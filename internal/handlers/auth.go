package handlers

import (
	"context"
	"strings"
	"time"

	authpb "awesomeProject3/api/auth/v1"
	"awesomeProject3/internal/models"

	"github.com/gofiber/fiber/v3"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const authTimeout = 3 * time.Second

type loginRequest struct {
	Login        string `json:"login"`
	Password     string `json:"password"`
	RefreshToken string `json:"refresh_token"`
}

func (h Handler) registerUser(c fiber.Ctx) error {
	var user models.ReqRegister
	if err := c.Bind().JSON(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	id, err := h.auth.RegisterUser(c.Context(), user)
	if err != nil {
		return replyError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": id})
}

func (h Handler) login(c fiber.Ctx) error {
	var req loginRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, cancel := context.WithTimeout(c.Context(), authTimeout)
	defer cancel()

	var tokens *authpb.Tokens
	var err error
	switch {
	case req.RefreshToken != "" && req.Login == "" && req.Password == "":
		tokens, err = h.tokens.RefreshToken(ctx, &authpb.RefreshTokenRequest{RefreshToken: req.RefreshToken})
	case req.RefreshToken == "" && req.Login != "" && req.Password != "":
		tokens, err = h.tokens.Login(ctx, &authpb.LoginRequest{Login: req.Login, Password: req.Password})
	default:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "send either login and password or a refresh_token"})
	}
	if err != nil {
		return replyTokenError(c, err)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(tokens)
}

func bearerToken(header string) string {
	scheme, token, found := strings.Cut(strings.TrimSpace(header), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}

func replyTokenError(c fiber.Ctx, err error) error {
	switch status.Code(err) {
	case codes.Unauthenticated:
		return replyError(c, models.ErrUnauthorized)
	case codes.Unavailable, codes.DeadlineExceeded, codes.Canceled:
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "auth service is unavailable"})
	default:
		return replyError(c, err)
	}
}
