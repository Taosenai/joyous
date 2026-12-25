package diagram

import (
	"fmt"
	"image/color"
	"math"
	"strings"
)

// Palette maps the SVG's surfaces and controls to the current desktop colors.
type Palette struct {
	colors *strings.Replacer
}

func NewPalette(surface, ink, accent, accentInk, accentEdge color.NRGBA, highContrast bool) Palette {
	dark := int(surface.R)+int(surface.G)+int(surface.B) < 384
	edge, detail := .44, .23
	if highContrast {
		edge, detail = .78, .55
	}
	grip := blend(surface, ink, .34)
	lip := blend(surface, ink, .22)
	shadow := blend(surface, color.NRGBA{A: 255}, .14)
	highlight := blend(surface, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, .65)
	metalTop := blend(surface, ink, .18)
	metalBottom := blend(surface, ink, .36)
	mfdBg := blend(surface, color.NRGBA{R: 24, G: 58, B: 82, A: 255}, .22)
	mfdInk := blend(ink, color.NRGBA{R: 16, G: 96, B: 158, A: 255}, .45)
	if dark {
		grip = blend(surface, color.NRGBA{}, .28)
		lip = blend(surface, color.NRGBA{}, .14)
		shadow = blend(surface, color.NRGBA{}, .45)
		highlight = blend(surface, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, .16)
		metalTop = blend(surface, color.NRGBA{R: 220, G: 226, B: 235, A: 255}, .26)
		metalBottom = blend(surface, color.NRGBA{}, .22)
		mfdBg = blend(surface, color.NRGBA{R: 12, G: 44, B: 68, A: 255}, .72)
		mfdInk = color.NRGBA{R: 132, G: 214, B: 255, A: 255}
	}
	housing := blend(surface, ink, .13)
	accentSoft := blend(surface, accent, .20)
	if dark {
		accentSoft = blend(surface, accent, .28)
	}
	inkDim := blend(surface, ink, .62)
	red := blend(surface, color.NRGBA{R: 224, G: 58, B: 52, A: 255}, .78)
	orange := blend(surface, color.NRGBA{R: 235, G: 118, B: 38, A: 255}, .82)
	if highContrast {
		red = color.NRGBA{R: 214, G: 40, B: 40, A: 255}
		orange = color.NRGBA{R: 224, G: 104, B: 18, A: 255}
	}
	return Palette{strings.NewReplacer(
		"@body@", cssColor(blend(surface, ink, .105)),
		"@recess@", cssColor(blend(surface, ink, .18)),
		"@key@", cssColor(blend(surface, ink, .04)),
		"@edge@", cssColor(blend(surface, ink, edge)),
		"@detail@", cssColor(blend(surface, ink, detail)),
		"@ink@", cssColor(ink),
		"@ink-dim@", cssColor(inkDim),
		"@shell-top@", cssColor(blend(surface, ink, .085)),
		"@shell-bottom@", cssColor(blend(surface, ink, .17)),
		"@grip-material@", cssColor(grip),
		"@lip@", cssColor(lip),
		"@shadow@", cssColor(shadow),
		"@highlight@", cssColor(highlight),
		"@metal-top@", cssColor(metalTop),
		"@metal-bottom@", cssColor(metalBottom),
		"@mfd-bg@", cssColor(mfdBg),
		"@mfd-ink@", cssColor(mfdInk),
		"@red@", cssColor(red),
		"@orange@", cssColor(orange),
		"@flight-front@", cssColor(blend(housing, color.NRGBA{}, .065)),
		"@flight-side@", cssColor(blend(housing, color.NRGBA{}, .14)),
		"@accent@", cssColor(accent),
		"@accent-soft@", cssColor(accentSoft),
		"@accent-ink@", cssColor(accentInk),
		"@accent-edge@", cssColor(accentEdge),
	)}
}

func blend(base, ink color.NRGBA, amount float64) color.NRGBA {
	mix := func(a, b uint8) uint8 {
		return uint8(math.Round(float64(a)*(1-amount) + float64(b)*amount))
	}
	return color.NRGBA{R: mix(base.R, ink.R), G: mix(base.G, ink.G), B: mix(base.B, ink.B), A: 255}
}

func cssColor(c color.NRGBA) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}
