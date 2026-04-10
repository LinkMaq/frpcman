package reload

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"frpcman/internal/config"
)

type Reloader struct {
	cfg config.Config
}

func New(cfg config.Config) *Reloader {
	return &Reloader{cfg: cfg}
}

func (r *Reloader) Sync(ctx context.Context, content []byte) (bool, error) {
	changed, err := writeIfChanged(r.cfg.FRPC.ConfigPath, content)
	if err != nil {
		return false, err
	}
	if !changed {
		return false, nil
	}
	if err := r.reload(ctx); err != nil {
		return true, err
	}
	return true, nil
}

func (r *Reloader) reload(ctx context.Context) error {
	if r.cfg.FRPC.ReloadMode == config.ReloadModeSignal {
		log.Printf("reloading frpc with signal command=%q", r.cfg.FRPC.ReloadCommand)
		return reloadWithSignal(r.cfg.FRPC.ReloadCommand)
	}
	log.Printf("reloading frpc with command=%q", r.cfg.FRPC.ReloadCommand)
	cmd := exec.CommandContext(ctx, "/bin/sh", "-c", r.cfg.FRPC.ReloadCommand)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("reload frpc: %w", err)
	}
	log.Printf("frpc reload command completed successfully")
	return nil
}

func writeIfChanged(path string, content []byte) (bool, error) {
	current, err := os.ReadFile(path)
	if err == nil && bytes.Equal(current, content) {
		return false, nil
	}
	if err != nil && !os.IsNotExist(err) {
		return false, fmt.Errorf("read existing config: %w", err)
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false, fmt.Errorf("create config dir: %w", err)
	}

	tmp, err := os.CreateTemp(dir, "frpcman-*.toml")
	if err != nil {
		return false, fmt.Errorf("create temp config: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := tmp.Write(content); err != nil {
		tmp.Close()
		return false, fmt.Errorf("write temp config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return false, fmt.Errorf("close temp config: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return false, fmt.Errorf("replace config: %w", err)
	}
	return true, nil
}

func reloadWithSignal(command string) error {
	fields := strings.Fields(command)
	if len(fields) != 2 {
		return fmt.Errorf("signal reloadCommand must be '<signal> <pid>', got %q", command)
	}

	sig, err := parseSignal(fields[0])
	if err != nil {
		return err
	}
	pid, err := strconv.Atoi(fields[1])
	if err != nil {
		return fmt.Errorf("parse reload pid: %w", err)
	}

	process, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("find process %d: %w", pid, err)
	}
	if err := process.Signal(sig); err != nil {
		return fmt.Errorf("signal process %d: %w", pid, err)
	}
	return nil
}

func parseSignal(name string) (syscall.Signal, error) {
	switch strings.ToUpper(strings.TrimPrefix(name, "SIG")) {
	case "HUP":
		return syscall.SIGHUP, nil
	case "USR1":
		return syscall.SIGUSR1, nil
	case "USR2":
		return syscall.SIGUSR2, nil
	default:
		return 0, fmt.Errorf("unsupported signal %q", name)
	}
}
