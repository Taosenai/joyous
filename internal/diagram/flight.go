package diagram

import (
	"fmt"
	"strings"

	"joyous/internal/input"
)

type FlightModel string

const (
	ModelGeneric    FlightModel = ""
	ModelGunfighter FlightModel = "gunfighter"
	ModelSTECS      FlightModel = "stecs"
	ModelX52        FlightModel = "x52"
	ModelX52Pro     FlightModel = "x52pro"
	ModelTWCS       FlightModel = "twcs"
)

type GunfighterGrip string

const (
	GripAuto     GunfighterGrip = ""
	GripMCGU     GunfighterGrip = "mcgu"
	GripMCG      GunfighterGrip = "mcg"
	GripSCGRight GunfighterGrip = "scg-r"
	GripSCGLeft  GunfighterGrip = "scg-l"
	GripKG12     GunfighterGrip = "kg12"
	GripF14      GunfighterGrip = "f14"
)

type STECSVariant string

const (
	STECSAuto     STECSVariant = ""
	STECSMini     STECSVariant = "mini"
	STECSMiniPlus STECSVariant = "mini-plus"
	STECSStandard STECSVariant = "standard"
	STECSMax      STECSVariant = "max"
)

type FlightOptions struct {
	GunfighterGrip GunfighterGrip
	STECSVariant   STECSVariant
}

type GripOption struct {
	ID    GunfighterGrip
	Label string
}

type STECSOption struct {
	ID    STECSVariant
	Label string
}

func GunfighterGrips() []GripOption {
	return []GripOption{
		{GripAuto, "Auto-detect"},
		{GripMCGU, "MCG Ultimate"},
		{GripMCG, "MCG / MCG Pro"},
		{GripSCGRight, "SCG Kosmosima (Right)"},
		{GripSCGLeft, "SCG Kosmosima (Left)"},
		{GripKG12, "KG12 (WWII)"},
		{GripF14, "F-14 Combat Grip"},
	}
}

func STECSVariants() []STECSOption {
	return []STECSOption{
		{STECSAuto, "Auto-detect"},
		{STECSMini, "STECS Mini"},
		{STECSMiniPlus, "STECS Mini Plus (ATEM)"},
		{STECSStandard, "STECS Standard (STEM)"},
		{STECSMax, "STECS Max (ATEM + STEM)"},
	}
}

func DetectFlightModel(d *input.Device) FlightModel {
	if d == nil {
		return ModelGeneric
	}
	n := strings.ToLower(d.Name)
	switch {
	case (d.Vendor == 0x06a3 && d.Product == 0x0762) || strings.Contains(n, "x52 pro") || strings.Contains(n, "x-52 pro"):
		return ModelX52Pro
	case (d.Vendor == 0x06a3 && (d.Product == 0x0255 || d.Product == 0x075c)) || strings.Contains(n, "x52") || strings.Contains(n, "x-52"):
		return ModelX52
	case (d.Vendor == 0x044f && d.Product == 0xb687) || strings.Contains(n, "twcs"):
		return ModelTWCS
	case strings.Contains(n, "stecs") || (d.Vendor == 0x231d && strings.Contains(n, "throttle")):
		return ModelSTECS
	case strings.Contains(n, "gunfighter") || (d.Vendor == 0x231d && isGunfighterPID(d.Product)):
		return ModelGunfighter
	default:
		return ModelGeneric
	}
}

func isGunfighterPID(pid uint16) bool {
	// VKB Gunfighter / BlackBox PIDs across Mk.I-IV and modular grips.
	return (pid >= 0x011f && pid <= 0x0129) || (pid >= 0x0130 && pid <= 0x0137)
}

func DetectGunfighterGrip(d *input.Device) GunfighterGrip {
	if d == nil {
		return GripMCG
	}
	n := strings.ToLower(d.Name)
	switch {
	case strings.Contains(n, "ultimate") || strings.Contains(n, "mcgu") || (d.Vendor == 0x231d && d.Product == 0x0129):
		return GripMCGU
	case strings.Contains(n, "f-14") || strings.Contains(n, "f14") || strings.Contains(n, "tomcat") || (d.Vendor == 0x231d && d.Product == 0x0128):
		return GripF14
	case strings.Contains(n, "kg12") || strings.Contains(n, "wwii") || strings.Contains(n, "ww2") || (d.Vendor == 0x231d && d.Product == 0x011f):
		return GripKG12
	case strings.Contains(n, "scg") || strings.Contains(n, "space combat") || strings.Contains(n, "kosmosima") ||
		(d.Vendor == 0x231d && (d.Product == 0x0126 || d.Product == 0x0127)):
		if strings.Contains(n, "left") || strings.Contains(n, " l ") || strings.HasSuffix(n, " l") ||
			(d.Vendor == 0x231d && d.Product == 0x0127) {
			return GripSCGLeft
		}
		return GripSCGRight
	default:
		return GripMCG
	}
}

func ResolveGunfighterGrip(d *input.Device, override GunfighterGrip) GunfighterGrip {
	if override != GripAuto {
		return override
	}
	return DetectGunfighterGrip(d)
}

func DetectSTECSVariant(d *input.Device) STECSVariant {
	if d == nil {
		return STECSStandard
	}
	n := strings.ToLower(d.Name)
	switch {
	case strings.Contains(n, "max"):
		return STECSMax
	case strings.Contains(n, "standard") || strings.Contains(n, "stem"):
		return STECSStandard
	case strings.Contains(n, "mini plus") || strings.Contains(n, "mini+") || strings.Contains(n, "atem"):
		return STECSMiniPlus
	case strings.Contains(n, "mini"):
		return STECSMini
	default:
		// Infer from reported button count if name is generic "VKBsim STECS".
		buttons := 0
		for _, c := range d.Controls {
			if c.Type == input.Key {
				buttons++
			}
		}
		switch {
		case buttons >= 56:
			return STECSMax
		case buttons >= 42:
			return STECSStandard
		case buttons >= 32:
			return STECSMiniPlus
		default:
			return STECSStandard
		}
	}
}

func ResolveSTECSVariant(d *input.Device, override STECSVariant) STECSVariant {
	if override != STECSAuto {
		return override
	}
	return DetectSTECSVariant(d)
}

func GunfighterDevice(t *input.Target) *input.Device {
	if t == nil {
		return nil
	}
	for _, d := range t.Devices {
		if DetectFlightModel(d) == ModelGunfighter {
			return d
		}
	}
	return nil
}

func STECSDevice(t *input.Target) *input.Device {
	if t == nil {
		return nil
	}
	for _, d := range t.Devices {
		if DetectFlightModel(d) == ModelSTECS {
			return d
		}
	}
	return nil
}

// ThrottleDevice returns the source of the diagram's lever axes. An integrated
// HOTAS shares the joystick's event node.
func ThrottleDevice(t *input.Target) (*input.Device, bool) {
	switch t.Kind {
	case input.Throttle:
		return t.Devices[0], false
	case input.HOTAS:
		if len(t.Devices) > 1 {
			return t.Devices[1], false
		}
		return t.Devices[0], true
	default:
		return nil, false
	}
}

func DefaultLevers(d *input.Device, integrated bool) []*input.Control {
	switch DetectFlightModel(d) {
	case ModelTWCS:
		// TWCS reports its main sliding rail on ABS_Z; ABS_THROTTLE is the pinky antenna wheel.
		if axis := d.Control(input.Abs, input.Z); axis != nil {
			return []*input.Control{axis}
		}
		if axis := d.Control(input.Abs, input.SliderThrottle); axis != nil {
			return []*input.Control{axis}
		}
	case ModelSTECS:
		// VKB STECS exposes dual split throttle levers on ABS_X and ABS_Y by default.
		if l, r := d.Control(input.Abs, input.X), d.Control(input.Abs, input.Y); l != nil && r != nil {
			return []*input.Control{l, r}
		}
		if l, r := d.Control(input.Abs, input.Z), d.Control(input.Abs, input.RZ); l != nil && r != nil {
			return []*input.Control{l, r}
		}
	case ModelX52, ModelX52Pro:
		for _, code := range []uint16{input.SliderThrottle, input.Z} {
			if axis := d.Control(input.Abs, code); axis != nil {
				return []*input.Control{axis}
			}
		}
	}

	var levers []*input.Control
	for _, code := range []uint16{input.SliderThrottle, input.Gas} {
		if axis := d.Control(input.Abs, code); axis != nil {
			levers = append(levers, axis)
		}
	}
	if len(levers) != 0 {
		return levers
	}
	if integrated {
		if axis := d.Control(input.Abs, input.Z); axis != nil {
			return []*input.Control{axis}
		}
		return nil
	}
	// Prefer a complete pair before choosing a single generic axis. The
	// selectors let the user correct the guess for programmable hardware.
	for _, pair := range [][2]uint16{{input.X, input.Y}, {input.Z, input.RZ}} {
		if a, b := d.Control(input.Abs, pair[0]), d.Control(input.Abs, pair[1]); a != nil && b != nil {
			return []*input.Control{a, b}
		}
	}
	for _, code := range []uint16{input.Z, input.X, input.Y, input.RX, input.RY, input.RZ} {
		if axis := d.Control(input.Abs, code); axis != nil {
			return []*input.Control{axis}
		}
	}
	return nil
}

// FlightButtonLabel returns a hardware-specific label for a 1-indexed flight button
// when the device model is recognized, falling back to "Button N".
func FlightButtonLabel(d *input.Device, number int, opts FlightOptions) string {
	switch DetectFlightModel(d) {
	case ModelTWCS:
		if name, ok := twcsButtonNames[number]; ok {
			return name
		}
	case ModelSTECS:
		if name, ok := stecsButtonNames[number]; ok {
			return name
		}
	case ModelX52:
		if name, ok := x52ButtonNames[number]; ok {
			return name
		}
	case ModelX52Pro:
		if name, ok := x52ProButtonNames[number]; ok {
			return name
		}
	case ModelGunfighter:
		if name := gunfighterButtonName(ResolveGunfighterGrip(d, opts.GunfighterGrip), number); name != "" {
			return name
		}
	}
	return fmt.Sprintf("Button %d", number)
}
