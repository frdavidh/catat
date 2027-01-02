-- name: LockDemoAccounts :exec
-- Kunci sampai akhir transaksi agar cek batas dan insert tidak balapan antar replika.
SELECT pg_advisory_xact_lock(hashtext('catat:demo_accounts'));

-- name: CountDemoAccountsByClient :one
-- Akun yang sudah dihapus pemiliknya tetap dihitung sampai masa berlakunya habis.
SELECT COUNT(*) FROM demo_accounts
WHERE client_key = sqlc.arg(client_key) AND expires_at > sqlc.arg(now);

-- name: CountActiveDemoAccounts :one
SELECT COUNT(*) FROM demo_accounts d
JOIN users u ON u.id = d.user_id
WHERE d.expires_at > sqlc.arg(now);

-- name: CreateDemoAccountRecord :exec
INSERT INTO demo_accounts (user_id, client_key, created_at, expires_at)
VALUES ($1, $2, $3, $4);

-- name: DeleteExpiredDemoUsers :execrows
-- Transaksi ikut terhapus lewat ON DELETE CASCADE.
DELETE FROM users WHERE id IN (
    SELECT user_id FROM demo_accounts WHERE expires_at <= sqlc.arg(now)
);

-- name: DeleteExpiredDemoCategories :exec
DELETE FROM categories WHERE user_id IN (
    SELECT user_id FROM demo_accounts WHERE expires_at <= sqlc.arg(now)
);

-- name: DeleteExpiredDemoAccountRecords :exec
DELETE FROM demo_accounts WHERE expires_at <= sqlc.arg(now);

-- name: IsDemoUser :one
SELECT EXISTS (SELECT 1 FROM demo_accounts WHERE user_id = $1);

-- name: ListOldestDemoUsers :many
SELECT d.user_id FROM demo_accounts d
JOIN users u ON u.id = d.user_id
WHERE d.expires_at > sqlc.arg(now)
ORDER BY d.created_at, d.user_id
LIMIT sqlc.arg(max_rows);

-- name: DeleteUsersByIDs :exec
-- Transaksi ikut terhapus lewat ON DELETE CASCADE.
DELETE FROM users WHERE id = ANY(sqlc.arg(ids)::bigint[]);

-- name: DeleteCategoriesByUserIDs :exec
DELETE FROM categories WHERE user_id = ANY(sqlc.arg(ids)::bigint[]);
