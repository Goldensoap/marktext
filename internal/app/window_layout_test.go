package app

import (
	"testing"

	"github.com/egoist/mygo"
)

func TestComputeCenteredWindowLayout_HighDPILaptop(t *testing.T) {
	// High-DPI laptop work area (e.g. 2160x1440 at 175% DPI -> 1234x775 DIPs).
	work := mygo.Rectangle{X: 0, Y: 0, Width: 1234, Height: 775}
	layout := ComputeCenteredWindowLayout(work)

	if !layout.HasPosition {
		t.Fatalf("expected explicit centered position")
	}
	if layout.Bounds.Width >= work.Width-100 || layout.Bounds.Height >= work.Height-80 {
		t.Fatalf("window %+v leaves insufficient desktop margin inside work area %+v", layout.Bounds, work)
	}
	expectedX := work.X + (work.Width-layout.Bounds.Width)/2
	expectedY := work.Y + (work.Height-layout.Bounds.Height)/2
	if layout.Bounds.X != expectedX || layout.Bounds.Y != expectedY {
		t.Fatalf("expected centered origin (%d, %d), got (%d, %d)",
			expectedX, expectedY, layout.Bounds.X, layout.Bounds.Y)
	}
}

func TestComputeCenteredWindowLayout_LargeAndSecondaryMonitors(t *testing.T) {
	// Secondary 4K/QHD monitor positioned left of primary display.
	work := mygo.Rectangle{X: -2560, Y: 24, Width: 2560, Height: 1392}
	layout := ComputeCenteredWindowLayout(work)

	if layout.Bounds.Width != 1360 || layout.Bounds.Height != 880 {
		t.Fatalf("expected capped dimensions 1360x880 on large display, got %dx%d",
			layout.Bounds.Width, layout.Bounds.Height)
	}
	wantX := -2560 + (2560-1360)/2
	wantY := 24 + (1392-880)/2
	if layout.Bounds.X != wantX || layout.Bounds.Y != wantY {
		t.Fatalf("expected secondary monitor center (%d, %d), got (%d, %d)",
			wantX, wantY, layout.Bounds.X, layout.Bounds.Y)
	}
}

func TestComputeCenteredWindowLayout_CompactAndFallback(t *testing.T) {
	compact := mygo.Rectangle{X: 0, Y: 0, Width: 720, Height: 480}
	layout := ComputeCenteredWindowLayout(compact)
	if layout.Bounds.Width > compact.Width-48 || layout.Bounds.Height > compact.Height-40 {
		t.Fatalf("expected compact screen margin preserved, got %+v", layout.Bounds)
	}
	if layout.MinWidth > layout.Bounds.Width || layout.MinHeight > layout.Bounds.Height {
		t.Fatalf("min size (%dx%d) must not exceed computed bounds (%dx%d)",
			layout.MinWidth, layout.MinHeight, layout.Bounds.Width, layout.Bounds.Height)
	}

	fallback := ComputeCenteredWindowLayout(mygo.Rectangle{})
	if fallback.HasPosition || fallback.Bounds.Width != defaultFallbackWidth || fallback.Bounds.Height != defaultFallbackHeight {
		t.Fatalf("unexpected headless fallback layout: %+v", fallback)
	}
}

func TestNeedsDisplayRefit(t *testing.T) {
	work := mygo.Rectangle{X: 0, Y: 0, Width: 1234, Height: 775}

	oversized := mygo.Rectangle{X: 0, Y: 0, Width: 1280, Height: 820}
	if !NeedsDisplayRefit(oversized, work) {
		t.Fatalf("expected oversized 1280x820 window to require refit inside 1234x775")
	}

	centered := ComputeCenteredWindowLayout(work).Bounds
	if NeedsDisplayRefit(centered, work) {
		t.Fatalf("centered layout %+v should not trigger refit inside %+v", centered, work)
	}
}
