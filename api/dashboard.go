package api

import (
	"errors"
	"net/http"
	"time"

	db "github.com/franklindh/catat/db/sqlc"
	"github.com/franklindh/catat/token"
	"github.com/franklindh/catat/util"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
)

type dashboardSummaryResponse struct {
	TotalIncome  pgtype.Numeric `json:"total_income" swaggertype:"number"`
	TotalExpense pgtype.Numeric `json:"total_expense" swaggertype:"number"`
}

type expenseByCategoryResponse struct {
	CategoryName     string         `json:"category_name"`
	IconUrl          string         `json:"icon_url"`
	TotalAmount      pgtype.Numeric `json:"total_amount" swaggertype:"number"`
	TransactionCount int64          `json:"transaction_count"`
}

type dailyExpenseTrendResponse struct {
	Date        string         `json:"date"`
	TotalAmount pgtype.Numeric `json:"total_amount" swaggertype:"number"`
}

type totalBalanceResponse struct {
	CurrentBalance pgtype.Numeric `json:"current_balance" swaggertype:"number"`
}

const defaultRangeDays = 30

type dateRange struct {
	start    pgtype.Timestamptz
	end      pgtype.Timestamptz
	location *time.Location
}

// dayBounds mengembalikan awal dan akhir satu hari kalender di zona tertentu.
// Akhirnya satu mikrodetik sebelum hari berikutnya, sesuai presisi Postgres.
func dayBounds(year int, month time.Month, day int, location *time.Location) (time.Time, time.Time) {
	start := time.Date(year, month, day, 0, 0, 0, 0, location)
	next := time.Date(year, month, day+1, 0, 0, 0, 0, location)
	return start, next.Add(-time.Microsecond)
}

// parseDateQuery menerima RFC3339 atau YYYY-MM-DD. Tanggal tanpa jam berarti
// seluruh hari itu di zona pengguna, jadi batas atas memakai akhir hari.
func parseDateQuery(ctx *gin.Context, paramName string, defaultValue time.Time, location *time.Location, upper bool) (pgtype.Timestamptz, error) {
	dateStr := ctx.Query(paramName)
	if dateStr == "" {
		return pgtype.Timestamptz{Time: defaultValue, Valid: true}, nil
	}

	parsedTime, err := time.Parse(time.RFC3339, dateStr)
	if err != nil {
		date, dateErr := time.Parse(time.DateOnly, dateStr)
		if dateErr != nil {
			return pgtype.Timestamptz{}, errors.New("invalid date format")
		}

		start, end := dayBounds(date.Year(), date.Month(), date.Day(), location)
		parsedTime = start
		if upper {
			parsedTime = end
		}
	}

	return pgtype.Timestamptz{Time: parsedTime, Valid: true}, nil
}

// parseDateRange membaca tz, start_date, dan end_date. Bawaannya 30 hari
// terakhir sampai akhir hari ini menurut zona pengguna.
func parseDateRange(ctx *gin.Context) (dateRange, error) {
	location, err := userLocation(ctx)
	if err != nil {
		return dateRange{}, err
	}

	year, month, day := time.Now().In(location).Date()
	defaultStart, _ := dayBounds(year, month, day-(defaultRangeDays-1), location)
	_, defaultEnd := dayBounds(year, month, day, location)

	start, err := parseDateQuery(ctx, "start_date", defaultStart, location, false)
	if err != nil {
		return dateRange{}, err
	}
	end, err := parseDateQuery(ctx, "end_date", defaultEnd, location, true)
	if err != nil {
		return dateRange{}, err
	}

	return dateRange{start: start, end: end, location: location}, nil
}

// getDashboard godoc
// @Summary      Get dashboard summary
// @Description  Mendapatkan ringkasan dashboard (total pemasukan dan pengeluaran)
// @Tags         Dashboard
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        start_date  query     string  false  "Start date (RFC3339, atau YYYY-MM-DD dihitung dari awal hari di zona tz)"
// @Param        end_date    query     string  false  "End date (RFC3339, atau YYYY-MM-DD sampai akhir hari di zona tz)"
// @Param        tz          query     string  false  "Zona waktu IANA, misalnya Asia/Jayapura (default UTC)"
// @Success      200         {object}  dashboardSummaryResponse
// @Failure      400         {object}  map[string]string  "Bad request"
// @Failure      401         {object}  map[string]string  "Unauthorized"
// @Failure      500         {object}  map[string]string  "Internal server error"
// @Router       /dashboard [get]
func (s *Server) getDashboard(ctx *gin.Context) {
	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, util.ErrorResponse(errors.New("authorization required")))
		return
	}

	authPayload, ok := payload.(*token.Payload)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, util.ErrorResponse(errors.New("invalid authorization payload")))
		return
	}

	period, err := parseDateRange(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, util.ErrorResponse(err))
		return
	}

	dashboard, err := s.store.GetDashboardSummary(ctx, db.GetDashboardSummaryParams{
		UserID:            authPayload.UserID,
		TransactionDate:   period.start,
		TransactionDate_2: period.end,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.ErrorResponse(err))
		return
	}

	rsp := dashboardSummaryResponse{
		TotalIncome:  dashboard.TotalIncome,
		TotalExpense: dashboard.TotalExpense,
	}
	ctx.JSON(http.StatusOK, rsp)
}

// getTotalBalance godoc
// @Summary      Get total balance
// @Description  Mendapatkan saldo total user (pemasukan - pengeluaran)
// @Tags         Dashboard
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  totalBalanceResponse
// @Failure      401  {object}  map[string]string  "Unauthorized"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /dashboard/balance [get]
func (s *Server) getTotalBalance(ctx *gin.Context) {
	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, util.ErrorResponse(errors.New("authorization required")))
		return
	}

	authPayload, ok := payload.(*token.Payload)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, util.ErrorResponse(errors.New("invalid authorization payload")))
		return
	}

	balance, err := s.store.GetTotalBalance(ctx, authPayload.UserID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.ErrorResponse(err))
		return
	}

	rsp := totalBalanceResponse{
		CurrentBalance: balance,
	}
	ctx.JSON(http.StatusOK, rsp)
}

// getExpenseByCategory godoc
// @Summary      Get expense by category
// @Description  Mendapatkan ringkasan pengeluaran berdasarkan kategori
// @Tags         Dashboard
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        start_date  query     string  false  "Start date (RFC3339, atau YYYY-MM-DD dihitung dari awal hari di zona tz)"
// @Param        end_date    query     string  false  "End date (RFC3339, atau YYYY-MM-DD sampai akhir hari di zona tz)"
// @Param        tz          query     string  false  "Zona waktu IANA, misalnya Asia/Jayapura (default UTC)"
// @Success      200         {array}   expenseByCategoryResponse
// @Failure      400         {object}  map[string]string  "Bad request"
// @Failure      401         {object}  map[string]string  "Unauthorized"
// @Failure      500         {object}  map[string]string  "Internal server error"
// @Router       /dashboard/expenses-by-category [get]
func (s *Server) getExpenseByCategory(ctx *gin.Context) {
	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, util.ErrorResponse(errors.New("authorization required")))
		return
	}

	authPayload, ok := payload.(*token.Payload)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, util.ErrorResponse(errors.New("invalid authorization payload")))
		return
	}

	period, err := parseDateRange(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, util.ErrorResponse(err))
		return
	}

	expenses, err := s.store.GetExpenseByCategory(ctx, db.GetExpenseByCategoryParams{
		UserID:            authPayload.UserID,
		TransactionDate:   period.start,
		TransactionDate_2: period.end,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.ErrorResponse(err))
		return
	}

	var rsp []expenseByCategoryResponse
	for _, expense := range expenses {
		iconUrl := ""
		if expense.IconUrl.Valid {
			iconUrl = expense.IconUrl.String
		}
		rsp = append(rsp, expenseByCategoryResponse{
			CategoryName:     expense.CategoryName,
			IconUrl:          iconUrl,
			TotalAmount:      expense.TotalAmount,
			TransactionCount: expense.TransactionCount,
		})
	}

	ctx.JSON(http.StatusOK, rsp)
}

// getDailyExpenseTrend godoc
// @Summary      Get daily expense trend
// @Description  Mendapatkan tren pengeluaran harian
// @Tags         Dashboard
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        start_date  query     string  false  "Start date (RFC3339, atau YYYY-MM-DD dihitung dari awal hari di zona tz)"
// @Param        end_date    query     string  false  "End date (RFC3339, atau YYYY-MM-DD sampai akhir hari di zona tz)"
// @Param        tz          query     string  false  "Zona waktu IANA, misalnya Asia/Jayapura (default UTC)"
// @Success      200         {array}   dailyExpenseTrendResponse
// @Failure      400         {object}  map[string]string  "Bad request"
// @Failure      401         {object}  map[string]string  "Unauthorized"
// @Failure      500         {object}  map[string]string  "Internal server error"
// @Router       /dashboard/daily-expense-trend [get]
func (s *Server) getDailyExpenseTrend(ctx *gin.Context) {
	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, util.ErrorResponse(errors.New("authorization required")))
		return
	}

	authPayload, ok := payload.(*token.Payload)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, util.ErrorResponse(errors.New("invalid authorization payload")))
		return
	}

	period, err := parseDateRange(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, util.ErrorResponse(err))
		return
	}

	trends, err := s.store.GetDailyExpenseTrend(ctx, db.GetDailyExpenseTrendParams{
		UserID:            authPayload.UserID,
		TransactionDate:   period.start,
		TransactionDate_2: period.end,
		Timezone:          period.location.String(),
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.ErrorResponse(err))
		return
	}

	var rsp []dailyExpenseTrendResponse
	for _, trend := range trends {
		dateStr := ""
		if trend.Date.Valid {
			dateStr = trend.Date.Time.Format("2006-01-02")
		}
		rsp = append(rsp, dailyExpenseTrendResponse{
			Date:        dateStr,
			TotalAmount: trend.TotalAmount,
		})
	}

	ctx.JSON(http.StatusOK, rsp)
}
