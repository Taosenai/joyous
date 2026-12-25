package main

import (
	"image/color"
	"math"

	"github.com/bnema/puregotk/v4/adw"
	"github.com/bnema/puregotk/v4/gdk"
	"github.com/bnema/puregotk/v4/glib"
	"github.com/bnema/puregotk/v4/gobject"

	"joyous/internal/diagram"
)

func (t *tester) watchAppearance() {
	t.styleManager = adw.StyleManagerGetDefault()
	t.readPalette()
	changed := func(_ gobject.Object, _ *gobject.ParamSpec) {
		if t.themeIdle != 0 {
			return
		}
		// Read the GTK colors after Libadwaita applies its updated styles.
		update := glib.SourceFunc(func(_ uintptr) bool {
			t.themeIdle = 0
			t.readPalette()
			t.refresh()
			return false
		})
		t.themeIdle = glib.IdleAdd(&update, 0)
	}
	for _, prop := range []string{"dark", "high-contrast", "accent-color"} {
		t.styleSignals = append(t.styleSignals, t.styleManager.ConnectNotifyWithDetail(prop, &changed))
	}
}

func (t *tester) readPalette() {
	ctx := t.window.GetStyleContext()
	defer ctx.Unref()

	surface, ink := color.NRGBA{R: 255, G: 255, B: 255, A: 255}, color.NRGBA{R: 36, G: 36, B: 36, A: 255}
	accent, edge := color.NRGBA{R: 53, G: 132, B: 228, A: 255}, color.NRGBA{R: 4, G: 97, B: 190, A: 255}
	if t.styleManager.GetDark() {
		surface, ink = color.NRGBA{R: 48, G: 48, B: 48, A: 255}, surface
		edge = color.NRGBA{R: 129, G: 208, B: 255, A: 255}
	}
	lookup := func(name string, fallback, background color.NRGBA) color.NRGBA {
		var rgba gdk.RGBA
		if !ctx.LookupColor(name, &rgba) {
			return fallback
		}
		return composite(rgba, background)
	}
	window := lookup("window_bg_color", surface, surface)
	surface = lookup("card_bg_color", surface, window)
	ink = lookup("card_fg_color", ink, surface)
	accent = lookup("accent_bg_color", accent, surface)
	accentInk := lookup("accent_fg_color", color.NRGBA{R: 255, G: 255, B: 255, A: 255}, accent)
	edge = lookup("accent_color", edge, surface)
	t.palette = diagram.NewPalette(surface, ink, accent, accentInk, edge, t.styleManager.GetHighContrast())
}

func composite(fg gdk.RGBA, bg color.NRGBA) color.NRGBA {
	channel := func(front float32, back uint8) uint8 {
		value := float64(front*255*fg.Alpha) + float64(back)*(1-float64(fg.Alpha))
		return uint8(math.Round(min(255, max(0, value))))
	}
	return color.NRGBA{R: channel(fg.Red, bg.R), G: channel(fg.Green, bg.G), B: channel(fg.Blue, bg.B), A: 255}
}
