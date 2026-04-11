package render

import (
	"bytes"
	"fmt"
	"sort"
	"text/template"

	"frpcman/internal/config"
	"frpcman/internal/domain"
)

var frpcTemplate = template.Must(template.New("frpc").Parse(`serverAddr = "{{ .ServerAddr }}"
serverPort = {{ .ServerPort }}
{{- if .Token }}
auth.method = "token"
auth.token = "{{ .Token }}"
{{- end }}
{{- if .TLSEnable }}
transport.tls.enable = true
{{- end }}
{{- if .TLSServerName }}
transport.tls.serverName = "{{ .TLSServerName }}"
{{- end }}
{{- if .TLSTrustedCAFile }}
transport.tls.trustedCaFile = "{{ .TLSTrustedCAFile }}"
{{- end }}
{{- if .TLSCertFile }}
transport.tls.certFile = "{{ .TLSCertFile }}"
{{- end }}
{{- if .TLSKeyFile }}
transport.tls.keyFile = "{{ .TLSKeyFile }}"
{{- end }}

{{- range .Proxies }}
[[proxies]]
name = "{{ .Name }}"
type = "tcp"
localIP = "{{ .LocalIP }}"
localPort = {{ .LocalPort }}
remotePort = {{ .RemotePort }}

{{- end }}
`))

type frpcTemplateData struct {
	ServerAddr       string
	ServerPort       int
	Token            string
	TLSEnable        bool
	TLSServerName    string
	TLSTrustedCAFile string
	TLSCertFile      string
	TLSKeyFile       string
	Proxies          []domain.DesiredProxy
}

func RenderFRPC(cfg config.Config, proxies []domain.DesiredProxy) ([]byte, error) {
	cloned := append([]domain.DesiredProxy(nil), proxies...)
	sort.Slice(cloned, func(i, j int) bool { return cloned[i].Name < cloned[j].Name })

	var buf bytes.Buffer
	data := frpcTemplateData{
		ServerAddr:       cfg.FRPS.ServerAddr,
		ServerPort:       cfg.FRPS.ServerPort,
		Token:            cfg.FRPS.Auth.Token,
		TLSEnable:        cfg.FRPS.Transport.TLS.Enable != nil && *cfg.FRPS.Transport.TLS.Enable,
		TLSServerName:    cfg.FRPS.Transport.TLS.ServerName,
		TLSTrustedCAFile: cfg.FRPS.Transport.TLS.TrustedCAFile,
		TLSCertFile:      cfg.FRPS.Transport.TLS.CertFile,
		TLSKeyFile:       cfg.FRPS.Transport.TLS.KeyFile,
		Proxies:          cloned,
	}
	if err := frpcTemplate.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("render frpc config: %w", err)
	}
	return buf.Bytes(), nil
}
