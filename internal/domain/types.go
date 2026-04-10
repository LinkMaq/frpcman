package domain

type DesiredProxy struct {
	Name       string
	Namespace  string
	Service    string
	NodeName   string
	LocalIP    string
	LocalPort  int32
	RemotePort int32
}

type ClusterSnapshot struct {
	Services       int
	Nodes          int
	DesiredProxies []DesiredProxy
}
