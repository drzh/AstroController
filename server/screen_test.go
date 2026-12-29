package server

import (
	"context"
	"net"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestScreenOption(t *testing.T) {
	for _, mode := range []string{"demo", "inspect", "stopcheck"} {
		path := filepath.Join(t.TempDir(), mode, "prefs.json")
		build := func() *Server {
			var s *Server
			var err error
			if mode == "demo" {
				s, err = New("8765", path, nil)
			} else if mode == "stopcheck" {
				s, err = NewZeroCheck("8765", path, func(context.Context) (net.Conn, error) { t.Fatal("display opened a connection"); return nil, ErrWiFi })
			} else {
				s, err = NewReadOnly("8765", path)
			}
			if err != nil {
				t.Fatal(err)
			}
			s.sessions["local"] = time.Time{}
			if s.inspect != nil {
				s.inspect.clients["local"] = &inspectionClient{Generation: 1}
			}
			return s
		}
		var states []bool
		apply := func(v bool) { states = append(states, v) }
		s := build()
		s.AttachDisplay(apply)
		for _, bad := range []string{`{}`, `{"enabled":null}`, `{"enabled":"yes"}`, `{"enabled":true,"speed":1}`} {
			if postLocal(s, "screen", bad).Code != 400 {
				t.Fatal(bad)
			}
		}
		if postLocal(s, "screen", `{"enabled":true}`).Code != 200 {
			t.Fatal("on")
		}
		config := `{"language":"en","theme":"day"}`
		if mode == "demo" {
			config = `{"schemaVersion":1,"language":"en","theme":"day"}`
		}
		if postLocal(s, "config", config).Code != 200 {
			t.Fatal("config")
		}
		next := build()
		next.AttachDisplay(apply)
		if postLocal(next, "screen", `{"enabled":false}`).Code != 200 {
			t.Fatal("off")
		}
		build().AttachDisplay(apply)
		if !reflect.DeepEqual(states, []bool{false, true, true, false, false}) {
			t.Fatal(mode, states)
		}
	}
}
