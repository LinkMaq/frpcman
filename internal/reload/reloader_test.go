package reload

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"frpcman/internal/config"
)

func TestSyncWritesOnlyOnChange(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "reload.count")
	cfg := config.Config{
		FRPC: config.FRPCConfig{
			ConfigPath:    filepath.Join(dir, "frpc.toml"),
			ReloadMode:    config.ReloadModeCommand,
			ReloadCommand: "touch " + marker,
		},
	}

	r := New(cfg)
	changed, err := r.Sync(context.Background(), []byte("hello"))
	if err != nil || !changed {
		t.Fatalf("first sync failed changed=%v err=%v", changed, err)
	}
	first, err := os.Stat(marker)
	if err != nil {
		t.Fatalf("missing reload marker: %v", err)
	}

	changed, err = r.Sync(context.Background(), []byte("hello"))
	if err != nil {
		t.Fatalf("second sync err=%v", err)
	}
	if changed {
		t.Fatalf("expected unchanged content to skip reload")
	}
	second, err := os.Stat(marker)
	if err != nil {
		t.Fatalf("missing reload marker after second sync: %v", err)
	}
	if !first.ModTime().Equal(second.ModTime()) {
		t.Fatalf("expected reload marker modtime unchanged")
	}
}
