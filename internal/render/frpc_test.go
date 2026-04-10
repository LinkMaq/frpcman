package render

import (
	"strings"
	"testing"

	"frpcman/internal/config"
	"frpcman/internal/domain"
)

func TestRenderFRPCStableOrder(t *testing.T) {
	cfg := config.Config{
		FRPS: config.FRPSConfig{
			ServerAddr: "frps.example.com",
			ServerPort: 7000,
			Auth:       config.AuthConfig{Token: "secret"},
		},
	}
	proxies := []domain.DesiredProxy{
		{Name: "b", LocalIP: "10.0.0.2", LocalPort: 30081, RemotePort: 30081},
		{Name: "a", LocalIP: "10.0.0.1", LocalPort: 30080, RemotePort: 30080},
	}

	content, err := RenderFRPC(cfg, proxies)
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	text := string(content)
	if !strings.Contains(text, `serverAddr = "frps.example.com"`) {
		t.Fatalf("missing serverAddr in rendered config: %s", text)
	}
	if strings.Index(text, `name = "a"`) > strings.Index(text, `name = "b"`) {
		t.Fatalf("expected proxies sorted by name: %s", text)
	}
}
