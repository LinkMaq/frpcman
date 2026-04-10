package kube

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/cache"
)

type SnapshotSource struct {
	client kubernetes.Interface
}

func NewSnapshotSource(client kubernetes.Interface) *SnapshotSource {
	return &SnapshotSource{client: client}
}

func (s *SnapshotSource) Run(ctx context.Context, onChange func([]corev1.Service, []corev1.Node) error) error {
	factory := informers.NewSharedInformerFactory(s.client, 30*time.Second)
	serviceInformer := factory.Core().V1().Services().Informer()
	nodeInformer := factory.Core().V1().Nodes().Informer()

	handler := cache.ResourceEventHandlerFuncs{
		AddFunc:    func(any) { _ = s.emit(onChange) },
		UpdateFunc: func(any, any) { _ = s.emit(onChange) },
		DeleteFunc: func(any) { _ = s.emit(onChange) },
	}
	serviceInformer.AddEventHandler(handler)
	nodeInformer.AddEventHandler(handler)

	factory.Start(ctx.Done())
	if !cache.WaitForCacheSync(ctx.Done(), serviceInformer.HasSynced, nodeInformer.HasSynced) {
		return fmt.Errorf("sync informer caches")
	}

	if err := s.emit(onChange); err != nil {
		return err
	}

	<-ctx.Done()
	return nil
}

func (s *SnapshotSource) emit(onChange func([]corev1.Service, []corev1.Node) error) error {
	services, err := s.client.CoreV1().Services("").List(context.Background(), metav1.ListOptions{})
	if err != nil {
		return fmt.Errorf("list services: %w", err)
	}
	nodes, err := s.client.CoreV1().Nodes().List(context.Background(), metav1.ListOptions{})
	if err != nil {
		return fmt.Errorf("list nodes: %w", err)
	}
	return onChange(services.Items, nodes.Items)
}
