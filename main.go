package main

import (
	_ "embed"
	"errors"
	"fmt"
	"image"
	"os"
	"runtime"
	"slices"
	"strconv"

	"github.com/bnema/puregotk/v4/adw"
	"github.com/bnema/puregotk/v4/gdk"
	"github.com/bnema/puregotk/v4/gio"
	"github.com/bnema/puregotk/v4/glib"
	"github.com/bnema/puregotk/v4/gobject"
	"github.com/bnema/puregotk/v4/gtk"
	"github.com/bnema/puregotk/v4/pango"

	"joyous/internal/diagram"
	"joyous/internal/input"
)

//go:embed style.css
var style string

const (
	appID       = "io.github.joyous.Joyous"
	gameIcon    = "applications-games-symbolic"
	diagramPage = "diagram"
	rawPage     = "raw"
)

func main() {
	runtime.LockOSThread()
	glib.SetApplicationName("Joyous")
	id := appID
	app := adw.NewApplication(&id, gio.GApplicationDefaultFlagsValue)
	var view *tester

	activate := func(_ gio.Application) {
		if view == nil {
			view = newTester(app)
		}
		view.window.Present()
	}
	shutdown := func(_ gio.Application) {
		if view != nil {
			view.close()
		}
	}
	app.ConnectActivate(&activate)
	app.ConnectShutdown(&shutdown)
	os.Exit(app.Run(len(os.Args), os.Args))
}

type tester struct {
	window       *adw.ApplicationWindow
	monitor      input.Monitor
	targets      []input.Target
	selected     *input.Target
	scanID       uint
	updateID     uint
	scanError    string
	styleManager *adw.StyleManager
	styleSignals []uint
	themeIdle    uint
	palette      diagram.Palette

	host           *gtk.Stack
	views          *adw.ViewStack
	switcher       *adw.ViewSwitcher
	deviceBox      *adw.Clamp
	picker         *adw.ComboRow
	setting        bool
	status         *adw.StatusPage
	picture        *gtk.Picture
	imageError     *gtk.Label
	lastSVG        string
	diagramCanvas  image.Point
	diagramPixels  image.Point
	diagramFailed  bool
	buttons        *gtk.Label
	diagramContent *gtk.Box
	otherAxes      *gtk.Box
	flightPanels   *gtk.Box
	flightSettings *gtk.Box
	rawContent     *gtk.Box
	rawRows        []rawRow
	meters         []axisMeter
	levers         [2]*input.Control
	leverChoices   map[string][2]int
	flightOpts     diagram.FlightOptions
	gripChoices    map[string]diagram.GunfighterGrip
	stecsChoices   map[string]diagram.STECSVariant
	pictureHeight  int
	flightState    []flightIndicator
}

func newTester(app *adw.Application) *tester {
	css := gtk.NewCssProvider()
	css.LoadFromData(style, len(style))
	gtk.StyleContextAddProviderForDisplay(gdk.DisplayGetDefault(), css, 600)
	css.Unref()

	t := &tester{window: adw.NewApplicationWindow(&app.Application)}
	t.window.SetTitle(str("Joyous"))
	t.window.SetIconName(str(appID))
	t.window.SetDefaultSize(900, 704)
	t.window.SetSizeRequest(380, 420)

	toolbar := adw.NewToolbarView()
	header := adw.NewHeaderBar()
	t.window.SetContent(&toolbar.Widget)
	toolbar.AddTopBar(&header.Widget)
	name := label("Joyous")
	name.AddCssClass("joyous-title")
	header.PackStart(&name.Widget)
	name.Unref()

	t.views = adw.NewViewStack()
	t.switcher = adw.NewViewSwitcher()
	t.switcher.SetPolicy(adw.ViewSwitcherPolicyWideValue)
	t.switcher.SetStack(t.views)
	header.SetTitleWidget(&t.switcher.Widget)
	t.switcher.Unref()
	header.Unref()

	content := gtk.NewBox(gtk.OrientationVerticalValue, 0)
	toolbar.SetContent(&content.Widget)
	toolbar.Unref()
	t.buildPicker(content)

	t.host = gtk.NewStack()
	t.host.SetVexpand(true)
	content.Append(&t.host.Widget)
	content.Unref()

	empty := buildEmpty()
	t.host.AddNamed(&empty.Widget, str("empty")).Unref()
	empty.Unref()
	t.status = adw.NewStatusPage()
	t.status.SetIconName(str("dialog-warning-symbolic"))
	t.host.AddNamed(&t.status.Widget, str("error")).Unref()
	t.status.Unref()
	t.host.AddNamed(&t.views.Widget, str("device")).Unref()
	t.host.Unref()

	t.buildDiagram()
	t.rawContent = gtk.NewBox(gtk.OrientationVerticalValue, 24)
	t.addView(t.rawContent, rawPage, "Raw Inputs", "view-list-bullet-symbolic")
	t.rawContent.Unref()
	t.views.Unref()
	pageChanged := func(_ gobject.Object, _ *gobject.ParamSpec) {
		t.refresh()
	}
	t.views.ConnectNotifyWithDetail("visible-child-name", &pageChanged)
	t.watchAppearance()
	t.syncSelection()
	t.scan()

	scan := glib.SourceFunc(func(_ uintptr) bool {
		t.scan()
		return true
	})
	t.scanID = glib.TimeoutAdd(850, &scan, 0)
	update := glib.SourceFunc(func(_ uintptr) bool {
		if t.monitor.Read() {
			for _, d := range t.selectedDevices() {
				if d.Err != nil && !d.Auxiliary() {
					t.syncSelection()
					t.scan()
					return true
				}
			}
			t.refresh()
		} else {
			t.renderDiagram()
		}
		return true
	})
	t.updateID = glib.TimeoutAdd(32, &update, 0)
	return t
}

func (t *tester) close() {
	glib.SourceRemove(t.scanID)
	glib.SourceRemove(t.updateID)
	if t.themeIdle != 0 {
		glib.SourceRemove(t.themeIdle)
	}
	for _, signal := range t.styleSignals {
		gobject.SignalHandlerDisconnect(&t.styleManager.Object, signal)
	}
	t.styleManager.Unref()
	t.monitor.Close()
}

func (t *tester) buildPicker(content *gtk.Box) {
	t.picker = adw.NewComboRow()
	t.picker.SetTitle("Controller")
	t.picker.SetTitleLines(1)
	t.picker.SetSubtitleLines(1)
	// Keep the standard popup rows and give the selected name more room.
	if list := t.picker.GetFactory(); list != nil {
		t.picker.SetListFactory(list)
		list.Unref()
	}
	factory := gtk.NewSignalListItemFactory()
	setup := func(_ gtk.SignalListItemFactory, ptr uintptr) {
		item := gtk.ListItemNewFromInternalPtr(ptr)
		name := label("")
		name.SetMaxWidthChars(58)
		name.SetEllipsize(pango.EllipsizeEndValue)
		item.SetChild(&name.Widget)
		name.Unref()
	}
	bind := func(_ gtk.SignalListItemFactory, ptr uintptr) {
		item := gtk.ListItemNewFromInternalPtr(ptr)
		object, child := item.GetItem(), item.GetChild()
		name := gtk.StringObjectNewFromInternalPtr(object.GoPointer()).GetString()
		gtk.LabelNewFromInternalPtr(child.GoPointer()).SetLabel(name)
		child.SetTooltipText(&name)
		child.Unref()
		object.Unref()
	}
	factory.ConnectSetup(&setup)
	factory.ConnectBind(&bind)
	t.picker.SetFactory(&factory.ListItemFactory)
	factory.Unref()

	icon := gtk.NewImageFromIconName(str(gameIcon))
	icon.AddCssClass("joyous-device-icon")
	t.picker.AddPrefix(&icon.Widget)
	icon.Unref()

	box := gtk.NewListBox()
	box.SetSelectionMode(gtk.SelectionNoneValue)
	box.AddCssClass("boxed-list")
	box.Append(&t.picker.Widget)
	t.picker.Unref()
	t.deviceBox = clamp(&box.Widget)
	box.Unref()
	margins(&t.deviceBox.Widget, 20, 0, 22)
	content.Append(&t.deviceBox.Widget)
	t.deviceBox.Unref()

	changed := func(_ gobject.Object, _ *gobject.ParamSpec) {
		if !t.setting {
			t.syncSelection()
		}
	}
	t.picker.ConnectNotifyWithDetail("selected", &changed)
}

func (t *tester) scan() {
	list, err := t.monitor.Scan()
	if err != nil {
		if t.scanError != err.Error() {
			t.scanError = err.Error()
			t.syncSelection()
		}
		return
	}
	hadError := t.scanError != ""
	t.scanError = ""
	if !hadError && slices.EqualFunc(t.targets, list, func(a, b input.Target) bool {
		return a.ID == b.ID && slices.Equal(a.Devices, b.Devices)
	}) {
		return
	}

	current := ""
	if t.selected != nil {
		current = t.selected.ID
	}
	t.targets = list
	pos := slices.IndexFunc(list, func(a input.Target) bool { return a.ID == current })
	if pos == -1 {
		pos = slices.IndexFunc(list, func(a input.Target) bool { return a.Devices[0].Err == nil })
	}
	names := make([]string, len(list))
	for i, target := range list {
		names[i] = target.Name
	}
	// Use event nodes as a suffix only when names are duplicated.
	for i, name := range names {
		for j, target := range list {
			if i != j && target.Name == name {
				names[i] += " (" + t.targets[i].Devices[0].Node + ")"
				break
			}
		}
	}
	t.setting = true
	if len(names) > 0 {
		model := gtk.NewStringList(names)
		t.picker.SetModel(model)
		model.Unref()
		t.picker.SetSelected(uint(max(0, pos)))
	} else {
		t.picker.SetModel((*gtk.StringList)(nil))
	}
	t.setting = false
	t.syncSelection()
}

func (t *tester) selectedDevices() []*input.Device {
	if t.selected == nil {
		return nil
	}
	return t.selected.Devices
}

func (t *tester) syncSelection() {
	t.selected = nil
	pos := t.picker.GetSelected()
	if pos < uint(len(t.targets)) {
		t.selected = &t.targets[pos]
	}
	t.deviceBox.SetVisible(t.selected != nil)
	t.switcher.SetSensitive(false)
	if t.scanError != "" {
		t.showError("Couldn’t look for controllers", t.scanError)
		return
	}
	if t.selected == nil {
		t.host.SetVisibleChildName("empty")
		return
	}

	target := t.selected
	detail := target.Detail()
	for _, d := range target.Devices {
		if d.Err != nil && !d.Auxiliary() {
			t.picker.SetSubtitle(detail)
			message := fmt.Sprintf("%s · %s", d.Node, d.Err)
			if errors.Is(d.Err, os.ErrPermission) {
				message = fmt.Sprintf("Your desktop session does not have permission to read %s.", d.Node)
			}
			t.showError("Can’t read this controller", message)
			return
		}
	}
	buttons, axes := target.Counts()
	t.picker.SetSubtitle(fmt.Sprintf("%s  ·  %s  ·  %s", detail, countLabel(buttons, "button", "buttons"), countLabel(axes, "axis", "axes")))
	t.switcher.SetSensitive(true)
	t.host.SetVisibleChildName("device")
	t.rebuildRows()
	t.refresh()
}

func (t *tester) showError(title, detail string) {
	t.status.SetTitle(title)
	t.status.SetDescription(&detail)
	t.host.SetVisibleChildName("error")
}

func countLabel(n int, singular, plural string) string {
	if n == 1 {
		return "1 " + singular
	}
	return strconv.Itoa(n) + " " + plural
}
