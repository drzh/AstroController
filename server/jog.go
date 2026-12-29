package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"time"

	"astrocontroller/core/mount"
	"astrocontroller/core/safety"
	"astrocontroller/core/transport"
	"astrocontroller/drivers"
	"astrocontroller/web"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// NewJog is a separate Android launch target. It reuses the authenticated
// local session and preferences only. No HTTP path can issue a motor command.
func NewJog(port, path string, open transport.Open) (*Server, error) {
	if open == nil {
		return nil, errors.New("missing jog connector")
	}
	app, err := NewReadOnly(port, path)
	if err != nil {
		return nil, err
	}
	files, err := fs.Sub(web.Jog, "jog")
	if err != nil {
		return nil, err
	}
	app.files, err = web.Handler(files, Version)
	if err != nil {
		return nil, err
	}
	app.inspect.jog = safety.NewJog(time.Now, func(ctx context.Context) (mount.JogDevice, error) {
		c, err := open(ctx)
		if err != nil {
			return nil, err
		}
		return drivers.JogLink{ZeroProbe: drivers.ZeroProbe{Conn: c}}, nil
	})
	return app, nil
}

func (s *Server) InterruptJog() {
	if s.inspect != nil && s.inspect.jog != nil {
		s.inspect.jog.HaltJog("interrupt")
	}
}

func (x *inspection) jogSocket(parent context.Context, ws *websocket.Conn) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	defer x.jog.CloseJog()
	// One authenticated socket owns this instance for its entire lifetime.
	// Stop processing on transport loss or input outside the fixed schema.
	go func() {
		defer cancel()
		defer x.jog.HaltJog("closed")
		for {
			typ, data, err := ws.Read(ctx)
			if err != nil || typ != websocket.MessageText {
				return
			}
			var cmd safety.JogInput
			dec := json.NewDecoder(bytes.NewReader(data))
			dec.DisallowUnknownFields()
			if dec.Decode(&cmd) != nil || dec.Decode(new(any)) != io.EOF {
				return
			}
			// Rejected input is handled by the supervisor, including disarm.
			_ = x.jog.JogInput(cmd)
		}
	}()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	var old safety.JogState
	for {
		st := x.jog.JogStatus()
		if st != old {
			writeCtx, stop := context.WithTimeout(ctx, 400*time.Millisecond)
			err := wsjson.Write(writeCtx, ws, map[string]any{"jog": st, "appVersion": Version})
			stop()
			if err != nil {
				return
			}
			old = st
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
