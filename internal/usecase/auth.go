package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"strings"
	"time"

	"awesomeProject3/internal/models"

	"golang.org/x/crypto/argon2"
)

const (
	accessLifetime  = 15 * time.Minute
	refreshLifetime = 7 * 24 * time.Hour
)

type AuthRepository interface {
	RegisterUser(context.Context, models.ReqUser, string, models.Credentials) (int, error)
	GetCredentials(context.Context, string) (models.Credentials, error)
	CreateSession(context.Context, int, models.Session) error
	GetSessionUser(context.Context, []byte, int64) (int, error)
	RotateSession(context.Context, []byte, int64, models.Session) error
}

type Auth struct {
	repo AuthRepository
}

func NewAuth(repo AuthRepository) *Auth {
	return &Auth{repo: repo}
}

func (a *Auth) RegisterUser(ctx context.Context, user models.ReqRegister) (int, error) {
	if err := validateUser(user.ReqUser); err != nil {
		return 0, err
	}
	login := strings.TrimSpace(user.Login)
	if login == "" || user.Password == "" {
		return 0, fmt.Errorf("%w: login and password are required", ErrInvalidUser)
	}

	salt := make([]byte, 16)
	rand.Read(salt)
	return a.repo.RegisterUser(ctx, user.ReqUser, login, models.Credentials{
		PasswordHash: hashPassword(user.Password, salt),
		PasswordSalt: salt,
	})
}

func (a *Auth) Login(ctx context.Context, login, password string) (models.Tokens, error) {
	login = strings.TrimSpace(login)
	if login == "" || password == "" {
		return models.Tokens{}, models.ErrUnauthorized
	}
	credentials, err := a.repo.GetCredentials(ctx, login)
	if err != nil {
		return models.Tokens{}, err
	}
	hash := hashPassword(password, credentials.PasswordSalt)
	if subtle.ConstantTimeCompare(hash, credentials.PasswordHash) != 1 {
		return models.Tokens{}, models.ErrUnauthorized
	}

	tokens, session := newSession(time.Now())
	if err := a.repo.CreateSession(ctx, credentials.UserID, session); err != nil {
		return models.Tokens{}, err
	}
	return tokens, nil
}

func (a *Auth) ValidateToken(ctx context.Context, accessToken string) (int, error) {
	if accessToken == "" {
		return 0, models.ErrUnauthorized
	}
	return a.repo.GetSessionUser(ctx, hashToken(accessToken), time.Now().Unix())
}

func (a *Auth) RefreshToken(ctx context.Context, refreshToken string) (models.Tokens, error) {
	if refreshToken == "" {
		return models.Tokens{}, models.ErrUnauthorized
	}
	now := time.Now()
	tokens, session := newSession(now)
	if err := a.repo.RotateSession(ctx, hashToken(refreshToken), now.Unix(), session); err != nil {
		return models.Tokens{}, err
	}
	return tokens, nil
}

func newSession(now time.Time) (models.Tokens, models.Session) {
	tokens := models.Tokens{
		AccessToken:      rand.Text(),
		RefreshToken:     rand.Text(),
		AccessExpiresAt:  now.Add(accessLifetime).Unix(),
		RefreshExpiresAt: now.Add(refreshLifetime).Unix(),
	}
	session := models.Session{
		AccessHash:       hashToken(tokens.AccessToken),
		RefreshHash:      hashToken(tokens.RefreshToken),
		AccessExpiresAt:  tokens.AccessExpiresAt,
		RefreshExpiresAt: tokens.RefreshExpiresAt,
	}
	return tokens, session
}

func hashPassword(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 3, 64*1024, 4, 32)
}

func hashToken(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}
