package input

import (
	"fmt"
	"strings"
)

type Kind string

const (
	Gamepad    Kind = "Gamepad"
	Joystick   Kind = "Joystick"
	Throttle   Kind = "Throttle"
	HOTAS      Kind = "HOTAS"
	FlightYoke Kind = "Flight yoke"
)

type Family string

const (
	Generic     Family = ""
	Xbox        Family = "Xbox-style"
	PlayStation Family = "PlayStation-style"
	Switch      Family = "Switch-style"
)

type EventType uint16

const (
	Key EventType = 1
	Rel EventType = 2
	Abs EventType = 3
)

const (
	X uint16 = iota
	Y
	Z
	RX
	RY
	RZ
	SliderThrottle
	Rudder
	Wheel
	Gas
	Brake
)

const (
	HatX uint16 = 0x10
	HatY uint16 = 0x11

	Trigger uint16 = 0x120
	Thumb   uint16 = 0x121
	Top     uint16 = 0x123

	South  uint16 = 0x130
	East   uint16 = 0x131
	FaceC  uint16 = 0x132
	North  uint16 = 0x133
	West   uint16 = 0x134
	FaceZ  uint16 = 0x135
	TL     uint16 = 0x136
	TR     uint16 = 0x137
	TL2    uint16 = 0x138
	TR2    uint16 = 0x139
	Select uint16 = 0x13a
	Start  uint16 = 0x13b
	Mode   uint16 = 0x13c
	ThumbL uint16 = 0x13d
	ThumbR uint16 = 0x13e

	DpadUp    uint16 = 0x220
	DpadDown  uint16 = 0x221
	DpadLeft  uint16 = 0x222
	DpadRight uint16 = 0x223

	TouchpadClick uint16 = 0x110
	KeyMenu       uint16 = 139
	Record        uint16 = 167
)

type Control struct {
	Type     EventType
	Code     uint16
	Value    int32
	Min, Max int32
	Seen     bool // Relative axes have no initial value to query.
}

func (c *Control) Fraction() float64 {
	if c == nil || c.Max <= c.Min {
		return 0
	}
	return min(1, max(0, (float64(c.Value)-float64(c.Min))/(float64(c.Max)-float64(c.Min))))
}

func (c *Control) Centered() float64 {
	if c == nil || c.Max <= c.Min {
		return 0
	}
	return 2*c.Fraction() - 1
}

func (c *Control) Label() string {
	switch c.Type {
	case Key:
		if c.Code == KeyMenu {
			return "KEY_MENU"
		}
		if c.Code == Record {
			return "KEY_RECORD"
		}
		if name, ok := buttonNames[c.Code]; ok {
			return "BTN_" + name
		}
		switch {
		case c.Code >= 0x2c0 && c.Code <= 0x2e7:
			return fmt.Sprintf("BTN_TRIGGER_HAPPY%d", c.Code-0x2bf)
		case c.Code >= 0x100 && c.Code <= 0x109:
			return fmt.Sprintf("BTN_%d", c.Code-0x100)
		default:
			return fmt.Sprintf("EV_KEY 0x%03X", c.Code)
		}
	case Abs:
		if c.Code >= HatX && c.Code <= 0x17 {
			return fmt.Sprintf("ABS_HAT%d%c", (c.Code-HatX)/2, 'X'+(c.Code-HatX)%2)
		}
		if name, ok := absNames[c.Code]; ok {
			return "ABS_" + name
		}
		return fmt.Sprintf("EV_ABS 0x%02X", c.Code)
	default:
		if name, ok := relNames[c.Code]; ok {
			return "REL_" + name
		}
		return fmt.Sprintf("EV_REL 0x%02X", c.Code)
	}
}

var buttonNames = map[uint16]string{
	TouchpadClick: "LEFT", 0x111: "RIGHT", 0x112: "MIDDLE", 0x145: "TOOL_FINGER",
	0x14a: "TOUCH", 0x14d: "TOOL_DOUBLETAP", 0x14e: "TOOL_TRIPLETAP",
	Trigger: "TRIGGER", Thumb: "THUMB", 0x122: "THUMB2", Top: "TOP",
	0x124: "TOP2", 0x125: "PINKIE", 0x126: "BASE", 0x127: "BASE2",
	0x128: "BASE3", 0x129: "BASE4", 0x12a: "BASE5", 0x12b: "BASE6", 0x12f: "DEAD",
	South: "SOUTH", East: "EAST", FaceC: "C", North: "NORTH", West: "WEST", FaceZ: "Z",
	TL: "TL", TR: "TR", TL2: "TL2", TR2: "TR2", Select: "SELECT", Start: "START",
	Mode: "MODE", ThumbL: "THUMBL", ThumbR: "THUMBR",
	DpadUp: "DPAD_UP", DpadDown: "DPAD_DOWN", DpadLeft: "DPAD_LEFT", DpadRight: "DPAD_RIGHT",
}

var absNames = map[uint16]string{
	X: "X", Y: "Y", Z: "Z", RX: "RX", RY: "RY", RZ: "RZ",
	SliderThrottle: "THROTTLE", Rudder: "RUDDER", Wheel: "WHEEL", Gas: "GAS", Brake: "BRAKE",
	0x18: "PRESSURE", 0x19: "DISTANCE", 0x1a: "TILT_X", 0x1b: "TILT_Y",
	0x1c: "TOOL_WIDTH", 0x20: "VOLUME", 0x21: "PROFILE", 0x28: "MISC",
	0x2f: "MT_SLOT", 0x30: "MT_TOUCH_MAJOR", 0x31: "MT_TOUCH_MINOR", 0x32: "MT_WIDTH_MAJOR",
	0x33: "MT_WIDTH_MINOR", 0x34: "MT_ORIENTATION", 0x35: "MT_POSITION_X", 0x36: "MT_POSITION_Y",
	0x37: "MT_TOOL_TYPE", 0x38: "MT_BLOB_ID", 0x39: "MT_TRACKING_ID", 0x3a: "MT_PRESSURE",
	0x3b: "MT_DISTANCE", 0x3c: "MT_TOOL_X", 0x3d: "MT_TOOL_Y",
}

var relNames = map[uint16]string{
	0: "X", 1: "Y", 2: "Z", 3: "RX", 4: "RY", 5: "RZ", 6: "HWHEEL",
	7: "DIAL", 8: "WHEEL", 9: "MISC", 0x0b: "WHEEL_HI_RES", 0x0c: "HWHEEL_HI_RES",
}

type Device struct {
	ID, Name, Node, Driver string
	AuxFor                 string
	Vendor, Product        uint16
	Kind                   Kind
	Family                 Family
	Err                    error
	Controls               []*Control

	fd      int
	dropped bool
	byCode  map[uint32]*Control
}

func (d *Device) Control(typ EventType, code uint16) *Control {
	return d.byCode[controlKey(typ, code)]
}

func (d *Device) Pressed(code uint16) bool {
	c := d.Control(Key, code)
	return c != nil && c.Value != 0
}

func (d *Device) Auxiliary() bool {
	return d.AuxFor != ""
}

// NewMockDevice constructs an in-memory Device with indexed controls for testing.
func NewMockDevice(name string, vendor, product uint16, kind Kind, family Family, controls []*Control) *Device {
	d := &Device{
		ID:       name,
		Name:     name,
		Node:     "/dev/input/event0",
		Vendor:   vendor,
		Product:  product,
		Kind:     kind,
		Family:   family,
		Controls: controls,
		fd:       -1,
		byCode:   make(map[uint32]*Control, len(controls)),
	}
	for _, c := range controls {
		d.byCode[controlKey(c.Type, c.Code)] = c
	}
	return d
}

func controlKey(typ EventType, code uint16) uint32 {
	return uint32(typ)<<16 | uint32(code)
}

func (d *Device) fileName() string {
	return d.Node[strings.LastIndex(d.Node, "/")+1:]
}

type Target struct {
	ID, Name string
	Kind     Kind
	Family   Family
	Devices  []*Device
}

func (t Target) Detail() string {
	kind := string(t.Kind)
	if t.Family != Generic {
		kind = fmt.Sprintf("%s %s", t.Family, strings.ToLower(kind))
	}
	nodes := make([]string, 0, len(t.Devices))
	for _, d := range t.Devices {
		nodes = append(nodes, d.fileName())
	}
	return fmt.Sprintf("%s  ·  %s", kind, strings.Join(nodes, " + "))
}

func (t Target) Counts() (buttons, axes int) {
	for _, d := range t.Devices {
		if d.Err != nil {
			continue
		}
		for _, c := range d.Controls {
			if c.Type == Key {
				buttons++
			} else {
				axes++
			}
		}
	}
	return
}

func targets(devices []*Device) []Target {
	var sticks, throttles []*Device
	list := make([]Target, 0, len(devices)+1)
	auxiliary := make(map[string][]*Device)
	for _, d := range devices {
		if d.Auxiliary() {
			auxiliary[d.AuxFor] = append(auxiliary[d.AuxFor], d)
		}
	}
	for _, d := range devices {
		if d.Auxiliary() {
			continue
		}
		members := append([]*Device{d}, auxiliary[d.ID]...)
		list = append(list, Target{d.ID, d.Name, d.Kind, d.Family, members})
		if d.Err != nil {
			continue
		}
		switch d.Kind {
		case Joystick:
			if d.Control(Abs, X) != nil && d.Control(Abs, Y) != nil {
				sticks = append(sticks, d)
			}
		case Throttle:
			throttles = append(throttles, d)
		}
	}
	if len(sticks) == 1 && len(throttles) == 1 {
		s, t := sticks[0], throttles[0]
		pair := Target{s.ID + "|" + t.ID, s.Name + " + " + t.Name, HOTAS, Generic, []*Device{s, t}}
		list = append([]Target{pair}, list...)
	}
	return list
}

type capabilities struct {
	axes, keys []uint16
	joystick   bool
}

func (c capabilities) hasAxis(code uint16) bool {
	for _, axis := range c.axes {
		if axis == code {
			return true
		}
	}
	return false
}

func (c capabilities) hasKey(first, last uint16) bool {
	for _, key := range c.keys {
		if key >= first && key <= last {
			return true
		}
	}
	return false
}

func containsAny(name string, parts ...string) bool {
	for _, part := range parts {
		if strings.Contains(name, part) {
			return true
		}
	}
	return false
}

// classify combines Linux capability conventions with names because flight hardware
// often reports generic buttons, and a HOTAS stick may also have its own slider.
func classify(name string, vendor, product uint16, c capabilities) (Kind, Family) {
	n := strings.ToLower(name)
	if containsAny(n, "motion sensor", "accelerometer", "gyroscope", " touchpad", " trackpad", "keyboard", " mouse", " imu", "consumer control") {
		return "", Generic
	}

	// Known flight hardware by USB VID/PID.
	switch {
	case vendor == 0x06a3 && (product == 0x0255 || product == 0x075c || product == 0x0762):
		return HOTAS, Generic
	case vendor == 0x044f && product == 0xb687:
		return Throttle, Generic
	case vendor == 0x231d && containsAny(n, "stecs", "space throttle"):
		return Throttle, Generic
	case vendor == 0x231d && (containsAny(n, "gunfighter", "mcg", "scg", "kosmosima", "kg12", "f-14", "f14", "gladiator")):
		return Joystick, Generic
	}

	stickAxes := c.hasAxis(X) && c.hasAxis(Y)
	flightButtons := c.hasKey(0x120, 0x12f)
	padButtons := c.hasKey(0x130, 0x13f) || c.hasKey(DpadUp, DpadRight)
	throttleAxis := c.hasAxis(SliderThrottle) || c.hasAxis(Gas)
	stickName := strings.HasSuffix(n, " stick") ||
		containsAny(n, "joystick", "flight stick", "flightstick", "flight control stick", "gladiator", "gunfighter", "t.16000m", "t16000m")
	throttleName := containsAny(n, "throttle", "twcs", " stecs", " cm3", "cadet-c base")
	hotasName := containsAny(n, "hotas", "hands on throttle", "hands-on throttle", "x52", "x-52", "throttle and stick", "throttle & stick")
	padName := containsAny(n, "gamepad", "game pad", "xinput", "x-input", "xbox", "x-box", "dualshock", "dualsense",
		"playstation", "ps3 controller", "ps4 controller", "ps5 controller",
		"joy-con", "joycon", "switch pro", "nintendo switch", "wireless controller")
	flightName := stickName || throttleName || hotasName || containsAny(n, "yoke", "rudder", "pedals", "flight controls")
	if !c.joystick && !flightButtons && !padButtons &&
		!((flightName || padName) && (len(c.axes) > 0 || len(c.keys) > 0)) &&
		!(throttleAxis && len(c.axes) > 0) {
		return "", Generic
	}

	switch {
	case strings.Contains(n, "yoke"):
		return FlightYoke, Generic
	case containsAny(n, "throttle and stick", "throttle & stick", "stick and throttle", "stick & throttle"):
		return HOTAS, Generic
	case throttleName && !stickName:
		return Throttle, Generic
	case stickName && !throttleName:
		return Joystick, Generic
	case hotasName || (stickName && throttleName):
		return HOTAS, Generic
	case containsAny(n, "rudder", "pedals"):
		return Joystick, Generic
	case !stickAxes && throttleAxis && !padButtons:
		return Throttle, Generic
	case flightButtons && !padButtons && !padName:
		return Joystick, Generic
	case padButtons || padName:
		switch {
		case vendor == 0x054c || containsAny(n, "dualshock", "dualsense", "playstation", "ps3 controller", "ps4 controller", "ps5 controller"):
			return Gamepad, PlayStation
		case vendor == 0x057e || containsAny(n, "joy-con", "joycon", "switch pro", "nintendo switch"):
			return Gamepad, Switch
		case vendor == 0x045e || containsAny(n, "xbox", "x-box", "xinput", "x-input"):
			return Gamepad, Xbox
		default:
			return Gamepad, Generic
		}
	default:
		return Joystick, Generic
	}
}
