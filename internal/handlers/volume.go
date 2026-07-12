// Package handlers contains gRPC handler implementations for volume CRUD.
// Each method satisfies one RPC in the VolumeService proto definition.
// Handlers delegate storage to the repository — they hold no state themselves.
package handlers

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/dassabya1997/Go_GRPC_JWT/internal/repository"
	pb "github.com/dassabya1997/Go_GRPC_JWT/proto/gen/volume"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// VolumeHandler implements pb.VolumeServiceServer for the CRUD methods.
type VolumeHandler struct {
	repo *repository.VolumeRepository
}

// NewVolumeHandler wires a VolumeHandler to its repository.
func NewVolumeHandler(repo *repository.VolumeRepository) *VolumeHandler {
	return &VolumeHandler{repo: repo}
}

// generateID returns a nanosecond-based unique volume ID.
func generateID() string {
	return fmt.Sprintf("vol-%d", time.Now().UnixNano())
}

// CreateVolume creates a new volume and persists it.
func (h *VolumeHandler) CreateVolume(_ context.Context, req *pb.CreateVolumeRequest) (*pb.CreateVolumeResponse, error) {
	vol := &pb.Volume{
		Id:     generateID(),
		Name:   req.Name,
		SizeGb: req.SizeGb,
		Status: "available",
	}

	if err := h.repo.Create(vol); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create volume: %v", err)
	}

	log.Printf("[CreateVolume] id=%s name=%s size=%dGB", vol.Id, vol.Name, vol.SizeGb)
	return &pb.CreateVolumeResponse{Volume: vol}, nil
}

// GetVolume fetches a single volume by ID.
func (h *VolumeHandler) GetVolume(_ context.Context, req *pb.GetVolumeRequest) (*pb.GetVolumeResponse, error) {
	vol, ok := h.repo.Get(req.Id)
	if !ok {
		return nil, status.Errorf(codes.NotFound, "volume %s not found", req.Id)
	}
	return &pb.GetVolumeResponse{Volume: vol}, nil
}

// ListVolumes returns all volumes.
func (h *VolumeHandler) ListVolumes(_ context.Context, _ *pb.ListVolumesRequest) (*pb.ListVolumesResponse, error) {
	return &pb.ListVolumesResponse{Volumes: h.repo.List()}, nil
}

// UpdateVolume modifies the name and/or size of an existing volume.
func (h *VolumeHandler) UpdateVolume(_ context.Context, req *pb.UpdateVolumeRequest) (*pb.UpdateVolumeResponse, error) {
	vol, ok := h.repo.Update(req.Id, req.Name, req.SizeGb)
	if !ok {
		return nil, status.Errorf(codes.NotFound, "volume %s not found", req.Id)
	}
	return &pb.UpdateVolumeResponse{Volume: vol}, nil
}

// DeleteVolume removes a volume by ID.
func (h *VolumeHandler) DeleteVolume(_ context.Context, req *pb.DeleteVolumeRequest) (*pb.DeleteVolumeResponse, error) {
	if !h.repo.Delete(req.Id) {
		return nil, status.Errorf(codes.NotFound, "volume %s not found", req.Id)
	}
	return &pb.DeleteVolumeResponse{Message: "deleted " + req.Id}, nil
}
