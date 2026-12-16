package linode

import "context"

// Profile is the authenticated user's profile.
type Profile struct {
	UID      int    `json:"uid"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

// ProfileService reads the current user's profile.
type ProfileService struct{ client *Client }

// Get returns the profile of the token owner. It is a cheap way to verify a token.
func (s *ProfileService) Get(ctx context.Context) (*Profile, error) {
	var out Profile
	if err := s.client.do(ctx, "GET", "/profile", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
