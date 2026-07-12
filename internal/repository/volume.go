// Package repository handles all direct database interactions for volumes.
// Nothing in this package knows about gRPC — it works purely with domain types.
package repository

import (
	"sync"

	"github.com/dassabya1997/Go_GRPC_JWT/internal/db"
	pb "github.com/dassabya1997/Go_GRPC_JWT/proto/gen/volume"
	"gorm.io/gorm"
)

// VolumeRepository is the single point of contact for volume persistence.
// It keeps an in-memory map (fast reads) synced with a SQLite database
// (durability across restarts).
type VolumeRepository struct {
	mu      sync.RWMutex
	store   map[string]*pb.Volume // in-memory index keyed by volume ID
	database *gorm.DB
}

// New creates a ready-to-use VolumeRepository.
func New(database *gorm.DB) *VolumeRepository {
	return &VolumeRepository{
		store:    make(map[string]*pb.Volume),
		database: database,
	}
}

// Create persists a new volume to both the in-memory store and the database.
func (r *VolumeRepository) Create(vol *pb.Volume) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.store[vol.Id] = vol
	return r.database.Create(&db.VolumeModel{
		VolumeID: vol.Id,
		Name:     vol.Name,
		SizeGB:   vol.SizeGb,
		Status:   vol.Status,
	}).Error
}

// Get returns a volume by ID, or nil if not found.
func (r *VolumeRepository) Get(id string) (*pb.Volume, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	vol, ok := r.store[id]
	return vol, ok
}

// List returns all volumes currently in the in-memory store.
func (r *VolumeRepository) List() []*pb.Volume {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]*pb.Volume, 0, len(r.store))
	for _, v := range r.store {
		out = append(out, v)
	}
	return out
}

// Update modifies name/size of an existing volume (in-memory only for now).
// Returns false when the volume is not found.
func (r *VolumeRepository) Update(id, name string, sizeGb int32) (*pb.Volume, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	vol, ok := r.store[id]
	if !ok {
		return nil, false
	}
	if name != "" {
		vol.Name = name
	}
	if sizeGb > 0 {
		vol.SizeGb = sizeGb
	}
	return vol, true
}

// Delete removes a volume from the in-memory store.
// Returns false when the volume is not found.
func (r *VolumeRepository) Delete(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.store[id]; !ok {
		return false
	}
	delete(r.store, id)
	return true
}
