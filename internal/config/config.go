package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Config struct {
	ListenAddr       string        `json:"listen_addr"`
	DataDir          string        `json:"data_dir"`
	ChamberID        string        `json:"chamber_id"`
	RegenHoldWindow  time.Duration `json:"regen_hold_window"`
	RoughTimeout     time.Duration `json:"rough_timeout"`
	GaugeStaleAfter  time.Duration `json:"gauge_stale_after"`
	MinForelineTorr  float64       `json:"min_foreline_torr"`
	MaxBaseTorr      float64       `json:"max_base_torr"`
	WarmupDuration   time.Duration `json:"warmup_duration"`
	PurgeDuration    time.Duration `json:"purge_duration"`
	CooldownDuration time.Duration `json:"cooldown_duration"`
	BakeSetpointC    float64       `json:"bake_setpoint_c"`
	TelemetryEvery   time.Duration `json:"telemetry_every"`
	JournalCapacity  int           `json:"journal_capacity"`
}

func Default() Config {
	return Config{
		ListenAddr: ":8742", DataDir: "./data", ChamberID: "CH-A1",
		RegenHoldWindow: 45 * time.Second, RoughTimeout: 8 * time.Minute,
		GaugeStaleAfter: 3 * time.Second, MinForelineTorr: 5.0, MaxBaseTorr: 1e-4,
		WarmupDuration: 90 * time.Minute, PurgeDuration: 12 * time.Minute,
		CooldownDuration: 4 * time.Hour, BakeSetpointC: 150.0,
		TelemetryEvery: 2 * time.Second, JournalCapacity: 1000,
	}
}

func Load(path string) (Config, error) {
	cfg := Default()
	if path == "" {
		return cfg, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return cfg, fmt.Errorf("config: %w", err)
	}
	return cfg, cfg.Validate()
}

func (c Config) Validate() error {
	if c.ListenAddr == "" {
		return fmt.Errorf("config: listen_addr required")
	}
	if c.RegenHoldWindow <= 0 {
		return fmt.Errorf("config: regen_hold_window must be positive")
	}
	if c.JournalCapacity < 50 {
		return fmt.Errorf("config: journal_capacity too small")
	}
	return nil
}

func (c Config) RegenHoldWindowDuration() time.Duration { return c.RegenHoldWindow }
