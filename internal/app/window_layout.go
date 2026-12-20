package app

import (
	"fmt"

	"github.com/egoist/mygo"

	"github.com/marktext/marktext/internal/theme"
)

const (
	startupWidthRatio  = 0.75
	startupHeightRatio = 0.78

	defaultFallbackWidth  = 980
	defaultFallbackHeight = 640

	preferredMinWidth  = 680
	preferredMinHeight = 440
)

// WindowLayout describes dynamically calculated window geometry and size
// constraints fitted and centered within a target display's work area.
type WindowLayout struct {
	Bounds          mygo.Rectangle
	HasPosition     bool
	MinWidth        int
	MinHeight       int
	MaxSidebarWidth int
}

// ComputeCenteredWindowLayout calculates proportional, centered window bounds
// inside work (a display's usable WorkArea in DIPs, excluding taskbars/Docks).
// It guarantees visible desktop margins on high-DPI laptops while capping
// dimensions on large monitors so startup never fills the whole screen.
func ComputeCenteredWindowLayout(work mygo.Rectangle) WindowLayout {
	if work.Width <= 0 || work.Height <= 0 {
		return WindowLayout{
			Bounds: mygo.Rectangle{
				Width:  defaultFallbackWidth,
				Height: defaultFallbackHeight,
			},
			HasPosition:     false,
			MinWidth:        preferredMinWidth,
			MinHeight:       preferredMinHeight,
			MaxSidebarWidth: 250,
		}
	}

	marginW := max(48, min(160, work.Width/8))
	marginH := max(40, min(120, work.Height/8))
	maxFitW := max(360, work.Width-marginW)
	maxFitH := max(280, work.Height-marginH)

	minW := min(preferredMinWidth, maxFitW)
	minH := min(preferredMinHeight, maxFitH)

	capW := 1280
	if work.Width >= 2200 {
		capW = 1360
	}
	capH := 840
	if work.Height >= 1300 {
		capH = 880
	}

	width := int(float64(work.Width) * startupWidthRatio)
	height := int(float64(work.Height) * startupHeightRatio)

	width = max(minW, min(width, min(capW, maxFitW)))
	height = max(minH, min(height, min(capH, maxFitH)))

	x := work.X + (work.Width-width)/2
	y := work.Y + (work.Height-height)/2

	maxSidebar := max(180, min(320, width*26/100))

	return WindowLayout{
		Bounds: mygo.Rectangle{
			X:      x,
			Y:      y,
			Width:  width,
			Height: height,
		},
		HasPosition:     true,
		MinWidth:        minW,
		MinHeight:       minH,
		MaxSidebarWidth: maxSidebar,
	}
}

// NeedsDisplayRefit reports whether winBounds overflows work or sits partially
// outside the usable display work area.
func NeedsDisplayRefit(winBounds, work mygo.Rectangle) bool {
	if work.Width <= 0 || work.Height <= 0 || winBounds.Width <= 0 || winBounds.Height <= 0 {
		return false
	}
	if winBounds.Width > work.Width-24 || winBounds.Height > work.Height-24 {
		return true
	}
	if winBounds.X < work.X || winBounds.Y < work.Y {
		return true
	}
	if winBounds.X+winBounds.Width > work.X+work.Width {
		return true
	}
	if winBounds.Y+winBounds.Height > work.Y+work.Height {
		return true
	}
	return false
}

// ActiveTargetDisplay selects the display containing the user's cursor so
// MarkText opens on the active monitor, falling back to the primary display.
func ActiveTargetDisplay() mygo.Display {
	cursor := mygo.Screen.CursorScreenPoint()
	disp := mygo.Screen.DisplayNearestPoint(cursor)
	if disp.WorkArea.Width > 0 && disp.WorkArea.Height > 0 {
		return disp
	}
	return mygo.Screen.PrimaryDisplay()
}

// PaletteHexColor formats an opaque CSS hex color string for native window
// background initialization so first-frame presentation never flashes.
func PaletteHexColor(c theme.RGBA) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}
