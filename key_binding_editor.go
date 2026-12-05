package main

import (
	"fmt"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/usausamikann/4k_game/internal/chart"
)

// Only the complete candidate may replace the live bindings.
type keyBindingEditor struct {
	active      bool
	candidate   [chart.LaneCount]ebiten.Key
	nextLane    int
	waitRelease bool
	message     string
}

func (e *keyBindingEditor) begin(held bool) {
	*e = keyBindingEditor{active: true, waitRelease: held}
}

func (e *keyBindingEditor) cancel() {
	*e = keyBindingEditor{}
}

// capture consumes physical press edges, not text input. The caller handles
// Escape and focus loss before accepting input. Returns true exactly once on
// successful completion. Held keys do not generate repeated edges.
func (e *keyBindingEditor) capture(edges []ebiten.Key, held bool) bool {
	if !e.active {
		return false
	}
	if e.waitRelease {
		if !held && len(edges) == 0 {
			e.waitRelease = false
			e.message = ""
		}
		return false
	}
	if len(edges) == 0 {
		return false
	}
	if len(edges) != 1 {
		e.message = "Press one key at a time"
		e.waitRelease = true
		return false
	}
	key := edges[0]
	log.Printf("key binding capture: name=%q id=%d", key.String(), int(key))
	if key == ebiten.KeyBackspace {
		if e.nextLane > 0 {
			e.nextLane--
		}
		e.message = ""
		return false
	}
	if _, ok := bindingName(key); !ok {
		e.message = fmt.Sprintf("Unsupported key: %s (%d)", key.String(), int(key))
		return false
	}
	for _, used := range e.candidate[:e.nextLane] {
		if used == key {
			e.message = fmt.Sprintf("Key already assigned: %s", key.String())
			return false
		}
	}
	e.candidate[e.nextLane] = key
	e.nextLane++
	e.message = ""
	if e.nextLane == chart.LaneCount {
		e.active = false
		return true
	}
	return false
}
