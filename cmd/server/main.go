package main

import (
	"context"
	"log"
	"net"

	"github.com/dassabya1997/Go_GRPC_JWT/internal/db"
	"github.com/dassabya1997/Go_GRPC_JWT/internal/handlers"
	"github.com/dassabya1997/Go_GRPC_JWT/internal/middleware"
	"github.com/dassabya1997/Go_GRPC_JWT/internal/repository"
	pb "github.com/dassabya1997/Go_GRPC_JWT/proto/gen/volume"

	"google.golang.org/grpc"
)

// ============================================================
//  server — thin facade that satisfies pb.VolumeServiceServer
//
//  It owns no logic; it delegates every call to the correct
//  handler. This keeps main.go to pure wiring code.
// ============================================================

type server struct {
	pb.UnimplementedVolumeServiceServer
	auth   *handlers.AuthHandler
	volume *handlers.VolumeHandler
}

// ---- Auth RPCs ----

func (s *server) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	return s.auth.Login(ctx, req)
}

func (s *server) Ping(ctx context.Context, req *pb.PingRequest) (*pb.PingResponse, error) {
	return s.auth.Ping(ctx, req)
}

// ---- Volume CRUD RPCs ----

func (s *server) CreateVolume(ctx context.Context, req *pb.CreateVolumeRequest) (*pb.CreateVolumeResponse, error) {
	return s.volume.CreateVolume(ctx, req)
}

func (s *server) GetVolume(ctx context.Context, req *pb.GetVolumeRequest) (*pb.GetVolumeResponse, error) {
	return s.volume.GetVolume(ctx, req)
}

func (s *server) ListVolumes(ctx context.Context, req *pb.ListVolumesRequest) (*pb.ListVolumesResponse, error) {
	return s.volume.ListVolumes(ctx, req)
}

func (s *server) UpdateVolume(ctx context.Context, req *pb.UpdateVolumeRequest) (*pb.UpdateVolumeResponse, error) {
	return s.volume.UpdateVolume(ctx, req)
}

func (s *server) DeleteVolume(ctx context.Context, req *pb.DeleteVolumeRequest) (*pb.DeleteVolumeResponse, error) {
	return s.volume.DeleteVolume(ctx, req)
}

// ============================================================
//  main — wire dependencies and start the gRPC server
// ============================================================

func main() {
	// 1. Open the SQLite database (creates volumes.db if absent)
	database, err := db.Connect()
	if err != nil {
		log.Fatalf("DB connect error: %v", err)
	}

	// 2. Build the dependency chain:
	//    database → repository → handlers → server
	repo := repository.New(database)

	srv := &server{
		auth:   handlers.NewAuthHandler(),
		volume: handlers.NewVolumeHandler(repo),
	}

	// 3. Start listening
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// 4. Create the gRPC server with the JWT middleware attached
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(middleware.JWTInterceptor),
	)

	pb.RegisterVolumeServiceServer(grpcServer, srv)

	log.Println("gRPC server listening on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
