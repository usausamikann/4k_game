package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestKeyEditorSequence(t *testing.T) {
	var e keyBindingEditor
	e.begin(true)
	if e.capture([]ebiten.Key{ebiten.KeyD}, true) || e.nextLane != 0 {
		t.Fatal("initial held key accepted")
	}
	e.capture(nil, false)
	e.capture([]ebiten.Key{ebiten.KeyS}, true)
	e.capture(nil, true)
	e.capture([]ebiten.Key{ebiten.KeyS}, true)
	if e.nextLane != 1 {
		t.Fatal("repeat or duplicate accepted")
	}
	e.capture([]ebiten.Key{ebiten.KeyF, ebiten.KeyJ}, true)
	e.capture([]ebiten.Key{ebiten.KeyF}, true)
	if e.nextLane != 1 {
		t.Fatal("simultaneous input accepted")
	}
	e.capture(nil, false)
	e.capture([]ebiten.Key{ebiten.KeyF}, true)
	e.capture([]ebiten.Key{ebiten.KeyBackspace}, true)
	if e.nextLane != 1 {
		t.Fatal("backspace did not go back")
	}
	e.capture([]ebiten.Key{ebiten.KeySpace}, true)
	if e.nextLane != 1 {
		t.Fatal("unsupported key accepted")
	}
	e.capture([]ebiten.Key{ebiten.KeyF}, true)
	e.capture([]ebiten.Key{ebiten.KeyJ}, true)
	if !e.capture([]ebiten.Key{ebiten.KeyQuote}, true) || e.active {
		t.Fatal("fourth physical key must commit")
	}
	want := [4]ebiten.Key{ebiten.KeyS, ebiten.KeyF, ebiten.KeyJ, ebiten.KeyQuote}
	if e.candidate != want || e.capture([]ebiten.Key{ebiten.KeyL}, true) {
		t.Fatal("wrong candidate or second commit")
	}
}

func TestKeyEditorCancel(t *testing.T) {
	var e keyBindingEditor
	e.begin(false)
	e.capture([]ebiten.Key{ebiten.KeyS}, true)
	e.cancel()
	if e.active || e.nextLane != 0 || e.capture([]ebiten.Key{ebiten.KeyF}, true) {
		t.Fatal("cancel failed")
	}
}

func TestSavedBindings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings", "config.json")
	keys, err := startupBindings(path, false, "")
	if err != nil || keys != defaultBindings() {
		t.Fatal("missing config should use defaults", err)
	}
	want, err := parseBindings("A,D,;,QUOTE")
	if err != nil {
		t.Fatal(err)
	}
	if err := saveBindings(path, want); err != nil {
		t.Fatal(err)
	}
	keys, err = startupBindings(path, true, "D,F,J,K")
	if err != nil || keys != defaultBindings() {
		t.Fatal("CLI override failed", err)
	}
	keys, err = startupBindings(path, false, "")
	if err != nil || keys != want {
		t.Fatal("saved settings did not round trip", err)
	}
	if err := saveBindings(path, defaultBindings()); err != nil {
		t.Fatal("replace saved settings", err)
	}
	keys, err = startupBindings(path, false, "")
	if err != nil || keys != defaultBindings() {
		t.Fatal("reset did not persist", err)
	}
	if err := os.WriteFile(path, []byte(`{"key_bindings":["A","A","J","K"]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := startupBindings(path, false, ""); err == nil {
		t.Fatal("invalid saved duplicate accepted")
	}
}
