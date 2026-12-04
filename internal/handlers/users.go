package handlers

import (
	"context"
	"errors"
	"log"
	"strconv"

	authpb "awesomeProject3/api/auth/v1"
	"awesomeProject3/internal/models"
	"awesomeProject3/internal/usecase"

	"github.com/gofiber/fiber/v3"
)

var errInvalidID = errors.New("id must be a positive integer")

type Handler struct {
	uc     usecase.Usecase
	auth   *usecase.Auth
	tokens authpb.AuthServiceClient
}

func Register(app *fiber.App, uc usecase.Usecase, auth *usecase.Auth, tokens authpb.AuthServiceClient) {
	h := Handler{uc: uc, auth: auth, tokens: tokens}

	app.Get("/", h.getUsers)
	app.Post("/", h.createUser)
	app.Put("/", h.updateUser)
	app.Delete("/", h.deleteUser)

	app.Get("/users", h.getUsers)
	app.Post("/users", h.createUser)
	app.Put("/users/:id", h.updateUser)
	app.Delete("/users/:id", h.deleteUser)

	app.Post("/register", h.registerUser)
	app.Post("/login", h.login)
}

func (h Handler) getUsers(c fiber.Ctx) error {
	users, err := h.uc.GetUsers()
	if err != nil {
		return replyError(c, err)
	}
	return c.JSON(fiber.Map{"data": users})
}

func (h Handler) createUser(c fiber.Ctx) error {
	var user models.ReqUser
	if err := c.Bind().Body(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	if err := h.uc.CreateUser(user); err != nil {
		return replyError(c, err)
	}
	return c.Status(fiber.StatusCreated).Send(nil)
}

func (h Handler) updateUser(c fiber.Ctx) error {
	id, err := userID(c)
	if err != nil {
		return replyError(c, err)
	}
	var user models.ReqUser
	if err := c.Bind().Body(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	if err := h.uc.UpdateUser(id, user); err != nil {
		return replyError(c, err)
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}

func (h Handler) deleteUser(c fiber.Ctx) error {
	id, err := userID(c)
	if err != nil {
		return replyError(c, err)
	}
	token := bearerToken(c.Get(fiber.HeaderAuthorization))
	if token == "" {
		return replyError(c, models.ErrUnauthorized)
	}

	ctx, cancel := context.WithTimeout(c.Context(), authTimeout)
	defer cancel()
	owner, err := h.tokens.ValidateToken(ctx, &authpb.ValidateTokenRequest{AccessToken: token})
	if err != nil {
		return replyTokenError(c, err)
	}
	if owner.GetUserId() != int64(id) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "users can only delete their own account"})
	}
	if err := h.uc.DeleteUser(id); err != nil {
		return replyError(c, err)
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}

func userID(c fiber.Ctx) (int, error) {
	id, err := strconv.Atoi(c.Params("id", c.Query("id")))
	if err != nil || id <= 0 {
		return 0, errInvalidID
	}
	return id, nil
}

func replyError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, errInvalidID), errors.Is(err, usecase.ErrInvalidUser):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, models.ErrLoginTaken):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, models.ErrUnauthorized):
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, models.ErrUserNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	default:
		log.Printf("users request: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal server error"})
	}
}
