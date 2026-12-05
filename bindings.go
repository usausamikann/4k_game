package main

import (
	"fmt"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/usausamikann/4k_game/internal/chart"
)

func defaultBindings() [chart.LaneCount]ebiten.Key {
	return [chart.LaneCount]ebiten.Key{ebiten.KeyD, ebiten.KeyF, ebiten.KeyJ, ebiten.KeyK}
}

// Accept every named Ebitengine key except controls reserved for editing or
// OS shortcuts. Do not guess the physical key from the character it types.
func bindingName(key ebiten.Key) (string, bool) {
	switch key {
	case ebiten.KeyEscape, ebiten.KeyBackspace,
		ebiten.KeyAlt, ebiten.KeyAltLeft, ebiten.KeyAltRight,
		ebiten.KeyControl, ebiten.KeyControlLeft, ebiten.KeyControlRight,
		ebiten.KeyShift, ebiten.KeyShiftLeft, ebiten.KeyShiftRight,
		ebiten.KeyMeta, ebiten.KeyMetaLeft, ebiten.KeyMetaRight,
		ebiten.KeyCapsLock, ebiten.KeyNumLock, ebiten.KeyScrollLock,
		ebiten.KeyContextMenu, ebiten.KeyPrintScreen:
		return "", false
	}
	name := key.String()
	return name, name != ""
}

// Preserve existing CLI and config aliases. Comma must use its canonical
// name because the CLI uses commas as separators. A literal colon is not
// an alias: it could refer to different physical keys on different layouts.
var bindingAliases = map[string]ebiten.Key{
	";": ebiten.KeySemicolon,
	"]": ebiten.KeyBracketRight,
	"[": ebiten.KeyBracketLeft,
	"'": ebiten.KeyQuote,
	"-": ebiten.KeyMinus,
	"=": ebiten.KeyEqual,
	".": ebiten.KeyPeriod,
	"/": ebiten.KeySlash,
	"\\": ebiten.KeyBackslash,
	"`": ebiten.KeyBackquote,
}

func bindingDisplayName(key ebiten.Key) string {
	switch key {
	case ebiten.KeySemicolon:
		return ";"
	case ebiten.KeyBracketRight:
		return "]"
	case ebiten.KeyBracketLeft:
		return "["
	case ebiten.KeyComma:
		return ","
	case ebiten.KeyPeriod:
		return "."
	case ebiten.KeyMinus:
		return "-"
	case ebiten.KeyEqual:
		return "="
	case ebiten.KeySlash:
		return "/"
	case ebiten.KeyBackslash:
		return "\\"
	case ebiten.KeyBackquote:
		return "`"
	case ebiten.KeyIntlBackslash:
		return "IntlSlash"
	}
	name := key.String()
	if strings.HasPrefix(name, "Digit") {
		return strings.TrimPrefix(name, "Digit")
	}
	if strings.HasPrefix(name, "Numpad") {
		return "KP" + strings.TrimPrefix(name, "Numpad")
	}
	return name
}

func parseBindings(text string) ([chart.LaneCount]ebiten.Key, error) {
	var keys [chart.LaneCount]ebiten.Key
	names := strings.Split(text, ",")
	if len(names) != chart.LaneCount {
		return keys, fmt.Errorf("keys must contain four distinct supported physical key names")
	}
	used := map[ebiten.Key]bool{}
	for lane, name := range names {
		name = strings.TrimSpace(name)
		key, alias := bindingAliases[name]
		if !alias {
			if err := key.UnmarshalText([]byte(name)); err != nil {
				return keys, fmt.Errorf("invalid lane key %q", name)
			}
		}
		if _, ok := bindingName(key); !ok || used[key] {
			return keys, fmt.Errorf("invalid or duplicate lane key %q", name)
		}
		keys[lane] = key
		used[key] = true
	}
	return keys, nil
}
