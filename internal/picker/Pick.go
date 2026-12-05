package picker

import "github.com/charmbracelet/huh"

// Choice is one app offered in the picker.
type Choice struct {
	ID    string
	Label string
}

// Pick asks the user to tick apps and returns the chosen ids.
func Pick(title string, choices []Choice) ([]string, error) {
	options := make([]huh.Option[string], 0, len(choices))
	for _, c := range choices {
		options = append(options, huh.NewOption(c.Label, c.ID))
	}
	var picked []string
	err := huh.NewMultiSelect[string]().
		Title(title).
		Description("Space to tick, enter to confirm.").
		Options(options...).
		Value(&picked).
		Run()
	return picked, err
}
