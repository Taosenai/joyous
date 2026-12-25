package diagram

import (
	"fmt"
	"math"

	"joyous/internal/input"
)

var twcsButtonNames = map[int]string{
	1:  "Thumb Button (Btn 1)",
	2:  "Ring Button (Orange)",
	3:  "Pinky Button (Orange)",
	4:  "Rocker Switch Up",
	5:  "Rocker Switch Down",
	6:  "Ministick Click",
	7:  "Middle Hat Up",
	8:  "Middle Hat Right",
	9:  "Middle Hat Down",
	10: "Middle Hat Left",
	11: "Bottom Hat Up",
	12: "Bottom Hat Right",
	13: "Bottom Hat Down",
	14: "Bottom Hat Left",
}

// twcsThrottleUnit renders a clean, refined top-down illustration of the Thrustmaster TWCS
// with its chamfered stealth base, twin steel S.M.A.R.T. rails, and contoured sliding grip.
func (s *scene) twcsThrottleUnit(d *input.Device, levers []*input.Control, buttons []numberedButton, hats []hatAxes) int {
	s.unitTitle(191, 64, "THRUSTMASTER TWCS THROTTLE")

	var mainAxis *input.Control
	for _, l := range levers {
		if l != nil {
			mainAxis = l
			break
		}
	}
	if mainAxis == nil {
		mainAxis = d.Control(input.Abs, input.Z)
		if mainAxis == nil {
			mainAxis = d.Control(input.Abs, input.SliderThrottle)
		}
	}
	antenna := d.Control(input.Abs, input.SliderThrottle)
	if antenna == mainAxis {
		antenna = nil
	}
	rocker := d.Control(input.Abs, input.RZ)
	if rocker == nil {
		rocker = d.Control(input.Abs, input.Rudder)
	}
	mx, my := d.Control(input.Abs, input.X), d.Control(input.Abs, input.Y)

	// --- 1. Clean Chamfered Stealth TWCS Base ---
	s.layer.WriteString(`
		<path d="M84 94H298L320 116V362L298 384H84L62 362V116Z" fill="@shadow@" opacity=".5" transform="translate(0 5)"/>
		<path d="M84 94H298L320 116V362L298 384H84L62 362V116Z" fill="url(#face-shell)" stroke="@edge@" stroke-width="1.7" stroke-linejoin="round"/>
		<line x1="88" y1="96" x2="294" y2="96" stroke="@highlight@" stroke-width="1.2" opacity=".65"/>
		<path d="M90 103H292L310 121V357L292 375H90L72 357V121Z" fill="none" stroke="@detail@" stroke-width="1"/>
		<!-- Recessed central rail bay -->
		<rect x="122" y="108" width="138" height="262" rx="9" fill="@recess@" stroke="@detail@" stroke-width="1.1"/>
		<!-- Twin S.M.A.R.T. brushed steel slide rails with subtle center sheen -->
		<rect x="148" y="116" width="12" height="246" rx="4" fill="url(#metal-shell)" stroke="@edge@" stroke-width="1.1"/>
		<line x1="152" y1="120" x2="152" y2="358" stroke="@highlight@" stroke-width="1" opacity=".55"/>
		<rect x="222" y="116" width="12" height="246" rx="4" fill="url(#metal-shell)" stroke="@edge@" stroke-width="1.1"/>
		<line x1="226" y1="120" x2="226" y2="358" stroke="@highlight@" stroke-width="1" opacity=".55"/>`)

	// Graduation ticks along left of rail bay.
	for i := 0; i <= 10; i++ {
		ty := 354 - float64(i)*23
		w := 6.
		if i%5 == 0 {
			w = 12.
		}
		fmt.Fprintf(&s.layer, `<line x1="%g" y1="%.1f" x2="117" y2="%.1f" stroke="@detail@" stroke-width="1.1"/>`, 117-w, ty, ty)
	}
	s.layer.WriteString(`
		<text x="98" y="128" text-anchor="end" font-family="sans-serif" font-size="7.5" font-weight="700" fill="@ink-dim@">100%</text>
		<text x="98" y="242" text-anchor="end" font-family="sans-serif" font-size="7.5" font-weight="700" fill="@ink-dim@">50%</text>
		<text x="98" y="357" text-anchor="end" font-family="sans-serif" font-size="7.5" font-weight="700" fill="@ink-dim@">0%</text>
		<line x1="88" y1="368" x2="110" y2="368" stroke="@orange@" stroke-width="2.4" stroke-linecap="round"/>
		<line x1="272" y1="368" x2="294" y2="368" stroke="@orange@" stroke-width="2.4" stroke-linecap="round"/>`)

	// --- 2. Sculpted Sliding TWCS Left-Hand Carriage ---
	frac := 0.5
	if mainAxis != nil {
		frac = mainAxis.Fraction()
	}
	cy := 298 - frac*104
	fmt.Fprintf(&s.layer, `<g transform="translate(191 %.1f)">`, cy)

	// Carriage drop shadow.
	s.layer.WriteString(`<rect x="-82" y="-56" width="164" height="116" rx="22" fill="@shadow@" opacity=".52" transform="translate(0 7)"/>`)

	// Front curved Rudder Rocker Paddle clearly visible ABOVE the carriage front edge (no overlap!).
	rockVal := 0.0
	rockStroke := "@edge@"
	if rocker != nil {
		rockVal = rocker.Centered()
		if math.Abs(rockVal) > .05 {
			rockStroke = "@accent-edge@"
		}
	}
	fmt.Fprintf(&s.layer, `<g transform="rotate(%.1f 0 -54)">
		<path d="M-54 -56Q0 -78 54 -56L48 -46Q0 -64 -48 -46Z" fill="url(#grip-grad)" stroke="%s" stroke-width="1.4" stroke-linejoin="round"/>
		<line x1="0" y1="-67" x2="0" y2="-56" stroke="@accent@" stroke-width="2" stroke-linecap="round"/>
	</g>`, rockVal*9, rockStroke)

	// Left Pinky Knurled Antenna Rotary Wheel.
	antVal := 0.0
	antActive := false
	if antenna != nil {
		antVal = antenna.Centered()
		antActive = math.Abs(antVal) > .08
	}
	s.knurledWheel(-89, 0, 14, 42, antActive)
	fmt.Fprintf(&s.layer, `<line x1="-95" y1="%.1f" x2="-83" y2="%.1f" stroke="@accent@" stroke-width="2.4" stroke-linecap="round"/>`,
		-antVal*14, -antVal*14)

	// Smooth contoured TWCS carriage body with ergonomic palm hump highlight.
	s.layer.WriteString(`
		<path d="M-82 -34C-82 -48 -70 -56 -52 -56H46C66 -56 80 -44 82 -24L82 28C82 48 68 58 46 58H-54C-72 58 -82 48 -82 32Z"
			fill="url(#face-shell)" stroke="@edge@" stroke-width="1.7"/>
		<line x1="-54" y1="-48" x2="42" y2="-48" stroke="@highlight@" stroke-width="1.4" stroke-linecap="round" opacity=".55"/>
		<!-- Recessed inner palm deck -->
		<rect x="-68" y="-42" width="110" height="86" rx="14" fill="@body@" stroke="@detail@" stroke-width=".95"/>
		<path d="M-48 22H24M-48 31H24" stroke="@detail@" stroke-width="1.4" stroke-linecap="round" opacity=".5"/>`)

	// Signature orange Thrustmaster buttons (Pinky 3, Ring 2, Side 1) in clean arc.
	s.smallBtn(-52, -22, 8.5, "3", buttonPressed(buttons, 3), "@orange@")
	s.smallBtn(-28, -28, 8.5, "2", buttonPressed(buttons, 2), "@orange@")
	s.smallBtn(-4, -28, 8.5, "1", buttonPressed(buttons, 1), "@orange@")

	// Index-finger analog ministick (ABS_X / ABS_Y + Btn 6 click).
	s.miniStick(24, -20, 12.5, mx, my, buttonPressed(buttons, 6), "")

	// Clean 2-way rocker switch (Btn 4 Up / Btn 5 Down).
	s.pillBtn(-48, 2, 24, 12, "4 ↑", buttonPressed(buttons, 4))
	s.pillBtn(-48, 17, 24, 12, "5 ↓", buttonPressed(buttons, 5))

	// Right thumb-wall bay with 3 evenly spaced thumb hats (POV + Middle 4-way + Bottom 4-way).
	s.layer.WriteString(`<rect x="48" y="-38" width="28" height="86" rx="10" fill="@recess@" stroke="@detail@" stroke-width=".95"/>`)
	if len(hats) > 0 {
		s.flightHatXY(62, -22, 9.5, hats[0].horizontal.Centered(), hats[0].vertical.Centered(), 0, "")
	} else {
		s.flightHatXY(62, -22, 9.5, 0, 0, 0, "")
	}
	s.buttonHat(62, 5, 9,
		buttonPressed(buttons, 7), buttonPressed(buttons, 8),
		buttonPressed(buttons, 9), buttonPressed(buttons, 10), "")
	s.buttonHat(62, 31, 9,
		buttonPressed(buttons, 11), buttonPressed(buttons, 12),
		buttonPressed(buttons, 13), buttonPressed(buttons, 14), "")

	s.layer.WriteString("</g>")

	// --- 3. Live axis readouts below base ---
	y := 396
	pct := int(math.Round(frac * 100))
	s.axisMark(78, y+10, fmt.Sprintf("THROTTLE %d%%", pct))
	s.meter(38, float64(y+16), 80, frac)
	if antenna != nil {
		s.axisMark(191, y+10, fmt.Sprintf("ANTENNA %d%%", int(math.Round(antenna.Fraction()*100))))
		s.meter(151, float64(y+16), 80, antenna.Fraction())
	}
	if rocker != nil {
		s.axisMark(304, y+10, "RUDDER ROCKER")
		s.centeredMeter(264, float64(y+16), 80, rocker.Centered())
	}

	return y + 36
}
