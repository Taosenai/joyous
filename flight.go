package main

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/bnema/puregotk/v4/adw"
	"github.com/bnema/puregotk/v4/gobject"
	"github.com/bnema/puregotk/v4/gtk"

	"joyous/internal/diagram"
	"joyous/internal/input"
)

type flightIndicator struct {
	widget *gtk.Label
	on     func() bool
	active bool
}

func (t *tester) refreshFlightIndicators() {
	for i := range t.flightState {
		indicator := &t.flightState[i]
		active := indicator.on()
		if active == indicator.active {
			continue
		}
		indicator.active = active
		if active {
			indicator.widget.AddCssClass("active")
		} else {
			indicator.widget.RemoveCssClass("active")
		}
	}
}

func flightPanel(parent *gtk.Box, d *input.Device) *gtk.Box {
	panel := gtk.NewBox(gtk.OrientationVerticalValue, 14)
	panel.SetValign(gtk.AlignStartValue)
	heading := label(string(d.Kind) + " · " + d.Name)
	heading.SetXalign(0)
	heading.SetWrap(true)
	heading.AddCssClass("title-4")
	panel.Append(&heading.Widget)
	heading.Unref()
	parent.Append(&panel.Widget)
	panel.Unref()
	return panel
}

func (t *tester) addFlightInputs(parent *gtk.Box, d *input.Device) {
	var keys, axes []*input.Control
	for _, c := range d.Controls {
		if c.Type == input.Key {
			keys = append(keys, c)
		} else if c.Type == input.Rel || c.Code < input.HatX || c.Code > input.HatX+7 {
			axes = append(axes, c)
		}
	}
	if len(keys) != 0 {
		group := section(parent, "Buttons")
		grid := gtk.NewFlowBox()
		grid.SetSelectionMode(gtk.SelectionNoneValue)
		grid.SetActivateOnSingleClick(false)
		grid.SetHomogeneous(true)
		grid.SetMinChildrenPerLine(3)
		grid.SetMaxChildrenPerLine(16)
		grid.SetColumnSpacing(5)
		grid.SetRowSpacing(5)
		grid.AddCssClass("flight-flow")
		for i, key := range keys {
			index := strconv.Itoa(i + 1)
			hint := fmt.Sprintf("%s · %s", diagram.FlightButtonLabel(d, i+1, t.flightOpts), key.Label())
			chip := t.flightChip(index, hint, func() bool { return key.Value != 0 })
			cell := gtk.NewFlowBoxChild()
			cell.SetFocusable(false)
			cell.SetChild(&chip.Widget)
			chip.Unref()
			grid.Append(&cell.Widget)
			cell.Unref()
		}
		group.Append(&grid.Widget)
		grid.Unref()
	}
	t.addFlightHats(parent, d)
	t.addMeters(parent, "Axes", axes, true)
}

func (t *tester) addFlightHats(parent *gtk.Box, d *input.Device) {
	var group *adw.PreferencesGroup
	for i := range 4 {
		code := input.HatX + uint16(2*i)
		x, y := d.Control(input.Abs, code), d.Control(input.Abs, code+1)
		if x == nil && y == nil {
			continue
		}
		if group == nil {
			group = adw.NewPreferencesGroup()
			group.SetTitle("Hat switches")
			parent.Append(&group.Widget)
			group.Unref()
		}
		row := adw.NewActionRow()
		row.SetTitle(fmt.Sprintf("Hat %d", i+1))
		directions := gtk.NewBox(gtk.OrientationHorizontalValue, 5)
		directions.SetValign(gtk.AlignCenterValue)
		for _, direction := range []struct {
			axis         *input.Control
			symbol, name string
			sign         int32
		}{{x, "←", "Left", -1}, {y, "↑", "Up", -1}, {y, "↓", "Down", 1}, {x, "→", "Right", 1}} {
			if direction.axis == nil {
				continue
			}
			chip := t.flightChip(direction.symbol, direction.name, func() bool {
				return float64(direction.sign)*direction.axis.Centered() > .5
			})
			directions.Append(&chip.Widget)
			chip.Unref()
		}
		row.AddSuffix(&directions.Widget)
		directions.Unref()
		group.Add(&row.Widget)
		row.Unref()
	}
}

func (t *tester) flightChip(text, hint string, on func() bool) *gtk.Label {
	chip := label(text)
	chip.AddCssClass("flight-indicator")
	chip.SetTooltipText(&hint)
	t.flightState = append(t.flightState, flightIndicator{widget: chip, on: on})
	return chip
}

func (t *tester) addLeverSelectors(group *adw.PreferencesGroup, device *input.Device, integrated bool) bool {
	var axes []*input.Control
	names := []string{"None"}
	for _, c := range device.Controls {
		if c.Type == input.Abs && (c.Code < input.HatX || c.Code > input.HatX+7) {
			axes = append(axes, c)
			names = append(names, c.Label())
		}
	}
	if len(axes) == 0 {
		return false
	}
	if saved, ok := t.leverChoices[t.selected.ID]; ok {
		for i, code := range saved {
			if code >= 0 {
				t.levers[i] = device.Control(input.Abs, uint16(code))
			}
		}
	} else {
		copy(t.levers[:], diagram.DefaultLevers(device, integrated))
	}

	settings := adw.NewExpanderRow()
	settings.SetTitle("Throttle levers")
	group.Add(&settings.Widget)
	settings.Unref()
	model := gtk.NewStringList(names)
	defer model.Unref()
	var pickers [2]*adw.ComboRow
	target := t.selected
	for i := range pickers {
		picker := adw.NewComboRow()
		pickers[i] = picker
		picker.SetTitle(fmt.Sprintf("Lever %d", i+1))
		picker.SetModel(model)
		picker.SetSelected(uint(slices.Index(axes, t.levers[i]) + 1))
		if len(axes) == 1 && i == 1 {
			picker.SetSensitive(false)
		}
		settings.AddRow(&picker.Widget)
		picker.Unref()
		changed := func(_ gobject.Object, _ *gobject.ParamSpec) {
			if t.selected != target {
				return
			}
			position := picker.GetSelected()
			t.levers[i] = nil
			if position > 0 && position <= uint(len(axes)) {
				axis := axes[position-1]
				t.levers[i] = axis
				if t.levers[1-i] == axis {
					pickers[1-i].SetSelected(0)
				}
			}
			if t.leverChoices == nil {
				t.leverChoices = make(map[string][2]int)
			}
			saved := [2]int{-1, -1}
			for j, lever := range t.levers {
				if lever != nil {
					saved[j] = int(lever.Code)
				}
			}
			t.leverChoices[target.ID] = saved
			t.refreshDiagram()
		}
		picker.ConnectNotifyWithDetail("selected", &changed)
	}
	return true
}

func (t *tester) addGripSelector(group *adw.PreferencesGroup, device *input.Device) {
	options := diagram.GunfighterGrips()
	detected := diagram.DetectGunfighterGrip(device)
	names := make([]string, len(options))
	for i, opt := range options {
		if opt.ID == diagram.GripAuto {
			names[i] = fmt.Sprintf("Auto (%s)", gripOptionLabel(options, detected))
		} else {
			names[i] = opt.Label
		}
	}
	if saved, ok := t.gripChoices[t.selected.ID]; ok {
		t.flightOpts.GunfighterGrip = saved
	}

	picker := adw.NewComboRow()
	picker.SetTitle("Gunfighter grip")
	model := gtk.NewStringList(names)
	picker.SetModel(model)
	model.Unref()
	selectedIdx := 0
	for i, opt := range options {
		if opt.ID == t.flightOpts.GunfighterGrip {
			selectedIdx = i
			break
		}
	}
	picker.SetSelected(uint(selectedIdx))
	group.Add(&picker.Widget)
	picker.Unref()

	target := t.selected
	changed := func(_ gobject.Object, _ *gobject.ParamSpec) {
		if t.selected != target {
			return
		}
		pos := int(picker.GetSelected())
		if pos >= 0 && pos < len(options) {
			t.flightOpts.GunfighterGrip = options[pos].ID
			if t.gripChoices == nil {
				t.gripChoices = make(map[string]diagram.GunfighterGrip)
			}
			t.gripChoices[target.ID] = t.flightOpts.GunfighterGrip
			t.refreshDiagram()
		}
	}
	picker.ConnectNotifyWithDetail("selected", &changed)
}

func (t *tester) addSTECSSelector(group *adw.PreferencesGroup, device *input.Device) {
	options := diagram.STECSVariants()
	detected := diagram.DetectSTECSVariant(device)
	names := make([]string, len(options))
	for i, opt := range options {
		if opt.ID == diagram.STECSAuto {
			names[i] = fmt.Sprintf("Auto (%s)", stecsOptionLabel(options, detected))
		} else {
			names[i] = opt.Label
		}
	}
	if saved, ok := t.stecsChoices[t.selected.ID]; ok {
		t.flightOpts.STECSVariant = saved
	}

	picker := adw.NewComboRow()
	picker.SetTitle("STECS variant")
	model := gtk.NewStringList(names)
	picker.SetModel(model)
	model.Unref()
	selectedIdx := 0
	for i, opt := range options {
		if opt.ID == t.flightOpts.STECSVariant {
			selectedIdx = i
			break
		}
	}
	picker.SetSelected(uint(selectedIdx))
	group.Add(&picker.Widget)
	picker.Unref()

	target := t.selected
	changed := func(_ gobject.Object, _ *gobject.ParamSpec) {
		if t.selected != target {
			return
		}
		pos := int(picker.GetSelected())
		if pos >= 0 && pos < len(options) {
			t.flightOpts.STECSVariant = options[pos].ID
			if t.stecsChoices == nil {
				t.stecsChoices = make(map[string]diagram.STECSVariant)
			}
			t.stecsChoices[target.ID] = t.flightOpts.STECSVariant
			t.refreshDiagram()
		}
	}
	picker.ConnectNotifyWithDetail("selected", &changed)
}

func stecsOptionLabel(options []diagram.STECSOption, id diagram.STECSVariant) string {
	for _, opt := range options {
		if opt.ID == id {
			return opt.Label
		}
	}
	return string(id)
}

func gripOptionLabel(options []diagram.GripOption, id diagram.GunfighterGrip) string {
	for _, opt := range options {
		if opt.ID == id {
			return opt.Label
		}
	}
	return string(id)
}

func hasFlightSchematic(target *input.Target) bool {
	return target.Kind == input.Joystick || target.Kind == input.Throttle || target.Kind == input.HOTAS
}
