package discovery

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	corev1 "k8s.io/api/core/v1"

	"frpcman/internal/domain"
)

func ResolveDesiredProxies(services []corev1.Service, nodes []corev1.Node, annotationFilterEnabled bool, annotationKey string) domain.ClusterSnapshot {
	proxies := make([]domain.DesiredProxy, 0)
	nodeInfos := make([]nodeInfo, 0, len(nodes))
	for _, node := range nodes {
		if ip, ok := nodeInternalIP(node); ok {
			nodeInfos = append(nodeInfos, nodeInfo{name: node.Name, internalIP: ip})
		}
	}

	sort.Slice(nodeInfos, func(i, j int) bool {
		return nodeInfos[i].name < nodeInfos[j].name
	})

	for _, svc := range services {
		if !isExposedNodePortService(svc, annotationFilterEnabled, annotationKey) {
			continue
		}
		for _, port := range svc.Spec.Ports {
			if port.NodePort == 0 {
				continue
			}
			for _, node := range nodeInfos {
				name := sanitizeProxyName(strings.Join([]string{
					svc.Namespace,
					svc.Name,
					node.name,
					int32String(port.NodePort),
				}, "-"))
				proxies = append(proxies, domain.DesiredProxy{
					Name:       name,
					Namespace:  svc.Namespace,
					Service:    svc.Name,
					NodeName:   node.name,
					LocalIP:    node.internalIP,
					LocalPort:  port.NodePort,
					RemotePort: port.NodePort,
				})
			}
		}
	}

	sort.Slice(proxies, func(i, j int) bool {
		return proxies[i].Name < proxies[j].Name
	})

	return domain.ClusterSnapshot{
		Services:       len(services),
		Nodes:          len(nodes),
		DesiredProxies: proxies,
	}
}

type nodeInfo struct {
	name       string
	internalIP string
}

func isExposedNodePortService(svc corev1.Service, annotationFilterEnabled bool, annotationKey string) bool {
	if svc.Spec.Type != corev1.ServiceTypeNodePort {
		return false
	}
	if !annotationFilterEnabled {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(svc.Annotations[annotationKey]), "true")
}

func nodeInternalIP(node corev1.Node) (string, bool) {
	for _, addr := range node.Status.Addresses {
		if addr.Type == corev1.NodeInternalIP && addr.Address != "" {
			return addr.Address, true
		}
	}
	return "", false
}

func sanitizeProxyName(in string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(in) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "proxy"
	}
	return out
}

func int32String(v int32) string {
	return fmt.Sprintf("%d", v)
}
