package picker

import "github.com/charmbracelet/huh"

// Choice is one layer offered in the picker.
type Choice struct {
	ID       string
	Label    string
	Selected bool
}

// Pick asks the user to tick layers and returns the chosen ids.
func Pick(title string, choices []Choice) ([]string, error) {
	options := make([]huh.Option[string], 0, len(choices))
	for _, c := range choices {
		options = append(options, huh.NewOption(c.Label, c.ID).Selected(c.Selected))
	}
	var picked []string
	err := huh.NewMultiSelect[string]().
		Title(title).
		Description("Space ticks one, ctrl+a ticks or unticks all, / filters, enter confirms.").
		Options(options...).
		Value(&picked).
		Run()
	return picked, err
}
