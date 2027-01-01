-- Hapus data demo dulu: tanpa tabel penanda, akun demo tidak bisa dibedakan lagi.
DELETE FROM "users" WHERE "id" IN (SELECT "user_id" FROM "demo_accounts");
DELETE FROM "categories" WHERE "user_id" IN (SELECT "user_id" FROM "demo_accounts");

DROP TABLE IF EXISTS "demo_accounts";
