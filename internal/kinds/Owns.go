package kinds

import (
	"strings"

	"github.com/mp-lb/fitout/internal/paths"
)

// Owns lists the paths a kind's tool keeps things in, beyond what up records
// itself. Safe paths hold what the tool can make again (caches, downloaded
// versions): down deletes them if they didn't exist before up. Data paths may
// hold something the user made or configured (history, logins): uninstall
// only offers them, default no.
//
// A path may use {param} for a layer parameter (~/.cache/{tool}) and ~ for
// the home folder.
type Owns struct {
	Safe []string `yaml:"safe"`
	Data []string `yaml:"data"`
}

// Owner is implemented by kinds that declare owned paths.
type Owner interface {
	Owns() Owns
}

// OneWayer is implemented by kinds that may be one-way: their up is not
// undone, because undoing costs more than it's worth.
type OneWayer interface {
	OneWay() bool
}

// OwnsOf returns k's owned paths for a layer with params, expanded.
func OwnsOf(k Kind, params map[string]string) Owns {
	o, ok := k.(Owner)
	if !ok {
		return Owns{}
	}
	own := o.Owns()
	return Owns{Safe: expandAll(own.Safe, params), Data: expandAll(own.Data, params)}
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
