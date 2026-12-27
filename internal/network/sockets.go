package network

import (
	"context"
	"encoding/base64"
	"io"
	"net"
	"time"
)

type SocketOptions struct {
	Mode    string // Binary / Text
	Timeout int
}

func netPayloadBytes(payload string, options SocketOptions) ([]byte, error) {
	if options.Mode == "Binary" {
		return base64.StdEncoding.DecodeString(payload)
	}
	return []byte(payload), nil
}

func netPayloadString(payload []byte, options SocketOptions) string {
	if options.Mode == "Binary" {
		return base64.StdEncoding.EncodeToString(payload)
	}
	return string(payload)
}

func (*Client) TCPPing(ctx context.Context, address string, options SocketOptions) (int64, error) {
	start := time.Now()
	dialer := net.Dialer{Timeout: Timeout(options.Timeout)}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return 0, err
	}
	defer conn.Close()

	return latency, nil
}

// DialContext only observes cancellation until the connection is established.
func dialSocket(ctx context.Context, network, address string, options SocketOptions) (net.Conn, func(), error) {
	dialer := net.Dialer{Timeout: Timeout(options.Timeout)}
	conn, err := dialer.DialContext(ctx, network, address)
	if err != nil {
		return nil, nil, err
	}
	if err := conn.SetDeadline(time.Now().Add(dialer.Timeout)); err != nil {
		conn.Close()
		return nil, nil, err
	}
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	return conn, func() {
		stop()
		conn.Close()
	}, nil
}

func (*Client) TCPRequest(ctx context.Context, address string, payload string, options SocketOptions) (string, error) {
	body, err := netPayloadBytes(payload, options)
	if err != nil {
		return "", err
	}

	conn, stop, err := dialSocket(ctx, "tcp", address, options)
	if err != nil {
		return "", err
	}
	defer stop()

	if len(body) > 0 {
		_, err = conn.Write(body)
		if err != nil {
			return "", err
		}
		if tcpConn, ok := conn.(*net.TCPConn); ok {
			_ = tcpConn.CloseWrite()
		}
	}

	resp, err := io.ReadAll(conn)
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		if netErr, ok := err.(net.Error); !ok || !netErr.Timeout() || len(resp) == 0 {
			return "", err
		}
	}

	return netPayloadString(resp, options), nil
}

func (*Client) UDPRequest(ctx context.Context, address string, payload string, options SocketOptions) (string, error) {
	body, err := netPayloadBytes(payload, options)
	if err != nil {
		return "", err
	}

	conn, stop, err := dialSocket(ctx, "udp", address, options)
	if err != nil {
		return "", err
	}
	defer stop()

	_, err = conn.Write(body)
	if err != nil {
		return "", err
	}

	buf := make([]byte, 65535)
	n, err := conn.Read(buf)
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return "", err
	}

	return netPayloadString(buf[:n], options), nil
}
