package panel

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Goral64/SuplaOS/internal/stack"
)

const sd4lTwo = `name: Two
supla:
  server: ${SUPLA_SERVER}
  mail: ${SUPLA_EMAIL}
channels:
  - type: ThermometerParsed
  - type: VirtualRelay
`

func TestParseSd4l(t *testing.T) {
	if _, err := parseSd4l([]byte(sd4lTemplate)); err != nil {
		t.Errorf("template: %v", err)
	}
	c, err := parseSd4l([]byte(sd4lTwo))
	if err != nil || c.Name != "Two" || len(c.Channels) != 2 {
		t.Fatalf("%+v %v", c, err)
	}
	for _, bad := range []string{
		"name: [",
		"name: x\nchannels:\n  - type: VirtualRelay\n",
		"supla: {server: a, mail: b}\nchannels: []\n",
		"supla: {server: a, mail: b}\nchannels:\n  - name: x\n",
		"supla: {server: a, mail: b}\nstate_files_path: /x\nchannels:\n  - type: VirtualRelay\n",
	} {
		if _, err := parseSd4l([]byte(bad)); err == nil {
			t.Errorf("%q: no error", bad)
		}
	}
}

func TestSd4lChannelChange(t *testing.T) {
	old, _ := parseSd4l([]byte(sd4lTwo))
	for text, ok := range map[string]bool{
		sd4lTwo:                              true,
		sd4lTwo + "  - type: BinaryParsed\n": true,
		strings.Replace(sd4lTwo, "  - type: VirtualRelay\n", "", 1):                                                           false,
		strings.Replace(sd4lTwo, "type: VirtualRelay", "type: CmdRelay", 1):                                                   false,
		strings.Replace(sd4lTwo, "ThermometerParsed\n  - type: VirtualRelay", "VirtualRelay\n  - type: ThermometerParsed", 1): false,
	} {
		next, err := parseSd4l([]byte(text))
		if err != nil {
			t.Fatal(err)
		}
		if err := sd4lChannelChange(old, next); (err == nil) != ok {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func sd4lServer(t *testing.T) (*Server, *stack.Stack, http.Handler, string) {
	t.Helper()
	s := newServer(t)
	st, err := s.openStack()
	if err != nil {
		t.Fatal(err)
	}
	st.State.Addons = map[string]*stack.Installed{sd4lID: {}}
	if err := st.Save(); err != nil {
		t.Fatal(err)
	}
	return s, st, s.Handler(), s.sessions.create(false)
}

func sd4lRequest(t *testing.T, h http.Handler, token, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.AddCookie(&http.Cookie{Name: cookieName, Value: token})
	r.Header.Set("X-SuplaOS", "1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestSd4lDevicesAPI(t *testing.T) {
	_, st, h, token := sd4lServer(t)
	state := filepath.Join(sd4lStateDir(st, "two"), "var", "lib", "supla-device")
	must(t, os.MkdirAll(state, 0o700))
	must(t, writeSd4l(sd4lFile(st, "two"), []byte(sd4lTwo)))
	must(t, os.WriteFile(filepath.Join(state, "guid_auth.yaml"), []byte("guid: ABC\nauthkey: SECRET\n"), 0o600))
	must(t, os.WriteFile(filepath.Join(state, "last_state.txt"), []byte("1 Starting\n2 Registered and ready\n"), 0o600))
	must(t, writeSd4l(sd4lFile(st, "broken"), []byte("name: [")))

	w := sd4lRequest(t, h, token, "GET", "/api/sd4l/devices", "")
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "SECRET") {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	var list struct{ Devices []sd4lDevice }
	must(t, json.Unmarshal(w.Body.Bytes(), &list))
	if len(list.Devices) != 2 || list.Devices[0].Name != "broken" || list.Devices[0].Error == "" {
		t.Fatalf("%+v", list.Devices)
	}
	if d := list.Devices[1]; d.Title != "Two" || d.Channels != 2 || d.GUID != "ABC" || len(d.State) != 2 {
		t.Errorf("%+v", d)
	}

	if w := sd4lRequest(t, h, token, "GET", "/api/sd4l/devices/two", ""); !strings.Contains(w.Body.String(), "VirtualRelay") {
		t.Errorf("get: %d %s", w.Code, w.Body)
	}
	if w := sd4lRequest(t, h, token, "GET", "/api/sd4l/devices/Bad.Name", ""); w.Code != http.StatusBadRequest {
		t.Errorf("bad name: %d", w.Code)
	}
	put := func(name string, body map[string]any) *httptest.ResponseRecorder {
		data, _ := json.Marshal(body)
		return sd4lRequest(t, h, token, "PUT", "/api/sd4l/devices/"+name, string(data))
	}
	if w := put("two", map[string]any{"yaml": "name: ["}); w.Code != http.StatusBadRequest {
		t.Errorf("invalid YAML: %d", w.Code)
	}
	if w := put("two", map[string]any{"yaml": sd4lTemplate, "create": true}); w.Code != http.StatusConflict {
		t.Errorf("create over a device: %d", w.Code)
	}
	// A registered device: a channel less is refused without force.
	less := strings.Replace(sd4lTwo, "  - type: VirtualRelay\n", "", 1)
	if w := put("two", map[string]any{"yaml": less}); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), `"channels":"changed"`) {
		t.Errorf("channel removed: %d %s", w.Code, w.Body)
	}
	if data, _ := os.ReadFile(sd4lFile(st, "two")); string(data) != sd4lTwo {
		t.Errorf("file changed: %s", data)
	}

	if w := sd4lRequest(t, h, token, "DELETE", "/api/sd4l/devices/none", ""); w.Code != http.StatusNotFound {
		t.Errorf("delete missing: %d", w.Code)
	}
}

func TestSd4lNotInstalled(t *testing.T) {
	s := newServer(t)
	w := sd4lRequest(t, s.Handler(), s.sessions.create(false), "GET", "/api/sd4l/devices", "")
	if w.Code != http.StatusNotFound {
		t.Errorf("%d", w.Code)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
