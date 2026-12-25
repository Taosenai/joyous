package main

import (
	"errors"
	"fmt"
	"image"
	"log"
	"math"
	"strconv"
	"strings"

	"github.com/bnema/puregotk/v4/adw"
	"github.com/bnema/puregotk/v4/gdk"
	"github.com/bnema/puregotk/v4/gdkpixbuf"
	"github.com/bnema/puregotk/v4/glib"
	"github.com/bnema/puregotk/v4/gobject"
	"github.com/bnema/puregotk/v4/graphene"
	"github.com/bnema/puregotk/v4/gtk"
	"github.com/bnema/puregotk/v4/pango"

	"joyous/internal/diagram"
	"joyous/internal/input"
)

type rawRow struct {
	control *input.Control
	value   *gtk.Label
	last    string
}

type axisMeter struct {
	control *input.Control
	bar     *gtk.ProgressBar
	delta   *gtk.Label
	last    float64
}

func buildEmpty() *adw.StatusPage {
	page := adw.NewStatusPage()
	page.SetIconName(str(gameIcon))
	page.SetTitle("Connect a controller")
	page.SetDescription(str("Plug in a gamepad, joystick, or throttle, or pair it over Bluetooth."))
	return page
}

func (t *tester) buildDiagram() {
	t.diagramContent = gtk.NewBox(gtk.OrientationVerticalValue, 16)
	t.flightSettings = gtk.NewBox(gtk.OrientationVerticalValue, 0)
	t.flightSettings.SetVisible(false)
	t.diagramContent.Append(&t.flightSettings.Widget)
	t.flightSettings.Unref()
	t.picture = newPicture("Controller diagram with live input")
	card := gtk.NewBox(gtk.OrientationVerticalValue, 0)
	card.AddCssClass("card")
	card.Append(&t.picture.Widget)
	t.picture.Unref()
	t.imageError = label("")
	t.imageError.SetWrap(true)
	margins(&t.imageError.Widget, 20, 20, 16)
	card.Append(&t.imageError.Widget)
	t.imageError.Unref()

	separator := gtk.NewSeparator(gtk.OrientationHorizontalValue)
	card.Append(&separator.Widget)
	separator.Unref()

	summary := gtk.NewBox(gtk.OrientationHorizontalValue, 16)
	summary.AddCssClass("joyous-summary")
	caption := label("Buttons held")
	summary.Append(&caption.Widget)
	caption.Unref()
	t.buttons = label("None")
	t.buttons.AddCssClass("value")
	t.buttons.SetXalign(1)
	t.buttons.SetHexpand(true)
	t.buttons.SetEllipsize(pango.EllipsizeEndValue)
	summary.Append(&t.buttons.Widget)
	t.buttons.Unref()
	card.Append(&summary.Widget)
	summary.Unref()
	t.diagramContent.Append(&card.Widget)
	card.Unref()

	t.otherAxes = gtk.NewBox(gtk.OrientationVerticalValue, 16)
	t.diagramContent.Append(&t.otherAxes.Widget)
	t.otherAxes.Unref()
	t.flightPanels = gtk.NewBox(gtk.OrientationHorizontalValue, 16)
	t.flightPanels.SetHomogeneous(true)
	t.flightPanels.SetVisible(false)
	t.diagramContent.Append(&t.flightPanels.Widget)
	t.flightPanels.Unref()
	t.addDiagramBreakpoint()
	t.addView(t.diagramContent, diagramPage, "Diagram", gameIcon)
	t.diagramContent.Unref()
}

func (t *tester) addDiagramBreakpoint() {
	breakpoint := adw.NewBreakpoint(adw.BreakpointConditionParse("max-width: 660px"))
	var orientation, homogeneous gobject.Value
	orientation.Init(gtk.OrientationGLibType())
	orientation.SetEnum(int(gtk.OrientationVerticalValue))
	breakpoint.AddSetter(&t.flightPanels.Object, "orientation", &orientation)
	orientation.Unset()
	homogeneous.Init(gobject.TypeBooleanVal)
	homogeneous.SetBoolean(false)
	breakpoint.AddSetter(&t.flightPanels.Object, "homogeneous", &homogeneous)
	homogeneous.Unset()
	changed := func(_ gobject.Object, _ *gobject.ParamSpec) { t.refresh() }
	t.flightPanels.ConnectNotifyWithDetail("orientation", &changed)
	t.window.AddBreakpoint(breakpoint)
}

func (t *tester) addView(content *gtk.Box, page, title, icon string) {
	inner := clamp(&content.Widget)
	margins(&inner.Widget, 18, 24, 22)
	scroll := gtk.NewScrolledWindow()
	scroll.SetPolicy(gtk.PolicyNeverValue, gtk.PolicyAutomaticValue)
	scroll.SetChild(&inner.Widget)
	inner.Unref()
	t.views.AddTitledWithIcon(&scroll.Widget, &page, title, icon).Unref()
	scroll.Unref()
}

func (t *tester) refresh() {
	if t.selected == nil || t.host.GetVisibleChildName() != "device" {
		return
	}
	if t.views.GetVisibleChildName() == rawPage {
		for i := range t.rawRows {
			row := &t.rawRows[i]
			value := strconv.FormatInt(int64(row.control.Value), 10)
			if row.control.Type == input.Rel && !row.control.Seen {
				value = "—"
			}
			if value == row.last {
				continue
			}
			row.value.SetLabel(value)
			row.last = value
			if row.control.Type == input.Key {
				if row.control.Value != 0 {
					row.value.AddCssClass("pressed")
				} else {
					row.value.RemoveCssClass("pressed")
				}
			}
		}
		return
	}

	t.refreshDiagram()

	var held []string
	for _, d := range t.selected.Devices {
		if d.Err != nil {
			continue
		}
		number := 0
		for _, c := range d.Controls {
			if c.Type != input.Key {
				continue
			}
			number++
			if c.Value == 0 || (d.Auxiliary() && c.Code != input.TouchpadClick) {
				continue
			}
			name := diagram.ButtonLabel(d, c)
			if t.selected.Kind != input.Gamepad {
				name = diagram.FlightButtonLabel(d, number, t.flightOpts)
			}
			if t.selected.Kind == input.HOTAS && len(t.selected.Devices) > 1 {
				name = string(d.Kind) + " " + name
			}
			held = append(held, name)
		}
	}
	message := "None"
	if len(held) > 0 {
		message = strings.Join(held, " · ")
	}
	if t.buttons.GetLabel() != message {
		t.buttons.SetLabel(message)
		t.buttons.SetTooltipText(&message)
	}
	t.refreshFlightIndicators()
	for i := range t.meters {
		meter := &t.meters[i]
		if meter.delta != nil {
			value := "—"
			if meter.control.Seen {
				value = strconv.FormatInt(int64(meter.control.Value), 10)
			}
			if meter.delta.GetLabel() != value {
				meter.delta.SetLabel(value)
			}
			continue
		}
		fraction := meter.control.Fraction()
		if fraction != meter.last {
			meter.bar.SetFraction(fraction)
			meter.last = fraction
		}
	}
}

func (t *tester) refreshDiagram() {
	if t.diagramFailed {
		return
	}
	narrow := t.flightPanels.GetOrientation() == gtk.OrientationVerticalValue
	height := 274
	if narrow {
		height = 174
	}
	var svg string
	width, frame := diagram.Width, diagram.Height
	if hasFlightSchematic(t.selected) {
		svg, width, frame = diagram.FlightSVG(t.selected, t.palette, t.levers[:], t.flightOpts, narrow)
		height = frame * 94 / 100
		if narrow {
			height = frame * 76 / 100
		}
	} else {
		svg = diagram.SVG(t.selected, t.palette, t.levers[:])
	}
	if t.pictureHeight != height {
		t.picture.SetSizeRequest(-1, height)
		t.pictureHeight = height
	}
	if svg != t.lastSVG {
		t.lastSVG = svg
		t.diagramCanvas = image.Pt(width, frame)
		t.diagramPixels = image.Point{}
	}
	t.renderDiagram()
}

func (t *tester) renderDiagram() {
	if t.diagramFailed || t.lastSVG == "" || t.host.GetVisibleChildName() != "device" || t.views.GetVisibleChildName() != diagramPage {
		return
	}
	width, height := t.picture.GetWidth(), t.picture.GetHeight()
	if width <= 0 || height <= 0 {
		return
	}
	canvas := t.diagramCanvas
	fit := min(float64(width)/float64(canvas.X), float64(height)/float64(canvas.Y))
	scale := float64(t.picture.GetScaleFactor())
	if gtk.GetMinorVersion() >= 12 {
		if surface := t.window.GetSurface(); surface != nil {
			scale = surface.GetScale()
			surface.Unref()
		}
	}
	pixels := image.Pt(int(math.Ceil(float64(canvas.X)*fit*scale)), int(math.Ceil(float64(canvas.Y)*fit*scale)))
	if pixels == t.diagramPixels {
		return
	}
	err := setSVG(t.picture, t.lastSVG, canvas, pixels)
	t.diagramPixels = pixels
	t.picture.SetVisible(err == nil)
	t.imageError.SetVisible(err != nil)
	if err != nil {
		t.diagramFailed = true
		t.imageError.SetLabel("Controller diagrams need the GdkPixbuf SVG loader. Raw Inputs is still available.")
		log.Printf("controller diagram: %s", err)
	}
}

func (t *tester) rebuildRows() {
	clear(t.rawContent)
	clear(t.otherAxes)
	clear(t.flightPanels)
	clear(t.flightSettings)
	t.rawRows = nil
	t.meters = nil
	t.flightState = nil
	t.levers = [2]*input.Control{}
	t.flightOpts = diagram.FlightOptions{}
	flight := t.selected.Kind != input.Gamepad
	t.flightSettings.SetVisible(false)
	var settingsGroup *adw.PreferencesGroup
	hasSettings := false
	ensureGroup := func() *adw.PreferencesGroup {
		if settingsGroup == nil {
			settingsGroup = adw.NewPreferencesGroup()
		}
		return settingsGroup
	}
	if gf := diagram.GunfighterDevice(t.selected); gf != nil {
		t.addGripSelector(ensureGroup(), gf)
		hasSettings = true
	}
	if stecs := diagram.STECSDevice(t.selected); stecs != nil {
		t.addSTECSSelector(ensureGroup(), stecs)
		hasSettings = true
	}
	if throttle, integrated := diagram.ThrottleDevice(t.selected); throttle != nil {
		if t.addLeverSelectors(ensureGroup(), throttle, integrated) {
			hasSettings = true
		}
	}
	if settingsGroup != nil {
		if hasSettings {
			t.flightSettings.Append(&settingsGroup.Widget)
			t.flightSettings.SetVisible(true)
		}
		settingsGroup.Unref()
	}
	paired := flight && len(t.selected.Devices) > 1
	t.flightPanels.SetVisible(paired)
	for _, d := range t.selected.Devices {
		if len(t.selected.Devices) > 1 {
			name := label(d.Name)
			name.AddCssClass("title-3")
			name.SetXalign(0)
			name.SetWrap(true)
			t.rawContent.Append(&name.Widget)
			name.Unref()
		}
		if d.Err != nil {
			details := label(fmt.Sprintf("%s · %s", d.Node, d.Err))
			details.SetXalign(0)
			details.SetWrap(true)
			details.AddCssClass("dim-label")
			t.rawContent.Append(&details.Widget)
			details.Unref()
			continue
		}
		t.addRawTable(d, "Axes", false)
		t.addRawTable(d, "Buttons", true)
		if !d.Auxiliary() {
			if flight {
				parent := t.otherAxes
				if paired {
					parent = flightPanel(t.flightPanels, d)
				}
				t.addFlightInputs(parent, d)
			} else {
				t.addMeters(t.otherAxes, "Other axes", diagram.AdditionalAxes(t.selected, d), false)
			}
		}
	}
}

func (t *tester) addRawTable(d *input.Device, title string, keys bool) {
	var controls []*input.Control
	for _, c := range d.Controls {
		if (c.Type == input.Key) == keys {
			controls = append(controls, c)
		}
	}
	if len(controls) == 0 {
		return
	}
	group := section(t.rawContent, title)
	table := gtk.NewGrid()
	table.SetColumnSpacing(16)
	table.AddCssClass("card")
	table.AddCssClass("joyous-table")

	headers := []string{"Control", "Reported range", "Raw value"}
	if keys {
		headers = []string{"Control", "Raw value"}
	}
	for col, header := range headers {
		cell := tableCell(table, col, 0, header, col == 0)
		cell.AddCssClass("heading")
	}
	for i, c := range controls {
		separator := gtk.NewSeparator(gtk.OrientationHorizontalValue)
		row := i*2 + 1
		table.Attach(&separator.Widget, 0, row, len(headers), 1)
		separator.Unref()
		name := tableCell(table, 0, row+1, c.Label(), true)
		name.AddCssClass("monospace")

		if !keys {
			reported := "—"
			if c.Type == input.Abs {
				reported = fmt.Sprintf("%d to %d", c.Min, c.Max)
			}
			rangeCell := tableCell(table, 1, row+1, reported, false)
			rangeCell.AddCssClass("dim-label")
		}
		value := tableCell(table, len(headers)-1, row+1, "", false)
		value.SetSelectable(true)
		value.AddCssClass("monospace")
		value.AddCssClass("raw-value")
		t.rawRows = append(t.rawRows, rawRow{control: c, value: value})
	}
	group.Append(&table.Widget)
	table.Unref()
}

func (t *tester) addMeters(parent *gtk.Box, title string, controls []*input.Control, relative bool) {
	var group *adw.PreferencesGroup
	for _, c := range controls {
		if c.Type != input.Abs && !(relative && c.Type == input.Rel) {
			continue
		}
		if group == nil {
			group = adw.NewPreferencesGroup()
			group.SetTitle(title)
			parent.Append(&group.Widget)
			group.Unref()
		}
		row := adw.NewActionRow()
		row.SetTitle(c.Label())
		meter := axisMeter{control: c, last: -1}
		if c.Type == input.Abs {
			bar := gtk.NewProgressBar()
			bar.SetValign(gtk.AlignCenterValue)
			bar.SetSizeRequest(104, -1)
			row.AddSuffix(&bar.Widget)
			bar.Unref()
			meter.bar = bar
		} else {
			row.SetSubtitle("Last delta")
			delta := label("—")
			delta.AddCssClass("monospace")
			row.AddSuffix(&delta.Widget)
			delta.Unref()
			meter.delta = delta
		}
		group.Add(&row.Widget)
		row.Unref()
		t.meters = append(t.meters, meter)
	}
}

func setSVG(picture *gtk.Picture, svg string, canvas, pixels image.Point) error {
	loader, err := gdkpixbuf.NewPixbufLoaderWithType("svg")
	if err != nil {
		return svgError(err)
	}
	defer loader.Unref()
	loader.SetSize(pixels.X, pixels.Y)
	data := []byte(svg)
	_, writeErr := loader.Write(data, uint(len(data)))
	_, closeErr := loader.Close()
	if writeErr != nil {
		err = svgError(writeErr)
		if closeErr != nil {
			_ = svgError(closeErr)
		}
		return err
	}
	if closeErr != nil {
		return svgError(closeErr)
	}
	pix := loader.GetPixbuf()
	if pix == nil {
		return errors.New("SVG decoder produced no image")
	}
	defer pix.Unref()
	texture := gdk.NewTextureForPixbuf(pix)
	if texture == nil {
		return errors.New("could not create a texture for the SVG")
	}
	defer texture.Unref()

	// Keep the picture's natural size in logical units as the texture changes resolution.
	size := graphene.Size{Width: float32(canvas.X), Height: float32(canvas.Y)}
	bounds := graphene.RectAlloc()
	defer bounds.Free()
	bounds.Init(0, 0, size.Width, size.Height)
	snapshot := gtk.NewSnapshot()
	snapshot.AppendTexture(texture, bounds)
	paintable := snapshot.FreeToPaintable(&size)
	picture.SetPaintable(paintable)
	(&gobject.Object{Ptr: paintable.GoPointer()}).Unref()
	return nil
}

func svgError(err error) error {
	if gerr, ok := err.(*glib.Error); ok {
		if gerr == nil {
			return errors.New("SVG decoder failed")
		}
		message := gerr.Error()
		gerr.Free()
		return errors.New(message)
	}
	return err
}

func newPicture(description string) *gtk.Picture {
	picture := gtk.NewPicture()
	picture.SetCanShrink(true)
	picture.SetSizeRequest(-1, 274)
	picture.SetContentFit(gtk.ContentFitContainValue)
	picture.SetAlternativeText(&description)
	return picture
}

func section(parent *gtk.Box, title string) *gtk.Box {
	group := gtk.NewBox(gtk.OrientationVerticalValue, 8)
	heading := label(title)
	heading.AddCssClass("heading")
	heading.SetXalign(0)
	group.Append(&heading.Widget)
	heading.Unref()
	parent.Append(&group.Widget)
	group.Unref()
	return group
}

func tableCell(table *gtk.Grid, col, row int, text string, grow bool) *gtk.Label {
	cell := label(text)
	cell.SetHexpand(grow)
	cell.SetXalign(1)
	if grow {
		cell.SetXalign(0)
		cell.SetEllipsize(pango.EllipsizeEndValue)
	}
	margins(&cell.Widget, 8, 8, 12)
	table.Attach(&cell.Widget, col, row, 1, 1)
	cell.Unref()
	return cell
}

func clamp(child *gtk.Widget) *adw.Clamp {
	widget := adw.NewClamp()
	widget.SetMaximumSize(1000)
	widget.SetTighteningThreshold(850)
	widget.SetChild(child)
	return widget
}

func margins(widget *gtk.Widget, top, bottom, sides int) {
	widget.SetMarginTop(top)
	widget.SetMarginBottom(bottom)
	widget.SetMarginStart(sides)
	widget.SetMarginEnd(sides)
}

func clear(box *gtk.Box) {
	for child := box.GetFirstChild(); child != nil; child = box.GetFirstChild() {
		box.Remove(child)
		child.Unref()
	}
}

func label(text string) *gtk.Label {
	return gtk.NewLabel(&text)
}

func str(s string) *string {
	return &s
}
