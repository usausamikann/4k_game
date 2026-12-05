package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/usausamikann/4k_game/internal/chart"
)

type keyConfig struct {
	KeyBindings []string `json:"key_bindings"`
}

func defaultConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "4k_game", "config.json"), nil
}

func startupBindings(path string, explicit bool, cli string) ([chart.LaneCount]ebiten.Key, error) {
	if explicit {
		return parseBindings(cli)
	}
	if path == "" {
		return defaultBindings(), nil
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return defaultBindings(), nil
	}
	if err != nil {
		return defaultBindings(), err
	}
	var cfg keyConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return defaultBindings(), err
	}
	if len(cfg.KeyBindings) != chart.LaneCount {
		return defaultBindings(), fmt.Errorf("expected four saved key bindings")
	}
	for _, name := range cfg.KeyBindings {
		if strings.Contains(name, ",") {
			return defaultBindings(), fmt.Errorf("invalid saved key name")
		}
	}
	return parseBindings(strings.Join(cfg.KeyBindings, ","))
}

func saveBindings(path string, keys [chart.LaneCount]ebiten.Key) error {
	if path == "" {
		return fmt.Errorf("configuration path unavailable")
	}
	cfg := keyConfig{KeyBindings: make([]string, chart.LaneCount)}
	for i, key := range keys {
		name, ok := bindingName(key)
		if !ok {
			return fmt.Errorf("unsupported key")
		}
		cfg.KeyBindings[i] = name
	}
	if _, err := parseBindings(strings.Join(cfg.KeyBindings, ",")); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(append(data, '\n'))
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
