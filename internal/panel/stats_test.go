package panel

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestStatsCleanLog(t *testing.T) {
	s := newServer(t)
	host, _ := os.Hostname()
	in := "12:04:31 pull from 192.168.1.20 and fe80::1c2:3ff:fe4d:5e6f, mail jan@example.com, " +
		"guid 3F2504E04F8911D39A0C0305E82C3301, at " + host + ".local, image mariadb:12.3.3"
	got := s.cleanLog(in)
	for _, leak := range []string{"192.168", "fe80", "jan@", "3F2504E0", host + ".local"} {
		if strings.Contains(got, leak) {
			t.Errorf("%q left in %q", leak, got)
		}
	}
	if !strings.Contains(got, "12:04:31") || !strings.Contains(got, "mariadb:12.3.3") {
		t.Errorf("too much left out: %q", got)
	}
}

// The receiver keeps only the fields it knows: every field sent must be
// one of them.
func TestStatsFieldsKnown(t *testing.T) {
	app, err := os.ReadFile("../../server/reports/app.py")
	if err != nil {
		t.Fatal(err)
	}
	fields := regexp.MustCompile(`(?s)FIELDS = \{(.*?)\n\}`).FindSubmatch(app)
	if fields == nil {
		t.Fatal("no FIELDS in app.py")
	}
	s := newServer(t)
	n := 1
	r := s.statsReport(t.Context(), "job_failed", nil)
	r.Supla, r.Devices, r.Channels, r.Clients, r.Job, r.Log = "v26.11", &n, &n, &n, "install supla", "x"
	data, _ := json.Marshal(r)
	var sent map[string]any
	json.Unmarshal(data, &sent)
	for key := range sent {
		if !strings.Contains(string(fields[1]), `"`+key+`":`) {
			t.Errorf("field %q unknown to the receiver", key)
		}
	}
	for _, e := range []string{"daily", "setup_done", "job_failed"} {
		if !strings.Contains(string(app), `"`+e+`"`) {
			t.Errorf("event %q unknown to the receiver", e)
		}
	}
}

// A failed operation on an add-on is reported with the end of its log,
// cleaned; other failed operations are not.
func TestStatsJobFailed(t *testing.T) {
	got := make(chan statsReport, 2)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var rep statsReport
		json.NewDecoder(r.Body).Decode(&rep)
		got <- rep
	}))
	defer srv.Close()
	old := statsURL
	statsURL = srv.URL
	defer func() { statsURL = old }()

	s := newServer(t)
	if err := s.saveSettings(func(st *Settings) { st.Stats = StatsSettings{On: true, ID: newStatsID()} }); err != nil {
		t.Fatal(err)
	}
	fail := func(title string) {
		j, err := s.jobs.start(title, func(j *Job) error {
			j.Logf("pulling from 10.0.0.7")
			return errors.New("broken")
		})
		if err != nil {
			t.Fatal(err)
		}
		for j.snapshot().State == "running" {
			time.Sleep(10 * time.Millisecond)
		}
	}
	fail("create Supla account")
	fail("install zigbee2mqtt")
	select {
	case rep := <-got:
		if rep.Event != "job_failed" || rep.Job != "install zigbee2mqtt" || strings.Contains(rep.Log, "10.0.0.7") ||
			!strings.Contains(rep.Log, "[address]") {
			t.Errorf("report: %+v", rep)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("no report")
	}
	select {
	case rep := <-got:
		t.Errorf("another report: %+v", rep)
	case <-time.After(200 * time.Millisecond):
	}
}
