package diagram

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"joyous/internal/input"
)

// Chassis, mounts, and levers share a front-right projection. Height
// stays vertical and the two deck axes keep the same slopes.
func flightPoint(x, depth, height float64) point {
	return point{184 + .94*x + .51*depth, 282 + .12*x - .46*depth - height}
}

func (s *scene) flightFace(fill, stroke string, points ...point) {
	fmt.Fprintf(&s.layer, `<polygon fill="%s" stroke="%s" stroke-width="1.2" stroke-linejoin="round" points="`, fill, stroke)
	for _, p := range points {
		fmt.Fprintf(&s.layer, "%.1f,%.1f ", p.x, p.y)
	}
	s.layer.WriteString(`"/>`)
}

func flightDeckOutline(w, d, height float64) []point {
	return []point{
		flightPoint(-w+11, -d, height), flightPoint(w-11, -d, height),
		flightPoint(w, -d+11, height), flightPoint(w, d-11, height),
		flightPoint(w-11, d, height), flightPoint(-w+11, d, height),
		flightPoint(-w, d-11, height), flightPoint(-w, -d+11, height),
	}
}

func (s *scene) flightChassis(width, depth, thickness float64) {
	shadow := flightDeckOutline(width+3, depth+3, -thickness-4)
	s.flightFace("@shadow@", "none", shadow...)
	top, bottom := flightDeckOutline(width, depth, 0), flightDeckOutline(width, depth, -thickness)
	s.flightFace("@flight-side@", "@edge@", top[1], top[2], top[3], top[4], bottom[4], bottom[3], bottom[2], bottom[1])
	s.flightFace("@flight-front@", "@edge@", top[7], top[0], top[1], bottom[1], bottom[0], bottom[7])
	s.flightFace("url(#face-shell)", "@edge@", top...)
	s.flightFace("none", "@detail@", flightDeckOutline(width-7, depth-7, 0)...)
	for _, x := range []float64{-width + 17, width - 17} {
		for _, d := range []float64{-depth + 17, depth - 17} {
			s.deckDisc(x, d, 0, 3.6, "@lip@", "@detail@")
			s.deckDisc(x, d, .5, 1.4, "@edge@", "none")
		}
	}
}

func (s *scene) deckDisc(x, depth, height, radius float64, fill, stroke string) {
	p := flightPoint(x, depth, height)
	fmt.Fprintf(&s.layer, `<circle r="%g" transform="matrix(.94 .12 .51 -.46 %.1f %.1f)" fill="%s" stroke="%s" stroke-width="1" vector-effect="non-scaling-stroke"/>`,
		radius, p.x, p.y, fill, stroke)
}

func (s *scene) stickUnit(d *input.Device, hats []hatAxes) {
	s.flightChassis(133, 64, 25)
	for _, ring := range []struct {
		height, radius float64
		fill           string
	}{{0, 52, "@flight-front@"}, {6, 46, "@grip-material@"}, {13, 42, "@flight-side@"}, {20, 34, "@lip@"}, {24, 27, "@grip-material@"}} {
		s.deckDisc(0, 8, ring.height, ring.radius, ring.fill, "@edge@")
	}

	ax, ay := d.Control(input.Abs, input.X), d.Control(input.Abs, input.Y)
	x, y := ax.Centered(), ay.Centered()
	pivot := flightPoint(0, 8, 23)
	// Rotate a rigid grip around the gimbal and foreshorten it when pitched.
	fmt.Fprintf(&s.layer, `<g transform="translate(%.1f %.1f) rotate(%.1f) scale(.92 %.3f)">
		<path d="M-11 -31H11L13 -5Q1 7-13 1Z" fill="@flight-side@" stroke="@edge@" stroke-width="1.5"/>
		<path d="M-17 -143L-15 -155Q-13 -164-2 -166L17 -163Q23 -161 23 -154V-145" fill="none" stroke="@edge@" stroke-width="3"/>
		<path d="M-42 -137Q-39 -148-20 -151L31 -146Q50 -143 51 -123L48 -93Q43 -79 24 -75L14 -52Q12 -44 20 -39L36 -33Q40 -29 35 -24Q24 -15-11 -19L-24 -24Q-30 -27-26 -38L-21 -78Q-39 -83-43 -96L-47 -119Q-48 -130-42 -137Z"
			fill="@flight-side@" stroke="@edge@" stroke-width="1.5"/>
		<path d="M-51 -130Q-49 -142-30 -143L23 -138Q41 -136 42 -118L39 -92Q36 -79 17 -73L8 -52Q5 -44 15 -39L28 -32Q34 -28 26 -23Q12 -16-17 -22L-28 -27Q-34 -30-29 -42L-23 -78Q-42 -82-47 -95L-53 -116Q-55 -123-51 -130Z"
			fill="url(#face-shell)" stroke="@edge@" stroke-width="1.7"/>
		<path d="M-45 -127Q-43 -137-31 -137L21 -132Q35 -130 35 -118L33 -94Q31 -84 16 -81L-21 -83Q-36 -86-40 -94L-47 -116Z" fill="@recess@" stroke="@detail@"/>
		<path d="M-17 -67L-21 -48M-11 -65L-15 -46M-5 -63L-9 -44Q-7 -39 0 -37" fill="none" stroke="@detail@" stroke-linecap="round"/>`,
		pivot.x, pivot.y, 16*x+9*y, 1-.09*y)

	for i, bx := range []float64{-33, -10, 13} {
		fmt.Fprintf(&s.layer, `<circle cx="%g" cy="%d" r="5.5" fill="@grip-material@" stroke="@detail@"/>`, bx, -122+i*2)
	}
	triggerFill, triggerEdge := "@flight-side@", "@edge@"
	if d.Pressed(input.Trigger) {
		triggerFill, triggerEdge = "@accent@", "@accent-edge@"
	}
	fmt.Fprintf(&s.layer, `<path d="M-42-89Q-36-85-30-84L-34-72Q-36-68-41-73L-46-80Z" fill="%s" stroke="%s" stroke-width="1.2"/>`, triggerFill, triggerEdge)
	if len(hats) == 0 {
		s.flightHat(-7, -103, 7.5, hatAxes{})
	}
	for i, hat := range hats {
		px := -8 + 20*(float64(i)-(float64(len(hats))-1)/2)
		s.flightHat(px, -103+.10*px, 6.8, hat)
	}
	s.layer.WriteString("</g>")

	// Live 2D gimbal reticle in the top-left corner of the stick view.
	s.gimbalReticle(52, 118, 22, ax, ay)

	if twist := stickTwist(d); twist != nil {
		center := flightPoint(0, -48, .2)
		fmt.Fprintf(&s.layer, `<g transform="matrix(1 .12 0 1 %.1f %.1f)">`, center.x, center.y)
		s.centeredMeter(-29, 0, 58, twist.Centered())
		s.layer.WriteString(`</g>`)
	}
}

type throttleLever struct {
	x    float64
	axis *input.Control
	hats []hatAxes
}

func (lever throttleLever) angle() float64 {
	if lever.axis == nil {
		return 0
	}
	return (2*lever.axis.Fraction() - 1) * .66
}

func (s *scene) throttleUnit(axes []*input.Control, hats []hatAxes, integrated bool) {
	width, depth := 138., 67.
	if integrated {
		width, depth = 129, 66
	}
	s.flightChassis(width, depth, 27)

	var levers []throttleLever
	for _, axis := range axes {
		if axis != nil {
			levers = append(levers, throttleLever{axis: axis})
		}
	}
	gripWidth := 138.
	switch len(levers) {
	case 0:
		levers = append(levers, throttleLever{hats: hats})
	case 1:
		levers[0].hats = hats
	default:
		gripWidth = 83
		levers[0].x, levers[1].x = -56, 56
		mid := (len(hats) + 1) / 2
		levers[0].hats, levers[1].hats = hats[:mid], hats[mid:]
	}
	for _, lever := range levers {
		x := lever.x
		s.flightFace("@lip@", "@detail@", flightPoint(x-30, -48, 0), flightPoint(x+30, -48, 0),
			flightPoint(x+30, 49, 0), flightPoint(x-30, 49, 0))
		s.flightFace("@grip-material@", "@edge@", flightPoint(x-17, -41, 1), flightPoint(x+17, -41, 1),
			flightPoint(x+17, 42, 1), flightPoint(x-17, 42, 1))
		s.deckDisc(x, 0, 7, 18, "@flight-side@", "@edge@")
	}
	// Paint the farther lever first when independent travel brings them together.
	slices.SortFunc(levers, func(a, b throttleLever) int {
		return int(math.Round((b.angle() - a.angle()) * 1000))
	})
	for _, lever := range levers {
		s.throttleGrip(lever, gripWidth, integrated && len(levers) == 1)
	}
}

func (s *scene) throttleGrip(lever throttleLever, width float64, single bool) {
	x, angle := lever.x, lever.angle()
	depth, height := math.Sin(angle)*92, 15+math.Cos(angle)*81
	head := flightPoint(x, depth, height)
	s.flightFace("@flight-side@", "@edge@", flightPoint(x+14, -7, 8), flightPoint(x+25, 7, 10),
		flightPoint(x+31, depth+12, height-7), flightPoint(x+21, depth-3, height-14))
	s.flightFace("@flight-front@", "@edge@", flightPoint(x-20, -7, 8), flightPoint(x+14, -7, 8),
		flightPoint(x+21, depth-3, height-14), flightPoint(x-23, depth-3, height-14))
	s.deckDisc(x, 0, 8, 13, "@flight-side@", "@detail@")
	fmt.Fprintf(&s.layer, `<g transform="translate(%.1f %.1f) rotate(%.1f)">`,
		head.x, head.y, 7.3+angle*10)
	if single {
		s.layer.WriteString(`<path d="M-65-7Q-66-16-57-24Q-39-40-9-33L45-19Q65-16 68-1L65 12Q59 26 46 26L-47 31Q-62 29-65 13Z" fill="@flight-side@" stroke="@edge@" stroke-width="1.6"/>
			<path d="M-67-5Q-67-13-59-19Q-44-30-23-27L37-15Q55-12 58 1L58 11Q55 23 42 24L-47 31Q-61 30-64 16Z" fill="url(#face-shell)" stroke="@edge@" stroke-width="1.6"/>
			<path d="M-62-15Q-43-29-12-26L47-13Q59-9 63-2Q57-9 47-10L-24-21Q-46-22-62-15Z" fill="@body@" stroke="@detail@" stroke-width="1"/>`)
	} else {
		fmt.Fprintf(&s.layer, `<g transform="scale(%.3f 1)">
			<path d="M-46-12Q-41-27-25-32L35-30Q48-29 53-18L56-3V8Q54 24 43 27L-35 25Q-47 23-47 12Z" fill="@flight-side@" stroke="@edge@" stroke-width="1.6"/>
			<path d="M-49-8Q-48-20-33-23L33-21Q48-21 48-7V12Q46 24 33 25L-32 25Q-49 24-49 12Z" fill="url(#face-shell)" stroke="@edge@" stroke-width="1.6"/>
			<path d="M-45-13Q-38-22-26-23L36-23Q45-22 50-17L53-10Q47-17 36-17L-32-17Q-41-17-45-13Z" fill="@body@" stroke="@detail@" stroke-width="1"/>
			<path d="M-30-26L-27-22M-18-28L-15-23M-6-28L-3-23M6-28L9-23M18-28L21-23" fill="none" stroke="@detail@" stroke-width="1" stroke-linecap="round"/>
			</g>`, width/100)
	}
	for i, hat := range lever.hats {
		hx := 22 * (float64(i) - (float64(len(lever.hats))-1)/2)
		s.flightHat(hx, -1, 7.5, hat)
	}
	s.layer.WriteString("</g>")
	if lever.axis != nil {
		center := flightPoint(x, -56, 0)
		fmt.Fprintf(&s.layer, `<g transform="matrix(1 .12 0 1 %.1f %.1f)">`, center.x, center.y)
		pct := int(math.Round(lever.axis.Fraction() * 100))
		s.axisMark(0, -5, fmt.Sprintf("%s %d%%", strings.TrimPrefix(lever.axis.Label(), "ABS_"), pct))
		s.meter(-27, 0, 54, lever.axis.Fraction())
		s.layer.WriteString("</g>")
	}
}
