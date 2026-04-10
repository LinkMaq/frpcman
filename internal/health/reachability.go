package health

import (
	"context"
	"fmt"
	"net"
	"time"

	"frpcman/internal/domain"
)

func Check(ctx context.Context, timeout time.Duration, proxy domain.DesiredProxy) error {
	address := fmt.Sprintf("%s:%d", proxy.LocalIP, proxy.LocalPort)
	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return err
	}
	_ = conn.Close()
	return nil
}
