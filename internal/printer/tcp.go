package printer

import (
	"context"
	"fmt"
	"net"
	"time"
)

type TCPClient struct{}

func NewTCPClient() *TCPClient {
	return &TCPClient{}
}

func (c *TCPClient) Print(ctx context.Context, ip string, port int, payload []byte, timeout time.Duration, retries int) error {
	addr := fmt.Sprintf("%s:%d", ip, port)
	var lastErr error
	for attempt := 1; attempt <= retries; attempt++ {
		dialer := net.Dialer{Timeout: timeout}
		conn, err := dialer.DialContext(ctx, "tcp", addr)
		if err != nil {
			lastErr = err
			continue
		}

		_ = conn.SetDeadline(time.Now().Add(timeout))
		if _, err := conn.Write(payload); err != nil {
			lastErr = err
			_ = conn.Close()
			continue
		}
		if err := conn.Close(); err != nil {
			lastErr = err
			continue
		}
		return nil
	}
	return fmt.Errorf("print failed after %d retries: %w", retries, lastErr)
}
