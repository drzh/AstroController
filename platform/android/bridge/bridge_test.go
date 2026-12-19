package bridge

import (
	"astrocontroller/core/safety"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func TestWebViewLifecycle(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	for pass := range 2 {
		start, err := Start(dir)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(Stop)
		u, err := url.Parse(start)
		if err != nil || u.Hostname() != "127.0.0.1" || u.Fragment == "" {
			t.Fatal("unexpected URL")
		}
		origin := "http://" + u.Host
		var token string
		request := func(method, path, key, body string, want int, target any) {
			t.Helper()
			req, err := http.NewRequestWithContext(ctx, method, origin+"/api/v1/"+path, strings.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("X-Demo-Key", key)
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Origin", origin)
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			if res.StatusCode != want {
				t.Fatal(path, res.StatusCode)
			}
			if target != nil {
				if err = json.NewDecoder(res.Body).Decode(target); err != nil {
					t.Fatal(err)
				}
			}
		}
		request("GET", "session", "", "", 403, nil)
		var auth map[string]string
		request("GET", "session", u.Fragment, "", 200, &auth)
		token = auth["token"]
		c, _, err := websocket.Dial(ctx, "ws://"+u.Host+"/api/v1/ws", &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {origin}}})
		if err != nil {
			t.Fatal(err)
		}
		if err = wsjson.Write(ctx, c, auth); err != nil {
			t.Fatal(err)
		}
		var initial struct{ State safety.Status }
		if err = wsjson.Read(ctx, c, &initial); err != nil {
			t.Fatal(err)
		}
		if initial.State.Motion != "OFF" || initial.State.Connection != "DISCONNECTED" {
			t.Fatal(initial)
		}
		var result safety.Status
		for i, path := range []string{"connect", "authorize", "tracking"} {
			body := fmt.Sprintf(`{"seq":%d,"generation":%d,"sentAt":%d,"mode":"solar"}`, i+1, i+1, time.Now().UnixMilli())
			request("POST", path, "", body, 200, &result)
		}
		if result.Motion != "TRACKING" {
			t.Fatal(pass, result)
		}
		Stop()
		for {
			if _, _, err = c.Read(ctx); err != nil {
				break
			}
		}
		if ctx.Err() != nil {
			t.Fatal("WebSocket survived pause")
		}
		c.CloseNow()
	}
}
