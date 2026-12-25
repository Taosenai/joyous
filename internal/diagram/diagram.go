package diagram

import (
	_ "embed"
	"fmt"
	"math"
	"strings"

	"joyous/internal/input"
)

//go:embed art.svg
var art string

const Width, Height = 820, 330

type scene struct {
	layer strings.Builder
	extra map[*input.Device]map[*input.Control]bool
}

func SVG(t *input.Target, palette Palette, levers []*input.Control) string {
	if t.Kind != input.Gamepad && t.Kind != input.FlightYoke {
		image, _, _ := FlightSVG(t, palette, levers, FlightOptions{}, false)
		return image
	}
	s := draw(t, false)
	return palette.colors.Replace(strings.Replace(art, "<!-- controls -->", s.layer.String(), 1))
}

func AdditionalAxes(t *input.Target, d *input.Device) []*input.Control {
	used := draw(t, true).extra[d]
	var axes []*input.Control
	for _, c := range d.Controls {
		if c.Type != input.Key && !used[c] {
			axes = append(axes, c)
		}
	}
	return axes
}

func draw(t *input.Target, track bool) *scene {
	s := &scene{}
	if track {
		s.extra = make(map[*input.Device]map[*input.Control]bool)
	}
	d := t.Devices[0]
	switch t.Kind {
	case input.Gamepad:
		click := false
		var touch touchPoint
		for _, aux := range t.Devices[1:] {
			if aux.Err != nil {
				continue
			}
			click = click || aux.Pressed(input.TouchpadClick)
			if !touch.active {
				touch = readTouchpad(aux)
			}
		}
		s.gamepad(d, click, touch)
	case input.FlightYoke:
		s.yoke(d)
	}
	return s
}

func readTouchpad(aux *input.Device) touchPoint {
	// Check standard Linux multitouch or single-touch axes on companion touchpad nodes.
	tracking := aux.Control(input.Abs, 0x39) // ABS_MT_TRACKING_ID
	touching := aux.Pressed(0x14a) || (tracking != nil && tracking.Value >= 0)
	if !touching {
		return touchPoint{}
	}
	x := aux.Control(input.Abs, 0x35) // ABS_MT_POSITION_X
	y := aux.Control(input.Abs, 0x36) // ABS_MT_POSITION_Y
	if x == nil || y == nil {
		x = aux.Control(input.Abs, input.X)
		y = aux.Control(input.Abs, input.Y)
	}
	if x == nil || y == nil {
		return touchPoint{}
	}
	return touchPoint{x: x.Fraction(), y: y.Fraction(), active: true}
}

func (s *scene) axis(d *input.Device, codes ...uint16) *input.Control {
	for _, code := range codes {
		if c := d.Control(input.Abs, code); c != nil {
			if s.extra != nil {
				if s.extra[d] == nil {
					s.extra[d] = make(map[*input.Control]bool)
				}
				s.extra[d][c] = true
			}
			return c
		}
	}
	return nil
}

func (s *scene) shell(id string) {
	fmt.Fprintf(&s.layer, `<use xlink:href="#%s"/>`, id)
}

func colors(active bool) (fill, border, ink string) {
	if active {
		return "@accent@", "@accent-edge@", "@accent-ink@"
	}
	return "@key@", "@edge@", "@ink@"
}

func (s *scene) button(x, y, w, h float64, label string, active bool) {
	fill, border, ink := colors(active)
	fmt.Fprintf(&s.layer, `<rect x="%g" y="%g" width="%g" height="%g" rx="%g" fill="%s" stroke="%s" stroke-width="1.15"/>`,
		x-w/2, y-h/2, w, h, min(w, h)/2, fill, border)
	if label != "" {
		fmt.Fprintf(&s.layer, `<text x="%g" y="%g" fill="%s" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="600">%s</text>`, x, y+4, ink, label)
	}
}

func (s *scene) key(d *input.Device, code uint16, x, y, w, h float64, label string) {
	if d.Control(input.Key, code) != nil {
		s.button(x, y, w, h, label, d.Pressed(code))
	}
}

func (s *scene) meter(x, y, w float64, value float64) {
	fmt.Fprintf(&s.layer, `<rect x="%g" y="%g" width="%g" height="5" rx="2.5" fill="@recess@" stroke="@detail@"/>`, x, y, w)
	if value > 0 {
		fmt.Fprintf(&s.layer, `<rect x="%g" y="%g" width="%.1f" height="5" rx="2.5" fill="@accent@"/>`, x, y, w*value)
	}
}

func (s *scene) centeredMeter(x, y, w, centered float64) {
	fmt.Fprintf(&s.layer, `<rect x="%g" y="%g" width="%g" height="5" rx="2.5" fill="@recess@" stroke="@detail@"/>`, x, y, w)
	mid := x + w/2
	fmt.Fprintf(&s.layer, `<line x1="%g" y1="%g" x2="%g" y2="%g" stroke="@edge@" stroke-width="1"/>`, mid, y-1.5, mid, y+6.5)
	if math.Abs(centered) > .02 {
		half := w / 2 * centered
		fx := mid
		fw := half
		if half < 0 {
			fx = mid + half
			fw = -half
		}
		fmt.Fprintf(&s.layer, `<rect x="%.1f" y="%g" width="%.1f" height="5" rx="2.5" fill="@accent@"/>`, fx, y, fw)
	}
}

func (s *scene) yoke(d *input.Device) {
	s.shell("yoke")
	pitch, roll := s.axis(d, input.Y), s.axis(d, input.X, input.RX)
	x, y := roll.Centered()*24, pitch.Centered()*18
	border := "@edge@"
	if math.Hypot(x, y) > 1.3 {
		border = "@accent-edge@"
	}
	// Shaft extending from housing to yoke hub.
	fmt.Fprintf(&s.layer, `<rect x="399" y="%.1f" width="22" height="%.1f" rx="4" fill="url(#metal-shell)" stroke="@edge@" stroke-width="1.2"/>`,
		178+y*0.5, max(12, 34-y*0.4))
	fmt.Fprintf(&s.layer, `<g transform="translate(0 %.1f) rotate(%.1f 410 188)">
		<path d="M288 94q8-12 25-5l19 9v43q0 24 18 30l31 10h58l31-10q18-6 18-30V98l19-9q17-7 25 5l6 49q2 51-47 68l-57 21h-48l-57-21q-49-17-47-68Z" fill="@shadow@" opacity=".45"/>
		<path d="M288 90q8-12 25-5l19 9v43q0 24 18 30l31 10h58l31-10q18-6 18-30V94l19-9q17-7 25 5l6 49q2 51-47 68l-57 21h-48l-57-21q-49-17-47-68Z" fill="url(#face-shell)" stroke="%s" stroke-width="1.8"/>
		<rect x="380" y="182" width="60" height="22" rx="6" fill="@recess@" stroke="@detail@"/>`,
		y, x, border)
	s.key(d, input.Trigger, 307, 118, 20, 20, "1")
	s.layer.WriteString("</g>")
	// Roll & Pitch telemetry bars.
	s.axisMark(164, 240, "ROLL")
	s.centeredMeter(124, 248, 80, roll.Centered())
	s.axisMark(656, 240, "PITCH")
	s.centeredMeter(616, 248, 80, pitch.Centered())
}
