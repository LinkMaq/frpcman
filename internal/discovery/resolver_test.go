package discovery

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"frpcman/internal/domain"
)

func TestResolveDesiredProxies(t *testing.T) {
	services := []corev1.Service{
		{
			ObjectMeta: objectMeta("demo", "default", map[string]string{"frpcman.io/expose": "true"}),
			Spec: corev1.ServiceSpec{
				Type: corev1.ServiceTypeNodePort,
				Ports: []corev1.ServicePort{
					{NodePort: 30080},
					{NodePort: 30443},
				},
			},
		},
		{
			ObjectMeta: objectMeta("ignored", "default", nil),
			Spec: corev1.ServiceSpec{
				Type:  corev1.ServiceTypeNodePort,
				Ports: []corev1.ServicePort{{NodePort: 30081}},
			},
		},
	}
	nodes := []corev1.Node{
		node("node-a", "10.0.0.1"),
		node("node-b", "10.0.0.2"),
	}

	got := ResolveDesiredProxies(services, nodes, true, "frpcman.io/expose")

	if got.Services != 2 || got.Nodes != 2 {
		t.Fatalf("unexpected snapshot counters: %+v", got)
	}
	if len(got.DesiredProxies) != 4 {
		t.Fatalf("expected 4 proxies, got %d", len(got.DesiredProxies))
	}

	want := []domain.DesiredProxy{
		{Name: "default-demo-node-a-30080", Namespace: "default", Service: "demo", NodeName: "node-a", LocalIP: "10.0.0.1", LocalPort: 30080, RemotePort: 30080},
		{Name: "default-demo-node-a-30443", Namespace: "default", Service: "demo", NodeName: "node-a", LocalIP: "10.0.0.1", LocalPort: 30443, RemotePort: 30443},
		{Name: "default-demo-node-b-30080", Namespace: "default", Service: "demo", NodeName: "node-b", LocalIP: "10.0.0.2", LocalPort: 30080, RemotePort: 30080},
		{Name: "default-demo-node-b-30443", Namespace: "default", Service: "demo", NodeName: "node-b", LocalIP: "10.0.0.2", LocalPort: 30443, RemotePort: 30443},
	}

	for i, proxy := range want {
		if got.DesiredProxies[i] != proxy {
			t.Fatalf("proxy[%d] mismatch: got %+v want %+v", i, got.DesiredProxies[i], proxy)
		}
	}
}

func TestResolveDesiredProxiesIgnoresNonNodePortAndMissingNodeIP(t *testing.T) {
	services := []corev1.Service{
		{
			ObjectMeta: objectMeta("demo", "default", map[string]string{"frpcman.io/expose": "true"}),
			Spec: corev1.ServiceSpec{
				Type:  corev1.ServiceTypeClusterIP,
				Ports: []corev1.ServicePort{{NodePort: 30080}},
			},
		},
	}
	nodes := []corev1.Node{{}}
	got := ResolveDesiredProxies(services, nodes, true, "frpcman.io/expose")
	if len(got.DesiredProxies) != 0 {
		t.Fatalf("expected 0 proxies, got %d", len(got.DesiredProxies))
	}
}

func TestResolveDesiredProxiesIncludesAllNodePortsWhenAnnotationFilterDisabled(t *testing.T) {
	services := []corev1.Service{
		{
			ObjectMeta: objectMeta("demo", "default", nil),
			Spec: corev1.ServiceSpec{
				Type:  corev1.ServiceTypeNodePort,
				Ports: []corev1.ServicePort{{NodePort: 30080}},
			},
		},
		{
			ObjectMeta: objectMeta("ignored", "default", map[string]string{"frpcman.io/expose": "false"}),
			Spec: corev1.ServiceSpec{
				Type:  corev1.ServiceTypeNodePort,
				Ports: []corev1.ServicePort{{NodePort: 30081}},
			},
		},
	}
	nodes := []corev1.Node{node("node-a", "10.0.0.1")}

	got := ResolveDesiredProxies(services, nodes, false, "frpcman.io/expose")
	if len(got.DesiredProxies) != 2 {
		t.Fatalf("expected 2 proxies, got %d", len(got.DesiredProxies))
	}
}

func objectMeta(name, namespace string, annotations map[string]string) metav1.ObjectMeta {
	return metav1.ObjectMeta{
		Name:        name,
		Namespace:   namespace,
		Annotations: annotations,
	}
}

func node(name, ip string) corev1.Node {
	return corev1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Status: corev1.NodeStatus{
			Addresses: []corev1.NodeAddress{{Type: corev1.NodeInternalIP, Address: ip}},
		},
	}
}
