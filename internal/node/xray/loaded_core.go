package xray

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
)

const systemdBus = "org.freedesktop.systemd1"

// GetLoadedCore reads the loaded xray.service ExecStart, rather than a unit
// file that may have changed since daemon-reload. busctl's typed JSON preserves
// argument boundaries, including spaces in binary and configuration paths.
func (p *RuntimeStatusProvider) GetLoadedCore(ctx context.Context) (ConfiguredCore, error) {
	output, err := p.runner.Output(ctx, "busctl", "--system", "--json=short", "call",
		systemdBus, "/org/freedesktop/systemd1", systemdBus+".Manager", "GetUnit", "s", runtimeStatusUnit)
	if err != nil {
		return ConfiguredCore{}, fmt.Errorf("read loaded xray.service: %w", err)
	}
	var unit struct {
		Type string
		Data []string
	}
	if err := json.Unmarshal(output, &unit); err != nil {
		return ConfiguredCore{}, fmt.Errorf("decode loaded xray.service: %w", err)
	}
	if unit.Type != "o" || len(unit.Data) != 1 || unit.Data[0] == "" {
		return ConfiguredCore{}, errors.New("loaded xray.service object is unavailable")
	}
	output, err = p.runner.Output(ctx, "busctl", "--system", "--json=short", "get-property",
		systemdBus, unit.Data[0], systemdBus+".Service", "ExecStart")
	if err != nil {
		return ConfiguredCore{}, fmt.Errorf("read loaded xray.service ExecStart: %w", err)
	}
	var property struct {
		Type string
		Data [][]json.RawMessage
	}
	if err := json.Unmarshal(output, &property); err != nil {
		return ConfiguredCore{}, fmt.Errorf("decode loaded ExecStart: %w", err)
	}
	if property.Type != "a(sasbttttuii)" || len(property.Data) != 1 || len(property.Data[0]) != 10 {
		return ConfiguredCore{}, errors.New("loaded ExecStart must contain one explicit command")
	}
	var executable string
	var argv []string
	if err := json.Unmarshal(property.Data[0][0], &executable); err != nil {
		return ConfiguredCore{}, fmt.Errorf("decode ExecStart executable: %w", err)
	}
	if err := json.Unmarshal(property.Data[0][1], &argv); err != nil {
		return ConfiguredCore{}, fmt.Errorf("decode ExecStart argv: %w", err)
	}
	if len(argv) == 0 || executable != argv[0] {
		return ConfiguredCore{}, errors.New("loaded ExecStart executable and argv disagree")
	}
	clearsConfdir := len(argv) == 10 && reflect.DeepEqual(argv[:6], []string{
		"/usr/bin/env", "-u", "xray.location.confdir", "-u", "XRAY_LOCATION_CONFDIR", "--",
	})
	if clearsConfdir {
		argv = argv[6:]
	}
	if len(argv) != 4 || argv[1] != "run" || argv[2] != "-config" || !filepath.IsAbs(argv[0]) || !filepath.IsAbs(argv[3]) {
		return ConfiguredCore{}, errors.New("loaded ExecStart does not bind one absolute Xray binary and config")
	}
	configured := ConfiguredCore{Binary: argv[0], ConfigPath: argv[3]}
	status, err := p.GetRuntimeStatus(ctx)
	if err != nil {
		return ConfiguredCore{}, err
	}
	if status.PID > 0 {
		if err := p.verifyStartedProcess(status.PID, configured); err != nil {
			return ConfiguredCore{}, fmt.Errorf("verify loaded Core process: %w", err)
		}
	} else if !clearsConfdir {
		return ConfiguredCore{}, errors.New("stopped service binding does not explicitly clear confdir")
	}
	return configured, nil
}
