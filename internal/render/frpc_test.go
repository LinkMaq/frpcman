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

func TestRenderFRPCWithOptionalTLSSecurity(t *testing.T) {
	tlsEnable := true
	cfg := config.Config{
		FRPS: config.FRPSConfig{
			ServerAddr: "frps.example.com",
			ServerPort: 7000,
			Transport: config.TransportConfig{
				TLS: config.TLSConfig{
					Enable:        &tlsEnable,
					ServerName:    "frps.example.com",
					TrustedCAFile: "/etc/frpcman/ca.crt",
					CertFile:      "/etc/frpcman/client.crt",
					KeyFile:       "/etc/frpcman/client.key",
				},
			},
		},
	}

	content, err := RenderFRPC(cfg, nil)
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	text := string(content)
	for _, want := range []string{
		`transport.tls.enable = true`,
		`transport.tls.serverName = "frps.example.com"`,
		`transport.tls.trustedCaFile = "/etc/frpcman/ca.crt"`,
		`transport.tls.certFile = "/etc/frpcman/client.crt"`,
		`transport.tls.keyFile = "/etc/frpcman/client.key"`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("expected %q in rendered config: %s", want, text)
		}
	}
}
