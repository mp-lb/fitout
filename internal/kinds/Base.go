package kinds

import "github.com/mp-lb/fitout/internal/platform"

// base gives kinds the common defaults so each only overrides what differs.
type base struct{}

func (base) Validate(map[string]string) error { return nil }
func (base) Platforms() []platform.OS         { return nil }
func (base) Root() bool                       { return false }
func (base) Requires() []string               { return nil }
func (base) Needs() []string                  { return nil }
