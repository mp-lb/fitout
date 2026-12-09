package kinds

import (
	"strings"

	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/mp-lb/fitout/internal/paths"
)

// Owns is the owned paths a kind or layer declares (see manifest.Owns).
type Owns = manifest.Owns

// Owner is implemented by kinds that declare owned paths.
type Owner interface {
	Owns() Owns
}

// OneWayer is implemented by kinds that may be one-way: their up is not
// undone, because undoing costs more than it's worth.
type OneWayer interface {
	OneWay() bool
}

// OwnsOf returns the owned paths of a layer of kind k with params: the
// kind's, plus the layer's own (extra), expanded.
func OwnsOf(k Kind, params map[string]string, extra Owns) Owns {
	var own Owns
	if o, ok := k.(Owner); ok {
		own = o.Owns()
	}
	safe := append(append([]string{}, own.Safe...), extra.Safe...)
	data := append(append([]string{}, own.Data...), extra.Data...)
	return Owns{Safe: expandAll(safe, params), Data: expandAll(data, params)}
}

// IsOneWay reports whether layers of kind k are one-way.
func IsOneWay(k Kind) bool {
	o, ok := k.(OneWayer)
	return ok && o.OneWay()
}

func expandAll(list []string, params map[string]string) []string {
	var out []string
	for _, p := range list {
		for name, v := range params {
			p = strings.ReplaceAll(p, "{"+name+"}", v)
		}
		if strings.Contains(p, "{") {
			continue // a parameter the layer didn't set
		}
		out = append(out, paths.Expand(p))
	}
	return out
}
