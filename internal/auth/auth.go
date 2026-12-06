package auth

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/DevParsi/R.RRast.ir/internal/crypto"
	"github.com/DevParsi/R.RRast.ir/internal/db"
)

type User struct {
	ID           int64
	Username     string
	PasswordHash string
	MasterKeyEnc []byte
	CreatedAt    int64
}

var ErrUsernameTaken = errors.New("نام کاربری قبلاً گرفته شده است")

func Register(database *db.DB, username, password string) (*User, error) {
	hash, err := crypto.HashPassword(password)
	if err != nil {
		return nil, err
	}

	masterKey := make([]byte, 32)

	result, err := database.Exec(
		"INSERT INTO users (username, password_hash, master_key_enc, created_at) VALUES (?, ?, ?, ?)",
		username, hash, masterKey, time.Now().Unix(),
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, ErrUsernameTaken
		}
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &User{
		ID:           id,
		Username:     username,
		PasswordHash: hash,
		MasterKeyEnc: masterKey,
		CreatedAt:    time.Now().Unix(),
	}, nil
}

func Login(database *db.DB, username, password string) (*User, error) {
	var user User
	err := database.QueryRow(
		"SELECT id, username, password_hash, master_key_enc, created_at FROM users WHERE username = ?",
		username,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.MasterKeyEnc, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, errors.New("کاربر یافت نشد")
	}
	if err != nil {
		return nil, err
	}

	if !crypto.VerifyPassword(user.PasswordHash, password) {
		return nil, errors.New("پسورد اشتباه است")
	}

	return &user, nil
}
