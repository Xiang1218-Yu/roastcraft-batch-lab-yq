package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	ListenAddr     string
	SnapshotPath   string
	WorkerInterval time.Duration
	DemoData       bool
}

func Load(path string) (Config, error) {
	type raw struct {
		ListenAddr         string `json:"listen_addr"`
		SnapshotPath       string `json:"snapshot_path"`
		WorkerIntervalSecs int    `json:"worker_interval_seconds"`
		DemoData           bool   `json:"demo_data"`
	}
	value := raw{ListenAddr: ":8094", SnapshotPath: "var/roastcraft-snapshot.json", WorkerIntervalSecs: 15, DemoData: true}
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, &value); err != nil {
			return Config{}, err
		}
	}
	if override := os.Getenv("ROASTCRAFT_LISTEN_ADDR"); override != "" {
		value.ListenAddr = override
	}
	if override := os.Getenv("ROASTCRAFT_WORKER_SECONDS"); override != "" {
		if seconds, err := strconv.Atoi(override); err == nil && seconds > 0 {
			value.WorkerIntervalSecs = seconds
		}
	}
	return Config{
		ListenAddr:     value.ListenAddr,
		SnapshotPath:   value.SnapshotPath,
		WorkerInterval: time.Duration(value.WorkerIntervalSecs) * time.Second,
		DemoData:       value.DemoData,
	}, nil
}

func (c Config) Summary() map[string]any {
	return map[string]any{
		"listen_addr":             c.ListenAddr,
		"snapshot_path":           c.SnapshotPath,
		"worker_interval_seconds": int(c.WorkerInterval.Seconds()),
		"demo_data":               c.DemoData,
		"fast_development_mode":   c.IsFastDevelopmentMode(),
		"storage_mode":            c.StorageMode(),
	}
}

func (c Config) Validate() error {
	if c.ListenAddr == "" {
		return fmt.Errorf("listen address is required")
	}
	if c.SnapshotPath == "" {
		return fmt.Errorf("snapshot path is required")
	}
	if c.WorkerInterval < time.Second {
		return fmt.Errorf("worker interval must be at least one second")
	}
	return nil
}

func (c Config) IsFastDevelopmentMode() bool {
	return c.WorkerInterval <= 5*time.Second
}

func (c Config) StorageMode() string {
	if c.SnapshotPath == "" {
		return "memory-only"
	}
	return "memory-with-snapshot"
}
