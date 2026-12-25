package diagram

import (
	"fmt"
	"math"
	"strings"

	"joyous/internal/input"
)

type point struct{ x, y float64 }

type gamepadLayout struct {
	shell                      string
	leftStick, rightStick      point
	dpad, face                 point
	selectKey, startKey, home  point
	capture                    point
	pitch, faceSize, thumbSize float64
	menu, labels               [2]string
	bumperNames, triggerNames  [2]string
	bumper, trigger            string
}

func padLayout(family input.Family) gamepadLayout {
	switch family {
	case input.Xbox:
		return gamepadLayout{
			shell: "pad-xbox", leftStick: point{305, 111}, rightStick: point{462, 171},
			dpad: point{357, 175}, face: point{512, 111}, pitch: 27, faceSize: 25, thumbSize: 23,
			selectKey: point{381, 110}, startKey: point{439, 110}, home: point{410, 72}, capture: point{410, 132},
			menu: [2]string{"▣", "≡"}, labels: [2]string{"View", "Menu"},
			bumperNames: [2]string{"LB", "RB"}, triggerNames: [2]string{"LT", "RT"},
			trigger: "M275 48Q299 32 333 32Q339 33 344 40L361 46Q312 42 275 52Z",
			bumper:  "M253 72Q267 52 288 49Q316 43 350 45L343 53Q286 53 253 73Z",
		}
	case input.PlayStation:
		return gamepadLayout{
			shell: "pad-playstation", leftStick: point{344, 169}, rightStick: point{477, 169},
			dpad: point{282, 113}, face: point{537, 113}, pitch: 29, faceSize: 26, thumbSize: 23,
			selectKey: point{314, 69}, startKey: point{506, 69}, home: point{410, 169},
			menu: [2]string{"⋯", "≡"}, labels: [2]string{"Create", "Options"},
			bumperNames: [2]string{"L1", "R1"}, triggerNames: [2]string{"L2", "R2"},
			trigger: "M255 51L257 40Q281 30 306 34Q309 34 310 45Z",
			bumper:  "M249 55L255 50Q280 42 313 44L317 49Q281 47 249 57Z",
		}
	case input.Switch:
		return gamepadLayout{
			shell: "pad-switch", leftStick: point{304, 115}, rightStick: point{462, 169},
			dpad: point{351, 169}, face: point{511, 115}, pitch: 28, faceSize: 24, thumbSize: 24,
			selectKey: point{362, 88}, startKey: point{458, 88}, home: point{438, 116}, capture: point{383, 116},
			menu: [2]string{"−", "+"}, labels: [2]string{"Minus", "Plus"},
			bumperNames: [2]string{"L", "R"}, triggerNames: [2]string{"ZL", "ZR"},
			trigger: "M277 48Q296 36 328 33Q335 33 352 42Q308 39 277 50Z",
			bumper:  "M253 67Q268 49 290 46Q313 41 345 42L337 49Q287 48 253 69Z",
		}
	default:
		return gamepadLayout{
			shell: "pad-generic", leftStick: point{351, 204}, rightStick: point{466, 204},
			dpad: point{294, 137}, face: point{523, 139}, pitch: 29, faceSize: 24, thumbSize: 25,
			selectKey: point{368, 107}, startKey: point{451, 107}, home: point{410, 124},
			menu: [2]string{"−", "+"}, labels: [2]string{"Select", "Start"},
			bumperNames: [2]string{"L", "R"}, triggerNames: [2]string{"LT", "RT"},
			trigger: "M279 49Q294 36 310 39Q314 39 318 47Z",
			bumper:  "M256 59Q279 46 314 46L321 50Q287 49 256 61Z",
		}
	}
}

type touchPoint struct {
	x, y   float64
	active bool
}

func (s *scene) gamepad(d *input.Device, touchpadPressed bool, touch touchPoint) {
	layout := padLayout(d.Family)
	keys := gamepadKeys(d)
	lx, ly := s.axis(d, input.X), s.axis(d, input.Y)
	rx, ry := s.axis(d, input.RX), s.axis(d, input.RY)
	if rx == nil && ry == nil {
		// Some drivers report the right stick as ABS_Z/ABS_RZ.
		z, rz := d.Control(input.Abs, input.Z), d.Control(input.Abs, input.RZ)
		dedicatedTriggers := d.Control(input.Abs, input.Brake) != nil && d.Control(input.Abs, input.Gas) != nil
		if z != nil && rz != nil && ((z.Min < 0 && rz.Min < 0) || dedicatedTriggers) {
			rx, ry = s.axis(d, input.Z), s.axis(d, input.RZ)
		}
	}
	var lt, rt *input.Control
	if rx == nil || rx.Code != input.Z {
		lt, rt = s.axis(d, input.Z, input.Brake, 0x15), s.axis(d, input.RZ, input.Gas, 0x14)
	} else {
		lt, rt = s.axis(d, input.Brake, 0x15), s.axis(d, input.Gas, 0x14)
	}
	lbAxis, rbAxis := s.axis(d, 0x13), s.axis(d, 0x12)

	// Flanking shoulder & trigger telemetry callouts.
	s.shoulderCallout(d, keys.lt, lt, layout.triggerNames[0], 116, 46, false)
	s.shoulderCallout(d, keys.lb, lbAxis, layout.bumperNames[0], 116, 80, false)
	s.shoulderCallout(d, keys.rt, rt, layout.triggerNames[1], 704, 46, true)
	s.shoulderCallout(d, keys.rb, rbAxis, layout.bumperNames[1], 704, 80, true)

	s.shoulder(d, keys.lt, lt, layout.trigger, false)
	s.shoulder(d, keys.rt, rt, layout.trigger, true)
	s.shell(layout.shell)
	s.shoulder(d, keys.lb, lbAxis, layout.bumper, false)
	s.shoulder(d, keys.rb, rbAxis, layout.bumper, true)

	if d.Family == input.PlayStation {
		s.touchpad(touchpadPressed, touch)
	}

	labels := faceLabels(d.Family)
	accents := faceAccents(d.Family)
	for i, delta := range [...]point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
		p := point{layout.face.x + delta.x*layout.pitch, layout.face.y + delta.y*layout.pitch}
		s.faceKey(d, keys.face[i], p.x, p.y, layout.faceSize, labels[i], accents[i])
	}
	s.directionPad(d, layout.dpad)
	s.key(d, keys.back, layout.selectKey.x, layout.selectKey.y, 17, 15, layout.menu[0])
	s.key(d, keys.start, layout.startKey.x, layout.startKey.y, 17, 15, layout.menu[1])
	s.homeKey(d, keys.home, layout.home.x, layout.home.y)
	if code := captureKey(d); code != 0 {
		s.key(d, code, layout.capture.x, layout.capture.y, 15, 13, "•")
	}
	s.thumb(layout.leftStick, layout.thumbSize, lx, ly, d.Pressed(keys.leftStick), "L")
	s.thumb(layout.rightStick, layout.thumbSize, rx, ry, d.Pressed(keys.rightStick), "R")
}

func (s *scene) shoulderCallout(d *input.Device, key uint16, axis *input.Control, name string, x, y float64, right bool) {
	if axis == nil && d.Control(input.Key, key) == nil {
		return
	}
	gain := axis.Fraction()
	pressed := d.Pressed(key)
	if pressed {
		gain = 1
	}
	active := pressed || gain > .02
	fill, border, ink := "@body@", "@detail@", "@ink-dim@"
	if active {
		fill, border, ink = "@accent-soft@", "@accent-edge@", "@ink@"
	}
	// Draw compact pill + analog bar.
	const w, h = 92., 22.
	left := x - w/2
	fmt.Fprintf(&s.layer, `<rect x="%g" y="%g" width="%g" height="%g" rx="6" fill="%s" stroke="%s" stroke-width="1.1"/>`,
		left, y-h/2, w, h, fill, border)

	// Connector line toward shoulder.
	if right {
		fmt.Fprintf(&s.layer, `<line x1="%g" y1="%g" x2="%g" y2="%g" stroke="%s" stroke-width="1" stroke-dasharray="2 2" opacity=".7"/>`,
			left, y, left-46, y, border)
	} else {
		fmt.Fprintf(&s.layer, `<line x1="%g" y1="%g" x2="%g" y2="%g" stroke="%s" stroke-width="1" stroke-dasharray="2 2" opacity=".7"/>`,
			left+w, y, left+w+46, y, border)
	}

	if axis != nil {
		// Show label + analog bar.
		labelX := left + 16
		barX := left + 33
		barW := 50.
		if right {
			labelX = left + w - 16
			barX = left + 9
		}
		fmt.Fprintf(&s.layer, `<text x="%g" y="%g" fill="%s" text-anchor="middle" font-family="sans-serif" font-size="10" font-weight="700">%s</text>`,
			labelX, y+3.5, ink, name)
		fmt.Fprintf(&s.layer, `<rect x="%g" y="%g" width="%g" height="6" rx="3" fill="@recess@" stroke="@detail@" stroke-width=".8"/>`,
			barX, y-3, barW)
		if gain > .01 {
			fillW := barW * gain
			fillX := barX
			if right {
				fillX = barX + barW - fillW
			}
			fmt.Fprintf(&s.layer, `<rect x="%.1f" y="%g" width="%.1f" height="6" rx="3" fill="@accent@"/>`,
				fillX, y-3, fillW)
		}
	} else {
		// Digital bumper/trigger pill.
		if active {
			fill, border, ink = "@accent@", "@accent-edge@", "@accent-ink@"
			fmt.Fprintf(&s.layer, `<rect x="%g" y="%g" width="%g" height="%g" rx="6" fill="%s" stroke="%s" stroke-width="1.2"/>`,
				left, y-h/2, w, h, fill, border)
		}
		fmt.Fprintf(&s.layer, `<text x="%g" y="%g" fill="%s" text-anchor="middle" font-family="sans-serif" font-size="10.5" font-weight="600">%s</text>`,
			x, y+3.5, ink, name)
	}
}

func (s *scene) shoulder(d *input.Device, key uint16, axis *input.Control, path string, mirror bool) {
	if axis == nil && d.Control(input.Key, key) == nil {
		return
	}
	transform := ""
	if mirror {
		transform = "translate(820 0) scale(-1 1)"
	}
	fmt.Fprintf(&s.layer, `<g transform="%s"><path d="%s" fill="@lip@" stroke="@edge@" stroke-width="1.1" stroke-linejoin="round"/>`, transform, path)
	gain := axis.Fraction()
	if d.Pressed(key) {
		gain = 1
	}
	if gain > .02 {
		fmt.Fprintf(&s.layer, `<path d="%s" fill="@accent@" fill-opacity="%.2f" stroke="@accent-edge@" stroke-width="1.4" stroke-linejoin="round"/>`, path, max(.25, gain))
	}
	s.layer.WriteString("</g>")
}

func (s *scene) faceKey(d *input.Device, code uint16, x, y, size float64, label, ring string) {
	if d.Control(input.Key, code) == nil {
		return
	}
	active := d.Pressed(code)
	r := size / 2
	// Subtle recessed bezel well.
	fmt.Fprintf(&s.layer, `<circle cx="%g" cy="%g" r="%g" fill="@recess@" stroke="@detail@" stroke-width=".9"/>`, x, y, r+2.2)
	if active {
		fmt.Fprintf(&s.layer, `<circle cx="%g" cy="%g" r="%g" fill="@accent@" stroke="@accent-edge@" stroke-width="1.5"/>`, x, y, r)
		fmt.Fprintf(&s.layer, `<text x="%g" y="%g" fill="@accent-ink@" text-anchor="middle" font-family="sans-serif" font-size="11.5" font-weight="700">%s</text>`, x, y+4, label)
		return
	}
	stroke := "@edge@"
	if ring != "" {
		stroke = ring
	}
	fmt.Fprintf(&s.layer, `<circle cx="%g" cy="%g" r="%g" fill="url(#key-cap)" stroke="%s" stroke-width="1.35"/>`, x, y, r, stroke)
	fmt.Fprintf(&s.layer, `<text x="%g" y="%g" fill="@ink@" text-anchor="middle" font-family="sans-serif" font-size="11.5" font-weight="600">%s</text>`, x, y+4, label)
}

func (s *scene) homeKey(d *input.Device, code uint16, x, y float64) {
	if d.Control(input.Key, code) == nil {
		return
	}
	active := d.Pressed(code)
	if active {
		fmt.Fprintf(&s.layer, `<circle cx="%g" cy="%g" r="14" fill="@accent-soft@" stroke="@accent-edge@" stroke-width="1"/>`, x, y)
	}
	s.button(x, y, 21, 21, "⌂", active)
}

func (s *scene) touchpad(active bool, touch touchPoint) {
	fill, border := "@recess@", "@edge@"
	if active {
		fill, border = "@accent@", "@accent-edge@"
	}
	// Subtle lightbar strips flanking the touchpad edges.
	barStroke := "@accent@"
	barOpacity := ".45"
	if active || touch.active {
		barOpacity = ".95"
	}
	fmt.Fprintf(&s.layer, `<path d="M326 54L337 109M494 54L483 109" stroke="%s" stroke-width="2.4" stroke-linecap="round" opacity="%s"/>`,
		barStroke, barOpacity)
	fmt.Fprintf(&s.layer, `<path d="M334 43Q410 32 486 43Q495 44 494 54L482 109Q478 125 462 125H358Q342 125 338 109L326 54Q325 44 334 43Z" fill="%s" stroke="%s" stroke-width="1.5"/>`, fill, border)
	// Subtle touch surface dots.
	if !active {
		for _, gy := range []int{62, 82, 102} {
			for _, gx := range []int{364, 387, 410, 433, 456} {
				fmt.Fprintf(&s.layer, `<circle cx="%d" cy="%d" r="1" fill="@detail@" opacity=".55"/>`, gx, gy)
			}
		}
	}
	if touch.active {
		tx := 340 + touch.x*140
		ty := 46 + touch.y*72
		fmt.Fprintf(&s.layer, `<circle cx="%.1f" cy="%.1f" r="8" fill="@accent-soft@" stroke="@accent-edge@" stroke-width="1.2"/>
			<circle cx="%.1f" cy="%.1f" r="3.2" fill="@accent@"/>`, tx, ty, tx, ty)
	}
	for _, x := range []int{395, 402, 410, 418, 425} {
		fmt.Fprintf(&s.layer, `<circle cx="%d" cy="138" r="1.7" fill="@edge@"/>`, x)
	}
}

func (s *scene) thumb(p point, size float64, a, b *input.Control, pressed bool, tag string) {
	if a == nil && b == nil && !pressed {
		return
	}
	dx, dy := a.Centered()*11, b.Centered()*11
	moved := math.Hypot(dx, dy) > .9
	wellR := size + 7
	wellStroke := "@detail@"
	if moved || pressed {
		wellStroke = "@accent-edge@"
	}
	// Recessed gimbal well with crosshair guides.
	fmt.Fprintf(&s.layer, `<circle cx="%g" cy="%g" r="%g" fill="@recess@" stroke="%s" stroke-width="1.3"/>
		<path d="M%g %gH%gM%g %gV%g" stroke="@detail@" stroke-width=".9" opacity=".7"/>
		<circle cx="%g" cy="%g" r="2" fill="@detail@"/>`,
		p.x, p.y, wellR, wellStroke,
		p.x-wellR+4, p.y, p.x+wellR-4, p.x, p.y-wellR+4, p.y+wellR-4,
		p.x, p.y)
	if moved {
		fmt.Fprintf(&s.layer, `<line x1="%g" y1="%g" x2="%.1f" y2="%.1f" stroke="@accent@" stroke-width="2" stroke-linecap="round"/>`,
			p.x, p.y, p.x+dx, p.y+dy)
	}

	fill, stroke, ink := "url(#thumb-cap)", "@edge@", "@ink-dim@"
	if pressed {
		fill, stroke, ink = "@accent@", "@accent-edge@", "@accent-ink@"
	} else if moved {
		stroke, ink = "@accent-edge@", "@ink@"
	}
	capR := size - 2
	fmt.Fprintf(&s.layer, `<g transform="translate(%.1f %.1f)">
		<circle cy="1.8" r="%g" fill="@shadow@" opacity=".45"/>
		<circle r="%g" fill="%s" stroke="%s" stroke-width="1.6"/>
		<circle r="%g" fill="none" stroke="%s" stroke-width="1" opacity=".55"/>
		<text y="3.5" fill="%s" text-anchor="middle" font-family="sans-serif" font-size="9.5" font-weight="700">%s</text></g>`,
		p.x+dx, p.y+dy, capR, capR, fill, stroke, capR-5.5, stroke, ink, tag)
}

func (s *scene) directionPad(d *input.Device, p point) {
	x, y := s.axis(d, input.HatX), s.axis(d, input.HatY)
	available := x != nil || y != nil
	active := [4]bool{y.Centered() < -.5, y.Centered() > .5, x.Centered() < -.5, x.Centered() > .5}
	for i, code := range [...]uint16{input.DpadUp, input.DpadDown, input.DpadLeft, input.DpadRight} {
		available = available || d.Control(input.Key, code) != nil
		active[i] = active[i] || d.Pressed(code)
	}
	if !available {
		return
	}

	fmt.Fprintf(&s.layer, `<g transform="translate(%g %g)">`, p.x, p.y)
	var sector string
	switch d.Family {
	case input.Xbox:
		s.layer.WriteString(`<circle r="33" fill="@recess@" stroke="@edge@" stroke-width="1.4"/><circle r="29" fill="url(#grip-grad)" stroke="@detail@"/>`)
		sector = "M-9-27H9L17-21L8-8H-8L-17-21Z"
	case input.PlayStation:
		s.layer.WriteString(`<circle r="32" fill="@recess@" stroke="@detail@" stroke-width="1" opacity=".55"/>`)
		sector = "M-10-29Q0-33 10-29V-19Q10-14 0-8Q-10-14-10-19Z"
	case input.Switch:
		s.layer.WriteString(`<path d="M-9-27H9V-9H27V9H9V27H-9V9H-27V-9H-9Z" fill="url(#grip-grad)" stroke="@edge@" stroke-linejoin="round" stroke-width="1.3"/>`)
		sector = "M-7-25H7V-10L0-5L-7-10Z"
	default:
		s.layer.WriteString(`<circle r="34" fill="@recess@" stroke="@edge@" stroke-width="1.4"/>`)
		sector = "M-11-29H11V-13L0-4L-11-13Z"
	}
	for i, rotate := range [...]int{0, 180, 270, 90} {
		fill, edge, arrow := "@grip-material@", "@detail@", "@ink-dim@"
		if active[i] {
			fill, edge, arrow = "@accent@", "@accent-edge@", "@accent-ink@"
		}
		fmt.Fprintf(&s.layer, `<g transform="rotate(%d)"><path d="%s" fill="%s" stroke="%s" stroke-linejoin="round"/>
			<path d="M-3.5-17L0-21.5L3.5-17" fill="none" stroke="%s" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"/></g>`,
			rotate, sector, fill, edge, arrow)
	}
	s.layer.WriteString(`<circle r="4.5" fill="@recess@" stroke="@detail@" stroke-width=".9"/></g>`)
}

type gamepadKeyCodes struct {
	face                  [4]uint16
	lb, rb, lt, rt        uint16
	back, start, home     uint16
	leftStick, rightStick uint16
}

func gamepadKeys(d *input.Device) gamepadKeyCodes {
	keys := gamepadKeyCodes{
		face: [4]uint16{input.North, input.South, input.West, input.East},
		lb:   input.TL, rb: input.TR, lt: input.TL2, rt: input.TR2,
		back: input.Select, start: input.Start, home: input.Mode,
		leftStick: input.ThumbL, rightStick: input.ThumbR,
	}
	if d.Family != input.Xbox {
		return keys
	}
	switch d.Driver {
	case "xpad":
		// xpad reports BTN_X and BTN_Y using the label-based aliases.
		keys.face[0], keys.face[2] = keys.face[2], keys.face[0]
	case "microsoft":
		if hasXboxSequentialButtons(d) {
			// Older Bluetooth Xbox HID layouts expose ten sequential buttons.
			// The triggers have their own axes and the guide button is KEY_MENU.
			keys.face = [4]uint16{input.North, input.South, input.FaceC, input.East}
			keys.lb, keys.rb = input.West, input.FaceZ
			keys.lt, keys.rt = 0, 0
			keys.back, keys.start, keys.home = input.TL, input.TR, input.KeyMenu
			keys.leftStick, keys.rightStick = input.TL2, input.TR2
		}
	}
	return keys
}

func hasXboxSequentialButtons(d *input.Device) bool {
	if d.Control(input.Key, input.Select) != nil || d.Control(input.Key, input.Start) != nil {
		return false
	}
	for code := input.South; code <= input.TR2; code++ {
		if d.Control(input.Key, code) == nil {
			return false
		}
	}
	return true
}

func faceLabels(family input.Family) [4]string {
	switch family {
	case input.Xbox:
		return [4]string{"Y", "A", "X", "B"}
	case input.PlayStation:
		return [4]string{"△", "×", "□", "○"}
	case input.Switch:
		return [4]string{"X", "B", "Y", "A"}
	default:
		return [4]string{"N", "S", "W", "E"}
	}
}

func faceAccents(family input.Family) [4]string {
	switch family {
	case input.Xbox:
		// Y (amber), A (green), X (blue), B (red)
		return [4]string{"#d4a017", "#2e9d5b", "#3b82d6", "#d64545"}
	case input.PlayStation:
		// Triangle (teal), Cross (blue), Square (pink), Circle (coral)
		return [4]string{"#2ea88e", "#4b7be5", "#c85ea8", "#de5a5a"}
	default:
		return [4]string{}
	}
}

func captureKey(d *input.Device) uint16 {
	if d.Family != input.Xbox && d.Family != input.Switch {
		return 0
	}
	if d.Control(input.Key, input.Record) != nil {
		return input.Record
	}
	if d.Family == input.Switch && d.Control(input.Key, input.FaceZ) != nil {
		return input.FaceZ
	}
	return 0
}

func ButtonLabel(d *input.Device, c *input.Control) string {
	if d.Auxiliary() && c.Code == input.TouchpadClick {
		return "Touchpad click"
	}
	if d.Kind == input.Gamepad {
		layout := padLayout(d.Family)
		keys := gamepadKeys(d)
		switch c.Code {
		case keys.lb:
			return layout.bumperNames[0]
		case keys.rb:
			return layout.bumperNames[1]
		case keys.lt:
			return layout.triggerNames[0]
		case keys.rt:
			return layout.triggerNames[1]
		case keys.back:
			return layout.labels[0]
		case keys.start:
			return layout.labels[1]
		case keys.home:
			return "Home"
		case keys.leftStick:
			return "Left stick"
		case keys.rightStick:
			return "Right stick"
		}
		if c.Code == captureKey(d) {
			if d.Family == input.Xbox {
				return "Share"
			}
			return "Capture"
		}
		if d.Family != input.Generic {
			labels := faceLabels(d.Family)
			for i, code := range keys.face {
				if c.Code == code {
					return labels[i]
				}
			}
		}
	}
	return strings.TrimPrefix(c.Label(), "BTN_")
}
