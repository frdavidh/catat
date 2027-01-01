-- Penanda akun demo. Sengaja tanpa FK ke users: baris harus tetap ada walau user
-- menghapus akunnya sendiri, supaya kategorinya (tanpa FK ke users) tetap bisa
-- dibersihkan dan batas per IP tidak bisa diakali.
CREATE TABLE "demo_accounts" (
  "user_id" bigint PRIMARY KEY,
  "client_key" varchar(64) NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "expires_at" timestamptz NOT NULL
);

CREATE INDEX "idx_demo_accounts_expires_at" ON "demo_accounts" ("expires_at");
CREATE INDEX "idx_demo_accounts_client_key" ON "demo_accounts" ("client_key");
