package diagram

import (
	"fmt"
	"strings"

	"joyous/internal/input"
)

const gripHatLimit = 4

type numberedButton struct {
	control *input.Control
	number  int
}

type hatAxes struct {
	horizontal, vertical *input.Control
	number               int
}

func flightInputs(d *input.Device) ([]numberedButton, []hatAxes) {
	var buttons []numberedButton
	var hats []hatAxes
	for _, control := range d.Controls {
		if control.Type == input.Key {
			buttons = append(buttons, numberedButton{control, len(buttons) + 1})
		}
	}
	for i := range 4 {
		code := input.HatX + 2*uint16(i)
		x, y := d.Control(input.Abs, code), d.Control(input.Abs, code+1)
		if x != nil || y != nil {
			hats = append(hats, hatAxes{x, y, i + 1})
		}
	}
	return buttons, hats
}

func FlightSVG(t *input.Target, palette Palette, levers []*input.Control, opts FlightOptions, narrow bool) (string, int, int) {
	d := t.Devices[0]
	throttle, integrated := ThrottleDevice(t)
	paired := t.Kind == input.HOTAS
	width := Width
	if narrow {
		width = 414
	}
	height := 0
	x := (width - 382) / 2
	s := &scene{}

	// Dedicated integrated X-52 / X-52 Pro HOTAS renderer.
	model := DetectFlightModel(d)
	if integrated && (model == ModelX52 || model == ModelX52Pro) {
		pro := model == ModelX52Pro
		buttons, hats := flightInputs(d)
		tx, sx, sy := x, x, 0
		if !narrow {
			tx, sx = 13, 425
		}
		fmt.Fprintf(&s.layer, `<g transform="translate(%d 0)">`, tx)
		height = s.x52ThrottleUnit(d, levers, buttons, pro)
		s.layer.WriteString("</g>")

		if narrow {
			sy = height + 8
		}
		fmt.Fprintf(&s.layer, `<g transform="translate(%d %d)">`, sx, sy)
		height = max(height, sy+s.x52StickUnit(d, buttons, hats, pro))
		s.layer.WriteString("</g>")

		top := 48
		height -= top
		size := fmt.Sprintf(`width="%d" height="%d" viewBox="0 %d %d %d"`, width, height, top, width, height)
		document := strings.Replace(art, `width="820" height="330" viewBox="0 0 820 330"`, size, 1)
		document = strings.Replace(document, "<!-- controls -->", s.layer.String(), 1)
		return palette.colors.Replace(document), width, height
	}

	if throttle != nil {
		tx := x
		if paired && !narrow {
			tx = 13
		}
		fmt.Fprintf(&s.layer, `<g transform="translate(%d 0)">`, tx)
		switch {
		case integrated:
			s.throttleUnit(levers, nil, true)
			height = 357
		case DetectFlightModel(throttle) == ModelTWCS:
			buttons, hats := flightInputs(throttle)
			height = s.twcsThrottleUnit(throttle, levers, buttons, hats)
		case DetectFlightModel(throttle) == ModelSTECS:
			buttons, hats := flightInputs(throttle)
			height = s.stecsThrottleUnit(throttle, levers, opts.STECSVariant, buttons, hats)
		default:
			buttons, hats := flightInputs(throttle)
			mounted := min(gripHatLimit, len(hats))
			s.throttleUnit(levers, hats[:mounted], false)
			height = s.flightDeck(357, buttons, hats[mounted:], unitAxes(throttle, levers))
		}
		s.layer.WriteString("</g>")
	}
	if t.Kind != input.Throttle {
		sx, sy := x, 0
		if paired && !narrow {
			sx = 425
		} else if paired {
			sy = height + 12
		}
		fmt.Fprintf(&s.layer, `<g transform="translate(%d %d)">`, sx, sy)
		switch {
		case integrated:
			s.stickUnit(d, nil)
			height = max(height, sy+357)
		case DetectFlightModel(d) == ModelGunfighter:
			buttons, hats := flightInputs(d)
			height = max(height, sy+s.vkbGunfighterUnit(d, opts.GunfighterGrip, buttons, hats))
		default:
			buttons, hats := flightInputs(d)
			mounted := min(gripHatLimit, len(hats))
			s.stickUnit(d, hats[:mounted])
			height = max(height, sy+s.flightDeck(357, buttons, hats[mounted:], unitAxes(d, nil, stickAxes(d)...)))
		}
		s.layer.WriteString("</g>")
	}
	if integrated {
		buttons, hats := flightInputs(d)
		axes := unitAxes(d, levers, stickAxes(d)...)
		if len(buttons)+len(hats)+len(axes) > 0 {
			// Both units report through one node. Put these controls on a
			// shared panel because evdev does not identify their location.
			fmt.Fprintf(&s.layer, `<g transform="translate(%d %d)">`, x, height+4)
			s.axisMark(191, 16, "Shared controls")
			height += 4 + s.flightDeck(24, buttons, hats, axes)
			s.layer.WriteString("</g>")
		}
	}

	top := 48
	throttleModel := DetectFlightModel(throttle)
	if (t.Kind == input.Throttle && throttleModel == ModelGeneric) || (paired && narrow && throttle != nil && throttleModel == ModelGeneric) {
		top = 92
	}
	height -= top
	size := fmt.Sprintf(`width="%d" height="%d" viewBox="0 %d %d %d"`, width, height, top, width, height)
	document := strings.Replace(art, `width="820" height="330" viewBox="0 0 820 330"`, size, 1)
	document = strings.Replace(document, "<!-- controls -->", s.layer.String(), 1)
	return palette.colors.Replace(document), width, height
}
