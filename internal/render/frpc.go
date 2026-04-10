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
	ServerAddr string
	ServerPort int
	Token      string
	Proxies    []domain.DesiredProxy
}

func RenderFRPC(cfg config.Config, proxies []domain.DesiredProxy) ([]byte, error) {
	cloned := append([]domain.DesiredProxy(nil), proxies...)
	sort.Slice(cloned, func(i, j int) bool { return cloned[i].Name < cloned[j].Name })

	var buf bytes.Buffer
	data := frpcTemplateData{
		ServerAddr: cfg.FRPS.ServerAddr,
		ServerPort: cfg.FRPS.ServerPort,
		Token:      cfg.FRPS.Auth.Token,
		Proxies:    cloned,
	}
	if err := frpcTemplate.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("render frpc config: %w", err)
	}
	return buf.Bytes(), nil
}
