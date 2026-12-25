package diagram

import (
	"encoding/xml"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"joyous/internal/input"
)

func testPalette(dark bool) Palette {
	if dark {
		return NewPalette(
			color.NRGBA{R: 42, G: 42, B: 46, A: 255},
			color.NRGBA{R: 242, G: 242, B: 246, A: 255},
			color.NRGBA{R: 53, G: 132, B: 228, A: 255},
			color.NRGBA{R: 255, G: 255, B: 255, A: 255},
			color.NRGBA{R: 129, G: 208, B: 255, A: 255},
			false,
		)
	}
	return NewPalette(
		color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		color.NRGBA{R: 36, G: 36, B: 36, A: 255},
		color.NRGBA{R: 53, G: 132, B: 228, A: 255},
		color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		color.NRGBA{R: 4, G: 97, B: 190, A: 255},
		false,
	)
}

func TestDetectFlightModelsAndGrips(t *testing.T) {
	cases := []struct {
		name    string
		vendor  uint16
		product uint16
		model   FlightModel
		grip    GunfighterGrip
	}{
		{"VKB-Sim Gunfighter Modern Combat Ultimate", 0x231d, 0x0129, ModelGunfighter, GripMCGU},
		{"VKB-Sim Gunfighter Modern Combat Pro", 0x231d, 0x0125, ModelGunfighter, GripMCG},
		{"VKB-Sim Gunfighter Space Combat", 0x231d, 0x0126, ModelGunfighter, GripSCGRight},
		{"VKB-Sim Gunfighter Space Combat Left", 0x231d, 0x0127, ModelGunfighter, GripSCGLeft},
		{"VKB-Sim Gunfighter KG12", 0x231d, 0x011f, ModelGunfighter, GripKG12},
		{"VKB-Sim Gunfighter F-14 Combat", 0x231d, 0x0128, ModelGunfighter, GripF14},
		{"Saitek Saitek X52 Flight Control System", 0x06a3, 0x075c, ModelX52, ""},
		{"Saitek Saitek X52 Pro Flight Control System", 0x06a3, 0x0762, ModelX52Pro, ""},
		{"Thrustmaster TWCS Throttle", 0x044f, 0xb687, ModelTWCS, ""},
		{"VKBsim STECS Throttle System Standard", 0x231d, 0x0138, ModelSTECS, ""},
	}
	for _, tc := range cases {
		d := &input.Device{Name: tc.name, Vendor: tc.vendor, Product: tc.product}
		if got := DetectFlightModel(d); got != tc.model {
			t.Errorf("DetectFlightModel(%q) = %q, want %q", tc.name, got, tc.model)
		}
		if tc.model == ModelGunfighter {
			if got := DetectGunfighterGrip(d); got != tc.grip {
				t.Errorf("DetectGunfighterGrip(%q) = %q, want %q", tc.name, got, tc.grip)
			}
		}
	}
}

func validateSVG(t *testing.T, name, svg string) {
	t.Helper()
	if strings.Contains(svg, "@") {
		t.Errorf("%s: SVG still contains unresolved palette token", name)
	}
	var doc any
	if err := xml.Unmarshal([]byte(svg), &doc); err != nil {
		t.Errorf("%s: invalid SVG XML: %v", name, err)
	}
	if dir := os.Getenv("JOYOUS_DUMP_SVG"); dir != "" {
		_ = os.WriteFile(filepath.Join(dir, name+".svg"), []byte(svg), 0644)
	}
}

func TestRenderAllDiagramsValidXML(t *testing.T) {
	for _, dark := range []bool{false, true} {
		p := testPalette(dark)
		suffix := "light"
		if dark {
			suffix = "dark"
		}
		for _, fam := range []input.Family{input.Xbox, input.PlayStation, input.Switch, input.Generic} {
			d := input.NewMockDevice("Gamepad", 0, 0, input.Gamepad, fam, []*input.Control{
				{Type: input.Abs, Code: input.X, Value: 12000, Min: -32768, Max: 32767},
				{Type: input.Abs, Code: input.Y, Value: -10000, Min: -32768, Max: 32767},
				{Type: input.Abs, Code: input.RX, Value: -8000, Min: -32768, Max: 32767},
				{Type: input.Abs, Code: input.RY, Value: 9000, Min: -32768, Max: 32767},
				{Type: input.Abs, Code: input.Z, Value: 180, Min: 0, Max: 255},
				{Type: input.Abs, Code: input.RZ, Value: 220, Min: 0, Max: 255},
				{Type: input.Abs, Code: input.HatX, Value: 1, Min: -1, Max: 1},
				{Type: input.Abs, Code: input.HatY, Value: 0, Min: -1, Max: 1},
				{Type: input.Key, Code: input.South, Value: 1},
				{Type: input.Key, Code: input.East, Value: 0},
				{Type: input.Key, Code: input.North, Value: 0},
				{Type: input.Key, Code: input.West, Value: 0},
				{Type: input.Key, Code: input.TL, Value: 1},
				{Type: input.Key, Code: input.TR, Value: 0},
				{Type: input.Key, Code: input.Select, Value: 0},
				{Type: input.Key, Code: input.Start, Value: 0},
				{Type: input.Key, Code: input.Mode, Value: 1},
				{Type: input.Key, Code: input.ThumbL, Value: 0},
				{Type: input.Key, Code: input.ThumbR, Value: 1},
			})
			target := &input.Target{ID: "pad", Name: "Gamepad", Kind: input.Gamepad, Family: fam, Devices: []*input.Device{d}}
			validateSVG(t, "gamepad-"+string(fam)+"-"+suffix, SVG(target, p, nil))
		}

		// VKB Gunfighter all grips
		vkbControls := []*input.Control{
			{Type: input.Abs, Code: input.X, Value: 10000, Min: -32768, Max: 32767},
			{Type: input.Abs, Code: input.Y, Value: -8000, Min: -32768, Max: 32767},
			{Type: input.Abs, Code: input.RX, Value: 15000, Min: -32768, Max: 32767},
			{Type: input.Abs, Code: input.RY, Value: -12000, Min: -32768, Max: 32767},
			{Type: input.Abs, Code: input.RZ, Value: 8000, Min: -32768, Max: 32767},
			{Type: input.Abs, Code: input.Z, Value: 180, Min: 0, Max: 255},
			{Type: input.Abs, Code: input.HatX, Value: 1, Min: -1, Max: 1},
			{Type: input.Abs, Code: input.HatY, Value: -1, Min: -1, Max: 1},
		}
		for i := range 28 {
			val := int32(0)
			if i == 0 || i == 2 || i == 6 {
				val = 1
			}
			vkbControls = append(vkbControls, &input.Control{Type: input.Key, Code: input.Trigger + uint16(i), Value: val})
		}
		gf := input.NewMockDevice("VKB-Sim Gunfighter Modern Combat Ultimate", 0x231d, 0x0129, input.Joystick, input.Generic, vkbControls)
		for _, opt := range GunfighterGrips() {
			if opt.ID == GripAuto {
				continue
			}
			target := &input.Target{ID: "gf", Name: gf.Name, Kind: input.Joystick, Devices: []*input.Device{gf}}
			svg, _, _ := FlightSVG(target, p, nil, FlightOptions{GunfighterGrip: opt.ID}, false)
			validateSVG(t, "vkb-"+string(opt.ID)+"-"+suffix, svg)
		}

		// VKB STECS Throttle System (all variants + paired with Gunfighter)
		stecsControls := []*input.Control{
			{Type: input.Abs, Code: input.X, Value: 48000, Min: 0, Max: 65535},
			{Type: input.Abs, Code: input.Y, Value: 36000, Min: 0, Max: 65535},
			{Type: input.Abs, Code: input.RX, Value: 14000, Min: -32768, Max: 32767},
			{Type: input.Abs, Code: input.RY, Value: -9000, Min: -32768, Max: 32767},
			{Type: input.Abs, Code: input.Z, Value: 210, Min: 0, Max: 255},
			{Type: input.Abs, Code: input.HatX, Value: 1, Min: -1, Max: 1},
			{Type: input.Abs, Code: input.HatY, Value: 0, Min: -1, Max: 1},
			{Type: input.Abs, Code: input.HatX + 2, Value: 0, Min: -1, Max: 1},
			{Type: input.Abs, Code: input.HatY + 2, Value: -1, Min: -1, Max: 1},
		}
		for i := range 52 {
			val := int32(0)
			if i == 0 || i == 5 || i == 18 || i == 29 || i == 34 || i == 40 {
				val = 1
			}
			stecsControls = append(stecsControls, &input.Control{Type: input.Key, Code: input.Trigger + uint16(i), Value: val})
		}
		stecs := input.NewMockDevice("VKBsim STECS Throttle System Max", 0x231d, 0x0138, input.Throttle, input.Generic, stecsControls)
		stecsLevers := DefaultLevers(stecs, false)
		if len(stecsLevers) != 2 || stecsLevers[0].Code != input.X || stecsLevers[1].Code != input.Y {
			t.Fatalf("DefaultLevers(STECS) = %v, want [ABS_X ABS_Y]", stecsLevers)
		}
		for _, opt := range STECSVariants() {
			if opt.ID == STECSAuto {
				continue
			}
			stTarget := &input.Target{ID: "stecs", Name: stecs.Name, Kind: input.Throttle, Devices: []*input.Device{stecs}}
			svg, _, _ := FlightSVG(stTarget, p, stecsLevers, FlightOptions{STECSVariant: opt.ID}, false)
			validateSVG(t, "stecs-"+string(opt.ID)+"-"+suffix, svg)
		}
		pairedVKB := &input.Target{ID: "gf|stecs", Name: gf.Name + " + " + stecs.Name, Kind: input.HOTAS, Devices: []*input.Device{gf, stecs}}
		svgVKB, _, _ := FlightSVG(pairedVKB, p, stecsLevers, FlightOptions{GunfighterGrip: GripMCGU, STECSVariant: STECSMax}, false)
		validateSVG(t, "paired-gf-stecs-"+suffix, svgVKB)

		// TWCS Throttle
		twcsControls := []*input.Control{
			{Type: input.Abs, Code: input.X, Value: 10000, Min: -32768, Max: 32767},
			{Type: input.Abs, Code: input.Y, Value: -10000, Min: -32768, Max: 32767},
			{Type: input.Abs, Code: input.Z, Value: 48000, Min: 0, Max: 65535},
			{Type: input.Abs, Code: input.RZ, Value: 12000, Min: -32768, Max: 32767},
			{Type: input.Abs, Code: input.SliderThrottle, Value: 200, Min: 0, Max: 255},
			{Type: input.Abs, Code: input.HatX, Value: -1, Min: -1, Max: 1},
			{Type: input.Abs, Code: input.HatY, Value: 0, Min: -1, Max: 1},
		}
		for i := range 14 {
			val := int32(0)
			if i == 1 || i == 5 || i == 7 {
				val = 1
			}
			twcsControls = append(twcsControls, &input.Control{Type: input.Key, Code: input.Trigger + uint16(i), Value: val})
		}
		twcs := input.NewMockDevice("Thrustmaster TWCS Throttle", 0x044f, 0xb687, input.Throttle, input.Generic, twcsControls)
		levers := DefaultLevers(twcs, false)
		if len(levers) != 1 || levers[0].Code != input.Z {
			t.Fatalf("DefaultLevers(TWCS) = %v, want [ABS_Z]", levers)
		}
		twcsTarget := &input.Target{ID: "twcs", Name: twcs.Name, Kind: input.Throttle, Devices: []*input.Device{twcs}}
		svg, _, _ := FlightSVG(twcsTarget, p, levers, FlightOptions{}, false)
		validateSVG(t, "twcs-"+suffix, svg)

		// Paired Gunfighter + TWCS HOTAS
		paired := &input.Target{ID: "gf|twcs", Name: gf.Name + " + " + twcs.Name, Kind: input.HOTAS, Devices: []*input.Device{gf, twcs}}
		svg, _, _ = FlightSVG(paired, p, levers, FlightOptions{GunfighterGrip: GripMCGU}, false)
		validateSVG(t, "paired-gf-twcs-"+suffix, svg)
		svg, _, _ = FlightSVG(paired, p, levers, FlightOptions{GunfighterGrip: GripMCGU}, true)
		validateSVG(t, "paired-gf-twcs-narrow-"+suffix, svg)

		// X-52 and X-52 Pro
		for _, tc := range []struct {
			name string
			pid  uint16
		}{
			{"Saitek Saitek X52 Flight Control System", 0x075c},
			{"Saitek Saitek X52 Pro Flight Control System", 0x0762},
		} {
			x52Controls := []*input.Control{
				{Type: input.Abs, Code: input.X, Value: 8000, Min: -32768, Max: 32767},
				{Type: input.Abs, Code: input.Y, Value: -6000, Min: -32768, Max: 32767},
				{Type: input.Abs, Code: input.RZ, Value: 12000, Min: -32768, Max: 32767},
				{Type: input.Abs, Code: input.SliderThrottle, Value: 190, Min: 0, Max: 255},
				{Type: input.Abs, Code: input.Z, Value: 200, Min: 0, Max: 255},
				{Type: input.Abs, Code: input.RX, Value: 80, Min: 0, Max: 255},
				{Type: input.Abs, Code: input.RY, Value: 170, Min: 0, Max: 255},
				{Type: input.Abs, Code: input.HatX, Value: 1, Min: -1, Max: 1},
				{Type: input.Abs, Code: input.HatY, Value: 0, Min: -1, Max: 1},
			}
			for i := range 39 {
				val := int32(0)
				if i == 0 || i == 8 || i == 28 || i == 30 {
					val = 1
				}
				x52Controls = append(x52Controls, &input.Control{Type: input.Key, Code: input.Trigger + uint16(i), Value: val})
			}
			x52 := input.NewMockDevice(tc.name, 0x06a3, tc.pid, input.HOTAS, input.Generic, x52Controls)
			x52Levers := DefaultLevers(x52, true)
			if len(x52Levers) != 1 || x52Levers[0].Code != input.SliderThrottle {
				t.Fatalf("DefaultLevers(%s) = %v, want [ABS_THROTTLE]", tc.name, x52Levers)
			}
			tag := "x52"
			if tc.pid == 0x0762 {
				tag = "x52pro"
			}
			target := &input.Target{ID: tc.name, Name: tc.name, Kind: input.HOTAS, Devices: []*input.Device{x52}}
			svg, _, _ = FlightSVG(target, p, x52Levers, FlightOptions{}, false)
			validateSVG(t, tag+"-"+suffix, svg)
			svg, _, _ = FlightSVG(target, p, x52Levers, FlightOptions{}, true)
			validateSVG(t, tag+"-narrow-"+suffix, svg)
		}
	}
}
