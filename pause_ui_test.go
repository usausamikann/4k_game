package main

import (
	"image/color"
	"testing"
)

func TestBindingLaneFill(t *testing.T) {
	dark := color.RGBA{R: 27, G: 34, B: 46, A: 255}
	complete := color.RGBA{R: 57, G: 67, B: 81, A: 255}
	active := color.RGBA{R: 65, G: 76, B: 94, A: 255}
	for _, tc := range []struct {
		editing bool
		next, lane int
		want color.RGBA
	}{
		{false, 4, 0, dark},
		{true, 0, 0, active},
		{true, 2, 0, complete},
		{true, 2, 1, complete},
		{true, 2, 2, active},
		{true, 2, 3, dark},
		{true, 1, 1, active},
		{true, 1, 2, dark},
	} {
		if got := bindingLaneFill(tc.editing, tc.next, tc.lane); got != tc.want {
			t.Errorf("bindingLaneFill(%v, %d, %d) = %v; want %v", tc.editing, tc.next, tc.lane, got, tc.want)
		}
	}
}
