package input

import "testing"

func TestClassifyFlightHardware(t *testing.T) {
	tests := []struct {
		name     string
		vendor   uint16
		product  uint16
		caps     capabilities
		wantKind Kind
		wantFam  Family
	}{
		{
			name:     "Saitek Saitek X52 Flight Control System",
			vendor:   0x06a3,
			product:  0x075c,
			caps:     capabilities{axes: []uint16{X, Y, Z, RX, RY, RZ, SliderThrottle}, keys: []uint16{Trigger}, joystick: true},
			wantKind: HOTAS,
		},
		{
			name:     "Saitek Saitek X52 Pro Flight Control System",
			vendor:   0x06a3,
			product:  0x0762,
			caps:     capabilities{axes: []uint16{X, Y, Z, RX, RY, RZ, SliderThrottle}, keys: []uint16{Trigger}, joystick: true},
			wantKind: HOTAS,
		},
		{
			name:     "Thrustmaster TWCS Throttle",
			vendor:   0x044f,
			product:  0xb687,
			caps:     capabilities{axes: []uint16{X, Y, Z, RZ, SliderThrottle}, keys: []uint16{Trigger}, joystick: true},
			wantKind: Throttle,
		},
		{
			name:     "VKB-Sim Gunfighter Modern Combat Pro",
			vendor:   0x231d,
			product:  0x0125,
			caps:     capabilities{axes: []uint16{X, Y, RX, RY, RZ}, keys: []uint16{Trigger}, joystick: true},
			wantKind: Joystick,
		},
		{
			name:     "VKB-Sim Gunfighter Space Combat Left",
			vendor:   0x231d,
			product:  0x0127,
			caps:     capabilities{axes: []uint16{X, Y, RZ}, keys: []uint16{Trigger}, joystick: true},
			wantKind: Joystick,
		},
		{
			name:     "VKBsim STECS Throttle System Max",
			vendor:   0x231d,
			product:  0x0138,
			caps:     capabilities{axes: []uint16{X, Y, RX, RY, Z}, keys: []uint16{Trigger}, joystick: true},
			wantKind: Throttle,
		},
		{
			name:     "Sony Interactive Entertainment DualSense Wireless Controller",
			vendor:   0x054c,
			product:  0x0ce6,
			caps:     capabilities{axes: []uint16{X, Y, RX, RY, Z, RZ}, keys: []uint16{South, East, North, West}, joystick: true},
			wantKind: Gamepad,
			wantFam:  PlayStation,
		},
	}

	for _, tc := range tests {
		gotKind, gotFam := classify(tc.name, tc.vendor, tc.product, tc.caps)
		if gotKind != tc.wantKind || gotFam != tc.wantFam {
			t.Errorf("classify(%q, %04x:%04x) = (%q, %q), want (%q, %q)",
				tc.name, tc.vendor, tc.product, gotKind, gotFam, tc.wantKind, tc.wantFam)
		}
	}
}
