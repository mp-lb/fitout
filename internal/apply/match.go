package apply

// matches reports whether a layer is named by any term, as its id or a tag.
func matches(id string, tags []string, terms []string) bool {
	for _, t := range terms {
		if t == id {
			return true
		}
		for _, tag := range tags {
			if t == tag {
				return true
			}
		}
	}
	return false
}

func namedByID(id string, terms []string) bool {
	for _, t := range terms {
		if t == id {
			return true
		}
	}
	return false
}
