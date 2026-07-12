// Package middleware provides gRPC interceptors (server-side middleware).
// An interceptor wraps every RPC call — exactly like HTTP middleware.
package middleware

import (
	"context"
	"strings"

	"github.com/dassabya1997/Go_GRPC_JWT/internal/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// publicMethods lists RPC full-method paths that do NOT require a JWT.
var publicMethods = map[string]bool{
	"/volume.VolumeService/Login": true,
	"/volume.VolumeService/Ping":  true,
}

// JWTInterceptor is a gRPC UnaryServerInterceptor that:
//  1. Skips auth for public methods (Login, Ping).
//  2. Reads the "authorization: Bearer <token>" metadata header.
//  3. Validates the JWT; rejects the call if invalid.
//  4. Forwards to the real handler when the token is good.
func JWTInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	// Public route — no token needed
	if publicMethods[info.FullMethod] {
		return handler(ctx, req)
	}

	// Pull gRPC metadata (equivalent to HTTP headers) from the context
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing metadata")
	}

	values := md["authorization"]
	if len(values) == 0 {
		return nil, status.Error(codes.Unauthenticated, "missing authorization header")
	}

	// Strip "Bearer " prefix and validate
	tokenStr := strings.TrimPrefix(values[0], "Bearer ")
	if _, err := auth.ValidateToken(tokenStr); err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid token: %v", err)
	}

	return handler(ctx, req)
}
