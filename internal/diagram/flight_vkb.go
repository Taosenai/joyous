package diagram

import (
	"fmt"
	"math"

	"joyous/internal/input"
)

func gunfighterButtonName(grip GunfighterGrip, number int) string {
	switch grip {
	case GripMCGU, GripMCG:
		if name, ok := vkbMCGButtonNames[number]; ok {
			return name
		}
	case GripSCGRight, GripSCGLeft:
		if name, ok := vkbSCGButtonNames[number]; ok {
			return name
		}
	case GripKG12:
		if name, ok := vkbKG12ButtonNames[number]; ok {
			return name
		}
	case GripF14:
		if name, ok := vkbF14ButtonNames[number]; ok {
			return name
		}
	}
	return ""
}

var vkbMCGButtonNames = map[int]string{
	1:  "Trigger Stage 1",
	2:  "Trigger Stage 2",
	3:  "Weapon Release",
	4:  "Pinky Button",
	5:  "Brake Lever Press",
	6:  "Master Mode Push",
	7:  "Gate Cont Push",
	8:  "Reset Hat Push",
	9:  "PC / CMS Push",
	24: "Folding Trigger Up",
	25: "Folding Trigger Armed",
	26: "Folding Trigger Fire",
}

var vkbSCGButtonNames = map[int]string{
	1: "Trigger Stage 1",
	2: "Trigger Stage 2",
	3: "A2 Red Button",
	4: "B1 Pinky Button",
	5: "Rapid Fire Pull",
	6: "Rapid Fire Push",
	7: "A1 Ministick Push",
	8: "A3 Hat Push",
	9: "A4 Hat Push",
}

var vkbKG12ButtonNames = map[int]string{
	1: "Trigger",
	2: "Top Cannon Button",
	3: "Pinky Lever",
	4: "Trigger Safety",
}

var vkbF14ButtonNames = map[int]string{
	1: "Trigger Stage 1",
	2: "Trigger Stage 2",
	3: "Weapon Release",
	4: "Pinky Paddle",
	5: "DLC Push",
	6: "Weapon Selector OFF",
	7: "Weapon Selector GUN",
	8: "Weapon Selector SW",
	9: "Weapon Selector SP",
}

func gunfighterGripTitle(grip GunfighterGrip) string {
	switch grip {
	case GripMCGU:
		return "MCG ULTIMATE"
	case GripMCG:
		return "MCG PRO"
	case GripSCGRight:
		return "SCG RIGHT"
	case GripSCGLeft:
		return "SCG LEFT"
	case GripKG12:
		return "KG12 WWII"
	case GripF14:
		return "F-14 COMBAT"
	default:
		return "MCG"
	}
}

func vkbBrakeAxis(d *input.Device) *input.Control {
	for _, code := range []uint16{input.SliderThrottle, input.Z, input.Brake, input.Rudder} {
		if c := d.Control(input.Abs, code); c != nil {
			return c
		}
	}
	return nil
}

// vkbGunfighterUnit renders a refined technical front-elevation of the VKB Gunfighter
// base and selected grip, with crisp callout labels that stay horizontal and legible.
func (s *scene) vkbGunfighterUnit(d *input.Device, gripOverride GunfighterGrip, buttons []numberedButton, hats []hatAxes) int {
	grip := ResolveGunfighterGrip(d, gripOverride)
	s.unitTitle(191, 64, "VKB GUNFIGHTER · "+gunfighterGripTitle(grip))

	// Compact chamfered anodized Gunfighter base + rubber concertina dust boot.
	s.vkbGunfighterBaseFront()

	// Pivoting grip centered cleanly on gimbal shaft at (191, 314).
	ax, ay := d.Control(input.Abs, input.X), d.Control(input.Abs, input.Y)
	x, y := ax.Centered(), ay.Centered()
	fmt.Fprintf(&s.layer, `<g transform="translate(191 314) rotate(%.1f) scale(1 %.3f)">`, 12*x, 1-.05*y)
	switch grip {
	case GripMCGU:
		s.vkbGripMCG(d, buttons, hats, true)
	case GripMCG:
		s.vkbGripMCG(d, buttons, hats, false)
	case GripSCGRight:
		s.vkbGripSCG(d, buttons, hats, false)
	case GripSCGLeft:
		s.vkbGripSCG(d, buttons, hats, true)
	case GripKG12:
		s.vkbGripKG12(d, buttons, hats)
	case GripF14:
		s.vkbGripF14(d, buttons, hats)
	default:
		s.vkbGripMCG(d, buttons, hats, false)
	}
	s.layer.WriteString("</g>")

	// Horizontal side callouts & telemetry (never tilt with the grip!).
	s.gimbalReticle(48, 128, 22, ax, ay)
	switch grip {
	case GripMCGU, GripMCG:
		if brake := vkbBrakeAxis(d); brake != nil {
			s.vkbBrakeGauge(336, 128, brake)
		}
		t1 := buttonPressed(buttons, 1) || d.Pressed(input.Trigger)
		t2 := buttonPressed(buttons, 2)
		foldOn := buttonPressed(buttons, 24) || buttonPressed(buttons, 25) || buttonPressed(buttons, 26)
		s.callout(176, 98, 128, 98, "FOLD", foldOn)
		s.callout(136, 206, 94, 206, "TRIG", t1 || t2)
		s.callout(146, 258, 94, 258, "BRAKE", buttonPressed(buttons, 5) || (vkbBrakeAxis(d) != nil && vkbBrakeAxis(d).Fraction() > .05))
		s.callout(236, 146, 280, 146, "WPN", buttonPressed(buttons, 3))
		s.callout(244, 242, 286, 242, "CMS", buttonPressed(buttons, 9))
		s.callout(166, 284, 94, 284, "PINKY", buttonPressed(buttons, 4))
	case GripSCGRight, GripSCGLeft:
		if rx, ry := d.Control(input.Abs, input.RX), d.Control(input.Abs, input.RY); rx != nil || ry != nil {
			s.miniStick(336, 126, 18, rx, ry, buttonPressed(buttons, 7), "A1 STICK")
		}
	case GripF14:
		t1 := buttonPressed(buttons, 1) || d.Pressed(input.Trigger)
		t2 := buttonPressed(buttons, 2)
		s.callout(140, 204, 94, 204, "TRIG", t1 || t2)
		s.callout(156, 272, 94, 272, "PINKY", buttonPressed(buttons, 4))
	case GripKG12:
		s.callout(148, 200, 96, 200, "TRIG", buttonPressed(buttons, 1) || d.Pressed(input.Trigger))
		s.callout(156, 272, 96, 272, "PINKY", buttonPressed(buttons, 3))
	}

	if twist := stickTwist(d); twist != nil {
		s.axisMark(191, 404, "TWIST")
		s.centeredMeter(131, 410, 120, twist.Centered())
		return 430
	}
	return 404
}

func (s *scene) vkbGunfighterBaseFront() {
	s.layer.WriteString(`
		<!-- Soft floor shadow -->
		<rect x="92" y="381" width="198" height="9" rx="4.5" fill="@shadow@" opacity=".55"/>
		<!-- Compact anodized square Gunfighter pedestal -->
		<path d="M108 334H274L286 344V378L278 384H104L96 378V344Z" fill="url(#metal-shell)" stroke="@edge@" stroke-width="1.6" stroke-linejoin="round"/>
		<line x1="100" y1="345" x2="282" y2="345" stroke="@highlight@" stroke-width="1.1" opacity=".65"/>
		<rect x="114" y="352" width="154" height="23" rx="4" fill="@recess@" stroke="@detail@" stroke-width=".9"/>
		<text x="191" y="367" text-anchor="middle" font-family="sans-serif" font-size="8.5" font-weight="700" fill="@ink-dim@" letter-spacing="1.5">VKB GUNFIGHTER</text>
		<circle cx="118" cy="340" r="2" fill="@edge@"/><circle cx="264" cy="340" r="2" fill="@edge@"/>
		<!-- Machined collar + smooth 3-rib concertina dust boot -->
		<rect x="150" y="326" width="82" height="8" rx="3" fill="@grip-material@" stroke="@edge@" stroke-width="1.2"/>
		<path d="M158 326Q162 318 168 317H214Q220 318 224 326Z" fill="@flight-side@" stroke="@edge@" stroke-width="1.1"/>
		<path d="M165 317Q169 309 174 308H208Q213 309 217 317Z" fill="@grip-material@" stroke="@edge@" stroke-width="1.1"/>
		<path d="M172 308Q175 301 180 300H202Q207 301 210 308Z" fill="@flight-side@" stroke="@edge@" stroke-width="1.1"/>
		<rect x="180" y="290" width="22" height="11" rx="2" fill="url(#metal-shell)" stroke="@edge@" stroke-width="1.1"/>`)
}

func (s *scene) vkbBrakeGauge(x, y float64, brake *input.Control) {
	frac := brake.Fraction()
	pct := int(math.Round(frac * 100))
	border := "@detail@"
	if frac > .03 {
		border = "@accent-edge@"
	}
	fmt.Fprintf(&s.layer, `<g transform="translate(%g %g)">
		<rect x="-22" y="-24" width="44" height="48" rx="6" fill="@recess@" stroke="%s" stroke-width="1.1"/>
		<rect x="-5" y="-16" width="10" height="32" rx="4" fill="@body@" stroke="@detail@" stroke-width=".9"/>`,
		x, y, border)
	if frac > .01 {
		h := 32 * frac
		fmt.Fprintf(&s.layer, `<rect x="-5" y="%.1f" width="10" height="%.1f" rx="4" fill="@accent@"/>`, 16-h, h)
	}
	fmt.Fprintf(&s.layer, `<text x="0" y="36" text-anchor="middle" font-family="sans-serif" font-size="8.5" font-weight="600" fill="@ink-dim@">BRAKE %d%%</text></g>`, pct)
}

func (s *scene) vkbGripMCG(d *input.Device, buttons []numberedButton, hats []hatAxes, ultimate bool) {
	shellFill := "url(#face-shell)"
	if ultimate {
		shellFill = "url(#metal-shell)"
	}

	// Curved folding metal top trigger (smooth ergonomic arc, not a blocky rectangle).
	foldOn := buttonPressed(buttons, 24) || buttonPressed(buttons, 25) || buttonPressed(buttons, 26)
	fmt.Fprintf(&s.layer, `<path d="M-18 -196C-18 -216 -10 -224 6 -222C16 -221 20 -214 16 -198Z" fill="%s" stroke="%s" stroke-width="1.4" stroke-linejoin="round"/>`,
		activeMetalFill(foldOn), activeEdge(foldOn))

	// Smooth curved 2-stage ergonomic main trigger integrated into front contour.
	t1 := buttonPressed(buttons, 1) || d.Pressed(input.Trigger)
	t2 := buttonPressed(buttons, 2)
	tFill, tEdge := "@grip-material@", "@edge@"
	if t2 {
		tFill, tEdge = "@accent@", "@accent-edge@"
	} else if t1 {
		tFill, tEdge = "@accent-soft@", "@accent-edge@"
	}
	fmt.Fprintf(&s.layer, `<path d="M-40 -128C-54 -124 -58 -110 -50 -96L-36 -102C-40 -110 -38 -118 -34 -124Z" fill="%s" stroke="%s" stroke-width="1.35" stroke-linejoin="round"/>`, tFill, tEdge)

	// Curved metal brake lever sweeping gracefully along lower front.
	brake := vkbBrakeAxis(d)
	bOn := (brake != nil && brake.Fraction() > .05) || buttonPressed(buttons, 5)
	fmt.Fprintf(&s.layer, `<path d="M-30 -88C-44 -76 -46 -52 -38 -34L-28 -40C-34 -54 -32 -70 -24 -80Z" fill="%s" stroke="%s" stroke-width="1.3" stroke-linejoin="round"/>`,
		activeMetalFill(bOn), activeEdge(bOn))

	// Sleek, balanced MCG silhouette with sculpted thumb pod and ergonomic palm shelf.
	fmt.Fprintf(&s.layer, `
		<rect x="-13" y="-30" width="26" height="24" rx="4" fill="@flight-side@" stroke="@edge@" stroke-width="1.3"/>
		<path d="M-40 -178C-38 -196 -20 -202 6 -200C34 -198 48 -188 50 -164L46 -116C44 -98 32 -90 22 -86L20 -46C20 -36 34 -32 46 -26C52 -22 48 -14 36 -14H-24C-34 -14 -36 -24 -34 -38L-30 -96C-44 -104 -48 -122 -48 -150C-48 -164 -44 -172 -40 -178Z"
			fill="%s" stroke="@edge@" stroke-width="1.7" stroke-linejoin="round"/>
		<!-- Top specular highlight along crown -->
		<path d="M-32 -184C-24 -194 -8 -197 10 -196C26 -195 38 -188 42 -176" fill="none" stroke="@highlight@" stroke-width="1.2" stroke-linecap="round" opacity=".6"/>
		<!-- Recessed sculpted faceplate -->
		<path d="M-36 -170C-34 -186 -18 -191 4 -190C26 -188 39 -180 40 -162L37 -120C35 -106 24 -100 10 -98H-18C-32 -98 -38 -108 -40 -124L-40 -154C-40 -162 -38 -166 -36 -170Z"
			fill="@recess@" stroke="@detail@" stroke-width="1"/>
		<!-- Sculpted CMS thumb pod on right waist -->
		<path d="M22 -88C38 -84 42 -74 40 -62C38 -52 28 -48 20 -48Z" fill="@body@" stroke="@edge@" stroke-width="1.25"/>`, shellFill)

	// Clean, uncluttered controls on the MCG face (no overflowing text!).
	rx, ry := d.Control(input.Abs, input.RX), d.Control(input.Abs, input.RY)
	if rx != nil || ry != nil {
		s.miniStick(-16, -162, 12.5, rx, ry, buttonPressed(buttons, 7), "")
	} else if len(hats) > 0 {
		s.flightHatXY(-16, -162, 11.5, hats[0].horizontal.Centered(), hats[0].vertical.Centered(), 0, "")
	} else {
		s.flightHatXY(-16, -162, 11.5, 0, 0, 0, "")
	}
	// Red Weapon Release button (clean red circle, no overflowing text!).
	s.smallBtn(22, -168, 7.5, "", buttonPressed(buttons, 3), "@red@")
	// Master Mode hat (center-right).
	if len(hats) > 0 {
		s.flightHatXY(16, -134, 11.5, hats[0].horizontal.Centered(), hats[0].vertical.Centered(), 0, "")
	} else {
		s.flightHatXY(16, -134, 11.5, 0, 0, 0, "")
	}
	// Reset hat (lower-left).
	if len(hats) > 1 {
		s.flightHatXY(-18, -122, 10, hats[1].horizontal.Centered(), hats[1].vertical.Centered(), 0, "")
	} else {
		s.flightHatXY(-18, -122, 10, 0, 0, 0, "")
	}
	// CMS thumb hat on right pod.
	if len(hats) > 2 {
		s.flightHatXY(29, -68, 8.5, hats[2].horizontal.Centered(), hats[2].vertical.Centered(), 0, "")
	} else {
		s.smallBtn(29, -68, 6.5, "", buttonPressed(buttons, 9), "")
	}
	// Pinky button on lower stem.
	s.smallBtn(-18, -32, 6, "", buttonPressed(buttons, 4), "")
}

func (s *scene) vkbGripSCG(d *input.Device, buttons []numberedButton, hats []hatAxes, leftHand bool) {
	dir := 1.0
	if leftHand {
		dir = -1.0
	}
	mx := func(v float64) float64 { return v * dir }

	t1 := buttonPressed(buttons, 1) || d.Pressed(input.Trigger)
	t2 := buttonPressed(buttons, 2)
	tFill, tEdge := "@grip-material@", "@edge@"
	if t2 {
		tFill, tEdge = "@accent@", "@accent-edge@"
	} else if t1 {
		tFill, tEdge = "@accent-soft@", "@accent-edge@"
	}
	rfOn := buttonPressed(buttons, 5) || buttonPressed(buttons, 6)
	fmt.Fprintf(&s.layer, `<g transform="scale(%g 1)">
		<!-- Curved main trigger + rapid-fire trigger -->
		<path d="M-38 -120C-52 -116 -54 -102 -46 -90L-34 -96C-38 -104 -36 -112 -32 -116Z" fill="%s" stroke="%s" stroke-width="1.35" stroke-linejoin="round"/>
		<path d="M-40 -140C-50 -138 -52 -130 -46 -124L-36 -127Z" fill="%s" stroke="%s" stroke-width="1.2" stroke-linejoin="round"/>
		<rect x="-13" y="-28" width="26" height="22" rx="4" fill="@flight-side@" stroke="@edge@" stroke-width="1.3"/>
		<!-- Smooth compact Kosmosima silhouette -->
		<path d="M-36 -164C-32 -184 -14 -190 8 -188C30 -186 44 -176 44 -152L40 -110C38 -94 28 -86 18 -82L18 -46C18 -36 32 -30 42 -24C48 -20 44 -14 32 -14H-22C-32 -14 -34 -24 -32 -38L-28 -92C-40 -100 -44 -116 -44 -142C-44 -152 -40 -158 -36 -164Z"
			fill="url(#face-shell)" stroke="@edge@" stroke-width="1.7" stroke-linejoin="round"/>
		<path d="M-30 -170C-22 -180 -6 -184 12 -183C26 -181 36 -174 38 -162" fill="none" stroke="@highlight@" stroke-width="1.2" stroke-linecap="round" opacity=".6"/>
		<path d="M-32 -156C-28 -174 -12 -179 8 -177C25 -176 35 -168 36 -150L33 -114C31 -102 22 -96 8 -95H-16C-28 -95 -34 -104 -36 -118L-36 -144C-36 -150 -34 -153 -32 -156Z"
			fill="@recess@" stroke="@detail@" stroke-width="1"/>
		<path d="M18 -84C34 -80 38 -70 36 -58C34 -50 26 -46 18 -46Z" fill="@body@" stroke="@edge@" stroke-width="1.25"/>
	</g>`, dir, tFill, tEdge, activeFill(rfOn), activeEdge(rfOn))

	rx, ry := d.Control(input.Abs, input.RX), d.Control(input.Abs, input.RY)
	if rx != nil || ry != nil {
		s.miniStick(mx(-15), -150, 12, rx, ry, buttonPressed(buttons, 7), "")
	} else if len(hats) > 0 {
		s.flightHatXY(mx(-15), -150, 11, hats[0].horizontal.Centered(), hats[0].vertical.Centered(), 0, "")
	} else {
		s.flightHatXY(mx(-15), -150, 11, 0, 0, 0, "")
	}
	s.smallBtn(mx(19), -156, 7.5, "A2", buttonPressed(buttons, 3), "@red@")
	if len(hats) > 0 {
		s.flightHatXY(mx(14), -124, 10.5, hats[0].horizontal.Centered(), hats[0].vertical.Centered(), 0, "")
	} else {
		s.flightHatXY(mx(14), -124, 10.5, 0, 0, 0, "")
	}
	if len(hats) > 1 {
		s.flightHatXY(mx(-16), -114, 9.5, hats[1].horizontal.Centered(), hats[1].vertical.Centered(), 0, "")
	} else {
		s.flightHatXY(mx(-16), -114, 9.5, 0, 0, 0, "")
	}
	if len(hats) > 2 {
		s.flightHatXY(mx(26), -66, 8, hats[2].horizontal.Centered(), hats[2].vertical.Centered(), 0, "")
	} else {
		s.smallBtn(mx(26), -66, 6.5, "C1", buttonPressed(buttons, 9), "")
	}
	s.smallBtn(mx(-16), -32, 6.5, "B1", buttonPressed(buttons, 4), "")
}

func (s *scene) vkbGripKG12(d *input.Device, buttons []numberedButton, hats []hatAxes) {
	tOn := buttonPressed(buttons, 1) || d.Pressed(input.Trigger)
	pOn := buttonPressed(buttons, 3)
	fmt.Fprintf(&s.layer, `
		<!-- Curved WWII trigger + pinky lever -->
		<path d="M-32 -134C-46 -128 -48 -112 -40 -98L-28 -104C-32 -114 -30 -124 -26 -128Z" fill="%s" stroke="%s" stroke-width="1.35" stroke-linejoin="round"/>
		<path d="M-22 -52C-36 -46 -38 -36 -30 -28L-20 -34Z" fill="%s" stroke="%s" stroke-width="1.25" stroke-linejoin="round"/>
		<rect x="-12" y="-28" width="24" height="22" rx="4" fill="@flight-side@" stroke="@edge@" stroke-width="1.3"/>
		<!-- Smooth classic WWII Luftwaffe KG12 silhouette -->
		<path d="M-26 -166C-24 -194 -12 -204 2 -204C22 -204 34 -190 34 -164C34 -140 26 -118 18 -96L15 -26C15 -16 6 -14 -2 -14C-16 -14 -22 -18 -22 -28L-24 -84C-34 -100 -36 -122 -34 -146C-32 -156 -28 -160 -26 -166Z"
			fill="url(#face-shell)" stroke="@edge@" stroke-width="1.7"/>
		<path d="M-18 -184C-12 -196 -2 -199 10 -198" fill="none" stroke="@highlight@" stroke-width="1.2" stroke-linecap="round" opacity=".6"/>
		<!-- Classic Bakelite vertical fluting -->
		<path d="M-12 -82L-14 -32M-3 -82L-4 -32M6 -82L5 -32" stroke="@detail@" stroke-width="1.3" stroke-linecap="round" opacity=".65"/>`,
		activeMetalFill(tOn), activeEdge(tOn), activeMetalFill(pOn), activeEdge(pOn))

	s.smallBtn(2, -180, 8.5, "B2", buttonPressed(buttons, 2), "@red@")
	if len(hats) > 0 {
		s.flightHatXY(6, -140, 12.5, hats[0].horizontal.Centered(), hats[0].vertical.Centered(), 0, "")
	} else {
		s.flightHatXY(6, -140, 12.5, 0, 0, 0, "")
	}
}

func (s *scene) vkbGripF14(d *input.Device, buttons []numberedButton, hats []hatAxes) {
	t1 := buttonPressed(buttons, 1) || d.Pressed(input.Trigger)
	t2 := buttonPressed(buttons, 2)
	tFill, tEdge := "@grip-material@", "@edge@"
	if t2 {
		tFill, tEdge = "@accent@", "@accent-edge@"
	} else if t1 {
		tFill, tEdge = "@accent-soft@", "@accent-edge@"
	}
	pOn := buttonPressed(buttons, 4)
	fmt.Fprintf(&s.layer, `
		<!-- Curved 2-stage trigger + pinky paddle -->
		<path d="M-36 -128C-50 -122 -52 -106 -44 -94L-32 -100C-36 -108 -34 -118 -30 -122Z" fill="%s" stroke="%s" stroke-width="1.35" stroke-linejoin="round"/>
		<path d="M-22 -54C-36 -48 -38 -36 -30 -28L-20 -34Z" fill="%s" stroke="%s" stroke-width="1.25" stroke-linejoin="round"/>
		<rect x="-13" y="-28" width="26" height="22" rx="4" fill="@flight-side@" stroke="@edge@" stroke-width="1.3"/>
		<!-- Smooth Grumman F-14 Tomcat grip silhouette -->
		<path d="M-34 -176C-28 -196 -10 -202 10 -198C32 -194 42 -184 42 -162L38 -114C36 -98 26 -90 16 -84L14 -26C14 -16 4 -14 -4 -14C-20 -14 -24 -20 -24 -30L-26 -92C-38 -102 -42 -120 -42 -146C-42 -160 -38 -168 -34 -176Z"
			fill="url(#face-shell)" stroke="@edge@" stroke-width="1.7"/>
		<path d="M-26 -184C-18 -193 -2 -196 14 -194" fill="none" stroke="@highlight@" stroke-width="1.2" stroke-linecap="round" opacity=".6"/>
		<path d="M-28 -168C-24 -184 -8 -188 10 -186C24 -184 31 -176 31 -160L28 -118C26 -106 16 -100 4 -100H-14C-26 -100 -32 -108 -34 -122L-34 -150Z"
			fill="@recess@" stroke="@detail@" stroke-width="1"/>`,
		tFill, tEdge, activeMetalFill(pOn), activeEdge(pOn))

	// Top 4-way Trim hat + Red Weapon Release button (clean circle, no text overflow!).
	if len(hats) > 0 {
		s.flightHatXY(-8, -160, 12.5, hats[0].horizontal.Centered(), hats[0].vertical.Centered(), 0, "")
	} else {
		s.flightHatXY(-8, -160, 12.5, 0, 0, 0, "")
	}
	s.smallBtn(18, -168, 7.5, "", buttonPressed(buttons, 3), "@red@")

	// Knurled horizontal DLC thumbwheel.
	s.knurledWheel(-14, -122, 24, 11, buttonPressed(buttons, 5))

	// Signature F-14 4-position Weapon Selector barrel (SP / SW / GUN / OFF).
	modes := []struct {
		label string
		btn   int
		y     float64
	}{
		{"SP", 9, -180},
		{"SW", 8, -163},
		{"GUN", 7, -146},
		{"OFF", 6, -129},
	}
	s.layer.WriteString(`<rect x="34" y="-192" width="32" height="75" rx="6" fill="@recess@" stroke="@edge@" stroke-width="1.3"/>`)
	for _, m := range modes {
		active := buttonPressed(buttons, m.btn)
		fill, ink := "@key@", "@ink-dim@"
		if active {
			fill, ink = "@accent@", "@accent-ink@"
		}
		fmt.Fprintf(&s.layer, `<rect x="37" y="%g" width="26" height="14" rx="3" fill="%s"/>
			<text x="50" y="%g" text-anchor="middle" font-family="sans-serif" font-size="7.5" font-weight="700" fill="%s">%s</text>`,
			m.y-7, fill, m.y+2.5, ink, m.label)
	}
}

func activeMetalFill(on bool) string {
	if on {
		return "@accent@"
	}
	return "url(#metal-shell)"
}
