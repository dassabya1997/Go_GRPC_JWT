// Package handlers contains gRPC handler implementations for auth RPCs.
package handlers

import (
	"context"

	"github.com/dassabya1997/Go_GRPC_JWT/internal/auth"
	pb "github.com/dassabya1997/Go_GRPC_JWT/proto/gen/volume"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// AuthHandler implements the Login (and Ping) RPCs.
type AuthHandler struct{}

// NewAuthHandler returns an AuthHandler.
func NewAuthHandler() *AuthHandler { return &AuthHandler{} }

// Login validates credentials and returns a signed JWT.
// In a real app: look up the user in a database and hash-compare the password.
func (h *AuthHandler) Login(_ context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	if req.Username != "admin" || req.Password != "password123" {
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}

	token, err := auth.GenerateToken(req.Username)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate token")
	}

	return &pb.LoginResponse{Token: token}, nil
}

// Ping is a public health-check RPC (no auth required).
func (h *AuthHandler) Ping(_ context.Context, req *pb.PingRequest) (*pb.PingResponse, error) {
	return &pb.PingResponse{Reply: "Pong! " + req.Message}, nil
}
