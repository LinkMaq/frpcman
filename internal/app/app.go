package app

import (
	"context"
	"log"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"

	"frpcman/internal/config"
	"frpcman/internal/discovery"
	"frpcman/internal/health"
	"frpcman/internal/kube"
	"frpcman/internal/reload"
	"frpcman/internal/render"
)

type Daemon struct {
	cfg       config.Config
	source    snapshotRunner
	reloader  *reload.Reloader
	reconcile func(context.Context, []corev1.Service, []corev1.Node) error
}

type snapshotRunner interface {
	Run(context.Context, func([]corev1.Service, []corev1.Node) error) error
}

func New(cfg config.Config) (*Daemon, error) {
	clientset, err := kube.NewClientset(cfg.Kubeconfig)
	if err != nil {
		return nil, err
	}
	return NewWithDependencies(cfg, kube.NewSnapshotSource(clientset), reload.New(cfg)), nil
}

func NewWithDependencies(cfg config.Config, source snapshotRunner, reloader *reload.Reloader) *Daemon {
	d := &Daemon{
		cfg:      cfg,
		source:   source,
		reloader: reloader,
	}
	d.reconcile = d.defaultReconcile
	return d
}

func (d *Daemon) Run(ctx context.Context) error {
	return d.source.Run(ctx, func(services []corev1.Service, nodes []corev1.Node) error {
		return d.reconcile(ctx, services, nodes)
	})
}

func (d *Daemon) defaultReconcile(ctx context.Context, services []corev1.Service, nodes []corev1.Node) error {
	snapshot := discovery.ResolveDesiredProxies(services, nodes, d.cfg.IsAnnotationFilterEnabled(), d.cfg.AnnotationKey)
	content, err := render.RenderFRPC(d.cfg, snapshot.DesiredProxies)
	if err != nil {
		return err
	}

	timeout := time.Duration(d.cfg.HealthCheck.TimeoutSeconds) * time.Second
	var wg sync.WaitGroup
	for _, proxy := range snapshot.DesiredProxies {
		proxy := proxy
		wg.Add(1)
		go func() {
			defer wg.Done()
			checkCtx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()
			if err := health.Check(checkCtx, timeout, proxy); err != nil {
				log.Printf("warning: proxy target unreachable name=%s address=%s:%d err=%v", proxy.Name, proxy.LocalIP, proxy.LocalPort, err)
			}
		}()
	}
	wg.Wait()

	changed, err := d.reloader.Sync(ctx, content)
	if err != nil {
		return err
	}
	if changed {
		log.Printf("frpc config updated proxies=%d services=%d nodes=%d", len(snapshot.DesiredProxies), snapshot.Services, snapshot.Nodes)
	} else {
		log.Printf("frpc config unchanged; skipping reload proxies=%d services=%d nodes=%d", len(snapshot.DesiredProxies), snapshot.Services, snapshot.Nodes)
	}
	return nil
}
