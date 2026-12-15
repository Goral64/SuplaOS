package panel

import (
	"bufio"
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Goral64/SuplaOS/internal/addon"
	"github.com/Goral64/SuplaOS/internal/stack"
	"github.com/Goral64/SuplaOS/internal/system"
)

// --- Session ---------------------------------------------------------------

func (s *Server) getSession(w http.ResponseWriter, r *http.Request) {
	ses := s.sessions.get(r)
	st := s.getSettings()
	writeJSON(w, http.StatusOK, map[string]any{
		"loggedIn":   ses != nil,
		"mustChange": ses != nil && ses.MustChange,
		"lang":       st.Lang,
		"setupDone":  st.SetupDone,
		"user":       system.User,
		"boot":       system.BootID(),
	})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req struct{ Password string }
	if err := readJSON(r, &req); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	ip := clientIP(r)
	if s.sessions.throttled(ip) {
		jsonError(w, http.StatusTooManyRequests, errors.New("too many attempts, wait a moment"))
		return
	}
	ok, err := system.CheckPassword(req.Password)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	s.sessions.result(ip, ok)
	if !ok {
		jsonError(w, http.StatusUnauthorized, errors.New("wrong password"))
		return
	}
	mustChange := req.Password == system.DefaultPassword
	setCookie(w, s.sessions.create(mustChange), int(sessionTimeout.Seconds()))
	writeJSON(w, http.StatusOK, map[string]any{"mustChange": mustChange})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	s.sessions.delete(r)
	setCookie(w, "", -1)
	writeJSON(w, http.StatusOK, map[string]any{})
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	var req struct{ Current, New string }
	if err := readJSON(r, &req); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	ok, err := system.CheckPassword(req.Current)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	if !ok {
		jsonError(w, http.StatusBadRequest, errors.New("wrong current password"))
		return
	}
	if req.New == system.DefaultPassword || req.New == req.Current {
		jsonError(w, http.StatusBadRequest, errors.New("choose a new password"))
		return
	}
	if err := system.SetPassword(req.New); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	s.sessions.passwordChanged(r)
	writeJSON(w, http.StatusOK, map[string]any{})
}

// --- System ----------------------------------------------------------------

func (s *Server) getSystem(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, system.ReadInfo(s.cfg.Root))
}

func (s *Server) power(w http.ResponseWriter, r *http.Request) {
	switch r.PathValue("action") {
	case "reboot":
		system.Reboot()
	case "poweroff":
		system.Poweroff()
	default:
		http.NotFound(w, r)
		return
	}
	// The interface waits for another boot ID to know the system is back.
	writeJSON(w, http.StatusOK, map[string]any{"boot": system.BootID()})
}

func (s *Server) getSettingsAPI(w http.ResponseWriter, r *http.Request) {
	st := s.getSettings()
	host, _ := os.Hostname()
	writeJSON(w, http.StatusOK, map[string]any{
		"lang": st.Lang, "setupDone": st.SetupDone,
		"timezone": system.Timezone(), "hostname": host,
	})
}

func (s *Server) putSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Lang      *string `json:"lang"`
		SetupDone *bool   `json:"setupDone"`
		Timezone  *string `json:"timezone"`
		Hostname  *string `json:"hostname"`
	}
	if err := readJSON(r, &req); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	// Only the language may be changed before the default password.
	if ses := s.sessions.get(r); ses.MustChange && (req.SetupDone != nil || req.Timezone != nil || req.Hostname != nil) {
		jsonError(w, http.StatusForbidden, errors.New("change the default password first"))
		return
	}
	if req.Lang != nil {
		if err := system.SetLanguage(*req.Lang); err != nil {
			jsonError(w, http.StatusBadRequest, err)
			return
		}
	}
	if req.Timezone != nil && *req.Timezone != system.Timezone() {
		if err := system.SetTimezone(*req.Timezone); err != nil {
			jsonError(w, http.StatusBadRequest, err)
			return
		}
		// The Wi-Fi follows the radio rules of the country of the zone.
		if err := system.ApplyWifiCountry(); err != nil {
			log.Printf("wifi country: %v", err)
		}
	}
	if req.Hostname != nil {
		if host, _ := os.Hostname(); host != *req.Hostname {
			if err := system.SetHostname(*req.Hostname); err != nil {
				jsonError(w, http.StatusBadRequest, err)
				return
			}
			// The browser moves to the new name right away.
			if err := s.renewCertificates(false); err != nil {
				log.Printf("certificates: %v", err)
			}
		}
	}
	firstRun := req.SetupDone != nil && *req.SetupDone && !s.getSettings().SetupDone
	err := s.saveSettings(func(st *Settings) {
		if req.Lang != nil {
			st.Lang = *req.Lang
		}
		if req.SetupDone != nil {
			st.SetupDone = *req.SetupDone
		}
	})
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	if firstRun {
		go func() {
			if err := s.sendStats("setup_done", nil); err != nil {
				log.Printf("anonymous report: %v", err)
			}
		}()
	}
	s.getSettingsAPI(w, r)
}

func (s *Server) getTimezones(w http.ResponseWriter, r *http.Request) {
	list, err := system.Timezones()
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) getNetwork(w http.ResponseWriter, r *http.Request) {
	n, err := system.ReadNetwork()
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, n)
}

func (s *Server) putNetwork(w http.ResponseWriter, r *http.Request) {
	var n system.Network
	if err := readJSON(r, &n); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	if err := n.Validate(); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	// The address may change: answer first, apply a moment later.
	go func() {
		time.Sleep(time.Second)
		if err := system.ApplyNetwork(&n); err != nil {
			log.Printf("network: %v", err)
		}
	}()
	writeJSON(w, http.StatusOK, map[string]any{})
}

func (s *Server) getWifi(w http.ResponseWriter, r *http.Request) {
	wf, err := system.ReadWifi()
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, wf)
}

// wifiDevice returns the Wi-Fi interface and whether this request came
// over it: then a change may cut the panel off before it answers.
func wifiDevice(r *http.Request) (string, bool, error) {
	wf, err := system.ReadWifi()
	if err != nil {
		return "", false, err
	}
	if wf.Device == "" {
		return "", false, errors.New("no Wi-Fi card found")
	}
	ip, _, _ := strings.Cut(wf.Address, "/")
	local, _ := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
	over := false
	if a, ok := local.(*net.TCPAddr); ok && ip != "" {
		over = a.IP.Equal(net.ParseIP(ip))
	}
	return wf.Device, over, nil
}

func (s *Server) scanWifi(w http.ResponseWriter, r *http.Request) {
	dev, _, err := wifiDevice(r)
	if err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	list, err := system.ScanWifi(dev)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// wifiChange runs a change of the Wi-Fi and answers when it is done, or
// right away when the panel is opened over Wi-Fi (async in the answer):
// the change may cut it off.
func wifiChange(w http.ResponseWriter, r *http.Request, change func(dev string) error) {
	dev, over, err := wifiDevice(r)
	if err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	if over {
		go func() {
			time.Sleep(time.Second)
			if err := change(dev); err != nil {
				log.Printf("wifi: %v", err)
			}
		}()
		writeJSON(w, http.StatusOK, map[string]any{"async": true})
		return
	}
	if err := change(dev); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{})
}

func (s *Server) connectWifi(w http.ResponseWriter, r *http.Request) {
	var c system.WifiConnect
	if err := readJSON(r, &c); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	if err := c.Validate(); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	wifiChange(w, r, func(dev string) error { return system.ConnectWifi(dev, &c) })
}

func (s *Server) disconnectWifi(w http.ResponseWriter, r *http.Request) {
	wifiChange(w, r, system.DisconnectWifi)
}

func (s *Server) connectSavedWifi(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	wifiChange(w, r, func(dev string) error { return system.ConnectSavedWifi(dev, name) })
}

func (s *Server) putSavedWifi(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Autoconnect bool `json:"autoconnect"`
	}
	if err := readJSON(r, &req); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	if err := system.SetWifiAutoconnect(r.PathValue("name"), req.Autoconnect); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{})
}

func (s *Server) forgetWifi(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	wifiChange(w, r, func(string) error { return system.ForgetWifi(name) })
}

// getSerial lists serial devices for the ZigBee coordinator, by id first.
func (s *Server) getSerial(w http.ResponseWriter, r *http.Request) {
	type dev struct {
		Path   string `json:"path"`
		Target string `json:"target"`
	}
	list := []dev{}
	byID, _ := filepath.Glob("/dev/serial/by-id/*")
	seen := map[string]bool{}
	for _, p := range byID {
		t, _ := filepath.EvalSymlinks(p)
		seen[t] = true
		list = append(list, dev{p, t})
	}
	for _, pattern := range []string{"/dev/ttyUSB*", "/dev/ttyACM*"} {
		m, _ := filepath.Glob(pattern)
		for _, p := range m {
			if !seen[p] {
				list = append(list, dev{p, p})
			}
		}
	}
	writeJSON(w, http.StatusOK, list)
}

// --- Add-ons ---------------------------------------------------------------

type optionDTO struct {
	addon.Option
	Default string `json:"default"`
}

type addonDTO struct {
	ID          string            `json:"id"`
	Name        addon.Text        `json:"name"`
	Description addon.Text        `json:"description"`
	Installed   bool              `json:"installed"`
	Requires    []string          `json:"requires"`
	Recommends  []string          `json:"recommends"`
	Options     []optionDTO       `json:"options"`
	Values      map[string]string `json:"values"`
	Web         *webDTO           `json:"web"`
	Backup      bool              `json:"backup"`
	Downloads   []addon.Download  `json:"downloads"`
	Containers  []stack.Container `json:"containers"`
	// Update: newer images in the registry, see addonImages.
	Update string                 `json:"update"`
	Images map[string]stack.Image `json:"images"`
}

type webDTO struct {
	Scheme string `json:"scheme"`
	Port   string `json:"port"`
	Path   string `json:"path"`
	// URL opens it from the browser of the request.
	URL string `json:"url"`
}

// webURL is the address of the web interface of a seen from the browser
// that opened the panel at host.
func (s *Server) webURL(st *stack.Stack, a *addon.Addon, host string, named map[string]string) string {
	if u := named[a.ID]; u != "" {
		return u
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	// The port is an option of the add-on.
	values := st.Values(a)
	port := os.Expand(a.Web.Port, func(k string) string { return values[k] })
	return a.Web.URLScheme() + "://" + net.JoinHostPort(host, port) + webPath(a)
}

func webPath(a *addon.Addon) string {
	if a.Web.Path == "" {
		return "/"
	}
	return a.Web.Path
}

func (s *Server) getAddons(w http.ResponseWriter, r *http.Request) {
	st, err := s.openStack()
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	containers, err := st.Containers(ctx)
	if err != nil {
		log.Printf("containers: %v", err)
	}
	named := s.namedURLs(st, r.Host)
	byService := map[string]stack.Container{}
	for _, c := range containers {
		byService[c.Service] = c
	}
	list := []addonDTO{}
	for _, id := range st.Catalog.IDs() {
		a := st.Catalog[id]
		d := addonDTO{ID: id, Name: a.Name, Description: a.Description, Installed: st.IsInstalled(id),
			Requires: nonNil(a.Requires), Recommends: nonNil(a.Recommends), Backup: a.Backup != nil,
			Values: map[string]string{}, Options: []optionDTO{}, Containers: []stack.Container{},
			Downloads: []addon.Download{}}
		values := st.Values(a)
		for i := range a.Options {
			o := &a.Options[i]
			if o.Type == addon.TypeSecret {
				continue
			}
			od := optionDTO{Option: *o, Default: stack.DefaultValue(o)}
			// Passwords are sent too: the panel is for the device owner, who
			// needs e.g. the MQTT password for other devices.
			if d.Installed {
				d.Values[o.Key] = values[o.Key]
			}
			d.Options = append(d.Options, od)
		}
		if d.Installed {
			d.Images, d.Update = s.addonImages(a.Services)
			if id == stack.SuplaID {
				d.Update = s.suplaUpdateState()
			}
			for _, svc := range a.Services {
				if c, ok := byService[svc]; ok {
					d.Containers = append(d.Containers, c)
				} else {
					d.Containers = append(d.Containers, stack.Container{Service: svc, State: "missing"})
				}
			}
			for _, dl := range a.Downloads {
				if _, err := os.Stat(filepath.Join(st.Dir(), dl.File)); err == nil {
					d.Downloads = append(d.Downloads, dl)
				}
			}
			if a.Web != nil {
				d.Web = &webDTO{Scheme: a.Web.URLScheme(), Port: st.Expand(a.Web.Port), Path: a.Web.Path,
					URL: s.webURL(st, a, r.Host, named)}
			}
		}
		list = append(list, d)
	}
	writeJSON(w, http.StatusOK, list)
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// stackJob runs fn on a freshly opened, locked stack as a job, with the
// docker compose output in the job log.
func (s *Server) stackJob(w http.ResponseWriter, title string, fn func(st *stack.Stack, j *Job) error) {
	j, err := s.startStackJob(title, fn)
	writeJob(w, j, err)
}

func (s *Server) startStackJob(title string, fn func(st *stack.Stack, j *Job) error) (*Job, error) {
	return s.jobs.start(title, func(j *Job) error {
		st, err := s.openStack()
		if err != nil {
			return err
		}
		st.Stdout, st.Stderr, st.Stdin = j, j, strings.NewReader("")
		if err := st.Lock(); err != nil {
			return err
		}
		defer st.Unlock()
		// Add-ons may have been installed, removed or got another port.
		defer func() { go s.updateProxies() }()
		if err := fn(st, j); err != nil {
			j.Logf("Error: %v", err)
			return err
		}
		return nil
	})
}

// readValues reads option values from the request.
func readValues(r *http.Request) (map[string]string, error) {
	var req struct {
		Values map[string]string `json:"values"`
	}
	if err := readJSON(r, &req); err != nil {
		return nil, err
	}
	if req.Values == nil {
		req.Values = map[string]string{}
	}
	return req.Values, nil
}

// dropUnchanged removes values equal to the stored ones, so that only real
// changes are applied.
func dropUnchanged(st *stack.Stack, a *addon.Addon, set map[string]string) {
	if !st.IsInstalled(a.ID) {
		return
	}
	values := st.Values(a)
	for k, v := range set {
		if values[k] == v {
			delete(set, k)
		}
	}
}

// summary ends a job with the add-on state and the address of its
// interface, as seen from the browser.
func (s *Server) summary(st *stack.Stack, j *Job, id, host string) {
	a := st.Catalog[id]
	j.Logf("")
	j.Logf("%s is running.", a.Name.In("en"))
	if a.Web != nil {
		j.Logf("Open: %s", s.webURL(st, a, host, s.namedURLs(st, host)))
	}
}

// installAddon installs an add-on; for Supla also the first account, when
// one is given.
func (s *Server) installAddon(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct {
		Values  map[string]string `json:"values"`
		Account *suplaAccount     `json:"account"`
	}
	if err := readJSON(r, &req); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	set := req.Values
	if set == nil {
		set = map[string]string{}
	}
	if req.Account != nil {
		err := req.Account.check()
		if err == nil && id != "supla" {
			err = errors.New("only Supla has accounts")
		}
		if err != nil {
			jsonError(w, http.StatusBadRequest, err)
			return
		}
	}
	s.stackJob(w, "install "+id, func(st *stack.Stack, j *Job) error {
		a := st.Catalog[id]
		if a == nil {
			return fmt.Errorf("unknown add-on %q", id)
		}
		dropUnchanged(st, a, set)
		j.Logf("Installing %s", id)
		fresh := st.State.Removed[id] == nil
		if err := st.Install(id, set); err != nil {
			return err
		}
		if err := st.Up(); err != nil {
			return err
		}
		if err := st.Verify(id); err != nil {
			s.checkImagesAfter(j)
			return err
		}
		if id == stack.SuplaID && fresh {
			raiseNewDatabase(st, j)
		}
		if req.Account != nil {
			if err := req.Account.create(st, j); err != nil {
				return err
			}
		}
		s.checkImagesAfter(j)
		s.summary(st, j, id, r.Host)
		return nil
	})
}

// raiseNewDatabase installs the newer database of the release of a Supla
// just installed; when that fails, Supla works on the one it has and the
// update waits on the Updates page as before.
func raiseNewDatabase(st *stack.Stack, j *Job) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if _, err := st.RaiseNewDatabase(ctx); err != nil {
		j.Logf("The newer database is not installed (%v), it waits on the Updates page", err)
	}
}

func (s *Server) configAddon(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	set, err := readValues(r)
	if err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	s.stackJob(w, "configure "+id, func(st *stack.Stack, j *Job) error {
		a := st.Catalog[id]
		if a == nil || !st.IsInstalled(id) {
			return fmt.Errorf("%s is not installed", id)
		}
		dropUnchanged(st, a, set)
		if len(set) == 0 {
			j.Logf("No changes.")
			return nil
		}
		if err := st.Configure(id, set); err != nil {
			return err
		}
		if err := st.Up(); err != nil {
			return err
		}
		s.checkImagesAfter(j)
		s.summary(st, j, id, r.Host)
		return nil
	})
}

// getOwn returns the own variables and compose file of an add-on, with the
// compose files they go over.
func (s *Server) getOwn(w http.ResponseWriter, r *http.Request) {
	st, err := s.openStack()
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	id := r.PathValue("id")
	inst := st.State.Addons[id]
	if inst == nil {
		jsonError(w, http.StatusNotFound, fmt.Errorf("%s is not installed", id))
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"env": inst.OwnEnv, "compose": inst.OwnCompose})
}

// setOwn keeps the own variables and compose file of an add-on and
// recreates what they change.
func (s *Server) setOwn(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct {
		Env     string `json:"env"`
		Compose string `json:"compose"`
	}
	if err := readJSON(r, &req); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	s.stackJob(w, "configure "+id, func(st *stack.Stack, j *Job) error {
		inst := st.State.Addons[id]
		if inst == nil {
			return fmt.Errorf("%s is not installed", id)
		}
		oldEnv, oldCompose := inst.OwnEnv, inst.OwnCompose
		if err := st.SetOwn(id, req.Env, req.Compose); err != nil {
			return err
		}
		err := st.Up()
		if err != nil {
			// docker compose config does not check everything: what does
			// not start goes back.
			j.Logf("Going back to the previous own settings")
			if rerr := st.SetOwn(id, oldEnv, oldCompose); rerr == nil {
				st.Up()
			}
		}
		return err
	})
}

func (s *Server) removeAddon(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct{ Purge bool }
	if err := readJSON(r, &req); err != nil && !errors.Is(err, io.EOF) {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	s.stackJob(w, "remove "+id, func(st *stack.Stack, j *Job) error {
		if d := st.Dependents(id); len(d) > 0 {
			return fmt.Errorf("%s is required by %s, remove it first", id, strings.Join(d, ", "))
		}
		services, err := st.Services(id)
		if err != nil {
			return err
		}
		if err := st.Compose(append([]string{"rm", "--stop", "--force"}, services...)...); err != nil {
			return err
		}
		if err := st.Remove(id); err != nil {
			return err
		}
		if len(st.State.Addons) > 0 {
			if err := st.Up(); err != nil {
				return err
			}
		} else {
			st.RemoveNetwork()
		}
		if req.Purge {
			j.Logf("Deleting the data of %s", id)
			return st.Purge(id)
		}
		return nil
	})
}

func (s *Server) addonAction(w http.ResponseWriter, r *http.Request) {
	id, action := r.PathValue("id"), r.PathValue("action")
	switch action {
	case "start", "stop", "restart", "update", "backup":
	default:
		http.NotFound(w, r)
		return
	}
	s.stackJob(w, action+" "+id, func(st *stack.Stack, j *Job) error {
		services, err := st.Services(id)
		if err != nil {
			return err
		}
		switch action {
		case "start":
			return st.Compose(append([]string{"up", "-d"}, services...)...)
		case "stop", "restart":
			return st.Compose(append([]string{action}, services...)...)
		case "update":
			if id == stack.SuplaID {
				// Never by services: only the whole package, on a release.
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
				defer cancel()
				err := st.UpgradeSupla(ctx, "")
				s.checkImagesAfter(j)
				return err
			}
			if st.Catalog[id].Backup != nil {
				path, err := st.Backup(id)
				if err != nil {
					return err
				}
				j.Logf("Backup saved to %s", path)
			}
			if err := st.Compose(append([]string{"pull"}, services...)...); err != nil {
				return err
			}
			if err := st.Compose(append([]string{"up", "-d"}, services...)...); err != nil {
				return err
			}
			s.checkImagesAfter(j)
			return st.Verify(id)
		default: // backup
			path, err := st.Backup(id)
			if err != nil {
				return err
			}
			j.Logf("Backup saved to %s", path)
			return nil
		}
	})
}

// addonLogs streams docker compose logs of the add-on as server-sent
// events until the browser goes away.
func (s *Server) addonLogs(w http.ResponseWriter, r *http.Request) {
	st, err := s.openStack()
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	services, err := st.Services(r.PathValue("id"))
	if err != nil {
		jsonError(w, http.StatusNotFound, err)
		return
	}
	tail := r.URL.Query().Get("tail")
	if _, err := strconv.Atoi(tail); err != nil {
		tail = "200"
	}
	cmd := st.Command(r.Context(), append([]string{"logs", "-f", "--no-color", "--tail", tail}, services...)...)
	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	if err := cmd.Start(); err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	go func() {
		cmd.Wait()
		pw.Close()
	}()
	sse := newSSE(w)
	sc := bufio.NewScanner(pr)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		sse.send("line", stripANSI(sc.Text()))
	}
	sse.send("end", "")
}

// downloadFile serves a file listed in downloads of an installed add-on.
func (s *Server) downloadFile(w http.ResponseWriter, r *http.Request) {
	st, err := s.openStack()
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	a := st.Catalog[r.PathValue("id")]
	if a == nil || !st.IsInstalled(a.ID) {
		jsonError(w, http.StatusNotFound, errors.New("add-on not installed"))
		return
	}
	i, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || i < 0 || i >= len(a.Downloads) {
		jsonError(w, http.StatusNotFound, errors.New("no such file"))
		return
	}
	p := filepath.Join(st.Dir(), a.Downloads[i].File)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", a.ID+"-"+filepath.Base(p)))
	// The files change, e.g. a new CA for devices: without it browsers
	// keep an old one for days, guessing from Last-Modified.
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, p)
}

// suplaUsers tells how many accounts the Supla database has; the panel
// offers creating one only when there is none (or registration is on).
func (s *Server) suplaUsers(w http.ResponseWriter, r *http.Request) {
	st, err := s.openStack()
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	if !st.IsInstalled("supla") {
		jsonError(w, http.StatusNotFound, errors.New("supla is not installed"))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	cmd := st.Command(ctx, "exec", "-T", "supla-db", "sh", "-c",
		`exec mariadb -N -B --user=supla --password="$MYSQL_PASSWORD" supla -e "select count(*) from supla_user"`)
	out, err := cmd.Output()
	if err != nil {
		jsonError(w, http.StatusServiceUnavailable, fmt.Errorf("database not available: %w", err))
		return
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"count": n})
}

// suplaServer is the address devices set as the server: one the
// certificate of supla-server (port 2016) has, which devices with Custom
// CA check. The Cloud address when it has it (without the port, which is
// the one of the Cloud), else the IP address of the device. The CA of the
// device signs only .local names and private addresses, so not a domain.
func (s *Server) suplaServer(w http.ResponseWriter, r *http.Request) {
	st, err := s.openStack()
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	if !st.IsInstalled("supla") {
		jsonError(w, http.StatusNotFound, errors.New("supla is not installed"))
		return
	}
	data, err := os.ReadFile(filepath.Join(st.Dir(), "ssl", "server", "cert.crt"))
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	host, _ := cloudHost(st.Values(st.Catalog["supla"])["SUPLA_HOST_ADDRESS"])
	server, covered := serverAddress(data, host)
	writeJSON(w, http.StatusOK, map[string]any{"server": server, "cloud": host, "covered": covered})
}

// serverAddress returns host when the certificate (PEM) has it, else the
// first address of the certificate that is not of the device itself.
func serverAddress(pemData []byte, host string) (string, bool) {
	block, _ := pem.Decode(pemData)
	if block == nil {
		return host, false
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return host, false
	}
	if cert.VerifyHostname(host) == nil {
		return host, true
	}
	for _, ip := range cert.IPAddresses {
		if !ip.IsLoopback() {
			return ip.String(), false
		}
	}
	for _, name := range cert.DNSNames {
		if name != "localhost" && name != "supla-server.local" {
			return name, false
		}
	}
	return host, false
}

// suplaAccount is a Supla Cloud account to create.
type suplaAccount struct{ Email, Password string }

func (a *suplaAccount) check() error {
	if !strings.Contains(a.Email, "@") || len(a.Password) < 8 {
		return errors.New("e-mail and a password of at least 8 characters are required")
	}
	return nil
}

func (a *suplaAccount) create(st *stack.Stack, j *Job) error {
	j.Logf("Creating the account %s", a.Email)
	if err := st.Run("supla", "console", []string{"supla:user:create", a.Email, a.Password}); err != nil {
		// Not the error itself: it has the command, with the password.
		return fmt.Errorf("creating the account %s: %w", a.Email, errors.Unwrap(err))
	}
	// E.g. MQTT turned on for the new account.
	st.QueueAfter("supla", "SUPLA_MQTT_BROKER_ENABLED")
	return st.RunAfter()
}

func (s *Server) createSuplaUser(w http.ResponseWriter, r *http.Request) {
	var req suplaAccount
	if err := readJSON(r, &req); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	if err := req.check(); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	s.stackJob(w, "create Supla account", func(st *stack.Stack, j *Job) error {
		return req.create(st, j)
	})
}

// --- Updates ---------------------------------------------------------------

func (s *Server) getUpdates(w http.ResponseWriter, r *http.Request) {
	u, err := system.ReadUpdates()
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	pending := []string{}
	type imagesDTO struct {
		ID     string                 `json:"id"`
		Name   addon.Text             `json:"name"`
		Images map[string]stack.Image `json:"images"`
	}
	images := []imagesDTO{}
	if st, err := s.openStack(); err == nil {
		if p, err := st.Pending(); err == nil && p != nil {
			pending = p
		}
		for _, a := range st.Order() {
			if a.ID == stack.SuplaID {
				continue // only as a whole, on its own card
			}
			if imgs, update := s.addonImages(a.Services); update == "available" {
				images = append(images, imagesDTO{a.ID, a.Name, imgs})
			}
		}
	}
	s.images.mu.Lock()
	var checked *time.Time
	if !s.images.checked.IsZero() {
		t := s.images.checked
		checked = &t
	}
	s.images.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"system": u, "addons": pending,
		"images": images, "imagesChecked": checked})
}

// checkUpdates downloads the package lists as a job.
func (s *Server) checkUpdates(w http.ResponseWriter, r *http.Request) {
	j, err := s.jobs.start("check for updates", func(j *Job) error {
		if err := system.CheckUpdates(j); err != nil {
			return err
		}
		j.Logf("Checking add-on images...")
		s.checkImagesAfter(j)
		return nil
	})
	if err != nil {
		jsonError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusAccepted, j.snapshot())
}

// startUpgrade starts the system update. It runs apart from the panel,
// which it may restart; the browser follows /api/updates/log.
func (s *Server) startUpgrade(w http.ResponseWriter, r *http.Request) {
	if j := s.jobs.current(); j != nil {
		jsonError(w, http.StatusConflict, errBusy{j})
		return
	}
	if err := system.StartUpgrade(); err != nil {
		jsonError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{})
}

func (s *Server) setAutoUpdates(w http.ResponseWriter, r *http.Request) {
	var req struct{ Enabled bool }
	if err := readJSON(r, &req); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	if err := system.SetAutoUpgrades(req.Enabled); err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": system.AutoUpgrades()})
}

func (s *Server) upgradeLog(w http.ResponseWriter, r *http.Request) {
	offset, _ := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
	text, next, err := system.UpgradeLog(offset)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	state := ""
	if u, err := system.ReadUpdates(); err == nil {
		state = u.State
	}
	writeJSON(w, http.StatusOK, map[string]any{"text": stripANSI(text), "offset": next, "state": state})
}

// applyAddons puts new versions of add-on files in place, after a backup
// of the add-ons that have one.
func (s *Server) applyAddons(w http.ResponseWriter, r *http.Request) {
	s.stackJob(w, "apply add-on updates", s.applyPending)
}

// applyPending puts new add-on files in place, after backups: their
// containers are recreated.
func (s *Server) applyPending(st *stack.Stack, j *Job) error {
	pending, err := st.Pending()
	if err != nil {
		return err
	}
	for _, id := range pending {
		if st.Catalog[id].Backup != nil {
			path, err := st.Backup(id)
			if err != nil {
				return err
			}
			j.Logf("Backup saved to %s", path)
		}
	}
	j.Logf("Applying: %s", strings.Join(pending, ", "))
	if err := st.Refetch(); err != nil {
		return err
	}
	if err := st.Apply(); err != nil {
		return err
	}
	if err := st.Up(); err != nil {
		return err
	}
	s.checkImagesAfter(j)
	if err := st.Verify(pending...); err != nil {
		return err
	}
	return nil
}

// ApplyPending applies new add-on files brought by an update of SuplaOS,
// once apt is done with it (the panel restarts in the middle of the update,
// Docker may still be updated after it). While SuplaOS is 0.x this happens
// on its own instead of waiting for Apply on the Updates page.
func (s *Server) ApplyPending() {
	for system.PackagesBusy() {
		time.Sleep(10 * time.Second)
	}
	st, err := s.openStack()
	if err != nil {
		log.Printf("apply: %v", err)
		return
	}
	pending, err := st.Pending()
	if err != nil || len(pending) == 0 {
		return
	}
	log.Printf("applying new files of %s", strings.Join(pending, ", "))
	for {
		_, err := s.startStackJob("apply add-on updates", s.applyPending)
		var busy errBusy
		if !errors.As(err, &busy) {
			if err != nil {
				log.Printf("apply: %v", err)
			}
			return
		}
		time.Sleep(10 * time.Second)
	}
}

// --- Backups ---------------------------------------------------------------

func (s *Server) backupPath(name string) (string, error) {
	if name != filepath.Base(name) || strings.HasPrefix(name, ".") {
		return "", errors.New("invalid name")
	}
	return filepath.Join(s.cfg.Root, "backups", name), nil
}

func (s *Server) getBackups(w http.ResponseWriter, r *http.Request) {
	type entry struct {
		Name  string    `json:"name"`
		Addon string    `json:"addon"`
		Size  int64     `json:"size"`
		Time  time.Time `json:"time"`
		// Full: a full backup of the device.
		Full bool `json:"full"`
	}
	st, err := s.openStack()
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	list := []entry{}
	entries, _ := os.ReadDir(filepath.Join(s.cfg.Root, "backups"))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue // upload in progress
		}
		if info, err := e.Info(); err == nil && info.Mode().IsRegular() {
			list = append(list, entry{e.Name(), st.Catalog.BackupOwner(e.Name()), info.Size(), info.ModTime(), stack.IsFullBackup(e.Name())})
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Time.After(list[j].Time) })
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) downloadBackup(w http.ResponseWriter, r *http.Request) {
	p, err := s.backupPath(r.PathValue("name"))
	if err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filepath.Base(p)))
	http.ServeFile(w, r, p)
}

func (s *Server) deleteBackup(w http.ResponseWriter, r *http.Request) {
	p, err := s.backupPath(r.PathValue("name"))
	if err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	if err := os.Remove(p); err != nil {
		jsonError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{})
}

// maxBackup limits uploaded backups.
const maxBackup = 4 << 30

// uploadBackup saves a backup sent as the request body, ?name= is its file
// name. Names get the add-on prefix, so the backup shows up with it.
func (s *Server) uploadBackup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	st, err := s.openStack()
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	if a := st.Catalog[id]; a == nil || a.Backup == nil {
		http.NotFound(w, r)
		return
	}
	name := filepath.Base(r.URL.Query().Get("name"))
	if !strings.HasSuffix(name, ".gz") {
		jsonError(w, http.StatusBadRequest, errors.New("a backup is a .gz file"))
		return
	}
	if st.Catalog.BackupOwner(name) != id {
		name = id + "-" + name
	}
	p, err := s.backupPath(name)
	if err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	if _, err := os.Stat(p); err == nil {
		jsonError(w, http.StatusConflict, fmt.Errorf("%s already exists", name))
		return
	}
	if err := st.SaveBackup(name, http.MaxBytesReader(w, r.Body, maxBackup)); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"name": name})
}

func (s *Server) restoreAddon(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct {
		Name string `json:"name"`
	}
	if err := readJSON(r, &req); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	p, err := s.backupPath(req.Name)
	if err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	st, err := s.openStack()
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	if st.Catalog.BackupOwner(req.Name) != id {
		jsonError(w, http.StatusBadRequest, fmt.Errorf("not a backup of %s", id))
		return
	}
	s.stackJob(w, "restore "+id, func(st *stack.Stack, j *Job) error {
		if err := st.Restore(id, p); err != nil {
			return err
		}
		j.Logf("Restored from %s", req.Name)
		return st.Verify(id)
	})
}

// --- Jobs ------------------------------------------------------------------

func (s *Server) currentJob(w http.ResponseWriter, r *http.Request) {
	if j := s.jobs.current(); j != nil {
		writeJSON(w, http.StatusOK, j.snapshot())
		return
	}
	writeJSON(w, http.StatusOK, nil)
}

func (s *Server) job(w http.ResponseWriter, r *http.Request) *Job {
	id, _ := strconv.Atoi(r.PathValue("id"))
	j := s.jobs.get(id)
	if j == nil {
		jsonError(w, http.StatusNotFound, errors.New("no such job"))
	}
	return j
}

func (s *Server) getJob(w http.ResponseWriter, r *http.Request) {
	if j := s.job(w, r); j != nil {
		writeJSON(w, http.StatusOK, j.snapshot())
	}
}

// jobEvents streams the job output: "line" events, then "end" with the
// job state.
func (s *Server) jobEvents(w http.ResponseWriter, r *http.Request) {
	j := s.job(w, r)
	if j == nil {
		return
	}
	sse := newSSE(w)
	if !j.follow(r.Context(), func(lines []string) {
		for _, l := range lines {
			sse.send("line", l)
		}
	}) {
		return
	}
	data, _ := json.Marshal(j.snapshot())
	sse.send("end", string(data))
}

type sseWriter struct {
	w http.ResponseWriter
	f http.Flusher
}

func newSSE(w http.ResponseWriter) *sseWriter {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	f, _ := w.(http.Flusher)
	s := &sseWriter{w, f}
	s.flush()
	return s
}

func (s *sseWriter) send(event, data string) {
	fmt.Fprintf(s.w, "event: %s\n", event)
	for _, l := range strings.Split(data, "\n") {
		fmt.Fprintf(s.w, "data: %s\n", l)
	}
	fmt.Fprint(s.w, "\n")
	s.flush()
}

func (s *sseWriter) flush() {
	if s.f != nil {
		s.f.Flush()
	}
}
