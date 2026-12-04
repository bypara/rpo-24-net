package main

import (
	"database/sql"
	"fmt"
	"log"
	"net"

	authpb "awesomeProject3/api/auth/v1"
	"awesomeProject3/internal/grpcserver"
	"awesomeProject3/internal/handlers"
	"awesomeProject3/internal/repositorys"
	"awesomeProject3/internal/usecase"

	"github.com/gofiber/fiber/v3"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	_ "modernc.org/sqlite"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	db, err := sql.Open("sqlite", "file:users.db?_pragma=foreign_keys(1)")
	if err != nil {
		return fmt.Errorf("open SQLite: %w", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	repo, err := repositorys.New(db)
	if err != nil {
		return err
	}

	listener, err := net.Listen("tcp", "127.0.0.1:50051")
	if err != nil {
		return fmt.Errorf("listen for gRPC: %w", err)
	}
	defer listener.Close()

	conn, err := grpc.NewClient(listener.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("create gRPC client: %w", err)
	}
	defer conn.Close()

	auth := usecase.NewAuth(repo)
	grpcServer := grpc.NewServer()
	grpcserver.Register(grpcServer, auth)
	defer grpcServer.Stop()
	go func() {
		if err := grpcServer.Serve(listener); err != nil {
			log.Printf("serve gRPC: %v", err)
		}
	}()

	app := fiber.New()
	handlers.Register(app, usecase.New(repo), auth, authpb.NewAuthServiceClient(conn))
	return app.Listen(":3000")
}
