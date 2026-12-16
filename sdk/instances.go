package linode

import (
	"context"
	"fmt"
	"time"
)

// Instance statuses reported by the API.
const (
	InstanceStatusRunning      = "running"
	InstanceStatusOffline      = "offline"
	InstanceStatusProvisioning = "provisioning"
	InstanceStatusBooting      = "booting"
	InstanceStatusShuttingDown = "shutting_down"
	InstanceStatusRebooting    = "rebooting"
)

// InstanceSpecs describes the resources of an instance plan.
type InstanceSpecs struct {
	Disk     int `json:"disk"`
	Memory   int `json:"memory"`
	VCPUs    int `json:"vcpus"`
	Transfer int `json:"transfer"`
	GPUs     int `json:"gpus"`
}

// Instance is a compute instance (a "Linode").
type Instance struct {
	ID         int           `json:"id"`
	Label      string        `json:"label"`
	Region     string        `json:"region"`
	Type       string        `json:"type"`
	Image      string        `json:"image"`
	Status     string        `json:"status"`
	IPv4       []string      `json:"ipv4"`
	IPv6       string        `json:"ipv6"`
	Tags       []string      `json:"tags"`
	Hypervisor string        `json:"hypervisor"`
	Created    string        `json:"created"`
	Updated    string        `json:"updated"`
	Specs      InstanceSpecs `json:"specs"`
}

// CreateInstanceRequest is the body for creating an instance.
type CreateInstanceRequest struct {
	Region         string   `json:"region"`
	Type           string   `json:"type"`
	Label          string   `json:"label,omitempty"`
	Image          string   `json:"image,omitempty"`
	RootPass       string   `json:"root_pass,omitempty"`
	AuthorizedKeys []string `json:"authorized_keys,omitempty"`
	Tags           []string `json:"tags,omitempty"`
	Booted         *bool    `json:"booted,omitempty"`
}

// UpdateInstanceRequest is the body for updating an instance. Nil/empty fields
// are left unchanged; a non-nil Tags pointer to an empty slice clears all tags.
type UpdateInstanceRequest struct {
	Label string    `json:"label,omitempty"`
	Tags  *[]string `json:"tags,omitempty"`
}

// InstancesService manages compute instances.
type InstancesService struct{ client *Client }

func instancePath(id int) string { return fmt.Sprintf("/linode/instances/%d", id) }

// Create provisions a new instance.
func (s *InstancesService) Create(ctx context.Context, req *CreateInstanceRequest) (*Instance, error) {
	var out Instance
	if err := s.client.do(ctx, "POST", "/linode/instances", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns a single instance.
func (s *InstancesService) Get(ctx context.Context, id int) (*Instance, error) {
	var out Instance
	if err := s.client.do(ctx, "GET", instancePath(id), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns one page of instances.
func (s *InstancesService) List(ctx context.Context, opts *ListOptions) (*Page[Instance], error) {
	return listPage[Instance](ctx, s.client, "/linode/instances", opts)
}

// ListAll returns every instance, following pagination automatically.
func (s *InstancesService) ListAll(ctx context.Context) ([]Instance, error) {
	return listAll[Instance](ctx, s.client, "/linode/instances")
}

// Update modifies mutable fields of an instance.
func (s *InstancesService) Update(ctx context.Context, id int, req *UpdateInstanceRequest) (*Instance, error) {
	var out Instance
	if err := s.client.do(ctx, "PUT", instancePath(id), nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete permanently removes an instance.
func (s *InstancesService) Delete(ctx context.Context, id int) error {
	return s.client.do(ctx, "DELETE", instancePath(id), nil, nil, nil)
}

// Boot powers an instance on.
func (s *InstancesService) Boot(ctx context.Context, id int) error {
	return s.client.do(ctx, "POST", instancePath(id)+"/boot", nil, struct{}{}, nil)
}

// Reboot restarts an instance.
func (s *InstancesService) Reboot(ctx context.Context, id int) error {
	return s.client.do(ctx, "POST", instancePath(id)+"/reboot", nil, struct{}{}, nil)
}

// Shutdown powers an instance off.
func (s *InstancesService) Shutdown(ctx context.Context, id int) error {
	return s.client.do(ctx, "POST", instancePath(id)+"/shutdown", nil, struct{}{}, nil)
}

// WaitForStatus polls until the instance reaches status or timeout elapses.
// The first check happens immediately.
func (s *InstancesService) WaitForStatus(ctx context.Context, id int, status string, timeout, interval time.Duration) (*Instance, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	for {
		inst, err := s.Get(ctx, id)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ErrTimeout
			}
			return nil, err
		}
		if inst.Status == status {
			return inst, nil
		}
		if err := sleep(ctx, interval); err != nil {
			return nil, ErrTimeout
		}
	}
}
