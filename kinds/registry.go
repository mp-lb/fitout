// Package registry embeds the registry kinds' kind.yaml files, so
// `fitout docs kinds` can describe them without fetching anything. Fitout
// still fetches a kind's scripts on demand when a layer uses it.
package registry

import "embed"

//go:embed */kind.yaml
var Files embed.FS
