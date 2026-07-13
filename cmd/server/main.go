package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"           // for thread-safe map access
	"time"

	"github.com/dassabya1997/Go_GRPC_JWT/internal/auth"
	pb "github.com/dassabya1997/Go_GRPC_JWT/proto/gen/volume"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// ============================================================
//  Server struct — holds all shared state
// ============================================================

type server struct {
	pb.UnimplementedVolumeServiceServer

	mu      sync.RWMutex        // protects the map for concurrent reads/writes
	volumes map[string]*pb.Volume
}

func newServer() *server {
	return &server{
		volumes: make(map[string]*pb.Volume),
	}
}

// ============================================================
//  Helper: generate a simple unique ID
// ============================================================

func generateID() string {
	return fmt.Sprintf("vol-%d", time.Now().UnixNano())
}

// ============================================================
//  Auth RPC — Login (public, no JWT needed to call this)
// ============================================================

// In a real app you would check against a database.
// Here we accept one hardcoded user for learning purposes.
func (s *server) Login(_ context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	if req.Username != "admin" || req.Password != "password123" {
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}

	token, err := auth.GenerateToken(req.Username)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate token")
	}

	return &pb.LoginResponse{Token: token}, nil
}

// ============================================================
//  Ping — health check (public)
// ============================================================

func (s *server) Ping(_ context.Context, req *pb.PingRequest) (*pb.PingResponse, error) {
	return &pb.PingResponse{Reply: "Pong! " + req.Message}, nil
}

// ============================================================
//  CRUD RPCs (all protected — interceptor checks JWT first)
// ============================================================

func (s *server) CreateVolume(_ context.Context, req *pb.CreateVolumeRequest) (*pb.CreateVolumeResponse, error) {
	vol := &pb.Volume{
		Id:     generateID(),
		Name:   req.Name,
		SizeGb: req.SizeGb,
		Status: "available",
	}

	s.mu.Lock()
	s.volumes[vol.Id] = vol
	s.mu.Unlock()

	log.Printf("Created volume: %s (%s, %dGB)", vol.Id, vol.Name, vol.SizeGb)
	return &pb.CreateVolumeResponse{Volume: vol}, nil
}

func (s *server) GetVolume(_ context.Context, req *pb.GetVolumeRequest) (*pb.GetVolumeResponse, error) {
	s.mu.RLock()
	vol, ok := s.volumes[req.Id]
	s.mu.RUnlock()

	if !ok {
		return nil, status.Errorf(codes.NotFound, "volume %s not found", req.Id)
	}
	return &pb.GetVolumeResponse{Volume: vol}, nil
}

func (s *server) ListVolumes(_ context.Context, _ *pb.ListVolumesRequest) (*pb.ListVolumesResponse, error) {
	s.mu.RLock()
	list := make([]*pb.Volume, 0, len(s.volumes))
	for _, v := range s.volumes {
		list = append(list, v)
	}
	s.mu.RUnlock()

	return &pb.ListVolumesResponse{Volumes: list}, nil
}

func (s *server) UpdateVolume(_ context.Context, req *pb.UpdateVolumeRequest) (*pb.UpdateVolumeResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	vol, ok := s.volumes[req.Id]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "volume %s not found", req.Id)
	}

	if req.Name != "" {
		vol.Name = req.Name
	}
	if req.SizeGb > 0 {
		vol.SizeGb = req.SizeGb
	}

	return &pb.UpdateVolumeResponse{Volume: vol}, nil
}

func (s *server) DeleteVolume(_ context.Context, req *pb.DeleteVolumeRequest) (*pb.DeleteVolumeResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.volumes[req.Id]; !ok {
		return nil, status.Errorf(codes.NotFound, "volume %s not found", req.Id)
	}

	delete(s.volumes, req.Id)
	return &pb.DeleteVolumeResponse{Message: "deleted " + req.Id}, nil
}

// ============================================================
//  JWT Interceptor — runs before EVERY RPC call
// ============================================================
//
// An interceptor is gRPC's equivalent of middleware.
// It sits between the network and your handler functions.

// publicMethods lists RPCs that do NOT need a token.
var publicMethods = map[string]bool{
	"/volume.VolumeService/Login": true,
	"/volume.VolumeService/Ping":  true,
}

func jwtInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	// ① Check if this RPC is on the public allow-list
    if publicMethods[info.FullMethod] {
        return handler(ctx, req)  // skip straight to the handler
    }

	// ② Extract incoming metadata from the context.
    //    metadata.FromIncomingContext reads the gRPC headers the client attached.
    //    ok=false means gRPC didn't attach metadata at all (very unusual).
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing metadata")
	}

	// ③ Read the "authorization" key from metadata.
    //    md["authorization"] returns a []string (multiple values allowed in HTTP/2).
    //    If empty → client sent no Authorization header → reject immediately.
	// The client sends the token as: authorization: Bearer 
	values := md["authorization"]
	if len(values) == 0 {
		return nil, status.Error(codes.Unauthenticated, "missing authorization header")
	}

	// ④ Strip the "Bearer " prefix to isolate the raw JWT string.
    //    strings.TrimPrefix is safe — if the prefix isn't there it returns the string unchanged.
    //    Raw JWT format: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwiZXhwIjoxNzE5ODI3MDU2fQ.xxxx
	tokenStr := strings.TrimPrefix(values[0], "Bearer ")

	// ⑤ Validate the JWT. Returns claims (username, expiry) if valid.
    //    Any signature mismatch, expired token, or wrong algorithm → error → reject.
	_, err := auth.ValidateToken(tokenStr)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid token: %v", err)
	}

	// ⑥ Token is valid → pass control to the actual handler
	return handler(ctx, req)
}

// ============================================================
//  main — wire everything together and start
// ============================================================

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// Attach the interceptor to the gRPC server
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(jwtInterceptor),
	)

	pb.RegisterVolumeServiceServer(grpcServer, newServer())

	log.Println("gRPC server listening on :50051")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}