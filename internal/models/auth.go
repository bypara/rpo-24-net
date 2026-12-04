package models

import "errors"

var (
	ErrLoginTaken   = errors.New("login is already taken")
	ErrUnauthorized = errors.New("invalid or expired credentials")
)

type ReqRegister struct {
	ReqUser
	Login    string `json:"login"`
	Password string `json:"password"`
}

type Credentials struct {
	UserID       int
	PasswordHash []byte
	PasswordSalt []byte
}

type Session struct {
	AccessHash       []byte
	RefreshHash      []byte
	AccessExpiresAt  int64
	RefreshExpiresAt int64
}

type Tokens struct {
	AccessToken      string
	RefreshToken     string
	AccessExpiresAt  int64
	RefreshExpiresAt int64
}
