package apply

import (
	"github.com/mp-lb/fitout/internal/hardware"
	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/mp-lb/fitout/internal/state"
)

// forThisHardware drops drivers whose hardware this computer doesn't have.
// A driver that's up stays, so taking the device out doesn't strand it.
func forThisHardware(layers []*manifest.Layer, store state.Store) ([]*manifest.Layer, error) {
	var out []*manifest.Layer
	for _, l := range layers {
		if l.Hardware != nil && !hardware.Present(*l.Hardware) {
			if _, recorded, err := store.Load(l.ID); err != nil {
				return nil, err
			} else if !recorded {
				continue
			}
		}
		out = append(out, l)
	}
	return out, nil
}
