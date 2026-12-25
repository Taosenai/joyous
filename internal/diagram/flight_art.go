package diagram

import (
	"fmt"
	"html"
	"math"
	"slices"
	"strings"

	"joyous/internal/input"
)

func (s *scene) flightHat(x, y, size float64, c hatAxes) {
	dx, dy := c.horizontal.Centered(), c.vertical.Centered()
	s.flightHatXY(x, y, size, dx, dy, c.number, "")
}

func (s *scene) flightHatXY(x, y, size, dx, dy float64, number int, tag string) {
	active := math.Hypot(dx, dy) > .4
	fill, edge, _ := colors(active)
	wellStroke := "@edge@"
	if active {
		wellStroke = "@accent-edge@"
	}
	fmt.Fprintf(&s.layer, `<g transform="translate(%g %g)">
		<circle r="%g" fill="@recess@" stroke="%s" stroke-width="1.15"/>
		<path d="M%g 0H%gM0 %gV%g" stroke="@detail@" stroke-width=".9"/>
		<circle cx="%.1f" cy="%.1f" r="%g" fill="%s" stroke="%s" stroke-width="1.1"/>`,
		x, y, size, wellStroke, -size+2.5, size-2.5, -size+2.5, size-2.5,
		dx*size*.45, dy*size*.45, size*.38, fill, edge)
	label := tag
	if label == "" && number > 0 {
		label = fmt.Sprintf("H%d", number)
	}
	if label != "" {
		fmt.Fprintf(&s.layer, `<text x="0" y="%g" text-anchor="middle" font-family="sans-serif" font-size="9" font-weight="600" fill="@ink-dim@">%s</text>`, size+10, label)
	}
	s.layer.WriteString("</g>")
}

func (s *scene) buttonHat(x, y, size float64, up, right, down, left bool, tag string) {
	var dx, dy float64
	if left {
		dx -= 1
	}
	if right {
		dx += 1
	}
	if up {
		dy -= 1
	}
	if down {
		dy += 1
	}
	if dx != 0 && dy != 0 {
		dx *= .707
		dy *= .707
	}
	s.flightHatXY(x, y, size, dx, dy, 0, tag)
}

func (s *scene) miniStick(x, y, size float64, ax, ay *input.Control, clicked bool, tag string) {
	dx, dy := ax.Centered(), ay.Centered()
	moved := math.Hypot(dx, dy) > .08
	stroke := "@edge@"
	if clicked || moved {
		stroke = "@accent-edge@"
	}
	capFill, capEdge := "url(#thumb-cap)", "@edge@"
	if clicked {
		capFill, capEdge = "@accent@", "@accent-edge@"
	} else if moved {
		capEdge = "@accent-edge@"
	}
	fmt.Fprintf(&s.layer, `<g transform="translate(%g %g)">
		<circle r="%g" fill="@recess@" stroke="%s" stroke-width="1.2"/>
		<path d="M%g 0H%gM0 %gV%g" stroke="@detail@" stroke-width=".85"/>`,
		x, y, size, stroke, -size+2.5, size-2.5, -size+2.5, size-2.5)
	if moved {
		fmt.Fprintf(&s.layer, `<line x1="0" y1="0" x2="%.1f" y2="%.1f" stroke="@accent@" stroke-width="1.6" stroke-linecap="round"/>`,
			dx*size*.55, dy*size*.55)
	}
	fmt.Fprintf(&s.layer, `<circle cx="%.1f" cy="%.1f" r="%g" fill="%s" stroke="%s" stroke-width="1.15"/>`,
		dx*size*.55, dy*size*.55, size*.42, capFill, capEdge)
	if tag != "" {
		fmt.Fprintf(&s.layer, `<text x="0" y="%g" text-anchor="middle" font-family="sans-serif" font-size="8.5" font-weight="600" fill="@ink-dim@">%s</text>`, size+10, tag)
	}
	s.layer.WriteString("</g>")
}

func (s *scene) gimbalReticle(x, y, r float64, ax, ay *input.Control) {
	dx, dy := ax.Centered(), ay.Centered()
	moved := math.Hypot(dx, dy) > .04
	border := "@detail@"
	if moved {
		border = "@accent-edge@"
	}
	px, py := dx*(r-4), dy*(r-4)
	fmt.Fprintf(&s.layer, `<g transform="translate(%g %g)">
		<rect x="%g" y="%g" width="%g" height="%g" rx="5" fill="@recess@" stroke="%s" stroke-width="1.1"/>
		<path d="M%g 0H%gM0 %gV%g" stroke="@detail@" stroke-width=".8" opacity=".75"/>
		<circle r="2" fill="@detail@"/>`,
		x, y, -r, -r, 2*r, 2*r, border, -r+3, r-3, -r+3, r-3)
	if moved {
		fmt.Fprintf(&s.layer, `<line x1="0" y1="0" x2="%.1f" y2="%.1f" stroke="@accent@" stroke-width="1.6" stroke-linecap="round"/>`, px, py)
	}
	dotFill := "@edge@"
	if moved {
		dotFill = "@accent@"
	}
	fmt.Fprintf(&s.layer, `<circle cx="%.1f" cy="%.1f" r="3.4" fill="%s" stroke="@accent-ink@" stroke-width=".8"/>
		<text x="0" y="%g" text-anchor="middle" font-family="sans-serif" font-size="8.5" font-weight="600" fill="@ink-dim@">X/Y</text></g>`,
		px, py, dotFill, r+10)
}

func (s *scene) smallBtn(x, y, r float64, label string, active bool, accentColor string) {
	fill, border, ink := "url(#key-cap)", "@edge@", "@ink@"
	if accentColor != "" {
		border = accentColor
	}
	if active {
		fill, border, ink = "@accent@", "@accent-edge@", "@accent-ink@"
	}
	fmt.Fprintf(&s.layer, `<circle cx="%g" cy="%g" r="%g" fill="@recess@" stroke="@detail@" stroke-width=".8"/>
		<circle cx="%g" cy="%g" r="%g" fill="%s" stroke="%s" stroke-width="1.35"/>`,
		x, y, r+1.6, x, y, r, fill, border)
	if label != "" {
		fontSize := 8.5
		if len(label) >= 3 {
			fontSize = 6.5
		} else if len(label) == 2 && r < 8.5 {
			fontSize = 7.2
		}
		fmt.Fprintf(&s.layer, `<text x="%g" y="%g" text-anchor="middle" font-family="sans-serif" font-size="%g" font-weight="700" fill="%s">%s</text>`,
			x, y+fontSize*.35, fontSize, ink, label)
	}
}

func (s *scene) callout(x1, y1, x2, y2 float64, text string, active bool) {
	stroke, ink := "@detail@", "@ink-dim@"
	if active {
		stroke, ink = "@accent-edge@", "@accent-edge@"
	}
	anchor := "start"
	tx := x2 + 4
	if x2 < x1 {
		anchor = "end"
		tx = x2 - 4
	}
	fmt.Fprintf(&s.layer, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="1" stroke-dasharray="2 2"/>
		<circle cx="%.1f" cy="%.1f" r="1.8" fill="%s"/>
		<text x="%.1f" y="%.1f" text-anchor="%s" font-family="sans-serif" font-size="8" font-weight="700" fill="%s">%s</text>`,
		x1, y1, x2, y2, stroke, x1, y1, stroke, tx, y2+2.8, anchor, ink, html.EscapeString(text))
}

func (s *scene) knurledWheel(x, y, w, h float64, active bool) {
	fill, border := "url(#metal-shell)", "@edge@"
	if active {
		fill, border = "@accent@", "@accent-edge@"
	}
	fmt.Fprintf(&s.layer, `<rect x="%g" y="%g" width="%g" height="%g" rx="3" fill="%s" stroke="%s" stroke-width="1.15"/>`,
		x-w/2, y-h/2, w, h, fill, border)
	// Subtle knurl ribs.
	if w > h {
		for gx := x - w/2 + 4; gx < x+w/2-2; gx += 4 {
			fmt.Fprintf(&s.layer, `<line x1="%.1f" y1="%g" x2="%.1f" y2="%g" stroke="@detail@" stroke-width=".9" opacity=".75"/>`, gx, y-h/2+1.5, gx, y+h/2-1.5)
		}
	} else {
		for gy := y - h/2 + 4; gy < y+h/2-2; gy += 4 {
			fmt.Fprintf(&s.layer, `<line x1="%g" y1="%.1f" x2="%g" y2="%.1f" stroke="@detail@" stroke-width=".9" opacity=".75"/>`, x-w/2+1.5, gy, x+w/2-1.5, gy)
		}
	}
}

func (s *scene) pillBtn(x, y, w, h float64, label string, active bool) {
	s.pillBtnAccent(x, y, w, h, label, active, "")
}

func (s *scene) pillBtnAccent(x, y, w, h float64, label string, active bool, accentColor string) {
	fill, border, ink := "url(#key-cap)", "@edge@", "@ink@"
	if accentColor != "" {
		border = accentColor
	}
	if active {
		fill, border, ink = "@accent@", "@accent-edge@", "@accent-ink@"
	}
	fmt.Fprintf(&s.layer, `<rect x="%g" y="%g" width="%g" height="%g" rx="%g" fill="%s" stroke="%s" stroke-width="1.15"/>`,
		x-w/2, y-h/2, w, h, min(4.5, h/2), fill, border)
	if label != "" {
		fmt.Fprintf(&s.layer, `<text x="%g" y="%g" text-anchor="middle" font-family="sans-serif" font-size="8.2" font-weight="600" fill="%s">%s</text>`, x, y+2.9, ink, label)
	}
}

func (s *scene) labeledPanel(y, height int, title string) {
	s.panel(y, height)
	if title != "" {
		fmt.Fprintf(&s.layer, `<text x="50" y="%d" font-family="sans-serif" font-size="8.5" font-weight="700" fill="@ink-dim@" letter-spacing=".4">%s</text>`, y+16, html.EscapeString(title))
	}
}

func (s *scene) unitTitle(x, y float64, title string) {
	fmt.Fprintf(&s.layer, `<text x="%g" y="%g" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="700" fill="@ink-dim@" letter-spacing=".4">%s</text>`,
		x, y, title)
}

func stickTwist(d *input.Device) *input.Control {
	if axis := d.Control(input.Abs, input.Rudder); axis != nil {
		return axis
	}
	return d.Control(input.Abs, input.RZ)
}

func stickAxes(d *input.Device) []uint16 {
	axes := []uint16{input.X, input.Y}
	if twist := stickTwist(d); twist != nil {
		axes = append(axes, twist.Code)
	}
	return axes
}

func unitAxes(d *input.Device, levers []*input.Control, excluded ...uint16) []*input.Control {
	var axes []*input.Control
	for _, c := range d.Controls {
		if c.Type == input.Rel {
			axes = append(axes, c)
		} else if c.Type == input.Abs && (c.Code < input.HatX || c.Code > input.HatX+7) &&
			!slices.Contains(excluded, c.Code) && !slices.Contains(levers, c) {
			axes = append(axes, c)
		}
	}
	return axes
}

func (s *scene) flightDeck(top int, keys []numberedButton, hats []hatAxes, axes []*input.Control) int {
	for len(hats) > 0 {
		n := min(6, len(hats))
		top += 6
		s.panel(top, 60)
		for i, h := range hats[:n] {
			s.flightHat(65+50*float64(i), float64(top+24), 12, h)
		}
		top += 60
		hats = hats[n:]
	}
	for len(axes) > 0 {
		top += 6
		n := min(5, len(axes))
		s.panel(top, 72)
		for i, axis := range axes[:n] {
			s.dial(66+62*float64(i), top+28, axis, "")
		}
		top += 72
		axes = axes[n:]
	}
	for len(keys) > 0 {
		n := min(30, len(keys))
		rows := (n + 9) / 10
		top += 6
		s.panel(top, rows*28+16)
		for start := 0; start < n; start += 10 {
			s.deckKeys(keys[start:min(start+10, n)], top+21+start/10*28)
		}
		top += rows*28 + 16
		keys = keys[n:]
	}
	return top + 10
}

func (s *scene) panel(y, height int) {
	fmt.Fprintf(&s.layer, `<path d="M68 %dV%dM310 %dV%d" stroke="@edge@" stroke-width="6" stroke-linecap="round"/>
		<rect x="29" y="%d" width="326" height="%d" rx="9" fill="@shadow@" opacity=".35"/>
		<rect x="28" y="%d" width="326" height="%d" rx="9" fill="url(#face-shell)" stroke="@edge@" stroke-width="1.4"/>
		<rect x="41" y="%d" width="300" height="%d" rx="5" fill="@recess@" stroke="@detail@" stroke-width=".9"/>
		<circle cx="34.5" cy="%d" r="1.8" fill="@edge@"/><circle cx="347.5" cy="%d" r="1.8" fill="@edge@"/>`,
		y-10, y, y-10, y, y+3, height, y, height, y+6, height-12, y+10, y+10)
}

func (s *scene) deckKeys(keys []numberedButton, y int) {
	for i, c := range keys {
		x, py := 68+27*float64(i), float64(y)
		fill, edge, ink := colors(c.control.Value != 0)
		if c.control.Value == 0 {
			fill = "url(#key-cap)"
		}
		fmt.Fprintf(&s.layer, `<rect x="%g" y="%g" width="22" height="18" rx="4.5" fill="%s" stroke="%s" stroke-width="1.1"/>
			<text x="%g" y="%g" text-anchor="middle" font-family="sans-serif" font-size="9.5" font-weight="600" fill="%s">%d</text>`,
			x-11, py-9, fill, edge, x, py+3.5, ink, c.number)
	}
}

func (s *scene) axisMark(x float64, y int, name string) {
	fmt.Fprintf(&s.layer, `<text x="%g" y="%d" text-anchor="middle" font-family="sans-serif" font-size="9.5" font-weight="600" fill="@ink-dim@">%s</text>`, x, y, name)
}

func (s *scene) dial(x float64, y int, axis *input.Control, labelOverride string) {
	value := axis.Centered()
	if axis != nil && axis.Type == input.Rel {
		value = max(-1, min(1, float64(axis.Value)/12))
	}
	angle := (value * 135) - 90
	radians := angle * math.Pi / 180
	active := math.Abs(value) > .05
	needleColor := "@ink@"
	if active {
		needleColor = "@accent-edge@"
	}
	// Outer track arc (-225 deg to +45 deg, 270 deg sweep).
	r := 15.5
	fmt.Fprintf(&s.layer, `<circle cx="%g" cy="%d" r="17" fill="@recess@" stroke="@detail@" stroke-width="1"/>`, x, y)
	s.arc(x, float64(y), r, -225, 45, "@detail@", 2.2)
	if active {
		if value > 0 {
			s.arc(x, float64(y), r, -90, angle, "@accent@", 2.6)
		} else {
			s.arc(x, float64(y), r, angle, -90, "@accent@", 2.6)
		}
	}
	fmt.Fprintf(&s.layer, `<circle cx="%g" cy="%d" r="11" fill="url(#key-cap)" stroke="@edge@" stroke-width="1.1"/>
		<path d="M%g %d L%.1f %.1f" stroke="%s" stroke-width="2" stroke-linecap="round"/>`,
		x, y, x, y, x+9.5*math.Cos(radians), float64(y)+9.5*math.Sin(radians), needleColor)
	name := labelOverride
	if name == "" && axis != nil {
		name = strings.TrimPrefix(strings.TrimPrefix(axis.Label(), "ABS_"), "REL_")
	}
	if name != "" {
		s.axisMark(x, y+30, name)
	}
}

func (s *scene) arc(cx, cy, r, startDeg, endDeg float64, stroke string, width float64) {
	if endDeg-startDeg < 1 {
		return
	}
	sr, er := startDeg*math.Pi/180, endDeg*math.Pi/180
	x1, y1 := cx+r*math.Cos(sr), cy+r*math.Sin(sr)
	x2, y2 := cx+r*math.Cos(er), cy+r*math.Sin(er)
	large := 0
	if endDeg-startDeg > 180 {
		large = 1
	}
	fmt.Fprintf(&s.layer, `<path d="M%.1f %.1f A%.1f %.1f 0 %d 1 %.1f %.1f" fill="none" stroke="%s" stroke-width="%.1f" stroke-linecap="round"/>`,
		x1, y1, r, r, large, x2, y2, stroke, width)
}

func buttonByNumber(buttons []numberedButton, n int) *input.Control {
	if n >= 1 && n <= len(buttons) {
		return buttons[n-1].control
	}
	return nil
}

func buttonPressed(buttons []numberedButton, n int) bool {
	c := buttonByNumber(buttons, n)
	return c != nil && c.Value != 0
}
