package linode

import (
	"context"
	"fmt"
)

// Domain is a DNS zone managed by the DNS Manager.
type Domain struct {
	ID          int      `json:"id"`
	Domain      string   `json:"domain"`
	Type        string   `json:"type"`
	SOAEmail    string   `json:"soa_email"`
	Description string   `json:"description"`
	Status      string   `json:"status"`
	Tags        []string `json:"tags"`
	TTLSec      int      `json:"ttl_sec"`
	RefreshSec  int      `json:"refresh_sec"`
	RetrySec    int      `json:"retry_sec"`
	ExpireSec   int      `json:"expire_sec"`
}

// CreateDomainRequest is the body for creating a domain.
type CreateDomainRequest struct {
	Domain      string   `json:"domain"`
	Type        string   `json:"type,omitempty"` // "master" (default) or "slave"
	SOAEmail    string   `json:"soa_email,omitempty"`
	Description string   `json:"description,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	TTLSec      int      `json:"ttl_sec,omitempty"`
}

// UpdateDomainRequest is the body for updating a domain.
//
// Fields are pointers so that "leave unchanged" (nil) can be distinguished from
// "set to empty/zero" (e.g. clearing the description); see String and Int.
type UpdateDomainRequest struct {
	SOAEmail    *string   `json:"soa_email,omitempty"`
	Description *string   `json:"description,omitempty"`
	Tags        *[]string `json:"tags,omitempty"`
	TTLSec      *int      `json:"ttl_sec,omitempty"`
}

// DomainsService manages DNS domains.
type DomainsService struct{ client *Client }

func domainPath(id int) string { return fmt.Sprintf("/domains/%d", id) }

// Create adds a domain.
func (s *DomainsService) Create(ctx context.Context, req *CreateDomainRequest) (*Domain, error) {
	var out Domain
	if err := s.client.do(ctx, "POST", "/domains", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns a domain by ID.
func (s *DomainsService) Get(ctx context.Context, id int) (*Domain, error) {
	var out Domain
	if err := s.client.do(ctx, "GET", domainPath(id), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns one page of domains.
func (s *DomainsService) List(ctx context.Context, opts *ListOptions) (*Page[Domain], error) {
	return listPage[Domain](ctx, s.client, "/domains", opts)
}

// ListAll returns every domain.
func (s *DomainsService) ListAll(ctx context.Context) ([]Domain, error) {
	return listAll[Domain](ctx, s.client, "/domains")
}

// Update modifies a domain.
func (s *DomainsService) Update(ctx context.Context, id int, req *UpdateDomainRequest) (*Domain, error) {
	var out Domain
	if err := s.client.do(ctx, "PUT", domainPath(id), nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes a domain.
func (s *DomainsService) Delete(ctx context.Context, id int) error {
	return s.client.do(ctx, "DELETE", domainPath(id), nil, nil, nil)
}

// FindByName returns the domain whose name matches exactly, or nil.
func (s *DomainsService) FindByName(ctx context.Context, name string) (*Domain, error) {
	all, err := s.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	for i := range all {
		if all[i].Domain == name {
			return &all[i], nil
		}
	}
	return nil, nil
}
