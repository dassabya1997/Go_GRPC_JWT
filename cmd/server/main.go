package main

import (
	"context"
	"fmt"
	"log"
	"net"

	// Import the generated code — this is what protoc created for you
	pb "github.com/dassabya1997/Go_GRPC_JWT/proto/gen/volume"

	"google.golang.org/grpc"
)

// ---- 1. Define a struct that "implements" the VolumeService interface ----
//
// The generated code (volume_grpc.pb.go) defines an interface called
// VolumeServiceServer with methods like Ping(), CreateVolume(), etc.
// Your struct MUST have all those methods — otherwise Go will not compile.

type server struct {
	// This line embeds the "unimplemented" version of the interface.
	// It means: for any method you have NOT written yet, return a
	// "not implemented" error automatically. Very useful during development.
	pb.UnimplementedVolumeServiceServer
}

// ---- 2. Implement the Ping method ----
//
// The signature (inputs and outputs) MUST exactly match what the proto says.
// context.Context is always the first argument — it carries deadlines, cancellations.

func (s *server) Ping(ctx context.Context, req *pb.PingRequest) (*pb.PingResponse, error) {
	fmt.Printf("Received Ping: %s\n", req.Message)

	// Build and return the response
	return &pb.PingResponse{
		Reply: "Pong from server! You said: " + req.Message,
	}, nil
}

// ---- 3. Main: start the gRPC server ----

func main() {
	// Listen on TCP port 50051 on all network interfaces
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// Create a new gRPC server (no options yet — we add auth later)
	grpcServer := grpc.NewServer()

	// Register YOUR server struct so gRPC knows to route calls to it
	pb.RegisterVolumeServiceServer(grpcServer, &server{})

	log.Println("gRPC server listening on :50051")

	// Start serving — this blocks forever (until you Ctrl+C)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
