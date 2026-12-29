// Package transport handles one bounded exchange on an already connected
// stream or datagram socket.
package transport

import (
	"context"
	"io"
	"net"
	"time"
)

// Open must give each request its own reply channel. In particular, an
// untagged datagram from a previous query cannot satisfy a new request.
type Open func(context.Context) (net.Conn, error)

func Exchange(ctx context.Context, c net.Conn, request []byte, read func(io.Reader) ([]byte, error)) ([]byte, error) {
	defer c.Close()
	return ExchangeOnStream(ctx, c, request, read)
}

// ExchangeOnStream leaves ownership with the caller. The caller must close
// the stream on any error and serialize requests with distinct replies.
func ExchangeOnStream(ctx context.Context, c net.Conn, request []byte, read func(io.Reader) ([]byte, error)) ([]byte, error) {
	return ExchangeWithTimeout(ctx, c, request, time.Second, read)
}

// ExchangeWithTimeout applies a per-request bound without extending the
// enclosing scan's deadline. Stream ownership remains with the caller.
func ExchangeWithTimeout(ctx context.Context, c net.Conn, request []byte, limit time.Duration, read func(io.Reader) ([]byte, error)) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	deadline := time.Now().Add(limit)
	if end, ok := ctx.Deadline(); ok && end.Before(deadline) {
		deadline = end
	}
	if err := c.SetDeadline(deadline); err != nil {
		return nil, err
	}
	n, err := c.Write(request)
	if err != nil {
		return nil, err
	}
	if n != len(request) {
		return nil, io.ErrShortWrite
	}
	data, err := read(c)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return data, err
}
