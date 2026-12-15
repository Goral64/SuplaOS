package panel

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Goral64/SuplaOS/internal/stack"
	"github.com/Goral64/SuplaOS/internal/system"
)

// Anonymous reports: when the owner turns them on, the panel sends a short
// report once a day, when the first run wizard ends and when an operation
// on add-ons fails. They tell which hardware SuplaOS runs on and where it
// trips up. Never the e-mail, passwords, addresses, names or identifiers.

var statsURL = "https://suplaos-reports.goral64.pl/reports"

// StatsSettings are the choice of the owner and the random number of this
// installation, to tell devices apart, not people.
type StatsSettings struct {
	On   bool      `yaml:"on,omitempty"`
	ID   string    `yaml:"id,omitempty"`
	Sent time.Time `yaml:"sent,omitempty"` // last daily report
}

// statsReport is what is sent; the receiver keeps only these fields.
type statsReport struct {
	Schema   int             `json:"schema"`
	ID       string          `json:"id"`
	Event    string          `json:"event"`
	Version  string          `json:"version"`
	Arch     string          `json:"arch"`
	Board    string          `json:"board"`
	Kernel   string          `json:"kernel"`
	OS       string          `json:"os"`
	CPUs     int             `json:"cpus"`
	RAM      int             `json:"ram_mb"`
	Disk     int             `json:"disk_mb"`
	Free     int             `json:"free_mb"`
	Uptime   int             `json:"uptime_h"`
	Addons   map[string]bool `json:"addons"`
	Supla    string          `json:"supla,omitempty"`
	Devices  *int            `json:"devices,omitempty"`
	Channels *int            `json:"channels,omitempty"`
	Clients  *int            `json:"clients,omitempty"`
	Job      string          `json:"job,omitempty"`
	Log      string          `json:"log,omitempty"`
}

// statsJobs are the operations whose failure is reported: those on
// add-ons. Others may carry addresses of other servers or accounts.
var statsJobs = []string{"install ", "configure ", "remove ", "start ", "stop ", "restart ", "update ",
	"apply add-on updates", "restore full backup"}

func newStatsID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// statsReport builds the report; the same one is shown to the owner and
// sent, so the two cannot differ.
func (s *Server) statsReport(ctx context.Context, event string, job *Job) statsReport {
	info := system.ReadInfo(s.cfg.Root)
	r := statsReport{
		Schema: 1, ID: s.getSettings().Stats.ID, Event: event, Version: info.Version,
		Arch: runtime.GOARCH, Board: hardware(), Kernel: readTrim("/proc/sys/kernel/osrelease"), OS: osName(),
		CPUs: info.CPUs, RAM: int(info.MemTotal >> 20), Disk: int(info.DiskTotal >> 20),
		Free: int(info.DiskFree >> 20), Uptime: int(info.Uptime / 3600), Addons: map[string]bool{},
	}
	if stk, err := s.openStack(); err == nil {
		containers, _ := stk.Containers(ctx)
		for _, a := range stk.Order() {
			ok := true
			for _, svc := range a.Services {
				i := slices.IndexFunc(containers, func(c stack.Container) bool { return c.Service == svc })
				if i < 0 || containers[i].State != "running" || containers[i].Health == "unhealthy" {
					ok = false
				}
			}
			r.Addons[a.ID] = ok
		}
		if inst, ok := stk.State.Addons[stack.SuplaID]; ok {
			if inst.Package != nil {
				r.Supla = inst.Package.Tag
			}
			if n := suplaCounts(ctx, stk); n != nil {
				r.Devices, r.Channels, r.Clients = &n[0], &n[1], &n[2]
			}
		}
	}
	if job != nil {
		job.mu.Lock()
		lines := slices.Clone(job.lines)
		job.mu.Unlock()
		r.Job = job.Title
		if len(lines) > 30 {
			lines = lines[len(lines)-30:]
		}
		r.Log = s.cleanLog(strings.Join(lines, "\n"))
	}
	return r
}

// suplaCounts returns the numbers of devices, channels and client apps in
// the Supla database, nil when it does not answer.
func suplaCounts(ctx context.Context, stk *stack.Stack) []int {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := stk.Command(ctx, "exec", "-T", "supla-db", "sh", "-c",
		`exec mariadb -N -B --user=supla --password="$MYSQL_PASSWORD" supla -e "select `+
			`(select count(*) from supla_iodevice), (select count(*) from supla_dev_channel), `+
			`(select count(*) from supla_client)"`).Output()
	if err != nil {
		return nil
	}
	f := strings.Fields(string(out))
	if len(f) != 3 {
		return nil
	}
	n := make([]int, 3)
	for i := range f {
		if n[i], err = strconv.Atoi(f[i]); err != nil {
			return nil
		}
	}
	return n
}

var (
	ipv4Re = regexp.MustCompile(`\b\d{1,3}(\.\d{1,3}){3}\b`)
	ipv6Re = regexp.MustCompile(`\b[0-9A-Fa-f]{1,4}(:[0-9A-Fa-f]{0,4}){3,7}\b`) // three colons at least: not a time
	hexRe  = regexp.MustCompile(`\b[0-9A-Fa-f]{16,}\b`)
)

// cleanLog leaves out of the lines of a log what the diagnostic report
// leaves out, and also the name of the device and addresses.
func (s *Server) cleanLog(text string) string {
	text = s.redact(text)
	if host, _ := os.Hostname(); len(host) >= 3 {
		text = strings.ReplaceAll(text, host, "[name]")
	}
	text = ipv4Re.ReplaceAllString(text, "[address]")
	text = ipv6Re.ReplaceAllString(text, "[address]")
	return hexRe.ReplaceAllString(text, "[hidden]")
}

// sendStats sends a report when the owner turned them on.
func (s *Server) sendStats(event string, job *Job) error {
	if set := s.getSettings().Stats; !set.On || set.ID == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	data, err := json.Marshal(s.statsReport(ctx, event, job))
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, statsURL, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", statsURL, resp.Status)
	}
	return nil
}

// statsJobFailed reports a failed operation on add-ons.
func (s *Server) statsJobFailed(j *Job) {
	if !slices.ContainsFunc(statsJobs, func(p string) bool { return strings.HasPrefix(j.Title, p) }) {
		return
	}
	if err := s.sendStats("job_failed", j); err != nil {
		log.Printf("anonymous report: %v", err)
	}
}

// WatchStats sends the daily report; it does not return. A report that
// did not go out is tried again an hour later.
func (s *Server) WatchStats() {
	for {
		time.Sleep(time.Hour)
		if set := s.getSettings().Stats; set.On && time.Since(set.Sent) >= 24*time.Hour {
			s.sendDaily()
		}
	}
}

// sendDaily sends the daily report and notes when.
func (s *Server) sendDaily() {
	if err := s.sendStats("daily", nil); err != nil {
		log.Printf("anonymous report: %v", err)
		return
	}
	if err := s.saveSettings(func(st *Settings) { st.Stats.Sent = time.Now() }); err != nil {
		log.Printf("anonymous report: %v", err)
	}
}

func (s *Server) getStats(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	// The number is drawn before the first look, so that the preview is
	// what will go out.
	if s.getSettings().Stats.ID == "" {
		if err := s.saveSettings(func(st *Settings) { st.Stats.ID = newStatsID() }); err != nil {
			jsonError(w, http.StatusInternalServerError, err)
			return
		}
	}
	set := s.getSettings().Stats
	preview, _ := json.MarshalIndent(s.statsReport(ctx, "daily", nil), "", "  ")
	writeJSON(w, http.StatusOK, map[string]any{"on": set.On, "preview": string(preview)})
}

// putStats turns the reports on or off; newId draws another number for
// this installation.
func (s *Server) putStats(w http.ResponseWriter, r *http.Request) {
	var req struct {
		On    bool `json:"on"`
		NewID bool `json:"newId"`
	}
	if err := readJSON(r, &req); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	turnedOn := req.On && !s.getSettings().Stats.On
	err := s.saveSettings(func(st *Settings) {
		st.Stats.On = req.On
		if st.Stats.ID == "" || req.NewID {
			st.Stats.ID = newStatsID()
		}
		if !req.On {
			st.Stats.Sent = time.Time{}
		}
	})
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	// The first report goes right away, not a day later.
	if turnedOn {
		go s.sendDaily()
	}
	s.getStats(w, r)
}
