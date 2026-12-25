package diagram

import (
	"fmt"
	"math"

	"joyous/internal/input"
)

var x52ButtonNames = map[int]string{
	1:  "Trigger Stage 1",
	2:  "Fire (Under Cover)",
	3:  "Fire A",
	4:  "Fire B",
	5:  "Fire C",
	6:  "Pinkie Switch",
	7:  "Fire D",
	8:  "Fire E",
	9:  "Toggle T1",
	10: "Toggle T2",
	11: "Toggle T3",
	12: "Toggle T4",
	13: "Toggle T5",
	14: "Toggle T6",
	15: "Trigger Stage 2",
	16: "Mouse Fire",
	17: "Wheel Scroll Up",
	18: "Wheel Scroll Down",
	19: "Wheel Click",
	20: "Stick Hat 2 Up",
	21: "Stick Hat 2 Right",
	22: "Stick Hat 2 Down",
	23: "Stick Hat 2 Left",
	24: "Throttle Hat Up",
	25: "Throttle Hat Right",
	26: "Throttle Hat Down",
	27: "Throttle Hat Left",
	28: "Mode 1",
	29: "Mode 2",
	30: "Mode 3",
	31: "i / Clutch Button",
	32: "MFD Function",
	33: "MFD Start/Stop",
	34: "MFD Reset",
}

var x52ProButtonNames = map[int]string{
	1:  "Trigger Stage 1",
	2:  "Fire (Under Cover)",
	3:  "Fire A",
	4:  "Fire B",
	5:  "Fire C",
	6:  "Pinkie Switch",
	7:  "Fire D",
	8:  "Fire E",
	9:  "Toggle T1",
	10: "Toggle T2",
	11: "Toggle T3",
	12: "Toggle T4",
	13: "Toggle T5",
	14: "Toggle T6",
	15: "Trigger Stage 2",
	16: "Mouse Fire",
	17: "Wheel Scroll Up",
	18: "Wheel Scroll Down",
	19: "Wheel Click",
	20: "Stick Hat 2 Up",
	21: "Stick Hat 2 Right",
	22: "Stick Hat 2 Down",
	23: "Stick Hat 2 Left",
	24: "Throttle Hat Up",
	25: "Throttle Hat Right",
	26: "Throttle Hat Down",
	27: "Throttle Hat Left",
	28: "Mode 1",
	29: "Mode 2",
	30: "Mode 3",
	31: "i / Clutch Button",
	32: "MFD Page Up",
	33: "MFD Page Down",
	34: "MFD Left Roller Up",
	35: "MFD Left Roller Down",
	36: "MFD Left Roller Click",
	37: "MFD Right Roller Up",
	38: "MFD Right Roller Down",
	39: "MFD Right Roller Click",
}

// x52ThrottleUnit renders a refined top-down elevation of the Saitek/Logitech X-52 or X-52 Pro Throttle.
func (s *scene) x52ThrottleUnit(d *input.Device, levers []*input.Control, buttons []numberedButton, pro bool) int {
	title := "SAITEK X-52 · THROTTLE"
	if pro {
		title = "SAITEK X-52 PRO · THROTTLE"
	}
	s.unitTitle(191, 64, title)

	var mainAxis *input.Control
	for _, l := range levers {
		if l != nil {
			mainAxis = l
			break
		}
	}
	if mainAxis == nil {
		mainAxis = d.Control(input.Abs, input.SliderThrottle)
		if mainAxis == nil {
			mainAxis = d.Control(input.Abs, input.Z)
		}
	}
	rotE := d.Control(input.Abs, input.Z)
	if rotE == mainAxis {
		rotE = d.Control(input.Abs, input.RX)
	}
	rotI := d.Control(input.Abs, input.RX)
	if rotI == rotE || rotI == mainAxis {
		rotI = d.Control(input.Abs, input.RY)
	}
	slider := d.Control(input.Abs, input.RY)
	if slider == rotI || slider == rotE || slider == mainAxis {
		slider = d.Control(input.Abs, 0x28)
	}

	baseFill := "url(#face-shell)"
	if pro {
		baseFill = "url(#metal-shell)"
	}

	// --- 1. Swept Ergonomic X-52 Throttle Base ---
	fmt.Fprintf(&s.layer, `
		<rect x="52" y="92" width="280" height="292" rx="28" fill="@shadow@" opacity=".5" transform="translate(0 5)"/>
		<rect x="52" y="92" width="280" height="292" rx="28" fill="%s" stroke="@edge@" stroke-width="1.7"/>
		<line x1="80" y1="94" x2="304" y2="94" stroke="@highlight@" stroke-width="1.3" opacity=".65"/>
		<!-- Right-hand recessed throttle channel -->
		<rect x="208" y="108" width="96" height="260" rx="16" fill="@recess@" stroke="@detail@" stroke-width="1.1"/>
		<rect x="244" y="120" width="24" height="236" rx="8" fill="@grip-material@" stroke="@edge@" stroke-width="1.1"/>`, baseFill)

	// --- 2. Backlit MFD LCD Screen + Controls on Left Deck ---
	mode := "MODE 1"
	if buttonPressed(buttons, 29) {
		mode = "MODE 2"
	} else if buttonPressed(buttons, 30) {
		mode = "MODE 3"
	}
	frac := 0.5
	if mainAxis != nil {
		frac = mainAxis.Fraction()
	}
	pct := int(math.Round(frac * 100))

	fmt.Fprintf(&s.layer, `
		<rect x="68" y="124" width="124" height="90" rx="10" fill="@recess@" stroke="@edge@" stroke-width="1.4"/>
		<rect x="76" y="132" width="108" height="62" rx="5" fill="@mfd-bg@" stroke="@accent-edge@" stroke-width="1.1"/>
		<text x="130" y="152" text-anchor="middle" font-family="monospace" font-size="10.5" font-weight="700" fill="@mfd-ink@">%s</text>
		<text x="130" y="170" text-anchor="middle" font-family="monospace" font-size="10" font-weight="600" fill="@mfd-ink@">THR %3d%%</text>
		<text x="130" y="185" text-anchor="middle" font-family="monospace" font-size="7.5" fill="@mfd-ink@" opacity=".8">SAITEK MFD</text>`,
		mode, pct)

	// MFD buttons (X-52) or metallic knurled roller wheels (X-52 Pro).
	if pro {
		r1 := buttonPressed(buttons, 34) || buttonPressed(buttons, 35) || buttonPressed(buttons, 36)
		r2 := buttonPressed(buttons, 37) || buttonPressed(buttons, 38) || buttonPressed(buttons, 39)
		pg := buttonPressed(buttons, 32) || buttonPressed(buttons, 33)
		s.knurledWheel(92, 232, 32, 16, r1)
		s.pillBtn(130, 232, 30, 16, "PG", pg)
		s.knurledWheel(168, 232, 32, 16, r2)
	} else {
		s.pillBtn(90, 232, 34, 16, "FUNC", buttonPressed(buttons, 32))
		s.pillBtn(130, 232, 34, 16, "S/S", buttonPressed(buttons, 33))
		s.pillBtn(170, 232, 34, 16, "RST", buttonPressed(buttons, 34))
	}

	if rotE != nil {
		s.dial(96, 294, rotE, "ROT E")
	}
	if rotI != nil {
		s.dial(162, 294, rotI, "ROT I")
	}
	if slider != nil {
		s.axisMark(130, 352, fmt.Sprintf("SLIDER %d%%", int(math.Round(slider.Fraction()*100))))
		s.meter(78, 358, 104, slider.Fraction())
	}

	// --- 3. Sculpted X-52 Throttle Handle sliding smoothly along the right slot ---
	hy := 296 - frac*120
	fmt.Fprintf(&s.layer, `<g transform="translate(256 %.1f)">
		<rect x="-56" y="-44" width="116" height="90" rx="22" fill="@shadow@" opacity=".52" transform="translate(0 6)"/>
		<rect x="-56" y="-46" width="116" height="90" rx="22" fill="%s" stroke="@edge@" stroke-width="1.7"/>
		<line x1="-36" y1="-36" x2="38" y2="-36" stroke="@highlight@" stroke-width="1.5" stroke-linecap="round" opacity=".55"/>
		<rect x="-44" y="-32" width="92" height="64" rx="14" fill="@body@" stroke="@detail@" stroke-width=".95"/>`,
		hy, baseFill)

	// Knurled Rotary E ring around Fire E & Rotary I ring around i/Clutch.
	s.layer.WriteString(`<circle cx="-20" cy="-14" r="13.5" fill="@recess@" stroke="@edge@" stroke-width="1.15" stroke-dasharray="2.4 1.8"/>`)
	s.layer.WriteString(`<circle cx="16" cy="-14" r="13.5" fill="@recess@" stroke="@edge@" stroke-width="1.15" stroke-dasharray="2.4 1.8"/>`)
	s.smallBtn(-20, -14, 8, "E", buttonPressed(buttons, 8), "")
	s.smallBtn(16, -14, 8, "i", buttonPressed(buttons, 31), "@accent-edge@")

	// Fire D, Mouse Fire, Scroll wheel, and 4-way Throttle Hat.
	s.smallBtn(-28, 15, 7.5, "D", buttonPressed(buttons, 7), "")
	s.pillBtn(0, 11, 22, 12, "M", buttonPressed(buttons, 16))
	s.knurledWheel(0, 26, 22, 8, buttonPressed(buttons, 17) || buttonPressed(buttons, 18) || buttonPressed(buttons, 19))
	s.buttonHat(34, 14, 10.5,
		buttonPressed(buttons, 24), buttonPressed(buttons, 25),
		buttonPressed(buttons, 26), buttonPressed(buttons, 27), "")
	s.layer.WriteString("</g>")

	return 404
}

// x52StickUnit renders a refined front-elevation of the Saitek/Logitech X-52 or X-52 Pro Stick
// with its wide curved base apron, 3 physical T1-T6 toggle switches, tall exposed chrome coil spring,
// flip-up red safety cover, glowing POV ring, and clean flanking callouts.
func (s *scene) x52StickUnit(d *input.Device, buttons []numberedButton, hats []hatAxes, pro bool) int {
	title := "SAITEK X-52 · STICK"
	if pro {
		title = "SAITEK X-52 PRO · STICK"
	}
	s.unitTitle(191, 64, title)

	baseFill := "url(#face-shell)"
	if pro {
		baseFill = "url(#metal-shell)"
	}

	// --- 1. Wide Curved X-52 Base Apron + Exposed Chrome Coil Spring ---
	fmt.Fprintf(&s.layer, `
		<path d="M58 382Q191 395 324 382L308 338Q191 326 74 338Z" fill="@shadow@" opacity=".55" transform="translate(0 5)"/>
		<path d="M58 382Q191 393 324 382L308 338Q191 326 74 338Z" fill="%s" stroke="@edge@" stroke-width="1.7" stroke-linejoin="round"/>
		<path d="M78 340Q191 329 304 340" fill="none" stroke="@highlight@" stroke-width="1.2" opacity=".65"/>
		<!-- Centering cone + exposed metallic coil spring -->
		<path d="M150 332L168 312H214L232 332Z" fill="url(#metal-shell)" stroke="@edge@" stroke-width="1.35"/>
		<rect x="174" y="278" width="34" height="34" rx="4" fill="@recess@" stroke="@detail@" stroke-width=".9"/>
		<path d="M170 308L212 303M170 299L212 294M170 290L212 285M170 281L212 276" stroke="url(#metal-shell)" stroke-width="3" stroke-linecap="round"/>`, baseFill)
	if pro {
		s.layer.WriteString(`<path d="M177 306L205 301M177 296L205 291M177 286L205 281" stroke="@edge@" stroke-width="1.5" stroke-linecap="round"/>`)
	}

	// Three physical metallic toggle switches (T1/T2, T3/T4, T5/T6) with recessed guards.
	toggles := []struct {
		x          float64
		upBtn, dn  int
		upLbl, dnL string
	}{
		{118, 9, 10, "T1", "T2"},
		{191, 11, 12, "T3", "T4"},
		{264, 13, 14, "T5", "T6"},
	}
	for _, tg := range toggles {
		fmt.Fprintf(&s.layer, `<rect x="%g" y="344" width="44" height="34" rx="6" fill="@recess@" stroke="@detail@" stroke-width=".95"/>`, tg.x-22)
		s.pillBtn(tg.x, 353, 36, 13, tg.upLbl, buttonPressed(buttons, tg.upBtn))
		s.pillBtn(tg.x, 369, 36, 13, tg.dnL, buttonPressed(buttons, tg.dn))
	}

	// --- 2. Smooth Sculpted X-52 Stick Grip ---
	ax, ay := d.Control(input.Abs, input.X), d.Control(input.Abs, input.Y)
	x, y := ax.Centered(), ay.Centered()
	fmt.Fprintf(&s.layer, `<g transform="translate(191 284) rotate(%.1f) scale(1 %.3f)">`, 12*x, 1-.05*y)

	t1 := buttonPressed(buttons, 1) || d.Pressed(input.Trigger)
	t2 := buttonPressed(buttons, 15)
	tFill, tEdge := "url(#metal-shell)", "@edge@"
	if t2 {
		tFill, tEdge = "@accent@", "@accent-edge@"
	} else if t1 {
		tFill, tEdge = "@accent-soft@", "@accent-edge@"
	}
	pOn := buttonPressed(buttons, 6)
	fmt.Fprintf(&s.layer, `
		<!-- Curved 2-stage metallic trigger + pinkie lever -->
		<path d="M-40 -118C-54 -112 -56 -96 -46 -84L-34 -92C-38 -100 -36 -108 -32 -114Z" fill="%s" stroke="%s" stroke-width="1.35" stroke-linejoin="round"/>
		<path d="M-26 -54C-42 -46 -44 -32 -34 -22L-22 -30Z" fill="%s" stroke="%s" stroke-width="1.3" stroke-linejoin="round"/>
		<!-- Adjustable hand-rest collar -->
		<rect x="-32" y="-20" width="70" height="10" rx="5" fill="url(#metal-shell)" stroke="@edge@" stroke-width="1.3"/>
		<!-- Smooth sculpted X-52 grip silhouette -->
		<path d="M-42 -170C-38 -190 -18 -196 8 -194C34 -192 48 -182 48 -156L44 -108C42 -92 30 -84 20 -80L18 -20H-26L-28 -90C-40 -98 -46 -116 -46 -144C-46 -156 -44 -164 -42 -170Z"
			fill="%s" stroke="@edge@" stroke-width="1.7" stroke-linejoin="round"/>
		<path d="M-32 -178C-24 -188 -6 -191 12 -190C28 -188 38 -180 42 -168" fill="none" stroke="@highlight@" stroke-width="1.2" stroke-linecap="round" opacity=".6"/>
		<path d="M-36 -162C-32 -180 -14 -185 8 -183C26 -182 37 -174 38 -154L35 -112C33 -98 22 -92 8 -91H-16C-30 -91 -36 -100 -38 -116L-38 -146Z"
			fill="@recess@" stroke="@detail@" stroke-width="1"/>`,
		tFill, tEdge, activeMetalFill(pOn), activeEdge(pOn), baseFill)

	// Flip-up translucent-red safety cover framing FIRE button (Btn 2).
	s.layer.WriteString(`<rect x="-35" y="-175" width="24" height="30" rx="5" fill="@red@" fill-opacity=".22" stroke="@red@" stroke-width="1.3"/>
		<line x1="-35" y1="-168" x2="-11" y2="-168" stroke="@red@" stroke-width=".95" opacity=".75"/>`)
	s.smallBtn(-23, -156, 7.5, "F", buttonPressed(buttons, 2), "@red@")

	// Glowing-ring center POV Hat 1.
	s.layer.WriteString(`<circle cx="4" cy="-152" r="15.5" fill="none" stroke="@accent@" stroke-width="1.7" opacity=".65"/>`)
	if len(hats) > 0 {
		s.flightHatXY(4, -152, 12, hats[0].horizontal.Centered(), hats[0].vertical.Centered(), 0, "")
	} else {
		s.flightHatXY(4, -152, 12, 0, 0, 0, "")
	}

	// Lower 8-way Hat 2.
	s.buttonHat(4, -114, 11,
		buttonPressed(buttons, 20), buttonPressed(buttons, 21),
		buttonPressed(buttons, 22), buttonPressed(buttons, 23), "")

	// Fire A, B, C buttons.
	s.smallBtn(27, -150, 7.2, "A", buttonPressed(buttons, 3), "")
	s.smallBtn(25, -122, 7.2, "B", buttonPressed(buttons, 4), "")
	s.smallBtn(-22, -118, 7.2, "C", buttonPressed(buttons, 5), "")
	s.layer.WriteString("</g>")

	// --- 3. Clean Flanking Telemetry & Mode Selector (no duplicate M2!) ---
	s.gimbalReticle(48, 128, 22, ax, ay)
	if twist := stickTwist(d); twist != nil {
		s.axisMark(48, 180, "TWIST")
		s.centeredMeter(20, 186, 56, twist.Centered())
	}
	s.callout(146, 184, 98, 224, "TRIG", t1 || t2)
	s.callout(156, 248, 98, 254, "PINKIE", pOn)

	fmt.Fprintf(&s.layer, `<g transform="translate(334 114)">
		<text x="0" y="-14" text-anchor="middle" font-family="sans-serif" font-size="8" font-weight="700" fill="@ink-dim@">MODE</text>`)
	s.pillBtn(0, 0, 42, 16, "M1", buttonPressed(buttons, 28))
	s.pillBtn(0, 20, 42, 16, "M2", buttonPressed(buttons, 29))
	s.pillBtn(0, 40, 42, 16, "M3", buttonPressed(buttons, 30))
	s.layer.WriteString("</g>")

	return 404
}
