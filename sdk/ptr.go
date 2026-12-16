package linode

// String returns a pointer to s, for optional request fields.
func String(s string) *string { return &s }

// Int returns a pointer to i, for optional request fields.
func Int(i int) *int { return &i }

// Bool returns a pointer to b, for optional request fields.
func Bool(b bool) *bool { return &b }
