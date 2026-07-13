package main

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "github.com/dassabya1997/Go_GRPC_JWT/proto/gen/volume"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

func main() {
	// ---- 1. Connect ----
	conn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("Connect failed: %v", err)
	}
	defer conn.Close()

	client := pb.NewVolumeServiceClient(conn)

	// ---- 2. Login to get a JWT ----
	loginCtx, cancelLogin := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelLogin()

	loginResp, err := client.Login(loginCtx, &pb.LoginRequest{
		Username: "admin",
		Password: "password123",
	})
	if err != nil {
		log.Fatalf("Login failed: %v", err)
	}
	fmt.Printf("Logged in. Token: %s...\n\n", loginResp.Token[:20])

	// ---- 3. Helper: create a context that carries the JWT ----
	//
	// metadata.AppendToOutgoingContext adds key-value pairs to the
	// context. gRPC sends them as headers to the server.

	authCtx := func() context.Context {
		ctx, _ := context.WithTimeout(context.Background(), 5*time.Second) //nolint// ② Attach the JWT as gRPC outgoing metadata.
    	
		//   "authorization" becomes a lowercase header key.
   		//   The value is literally the string "Bearer eyJhbGci..."
		return metadata.AppendToOutgoingContext(ctx,
			"authorization", "Bearer "+loginResp.Token,
		)
	}

	// ---- 4. Create a volume ----
	createResp, err := client.CreateVolume(authCtx(), &pb.CreateVolumeRequest{
		Name:   "my-first-volume",
		SizeGb: 100,
	})
	if err != nil {
		log.Fatalf("CreateVolume failed: %v", err)
	}
	vol := createResp.Volume
	fmt.Printf("Created: ID=%s Name=%s Size=%dGB Status=%s\n\n", vol.Id, vol.Name, vol.SizeGb, vol.Status)

	// ---- 5. Get it back ----
	// vol.Id was captured from the CreateVolume response earlier (line 65).
	// authCtx() injects the "authorization" metadata header.
	// &pb.GetVolumeRequest{Id: vol.Id} is the request proto message — only
	//   one field: the string ID of the volume we want to fetch.
	getResp, err := client.GetVolume(authCtx(), &pb.GetVolumeRequest{Id: vol.Id})
	if err != nil {
		log.Fatalf("GetVolume failed: %v", err)
	}
	fmt.Printf("Got: %+v\n\n", getResp.Volume)

	// ---- 6. List all ----
	// authCtx() injects the "authorization" metadata header.
	// &pb.ListVolumesRequest{} is an EMPTY message (proto: message ListVolumesRequest {})
	// No filter, no pagination — returns everything. Still needs auth.
	listResp, err := client.ListVolumes(authCtx(), &pb.ListVolumesRequest{})
	if err != nil {
		log.Fatalf("ListVolumes failed: %v", err)
	}
	fmt.Printf("Total volumes: %d\n\n", len(listResp.Volumes))

	// ---- 7. Update ----
	updateResp, err := client.UpdateVolume(authCtx(), &pb.UpdateVolumeRequest{
		Id:     vol.Id,
		Name:   "renamed-volume",
		SizeGb: 200,
	})
	if err != nil {
		log.Fatalf("UpdateVolume failed: %v", err)
	}
	fmt.Printf("Updated: %+v\n\n", updateResp.Volume)

	// ---- 8. Delete ----
	delResp, err := client.DeleteVolume(authCtx(), &pb.DeleteVolumeRequest{Id: vol.Id})
	if err != nil {
		log.Fatalf("DeleteVolume failed: %v", err)
	}
	fmt.Printf("Deleted: %s\n\n", delResp.Message)

	// ---- 9. Try without auth — should get Unauthenticated error ----
	noAuthCtx, cancelNoAuth := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelNoAuth()

	_, err = client.ListVolumes(noAuthCtx, &pb.ListVolumesRequest{})
	if err != nil {
		fmt.Printf("Expected error (no auth): %v\n", err)
	}
}