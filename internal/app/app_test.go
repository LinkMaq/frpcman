package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"frpcman/internal/config"
	"frpcman/internal/reload"
)

func TestDaemonRunReconcilesSnapshot(t *testing.T) {
	dir := t.TempDir()
	annotationFilterEnabled := true
	cfg := config.Config{
		AnnotationFilterEnabled: &annotationFilterEnabled,
		AnnotationKey:           "frpcman.io/expose",
		HealthCheck:             config.HealthCheck{TimeoutSeconds: 1},
		FRPS: config.FRPSConfig{
			ServerAddr: "frps.local",
			ServerPort: 7000,
		},
		FRPC: config.FRPCConfig{
			ConfigPath:    filepath.Join(dir, "frpc.toml"),
			ReloadMode:    config.ReloadModeCommand,
			ReloadCommand: "true",
		},
	}

	source := &fakeSource{
		services: []corev1.Service{{
			ObjectMeta: metav1.ObjectMeta{
				Name:        "demo",
				Namespace:   "default",
				Annotations: map[string]string{"frpcman.io/expose": "true"},
			},
			Spec: corev1.ServiceSpec{
				Type:  corev1.ServiceTypeNodePort,
				Ports: []corev1.ServicePort{{NodePort: 30080}},
			},
		}},
		nodes: []corev1.Node{{
			ObjectMeta: metav1.ObjectMeta{Name: "node-a"},
			Status: corev1.NodeStatus{
				Addresses: []corev1.NodeAddress{{Type: corev1.NodeInternalIP, Address: "10.0.0.1"}},
			},
		}},
	}

	d := NewWithDependencies(cfg, source, reload.New(cfg))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := d.Run(ctx); err != nil {
		t.Fatalf("run daemon: %v", err)
	}

	content, err := os.ReadFile(cfg.FRPC.ConfigPath)
	if err != nil {
		t.Fatalf("read frpc config: %v", err)
	}
	if !strings.Contains(string(content), `remotePort = 30080`) {
		t.Fatalf("expected rendered remotePort in config: %s", string(content))
	}
}

func TestDaemonRunReconcilesAllNodePortsWhenAnnotationFilterDisabled(t *testing.T) {
	dir := t.TempDir()
	annotationFilterEnabled := false
	cfg := config.Config{
		AnnotationFilterEnabled: &annotationFilterEnabled,
		AnnotationKey:           "frpcman.io/expose",
		HealthCheck:             config.HealthCheck{TimeoutSeconds: 1},
		FRPS: config.FRPSConfig{
			ServerAddr: "frps.local",
			ServerPort: 7000,
		},
		FRPC: config.FRPCConfig{
			ConfigPath:    filepath.Join(dir, "frpc.toml"),
			ReloadMode:    config.ReloadModeCommand,
			ReloadCommand: "true",
		},
	}

	source := &fakeSource{
		services: []corev1.Service{{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "demo",
				Namespace: "default",
			},
			Spec: corev1.ServiceSpec{
				Type:  corev1.ServiceTypeNodePort,
				Ports: []corev1.ServicePort{{NodePort: 30080}},
			},
		}},
		nodes: []corev1.Node{{
			ObjectMeta: metav1.ObjectMeta{Name: "node-a"},
			Status: corev1.NodeStatus{
				Addresses: []corev1.NodeAddress{{Type: corev1.NodeInternalIP, Address: "10.0.0.1"}},
			},
		}},
	}

	d := NewWithDependencies(cfg, source, reload.New(cfg))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := d.Run(ctx); err != nil {
		t.Fatalf("run daemon: %v", err)
	}

	content, err := os.ReadFile(cfg.FRPC.ConfigPath)
	if err != nil {
		t.Fatalf("read frpc config: %v", err)
	}
	if !strings.Contains(string(content), `remotePort = 30080`) {
		t.Fatalf("expected rendered remotePort in config: %s", string(content))
	}
}

type fakeSource struct {
	services []corev1.Service
	nodes    []corev1.Node
}

func (f *fakeSource) Run(ctx context.Context, onChange func([]corev1.Service, []corev1.Node) error) error {
	return onChange(f.services, f.nodes)
}
