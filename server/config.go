package server

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"astrocontroller/core/tracking"
)

type Preferences struct {
	KeepScreenOn         bool   `json:"keepScreenOn"`
	CalibrationPPM       int    `json:"calibrationPPM"`
	ManualDuringTracking bool   `json:"manualDuringTracking"`
	Schema               int    `json:"schemaVersion"`
	Language             string `json:"language"`
	Theme                string `json:"theme"`
}

func (p Preferences) valid() bool {
	return tracking.ValidCalibration(p.CalibrationPPM) && p.Schema == 1 && (p.Language == "zh" || p.Language == "en") && (p.Theme == "night" || p.Theme == "day")
}

func load(path string) (Preferences, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Preferences{Schema: 1, Language: "zh", Theme: "night", ManualDuringTracking: true}, nil
	}
	p := Preferences{ManualDuringTracking: true}
	if err != nil {
		return p, err
	}
	if json.Unmarshal(b, &p) != nil || !p.valid() {
		return p, errors.New("invalid Demo preferences")
	}
	return p, nil
}

func save(path string, p any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".prefs-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(p)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
