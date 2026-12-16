package linode

import (
	"context"
	"fmt"
)

// Volume is a block storage volume.
type Volume struct {
	ID             int      `json:"id"`
	Label          string   `json:"label"`
	Size           int      `json:"size"` // GiB
	Region         string   `json:"region"`
	Status         string   `json:"status"`
	LinodeID       *int     `json:"linode_id"`
	FilesystemPath string   `json:"filesystem_path"`
	Tags           []string `json:"tags"`
}

// CreateVolumeRequest is the body for creating a volume.
type CreateVolumeRequest struct {
	Label    string   `json:"label"`
	Region   string   `json:"region,omitempty"`
	Size     int      `json:"size,omitempty"`
	LinodeID *int     `json:"linode_id,omitempty"`
	Tags     []string `json:"tags,omitempty"`
}

// UpdateVolumeRequest is the body for updating a volume.
type UpdateVolumeRequest struct {
	Label string    `json:"label,omitempty"`
	Tags  *[]string `json:"tags,omitempty"`
}

// VolumesService manages block storage volumes.
type VolumesService struct{ client *Client }

func volumePath(id int) string { return fmt.Sprintf("/volumes/%d", id) }

// Create adds a volume.
func (s *VolumesService) Create(ctx context.Context, req *CreateVolumeRequest) (*Volume, error) {
	var out Volume
	if err := s.client.do(ctx, "POST", "/volumes", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns a volume by ID.
func (s *VolumesService) Get(ctx context.Context, id int) (*Volume, error) {
	var out Volume
	if err := s.client.do(ctx, "GET", volumePath(id), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns one page of volumes.
func (s *VolumesService) List(ctx context.Context, opts *ListOptions) (*Page[Volume], error) {
	return listPage[Volume](ctx, s.client, "/volumes", opts)
}

// ListAll returns every volume.
func (s *VolumesService) ListAll(ctx context.Context) ([]Volume, error) {
	return listAll[Volume](ctx, s.client, "/volumes")
}

// Update modifies a volume.
func (s *VolumesService) Update(ctx context.Context, id int, req *UpdateVolumeRequest) (*Volume, error) {
	var out Volume
	if err := s.client.do(ctx, "PUT", volumePath(id), nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes a volume.
func (s *VolumesService) Delete(ctx context.Context, id int) error {
	return s.client.do(ctx, "DELETE", volumePath(id), nil, nil, nil)
}
