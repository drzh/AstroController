package server

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProfile(t *testing.T) {
	s, err := New("8765", filepath.Join(t.TempDir(), "demo", "preferences.json"), nil)
	if err != nil {
		t.Fatal(err)
	}
	s.sessions["test"] = time.Time{}
	check := func(id, body string, want int) string {
		t.Helper()
		method := "POST"
		if body == "" {
			method = "GET"
		}
		r := httptest.NewRequest(method, "http://localhost:8765/api/v1/profile?id="+id, strings.NewReader(body))
		r.Header.Set("Origin", "http://localhost:8765")
		r.Header.Set("Authorization", "Bearer test")
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatal(w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	id := strings.Repeat("b", 64)
	check("../prefs", "", 400)
	check("keyboard", `{"schemaVersion":1,"keys":["Escape","KeyW","KeyS","KeyA","KeyD"]}`, 400)
	check("keyboard", `{"schemaVersion":1,"keys":["ShiftLeft","KeyW","KeyS","KeyA","KeyD"]}`, 200)
	pad := `{"schemaVersion":1,"buttons":[0,1,2,3,4,5,6,8,9,12,13,14,15],"axes":[0,1,-1,-1,-1,-1],"deadZone":0.2,"hysteresis":0.05}`
	check(id, strings.Replace(pad, "1,2", "1,1", 1), 400)
	check(id, strings.Replace(pad, "0.05", "0.2", 1), 400)
	check(id, strings.Replace(pad, "5,6", "5,-1", 1), 400)
	if saved := check(id, pad, 200); check(id, "", 200) != saved {
		t.Fatal("profile mismatch")
	}
	if check(strings.Repeat("c", 64), "", 200) != "null\n" {
		t.Fatal("profile leak")
	}
}
