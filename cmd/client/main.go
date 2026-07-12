package main

import (
	"context"
	"log"
	"time"

	pb "github.com/dassabya1997/Go_GRPC_JWT/proto/gen/volume"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// ---- Connect to the server ----
	//
	// "localhost:50051" = where the server is running
	// grpc.WithTransportCredentials(insecure.NewCredentials()) = no TLS for now
	// (we add TLS in Next Steps)

	conn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("Could not connect: %v", err)
	}
	defer conn.Close() // always close the connection when main() exits

	// ---- Create a client stub ----
	//
	// This is a Go object that has methods matching your proto service.
	// When you call client.Ping(), it sends a network request to the server.

	client := pb.NewVolumeServiceClient(conn)

	// ---- Set a deadline ----
	//
	// Always use a context with timeout. If the server takes too long, cancel.

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// ---- Call Ping ----

	resp, err := client.Ping(ctx, &pb.PingRequest{Message: "Hello gRPC!"})
	if err != nil {
		log.Fatalf("Ping failed: %v", err)
	}

	log.Printf("Response from server: %s", resp.Reply)
}