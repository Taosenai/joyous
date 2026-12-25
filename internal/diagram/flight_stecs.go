package diagram

import (
	"fmt"
	"math"

	"joyous/internal/input"
)

var stecsButtonNames = map[int]string{
	1:  "Base White 1",
	2:  "Base White 2",
	3:  "Base White 3",
	4:  "Mode Rotary 1",
	5:  "Mode Rotary 2",
	6:  "Mode Rotary 3",
	7:  "Mode Rotary 4",
	8:  "Mode Rotary 5",
	9:  "Left Grip Trigger 1",
	10: "Left Grip Trigger 2",
	11: "Left Grip Button 1",
	12: "Left Grip Button 2",
	13: "Left Encoder 1 Up",
	14: "Left Encoder 1 Down",
	15: "Left Encoder 2 Up",
	16: "Left Encoder 2 Down",
	17: "Right Grip Trigger 1",
	18: "Right Grip Trigger 2",
	19: "Right Grip Red Button",
	20: "Right Grip Thumb Button",
	21: "Right Grip Pinky Button",
	22: "Right Grip Index Button",
	23: "Right Ministick Push",
	24: "Right Hat 1 Push",
	25: "Right Hat 2 Push",
	26: "ATEM Button 1",
	27: "ATEM Button 2",
	28: "ATEM Button 3",
	29: "ATEM Button 4",
	30: "ATEM Safety Switch 1",
	31: "ATEM Safety Switch 2",
	32: "ATEM Encoder Push",
	33: "STEM A1",
	34: "STEM A2",
	35: "STEM B1",
	36: "STEM B2",
	37: "STEM B3",
	38: "STEM B4",
	39: "STEM B5",
	40: "STEM C1",
	41: "STEM K1 Up",
	42: "STEM K1 Down",
	43: "STEM K2 Up",
	44: "STEM K2 Down",
	45: "STEM Flip Up",
	46: "STEM Flip Down",
	47: "STEM Toggle Up",
	48: "STEM Toggle Down",
}

func stecsVariantTitle(v STECSVariant) string {
	switch v {
	case STECSMini:
		return "MINI"
	case STECSMiniPlus:
		return "MINI PLUS"
	case STECSStandard:
		return "STANDARD"
	case STECSMax:
		return "MAX"
	default:
		return "STANDARD"
	}
}

// stecsThrottleUnit renders a unified top-down VKB STECS throttle housing with contoured twin
// split MTG-L / MTG-R grips, detent markers, right-side mode dial + base buttons, and flush STEM/ATEM consoles.
func (s *scene) stecsThrottleUnit(d *input.Device, levers []*input.Control, variantOverride STECSVariant, buttons []numberedButton, hats []hatAxes) int {
	variant := ResolveSTECSVariant(d, variantOverride)
	s.unitTitle(191, 64, "VKB STECS · "+stecsVariantTitle(variant))

	var leftAxis, rightAxis *input.Control
	for _, l := range levers {
		if l == nil {
			continue
		}
		if leftAxis == nil {
			leftAxis = l
		} else if rightAxis == nil {
			rightAxis = l
		}
	}
	if leftAxis == nil {
		leftAxis = d.Control(input.Abs, input.X)
		if leftAxis == nil {
			leftAxis = d.Control(input.Abs, input.Z)
		}
	}
	if rightAxis == nil {
		rightAxis = d.Control(input.Abs, input.Y)
		if rightAxis == nil || rightAxis == leftAxis {
			rightAxis = leftAxis
		}
	}
	mx, my := d.Control(input.Abs, input.RX), d.Control(input.Abs, input.RY)
	wheel := d.Control(input.Abs, input.Z)
	if wheel == leftAxis || wheel == rightAxis {
		wheel = d.Control(input.Abs, input.RZ)
	}
	if wheel == leftAxis || wheel == rightAxis {
		wheel = nil
	}

	hasSTEM := variant == STECSStandard || variant == STECSMax
	hasATEM := variant == STECSMiniPlus || variant == STECSMax
	topY := 82
	stemH, atemH, baseH := 0, 0, 250
	if hasSTEM {
		stemH = 92
	}
	if hasATEM {
		atemH = 54
	}
	totalH := stemH + atemH + baseH

	// Unified outer industrial chassis silhouette (STEM + ATEM + Main Throttle as one cohesive assembly).
	fmt.Fprintf(&s.layer, `
		<rect x="48" y="%d" width="286" height="%d" rx="14" fill="@shadow@" opacity=".5" transform="translate(0 5)"/>
		<rect x="48" y="%d" width="286" height="%d" rx="14" fill="url(#metal-shell)" stroke="@edge@" stroke-width="1.7"/>
		<line x1="62" y1="%d" x2="320" y2="%d" stroke="@highlight@" stroke-width="1.2" opacity=".65"/>`,
		topY, totalH, topY, totalH, topY+2, topY+2)

	curY := topY
	if hasSTEM {
		s.stecsSTEMDeck(curY, stemH, buttons)
		curY += stemH
		fmt.Fprintf(&s.layer, `<line x1="50" y1="%d" x2="332" y2="%d" stroke="@edge@" stroke-width="1.4"/>`, curY, curY)
	}
	if hasATEM {
		s.stecsATEMDeck(curY, atemH, buttons)
		curY += atemH
		fmt.Fprintf(&s.layer, `<line x1="50" y1="%d" x2="332" y2="%d" stroke="@edge@" stroke-width="1.4"/>`, curY, curY)
	}

	// Main throttle bay.
	baseTop := curY
	fmt.Fprintf(&s.layer, `<rect x="60" y="%d" width="206" height="%d" rx="9" fill="@recess@" stroke="@detail@" stroke-width="1"/>`,
		baseTop+12, baseH-24)

	// Twin recessed lever tracks with VKB red afterburner & grey cruise/idle detents.
	for _, slotX := range []int{96, 188} {
		fmt.Fprintf(&s.layer, `
			<rect x="%d" y="%d" width="36" height="%d" rx="6" fill="@grip-material@" stroke="@edge@" stroke-width="1.1"/>
			<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="@red@" stroke-width="2.4" stroke-linecap="round"/>
			<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="@detail@" stroke-width="1.6" stroke-linecap="round"/>
			<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="@detail@" stroke-width="1.6" stroke-linecap="round"/>`,
			slotX, baseTop+22, baseH-44,
			slotX+40, baseTop+56, slotX+49, baseTop+56,
			slotX+40, baseTop+124, slotX+48, baseTop+124,
			slotX+40, baseTop+194, slotX+48, baseTop+194)
	}

	// Right-side VKB STECS control strip: 5-pos rotary Mode dial + 3 signature white base buttons.
	dialX, dialY := 300., float64(baseTop+58)
	modeIdx := 0
	for i := range 5 {
		if buttonPressed(buttons, 4+i) {
			modeIdx = i + 1
		}
	}
	fmt.Fprintf(&s.layer, `<g transform="translate(%g %g)">
		<circle r="20" fill="@recess@" stroke="@edge@" stroke-width="1.2"/>`, dialX, dialY)
	for i := range 5 {
		a := (-145.0 + float64(i)*35.0) * math.Pi / 180
		dotFill := "@detail@"
		if modeIdx == i+1 {
			dotFill = "@accent@"
		}
		fmt.Fprintf(&s.layer, `<circle cx="%.1f" cy="%.1f" r="2.1" fill="%s"/>`, 15.5*math.Cos(a), 15.5*math.Sin(a), dotFill)
	}
	knobAngle := (-145.0 + float64(max(0, modeIdx-1))*35.0) * math.Pi / 180
	fmt.Fprintf(&s.layer, `<circle r="10.5" fill="url(#key-cap)" stroke="@edge@" stroke-width="1.15"/>
		<line x1="0" y1="0" x2="%.1f" y2="%.1f" stroke="@accent-edge@" stroke-width="2.1" stroke-linecap="round"/>
		<text x="0" y="31" text-anchor="middle" font-family="sans-serif" font-size="7.5" font-weight="700" fill="@ink-dim@">MODE</text></g>`,
		9*math.Cos(knobAngle), 9*math.Sin(knobAngle))

	for i := range 3 {
		by := float64(baseTop + 122 + i*35)
		s.pillBtn(300, by, 34, 22, fmt.Sprintf("B%d", i+1), buttonPressed(buttons, i+1))
	}

	// --- Contoured 3D-shaded MTG-L and MTG-R Throttle Handles ---
	leftFrac, rightFrac := 0.5, 0.5
	if leftAxis != nil {
		leftFrac = leftAxis.Fraction()
	}
	if rightAxis != nil {
		rightFrac = rightAxis.Fraction()
	}
	leftY := float64(baseTop+184) - leftFrac*116
	rightY := float64(baseTop+184) - rightFrac*116

	// MTG-L (Left Grip) with smooth rounded ergonomics, specular top-curve highlight, and knurled wheel encoders.
	fmt.Fprintf(&s.layer, `<g transform="translate(114 %.1f)">
		<rect x="-44" y="-34" width="88" height="72" rx="16" fill="@shadow@" opacity=".5" transform="translate(0 6)"/>
		<!-- Front index triggers -->
		<rect x="-26" y="-44" width="22" height="10" rx="3.5" fill="%s" stroke="%s" stroke-width="1.2"/>
		<rect x="4" y="-44" width="22" height="10" rx="3.5" fill="%s" stroke="%s" stroke-width="1.2"/>
		<!-- Main sculpted MTG-L handle -->
		<rect x="-44" y="-36" width="88" height="72" rx="16" fill="url(#face-shell)" stroke="@edge@" stroke-width="1.7"/>
		<line x1="-30" y1="-26" x2="30" y2="-26" stroke="@highlight@" stroke-width="1.5" stroke-linecap="round" opacity=".55"/>
		<rect x="-34" y="-22" width="68" height="48" rx="10" fill="@body@" stroke="@detail@" stroke-width=".9"/>
		<!-- Metallic split-throttle link lock -->
		<rect x="41" y="-10" width="9" height="20" rx="2.5" fill="url(#metal-shell)" stroke="@edge@" stroke-width="1.1"/>`,
		leftY,
		activeFill(buttonPressed(buttons, 9)), activeEdge(buttonPressed(buttons, 9)),
		activeFill(buttonPressed(buttons, 10)), activeEdge(buttonPressed(buttons, 10)))
	s.smallBtn(-18, -8, 7.5, "L1", buttonPressed(buttons, 11), "")
	s.smallBtn(-18, 12, 7.5, "L2", buttonPressed(buttons, 12), "")
	s.knurledWheel(14, -8, 24, 11, buttonPressed(buttons, 13) || buttonPressed(buttons, 14))
	s.knurledWheel(14, 12, 24, 11, buttonPressed(buttons, 15) || buttonPressed(buttons, 16))
	s.layer.WriteString("</g>")

	// MTG-R (Right Grip) with smooth rounded ergonomics, specular curve highlight, 2x 5-way hats, ministick, red button.
	fmt.Fprintf(&s.layer, `<g transform="translate(210 %.1f)">
		<rect x="-44" y="-36" width="94" height="76" rx="17" fill="@shadow@" opacity=".5" transform="translate(0 6)"/>
		<!-- Front triggers -->
		<rect x="-24" y="-46" width="24" height="10" rx="3.5" fill="%s" stroke="%s" stroke-width="1.2"/>
		<rect x="6" y="-46" width="24" height="10" rx="3.5" fill="%s" stroke="%s" stroke-width="1.2"/>
		<!-- Main sculpted MTG-R handle -->
		<rect x="-44" y="-38" width="94" height="76" rx="17" fill="url(#face-shell)" stroke="@edge@" stroke-width="1.7"/>
		<line x1="-28" y1="-28" x2="34" y2="-28" stroke="@highlight@" stroke-width="1.5" stroke-linecap="round" opacity=".55"/>
		<rect x="-34" y="-24" width="74" height="52" rx="11" fill="@body@" stroke="@detail@" stroke-width=".9"/>`,
		rightY,
		activeFill(buttonPressed(buttons, 17)), activeEdge(buttonPressed(buttons, 17)),
		activeFill(buttonPressed(buttons, 18)), activeEdge(buttonPressed(buttons, 18)))
	s.smallBtn(-20, -12, 7.2, "", buttonPressed(buttons, 19), "@red@")
	if len(hats) > 0 {
		s.flightHatXY(4, -12, 9.5, hats[0].horizontal.Centered(), hats[0].vertical.Centered(), 0, "")
	} else {
		s.flightHatXY(4, -12, 9.5, 0, 0, 0, "")
	}
	if len(hats) > 1 {
		s.flightHatXY(28, -10, 9, hats[1].horizontal.Centered(), hats[1].vertical.Centered(), 0, "")
	} else {
		s.flightHatXY(28, -10, 9, 0, 0, 0, "")
	}
	s.miniStick(4, 14, 10.5, mx, my, buttonPressed(buttons, 23), "")
	s.smallBtn(-20, 14, 6.8, "P", buttonPressed(buttons, 21), "")
	s.smallBtn(28, 15, 6.8, "T", buttonPressed(buttons, 20), "")
	s.layer.WriteString("</g>")

	// Live telemetry strip below housing.
	footY := topY + totalH + 16
	s.axisMark(82, footY+8, fmt.Sprintf("LEFT %d%%", int(math.Round(leftFrac*100))))
	s.meter(42, float64(footY+14), 80, leftFrac)
	s.axisMark(191, footY+8, fmt.Sprintf("RIGHT %d%%", int(math.Round(rightFrac*100))))
	s.meter(151, float64(footY+14), 80, rightFrac)
	if wheel != nil {
		s.axisMark(300, footY+8, fmt.Sprintf("WHEEL %d%%", int(math.Round(wheel.Fraction()*100))))
		s.meter(260, float64(footY+14), 80, wheel.Fraction())
	}

	return footY + 34
}

func (s *scene) stecsATEMDeck(y, h int, buttons []numberedButton) {
	fmt.Fprintf(&s.layer, `<rect x="60" y="%d" width="262" height="%d" rx="6" fill="@recess@" stroke="@detail@" stroke-width=".9"/>
		<text x="68" y="%d" font-family="sans-serif" font-size="7" font-weight="700" fill="@ink-dim@" letter-spacing=".6">ATEM</text>`,
		y+6, h-12, y+15)
	for i := range 4 {
		s.pillBtn(84+float64(i)*30, float64(y+32), 24, 17, fmt.Sprintf("A%d", i+1), buttonPressed(buttons, 26+i))
	}
	s.pillBtnAccent(212, float64(y+32), 38, 17, "SAFE1", buttonPressed(buttons, 30), "@red@")
	s.pillBtnAccent(254, float64(y+32), 38, 17, "SAFE2", buttonPressed(buttons, 31), "@red@")
	s.smallBtn(298, float64(y+32), 9.5, "", buttonPressed(buttons, 32), "")
}

func (s *scene) stecsSTEMDeck(y, h int, buttons []numberedButton) {
	fmt.Fprintf(&s.layer, `<rect x="60" y="%d" width="262" height="%d" rx="6" fill="@recess@" stroke="@detail@" stroke-width=".9"/>
		<text x="68" y="%d" font-family="sans-serif" font-size="7" font-weight="700" fill="@ink-dim@" letter-spacing=".6">STEM</text>`,
		y+7, h-14, y+17)
	labels := []string{"A1", "A2", "B1", "B2", "B3", "B4", "B5", "C1"}
	for i, lbl := range labels {
		s.pillBtn(79+float64(i)*32, float64(y+37), 26, 17, lbl, buttonPressed(buttons, 33+i))
	}
	s.pillBtn(91, float64(y+66), 48, 17, "K1 ↑↓", buttonPressed(buttons, 41) || buttonPressed(buttons, 42))
	s.pillBtn(147, float64(y+66), 48, 17, "K2 ↑↓", buttonPressed(buttons, 43) || buttonPressed(buttons, 44))
	s.pillBtnAccent(213, float64(y+66), 58, 17, "FLIP ↑↓", buttonPressed(buttons, 45) || buttonPressed(buttons, 46), "@red@")
	s.pillBtn(281, float64(y+66), 58, 17, "TGL ↑↓", buttonPressed(buttons, 47) || buttonPressed(buttons, 48))
}

func activeFill(on bool) string {
	if on {
		return "@accent@"
	}
	return "@grip-material@"
}

func activeEdge(on bool) string {
	if on {
		return "@accent-edge@"
	}
	return "@edge@"
}
