FROM golang:1.27.5-alpine AS builder
WORKDIR /app


COPY go.mod go.sum ./
RUN go mod download


COPY . .
# BuildKit mengisi TARGETARCH; tanpa BuildKit dipakai arsitektur mesin build.
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=linux GOARCH="${TARGETARCH:-$(go env GOARCH)}" go build -o main main.go


# Binary migrate diverifikasi dengan SHA-256 dari sha256sum.txt rilisnya. Saat
# mengganti versi, ganti juga kedua checksum.
RUN set -eu; \
    arch="${TARGETARCH:-$(go env GOARCH)}"; \
    case "$arch" in \
      amd64) sum=2ac648fbd1b127b69ab5a7b33cf96212178f71e22379fc50573630c6f4c7ce18 ;; \
      arm64) sum=2fea2455c0f3f07cc3f4b98471c951ad1a716059574b20b6416bd1e9058751c5 ;; \
      *) echo "arsitektur $arch tidak didukung (amd64 atau arm64)" >&2; exit 1 ;; \
    esac; \
    wget -qO migrate.tar.gz "https://github.com/golang-migrate/migrate/releases/download/v4.19.1/migrate.linux-$arch.tar.gz"; \
    echo "$sum  migrate.tar.gz" | sha256sum -c -; \
    tar xzf migrate.tar.gz migrate


FROM alpine:3.23
RUN apk add --no-cache netcat-openbsd tzdata
WORKDIR /app
COPY --from=builder /app/main .
COPY --from=builder /app/migrate ./migrate
COPY start.sh .
COPY wait-for.sh .
COPY db/migration ./db/migration
RUN chmod +x /app/start.sh /app/wait-for.sh

EXPOSE 3000
CMD ["/app/main"]
ENTRYPOINT ["/app/start.sh"]