package input

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	sysInput = "/sys/class/input"
	devInput = "/dev/input"
)

type Monitor struct {
	devices map[string]*Device
}

func (m *Monitor) Scan() ([]Target, error) {
	nodes, err := filepath.Glob(filepath.Join(sysInput, "event*"))
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(devInput); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if m.devices == nil {
		m.devices = make(map[string]*Device)
	}

	found := make(map[string]*Device)
	var devices []*Device
	type companion struct {
		id, node, name, base string
	}
	var companions []companion
	for _, node := range nodes {
		sysDevice := filepath.Join(node, "device")
		id, err := filepath.EvalSymlinks(sysDevice)
		if err != nil {
			continue
		}
		if d := m.devices[id]; d != nil && d.Err == nil && !d.Auxiliary() {
			found[id] = d
			devices = append(devices, d)
			continue
		}
		name := readString(filepath.Join(id, "name"))
		if base := auxiliaryBase(name); base != "" {
			companions = append(companions, companion{id, node, name, base})
			continue
		}
		d := discover(id, node, name)
		if d != nil {
			d = keepUnreadable(m.devices[id], d)
			found[id] = d
			devices = append(devices, d)
		}
	}
	primary := make(map[string][]*Device)
	for _, d := range devices {
		if d.Kind == Gamepad {
			key := filepath.Join(filepath.Dir(d.ID), strings.ToLower(d.Name))
			primary[key] = append(primary[key], d)
		}
	}
	for _, c := range companions {
		owners := primary[filepath.Join(filepath.Dir(c.id), c.base)]
		if len(owners) != 1 {
			continue
		}
		owner := owners[0]
		d := m.devices[c.id]
		if d == nil || d.Err != nil || d.AuxFor != owner.ID {
			aux := &Device{ID: c.id, Name: c.name, Node: eventPath(c.node), AuxFor: owner.ID, fd: -1}
			aux.connect()
			d = keepUnreadable(d, aux)
		}
		found[c.id] = d
		devices = append(devices, d)
	}
	for id, d := range m.devices {
		if found[id] != d {
			d.close()
		}
	}
	m.devices = found
	slices.SortFunc(devices, func(a, b *Device) int {
		return strings.Compare(strings.ToLower(a.Name)+"\x00"+a.Node, strings.ToLower(b.Name)+"\x00"+b.Node)
	})
	return targets(devices), nil
}

// Read drains nonblocking clients, with a per-device limit to keep GTK responsive.
func (m *Monitor) Read() bool {
	changed := false
	for _, d := range m.devices {
		if d.fd < 0 {
			continue
		}
		dirty, err := d.read()
		if err != nil {
			d.Err = err
			d.close()
			dirty = true
		}
		changed = changed || dirty
	}
	return changed
}

func (m *Monitor) Close() {
	for _, d := range m.devices {
		d.close()
	}
	m.devices = nil
}

func keepUnreadable(previous, device *Device) *Device {
	if previous != nil && previous.Err != nil && device.Err != nil &&
		previous.Err.Error() == device.Err.Error() && previous.Kind == device.Kind &&
		previous.Name == device.Name && previous.AuxFor == device.AuxFor {
		return previous
	}
	return device
}

func auxiliaryBase(name string) string {
	name = strings.ToLower(name)
	for _, suffix := range []string{" touchpad", " motion sensors", " motion sensor", " (imu)", " imu"} {
		if base, ok := strings.CutSuffix(name, suffix); ok {
			return base
		}
	}
	return ""
}

func eventPath(node string) string {
	return filepath.Join(devInput, filepath.Base(node))
}

func discover(id, node, name string) *Device {
	vendor, _ := strconv.ParseUint(readString(filepath.Join(id, "id/vendor")), 16, 16)
	product, _ := strconv.ParseUint(readString(filepath.Join(id, "id/product")), 16, 16)
	udev := readString(filepath.Join("/run/udev/data", "c"+readString(filepath.Join(node, "dev"))))
	joyNodes, _ := filepath.Glob(filepath.Join(id, "js*"))
	caps := capabilities{
		axes:     sysBits(filepath.Join(id, "capabilities/abs")),
		keys:     sysBits(filepath.Join(id, "capabilities/key")),
		joystick: len(joyNodes) != 0 || strings.Contains("\n"+udev+"\n", "\nE:ID_INPUT_JOYSTICK=1\n"),
	}
	kind, family := classify(name, uint16(vendor), uint16(product), caps)
	if kind == "" {
		return nil
	}
	path := eventPath(node)
	if name == "" {
		name = filepath.Base(path)
	}
	d := &Device{
		ID: id, Name: name, Node: path, Driver: driverName(id),
		Vendor: uint16(vendor), Product: uint16(product),
		Kind: kind, Family: family, fd: -1,
	}
	d.connect()
	return d
}

func (d *Device) connect() {
	d.Err = d.open()
	if d.Err != nil {
		d.close()
	}
}

func driverName(path string) string {
	for path != "/sys/devices" && path != "/" {
		if link, err := os.Readlink(filepath.Join(path, "driver")); err == nil {
			return filepath.Base(link)
		}
		path = filepath.Dir(path)
	}
	return ""
}

func readString(path string) string {
	data, _ := os.ReadFile(path)
	return strings.ToValidUTF8(strings.TrimSpace(string(data)), "�")
}

func sysBits(path string) []uint16 {
	words := strings.Fields(readString(path))
	var codes []uint16
	for i := len(words) - 1; i >= 0; i-- {
		word, err := strconv.ParseUint(words[i], 16, strconv.IntSize)
		if err != nil {
			continue
		}
		base := (len(words) - 1 - i) * strconv.IntSize
		for bit := range strconv.IntSize {
			if word&(uint64(1)<<bit) != 0 {
				codes = append(codes, uint16(base+bit))
			}
		}
	}
	return codes
}

// The evdev ioctl numbers use Linux's asm-generic layout, except on PowerPC
// and MIPS, which have three direction bits and thirteen size bits.
func readIOCTL(number, size uintptr) uintptr {
	dirShift := 30
	switch runtime.GOARCH {
	case "ppc64", "ppc64le", "mips", "mipsle", "mips64", "mips64le":
		dirShift = 29
	}
	return 2<<dirShift | size<<16 | 'E'<<8 | number
}

func ioctlRead(fd int, number, size uintptr, data unsafe.Pointer) error {
	_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), readIOCTL(number, size), uintptr(data))
	if errno != 0 {
		return errno
	}
	return nil
}

type absInfo struct {
	Value, Min, Max, Fuzz, Flat, Resolution int32
}

func (d *Device) open() error {
	fd, err := unix.Open(d.Node, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	d.fd = fd
	// The kernel may have reused an event number since the sysfs scan.
	if id, err := filepath.EvalSymlinks(filepath.Join(sysInput, d.fileName(), "device")); err != nil || d.ID != id {
		return unix.ENODEV
	}

	d.Controls = nil
	d.byCode = make(map[uint32]*Control)
	for _, group := range []struct {
		typ   EventType
		bytes int
	}{{Key, 96}, {Abs, 8}, {Rel, 2}} {
		mask, err := d.readMask(0x20+uintptr(group.typ), group.bytes) // EVIOCGBIT
		if err != nil {
			return err
		}
		for code := range len(mask) * 8 {
			if !bitSet(mask, uint16(code)) {
				continue
			}
			c := &Control{Type: group.typ, Code: uint16(code)}
			d.Controls = append(d.Controls, c)
			d.byCode[controlKey(c.Type, c.Code)] = c
		}
	}
	return d.syncState()
}

func (d *Device) readMask(number uintptr, size int) ([]byte, error) {
	// evdev copies native unsigned-long words for bitmap ioctls.
	wordBytes := strconv.IntSize / 8
	size = (size + wordBytes - 1) &^ (wordBytes - 1)
	mask := make([]byte, size)
	return mask, ioctlRead(d.fd, number, uintptr(size), unsafe.Pointer(&mask[0]))
}

func bitSet(mask []byte, code uint16) bool {
	index := int(code / 8)
	if isBigEndian {
		wordBytes := strconv.IntSize / 8
		index ^= wordBytes - 1
	}
	return index < len(mask) && mask[index]&(1<<(code%8)) != 0
}

var isBigEndian = runtime.GOARCH == "s390x" || runtime.GOARCH == "ppc64" ||
	runtime.GOARCH == "mips" || runtime.GOARCH == "mips64"

func (d *Device) syncState() error {
	keys, err := d.readMask(0x18, 96) // EVIOCGKEY
	if err != nil {
		return err
	}
	for _, c := range d.Controls {
		switch c.Type {
		case Key:
			c.Value = 0
			if bitSet(keys, c.Code) {
				c.Value = 1
			}
			c.Seen = true
		case Abs:
			var info absInfo
			err := ioctlRead(d.fd, 0x40+uintptr(c.Code), unsafe.Sizeof(info), unsafe.Pointer(&info)) // EVIOCGABS
			if err != nil {
				return fmt.Errorf("%s: %w", c.Label(), err)
			}
			c.Value, c.Min, c.Max = info.Value, info.Min, info.Max
			c.Seen = true
		case Rel:
			c.Seen = false
		}
	}
	return nil
}

type event struct {
	Time  unix.Timeval
	Type  EventType
	Code  uint16
	Value int32
}

func (d *Device) read() (bool, error) {
	var batch [64]event
	eventSize := int(unsafe.Sizeof(batch[0]))
	buffer := unsafe.Slice((*byte)(unsafe.Pointer(&batch[0])), len(batch)*eventSize)
	dirty := false
	for range 8 {
		n, err := unix.Read(d.fd, buffer)
		if errors.Is(err, unix.EAGAIN) {
			break
		}
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			return dirty, err
		}
		if n == 0 {
			return dirty, unix.ENODEV
		}
		for _, e := range batch[:n/eventSize] {
			switch {
			case e.Type == 0 && e.Code == 3: // SYN_DROPPED
				d.dropped = true
			case d.dropped && e.Type == 0 && e.Code == 0: // SYN_REPORT
				if err := d.syncState(); err != nil {
					return dirty, err
				}
				d.dropped, dirty = false, true
			case !d.dropped:
				if c := d.Control(e.Type, e.Code); c != nil && (!c.Seen || c.Value != e.Value) {
					c.Value, c.Seen, dirty = e.Value, true, true
				}
			}
		}
	}
	return dirty, nil
}

func (d *Device) close() {
	if d.fd >= 0 {
		_ = unix.Close(d.fd)
		d.fd = -1
	}
}
