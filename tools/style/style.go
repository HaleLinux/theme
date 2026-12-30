package style

import (
	"strings"

	"github.com/HaleLinux/theme/tools/scheme"
)

// Files draws one whole style. The keys are paths inside the style's directory. What is missing here
// (icons of the edit mode, sticky notes, old meters) KSvg takes from Plasma's own style.
func Files(s scheme.Scheme, shape Shape) map[string][]byte {
	classes := Classes(s)
	out := map[string][]byte{}
	add := func(draw func(*Doc), names ...string) {
		for _, blurred := range []bool{false, true} {
			d := Doc{shape: shape, blurred: blurred}
			draw(&d)
			data := d.Bytes(classes)
			for _, n := range names {
				if strings.HasPrefix(n, "translucent/") == blurred {
					out[n+".svg"] = data
				}
			}
		}
	}
	// Plasma asks for these in the variants "solid", "opaque" and "translucent" too, by full name.
	everywhere := func(draw func(*Doc), name string) {
		add(draw, name, "solid/"+name, "opaque/"+name, "translucent/"+name)
	}
	everywhere(dialog, "dialogs/background")
	everywhere(panel, "widgets/panel-background")
	everywhere(tooltip, "widgets/tooltip")
	everywhere(widget, "widgets/background")
	add(translucentWidget, "widgets/translucentbackground")
	add(heading, "widgets/plasmoidheading")
	add(toolbar, "widgets/toolbar")
	add(groupFrame, "widgets/frame")
	add(scrollFrame, "widgets/scrollwidget")
	add(separator, "widgets/line")

	add(button, "widgets/button")
	add(field, "widgets/lineedit")
	add(row, "widgets/listitem")
	add(item, "widgets/viewitem")
	add(menuItem, "widgets/menubaritem")
	add(tabs, "widgets/tabbar")
	add(tasks, "widgets/tasks")
	add(pager, "widgets/pager")

	add(slider, "widgets/slider")
	add(meter, "widgets/bar_meter_horizontal", "widgets/bar_meter_vertical")
	add(scrollBar, "widgets/scrollbar")
	add(toggle, "widgets/switch")
	add(radio, "widgets/radiobutton")
	add(marks, "widgets/checkmarks")
	add(roundButton, "widgets/actionbutton")
	add(arrows, "widgets/arrows")
	add(busy, "widgets/busywidget")
	add(clock, "widgets/clock")
	out["plasmarc"] = shape.effects()
	out["metadata.json"] = shape.metadata()
	return out
}
