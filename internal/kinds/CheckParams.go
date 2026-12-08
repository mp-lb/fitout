package kinds

import (
	"errors"
	"fmt"
	"sort"
)

// CheckParams rejects missing and unknown parameters, fills defaults and
// runs the kind's own checks. It returns the parameters to use.
func CheckParams(k Kind, given map[string]string) (map[string]string, error) {
	out := map[string]string{}
	for key, v := range given {
		out[key] = v
	}
	specs := k.Params()
	if specs != nil {
		known := map[string]bool{}
		var errs []error
		for _, p := range specs {
			known[p.Name] = true
			if _, ok := out[p.Name]; !ok {
				if p.Required {
					errs = append(errs, fmt.Errorf("%s needs %s", k.Name(), p.Name))
				} else if p.Default != "" {
					out[p.Name] = p.Default
				}
			}
		}
		var unknown []string
		for key := range out {
			if !known[key] {
				unknown = append(unknown, key)
			}
		}
		sort.Strings(unknown)
		for _, key := range unknown {
			errs = append(errs, fmt.Errorf("%s has no parameter %q", k.Name(), key))
		}
		if err := errors.Join(errs...); err != nil {
			return nil, err
		}
	}
	return out, k.Validate(out)
}
