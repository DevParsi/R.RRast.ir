-- migrations/001_init.sql
-- RooRast Database Schema v1

CREATE TABLE IF NOT EXISTS users (
                                     id             INTEGER PRIMARY KEY AUTOINCREMENT,
                                     username       TEXT UNIQUE NOT NULL,
                                     password_hash  TEXT NOT NULL,
                                     master_key_enc BLOB NOT NULL,
                                     created_at     INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS deep_accounts (
                                             id            INTEGER PRIMARY KEY AUTOINCREMENT,
                                             user_id       INTEGER NOT NULL REFERENCES users(id),
                                             password_hash TEXT NOT NULL,
                                             vault_key_enc BLOB NOT NULL,
                                             ui_theme      TEXT DEFAULT 'default',
                                             created_at    INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS documents (
                                         id          INTEGER PRIMARY KEY AUTOINCREMENT,
                                         user_id     INTEGER NOT NULL REFERENCES users(id),
                                         title       TEXT NOT NULL,
                                         slug        TEXT UNIQUE NOT NULL,
                                         format      TEXT NOT NULL,
                                         access      TEXT NOT NULL,
                                         content_enc BLOB,
                                         created_at  INTEGER NOT NULL,
                                         updated_at  INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS shortlinks (
                                          code       TEXT PRIMARY KEY,
                                          target     TEXT NOT NULL,
                                          created_at INTEGER NOT NULL
);