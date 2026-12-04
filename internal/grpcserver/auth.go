package grpcserver

import (
	"context"
	"errors"
	"log"

	authpb "awesomeProject3/api/auth/v1"
	"awesomeProject3/internal/models"
	"awesomeProject3/internal/usecase"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthServer struct {
	authpb.UnimplementedAuthServiceServer
	uc *usecase.Auth
}

func Register(server *grpc.Server, uc *usecase.Auth) {
	authpb.RegisterAuthServiceServer(server, &AuthServer{uc: uc})
}

func (s *AuthServer) Login(ctx context.Context, req *authpb.LoginRequest) (*authpb.Tokens, error) {
	tokens, err := s.uc.Login(ctx, req.GetLogin(), req.GetPassword())
	if err != nil {
		return nil, authError(err)
	}
	return tokenResponse(tokens), nil
}

func (s *AuthServer) ValidateToken(ctx context.Context, req *authpb.ValidateTokenRequest) (*authpb.ValidateTokenResponse, error) {
	id, err := s.uc.ValidateToken(ctx, req.GetAccessToken())
	if err != nil {
		return nil, authError(err)
	}
	return &authpb.ValidateTokenResponse{UserId: int64(id)}, nil
}

func (s *AuthServer) RefreshToken(ctx context.Context, req *authpb.RefreshTokenRequest) (*authpb.Tokens, error) {
	tokens, err := s.uc.RefreshToken(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, authError(err)
	}
	return tokenResponse(tokens), nil
}

func tokenResponse(tokens models.Tokens) *authpb.Tokens {
	return &authpb.Tokens{
		AccessToken:      tokens.AccessToken,
		RefreshToken:     tokens.RefreshToken,
		AccessExpiresAt:  tokens.AccessExpiresAt,
		RefreshExpiresAt: tokens.RefreshExpiresAt,
	}
}

func authError(err error) error {
	switch {
	case errors.Is(err, models.ErrUnauthorized):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	default:
		log.Printf("auth RPC: %v", err)
		return status.Error(codes.Internal, "internal server error")
	}
}
