package highlight

import "github.com/gdamore/tcell/v2"

// DefaultScheme provides a basic color scheme
var DefaultScheme = ColorScheme{
	Name:        "default",
	Keyword:     tcell.ColorBlue,
	Type:        tcell.ColorDarkCyan,
	String:      tcell.ColorGreen,
	Number:      tcell.ColorYellow,
	Comment:     tcell.ColorGray,
	Function:    tcell.ColorDarkMagenta,
	Operator:    tcell.ColorWhite,
	Punctuation: tcell.ColorWhite,
	Label:       tcell.ColorYellow,
	Register:    tcell.ColorAliceBlue,
	Directive:   tcell.ColorFuchsia,
	Variable:    tcell.ColorWhite,
	Constant:    tcell.ColorYellow,
	Default:     tcell.ColorWhite,
}

// MonokaiScheme - popular dark theme
var MonokaiScheme = ColorScheme{
	Name:        "monokai",
	Keyword:     tcell.ColorPurple,
	Type:        tcell.ColorLightCyan,
	String:      tcell.ColorYellow,
	Number:      tcell.ColorPurple,
	Comment:     tcell.ColorGray,
	Function:    tcell.ColorGreen,
	Operator:    tcell.ColorRed,
	Punctuation: tcell.ColorWhite,
	Label:       tcell.ColorYellow,
	Register:    tcell.ColorLightCyan,
	Directive:   tcell.ColorPurple,
	Variable:    tcell.ColorWhite,
	Constant:    tcell.ColorPurple,
	Default:     tcell.ColorWhite,
}

// SolarizedDarkScheme - solarized dark theme
var SolarizedDarkScheme = ColorScheme{
	Name:        "solarized-dark",
	Keyword:     tcell.ColorGreen,
	Type:        tcell.ColorYellow,
	String:      tcell.ColorTeal,
	Number:      tcell.ColorPurple,
	Comment:     tcell.ColorOlive,
	Function:    tcell.ColorBlue,
	Operator:    tcell.ColorOrange,
	Punctuation: tcell.ColorSilver,
	Label:       tcell.ColorOrange,
	Register:    tcell.ColorRed,
	Directive:   tcell.ColorPurple,
	Variable:    tcell.ColorBlue,
	Constant:    tcell.ColorPurple,
	Default:     tcell.ColorSilver,
}

// GetScheme returns a color scheme by name
func GetScheme(name string) ColorScheme {
	switch name {
	case "monokai":
		return MonokaiScheme
	case "solarized-dark":
		return SolarizedDarkScheme
	default:
		return DefaultScheme
	}
}

// AvailableSchemes returns the names of all available color schemes
func AvailableSchemes() []string {
	return []string{"default", "monokai", "solarized-dark"}
}
