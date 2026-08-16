package main

import "testing"

func TestGameTouchLayout(t *testing.T) {
	tests := []struct {
		name     string
		width    int
		height   int
		portrait bool
	}{
		{name: "portrait", width: 390, height: 700, portrait: true},
		{name: "landscape", width: 844, height: 390},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			layout := gameTouchLayout(tt.width, tt.height)
			if !layout.visible {
				t.Fatal("controls should be visible")
			}
			if layout.gameArea.Empty() {
				t.Fatal("game area is empty")
			}

			seen := map[uint8]bool{}
			for _, button := range layout.keys {
				if button.rect.w <= 0 || button.rect.h <= 0 {
					t.Fatalf("key %X has an invalid rectangle: %+v", button.key, button.rect)
				}
				if seen[button.key] {
					t.Fatalf("key %X appears more than once", button.key)
				}
				seen[button.key] = true
			}

			firstKey := layout.keys[0].rect
			if tt.portrait && float32(layout.gameArea.Max.Y) > firstKey.y {
				t.Fatal("portrait keypad overlaps the game area")
			}
			if !tt.portrait && float32(layout.gameArea.Max.X) > firstKey.x {
				t.Fatal("landscape keypad overlaps the game area")
			}
		})
	}
}

func TestGameTouchLayoutHiddenInSmallWindow(t *testing.T) {
	layout := gameTouchLayout(100, 60)
	if layout.visible {
		t.Fatal("controls should be hidden")
	}
	if got := layout.gameArea.Dx(); got != 100 {
		t.Errorf("game area width = %d, want 100", got)
	}
	if got := layout.gameArea.Dy(); got != 60 {
		t.Errorf("game area height = %d, want 60", got)
	}
}

func TestRepeatedDuration(t *testing.T) {
	for _, duration := range []int{1, keyRepeatDelay + keyRepeatInterval, keyRepeatDelay + 2*keyRepeatInterval} {
		if !repeatedDuration(duration) {
			t.Errorf("duration %d should repeat", duration)
		}
	}
	for _, duration := range []int{0, 2, keyRepeatDelay, keyRepeatDelay + 1} {
		if repeatedDuration(duration) {
			t.Errorf("duration %d should not repeat", duration)
		}
	}
}
