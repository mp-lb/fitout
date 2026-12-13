package apply

import "strings"

// genericNameParts end package ids without naming the app, as in
// org.kiwix.desktop or com.example.App.
var genericNameParts = map[string]bool{"desktop": true, "app": true, "application": true, "client": true, "gui": true}

// nameWord is the part of a package id (org.kiwix.desktop, @scope/tool,
// owner/repo) that names the app: its last part that isn't generic.
func nameWord(id string) string {
	parts := strings.FieldsFunc(id, func(r rune) bool { return strings.ContainsRune("./@:", r) })
	for i := len(parts) - 1; i >= 0; i-- {
		if !genericNameParts[strings.ToLower(parts[i])] {
			return parts[i]
		}
	}
	return ""
}
