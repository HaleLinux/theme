package style

import (
	"fmt"
	"strings"

	_ "embed"
)

//go:embed plasmarc
var effects string

//go:embed metadata.json
var metadata string

// Shape is what the Plasma styles of the desktops differ in. The drawing itself is the same.
type Shape struct {
	// ID is the directory of the style, Name what people read.
	ID, Name string
	// Sheet, Tip and Control are the corner radii of popups, of tooltips and of what is pressed.
	Sheet, Tip, Control float64
	// Glass is the opacity of sheets where the window manager blurs what is behind them; 0 keeps them opaque.
	Glass float64
	// Boxed fields are blocks to write in; the others are lines to write on.
	Boxed bool
}

// Shapes are all styles; the first is that of the desktop with the line. The radii of the others follow
// windows.radius of their design (/usr/share/hale/styles), so that popups and windows belong together.
var Shapes = []Shape{
	{ID: "hale", Name: "Hale", Sheet: 5, Tip: 5, Control: 5},
	{ID: "hale-tan", Name: "Hale Tan", Sheet: 22, Tip: 10, Control: 9, Boxed: true},
	{ID: "hale-ada", Name: "Hale Ada", Sheet: 24, Tip: 10, Control: 11, Glass: 0.8, Boxed: true},
	{ID: "hale-pano", Name: "Hale Pano", Sheet: 11, Tip: 7, Control: 6, Boxed: true},
}

// corner is the size of a corner part that holds this radius; small ones share a size.
func corner(least, radius float64) float64 { return max(least, radius+1) }

// effects tells Plasma whether to ask for a blur. Opaque sheets do not, which also spares the graphics card.
func (s Shape) effects() []byte {
	if s.Glass == 0 {
		return []byte(effects)
	}
	return []byte("# Sheets are of glass where the window manager can blur what is behind them, and opaque elsewhere.\n" +
		strings.Replace(strings.SplitN(effects, "\n", 2)[1], "[BlurBehindEffect]\nenabled=false", "[BlurBehindEffect]\nenabled=true", 1))
}

func (s Shape) metadata() []byte {
	text := strings.Replace(metadata, `"Id": "hale"`, fmt.Sprintf(`"Id": %q`, s.ID), 1)
	return []byte(strings.Replace(text, `"Name": "Hale",
        "Version"`, fmt.Sprintf(`"Name": %q,
        "Version"`, s.Name), 1))
}
