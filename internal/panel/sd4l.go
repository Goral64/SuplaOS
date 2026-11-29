package panel

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/Goral64/SuplaOS/internal/stack"
	"gopkg.in/yaml.v3"
)

// Devices of the sd4l add-on: one supla-device-linux for every
// var/sd4l/devices/<name>.yaml. Its GUID and AUTHKEY are in
// var/sd4l/state/<name>/var/lib/supla-device (see images/sd4l/sd4l-run.sh).

const sd4lID = "sd4l"

var sd4lName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)

// sd4lTemplate is the file of a new device.
const sd4lTemplate = `name: My device
log_level: info
security_level: ${SUPLA_SECURITY_LEVEL}

supla:
  server: ${SUPLA_SERVER}
  mail: ${SUPLA_EMAIL}

# Supla knows the channels by channel_number: keep the numbers. A channel
# removed or with another type under its number is a conflict, which ends
# when that channel is removed in Supla Cloud.
# All options: https://github.com/SUPLA/supla-device/blob/main/extras/examples/linux/README.md
channels:
  - type: GeneralPurposeMeasurementParsed
    channel_number: 0
    value: 0
    source:
      type: Cmd
      command: "echo 1"
    parser:
      type: Simple
`

type sd4lDevice struct {
	Name     string   `json:"name"`
	Title    string   `json:"title"`
	Channels int      `json:"channels"`
	GUID     string   `json:"guid"`
	State    []string `json:"state"`
	Error    string   `json:"error,omitempty"`
}

func sd4lDir(st *stack.Stack) string { return filepath.Join(st.Dir(), "var", "sd4l") }

func sd4lFile(st *stack.Stack, name string) string {
	return filepath.Join(sd4lDir(st), "devices", name+".yaml")
}

func sd4lStateDir(st *stack.Stack, name string) string {
	return filepath.Join(sd4lDir(st), "state", name)
}

// sd4lStack opens the stack for a request on the devices, with the add-on
// installed and, with named, a valid name in the path.
func (s *Server) sd4lStack(w http.ResponseWriter, r *http.Request, named bool) (*stack.Stack, string, bool) {
	st, err := s.openStack()
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return nil, "", false
	}
	if st.State.Addons[sd4lID] == nil {
		jsonError(w, http.StatusNotFound, fmt.Errorf("%s is not installed", sd4lID))
		return nil, "", false
	}
	name := r.PathValue("name")
	if named && !sd4lName.MatchString(name) {
		jsonError(w, http.StatusBadRequest, fmt.Errorf("the device name has to be 1 to 32 small letters, digits, - or _, not %q", name))
		return nil, "", false
	}
	return st, name, true
}

func (s *Server) getSd4lDevices(w http.ResponseWriter, r *http.Request) {
	st, _, ok := s.sd4lStack(w, r, false)
	if !ok {
		return
	}
	devices, err := listSd4l(st)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": devices, "template": sd4lTemplate})
}

func listSd4l(st *stack.Stack) ([]sd4lDevice, error) {
	files, err := filepath.Glob(filepath.Join(sd4lDir(st), "devices", "*.yaml"))
	if err != nil {
		return nil, err
	}
	devices := []sd4lDevice{}
	host, _ := os.Hostname()
	for _, f := range files {
		d := sd4lDevice{Name: strings.TrimSuffix(filepath.Base(f), ".yaml")}
		if data, err := os.ReadFile(f); err != nil {
			d.Error = err.Error()
		} else if c, err := parseSd4l(data); err != nil {
			d.Error = err.Error()
		} else {
			// As the add-on fills it in.
			d.Title, d.Channels = strings.ReplaceAll(c.Name, "${SUPLAOS_HOSTNAME}", host), len(c.Channels)
		}
		state := filepath.Join(sd4lStateDir(st, d.Name), "var", "lib", "supla-device")
		d.GUID = sd4lGUID(filepath.Join(state, "guid_auth.yaml"))
		d.State = lastLines(filepath.Join(state, "last_state.txt"), 5)
		devices = append(devices, d)
	}
	return devices, nil
}

// sd4lGUID reads only the GUID: the file also holds the AUTHKEY.
func sd4lGUID(file string) string {
	data, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	var g struct {
		GUID string `yaml:"guid"`
	}
	yaml.Unmarshal(data, &g)
	return g.GUID
}

func lastLines(file string, n int) []string {
	f, err := os.Open(file)
	if err != nil {
		return nil
	}
	defer f.Close()
	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if l := strings.TrimSpace(sc.Text()); l != "" {
			lines = append(lines, l)
		}
	}
	return lines[max(0, len(lines)-n):]
}

func (s *Server) getSd4lDevice(w http.ResponseWriter, r *http.Request) {
	st, name, ok := s.sd4lStack(w, r, true)
	if !ok {
		return
	}
	data, err := os.ReadFile(sd4lFile(st, name))
	if errors.Is(err, os.ErrNotExist) {
		jsonError(w, http.StatusNotFound, fmt.Errorf("no device %s", name))
		return
	} else if err != nil {
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"yaml": string(data)})
}

// sd4lConfig is what the panel checks in a device file.
type sd4lConfig struct {
	Name           string `yaml:"name"`
	StateFilesPath string `yaml:"state_files_path"`
	Supla          *struct {
		Server string `yaml:"server"`
		Mail   string `yaml:"mail"`
	} `yaml:"supla"`
	Channels []struct {
		Type   string `yaml:"type"`
		Number *int   `yaml:"channel_number"`
	} `yaml:"channels"`
}

// number is the channel number Supla knows the channel by: channel_number,
// or else its place in the list.
func (c *sd4lConfig) number(i int) int {
	if n := c.Channels[i].Number; n != nil {
		return *n
	}
	return i
}

func parseSd4l(data []byte) (*sd4lConfig, error) {
	var c sd4lConfig
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("YAML: %w", err)
	}
	switch {
	case c.Supla == nil || c.Supla.Server == "" || c.Supla.Mail == "":
		return nil, errors.New("the file needs supla: with server: and mail:")
	case len(c.Channels) == 0:
		return nil, errors.New("the file needs at least one channel in channels:")
	case c.StateFilesPath != "":
		return nil, errors.New("leave out state_files_path: the add-on keeps the state of each device itself")
	}
	used := map[int]bool{}
	for i, ch := range c.Channels {
		n := c.number(i)
		switch {
		case ch.Type == "":
			return nil, fmt.Errorf("channel %d has no type", n)
		case n < 0 || n > 127:
			return nil, fmt.Errorf("channel number %d is not 0 to 127", n)
		case used[n]:
			return nil, fmt.Errorf("channel number %d is used twice", n)
		}
		used[n] = true
	}
	return &c, nil
}

// sd4lChannelChange says what Supla takes as a conflict of a registered
// device: a channel number gone, or another type under it. Supla knows
// the channels by their numbers, new numbers are added.
func sd4lChannelChange(old, next *sd4lConfig) error {
	types := map[int]string{}
	for i, ch := range next.Channels {
		types[next.number(i)] = ch.Type
	}
	for i, ch := range old.Channels {
		n := old.number(i)
		switch t, ok := types[n]; {
		case !ok:
			return fmt.Errorf("channel %d (%s) removed", n, ch.Type)
		case t != ch.Type:
			return fmt.Errorf("channel %d is %s instead of %s", n, t, ch.Type)
		}
	}
	return nil
}

// putSd4lDevice saves a device file and restarts the add-on when it
// runs. Changes Supla refuses for a registered device need force.
func (s *Server) putSd4lDevice(w http.ResponseWriter, r *http.Request) {
	st, name, ok := s.sd4lStack(w, r, true)
	if !ok {
		return
	}
	var req struct {
		YAML   string `json:"yaml"`
		Create bool   `json:"create"`
		Force  bool   `json:"force"`
	}
	if err := readJSON(r, &req); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	data := []byte(strings.ReplaceAll(req.YAML, "\r\n", "\n"))
	next, err := parseSd4l(data)
	if err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	file := sd4lFile(st, name)
	oldData, err := os.ReadFile(file)
	switch {
	case err == nil && req.Create:
		jsonError(w, http.StatusConflict, fmt.Errorf("there is a device %s already", name))
		return
	case err != nil && !errors.Is(err, os.ErrNotExist):
		jsonError(w, http.StatusInternalServerError, err)
		return
	}
	if old, perr := parseSd4l(oldData); err == nil && perr == nil && !req.Force &&
		sd4lGUID(filepath.Join(sd4lStateDir(st, name), "var", "lib", "supla-device", "guid_auth.yaml")) != "" {
		if cerr := sd4lChannelChange(old, next); cerr != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": cerr.Error(), "channels": "changed"})
			return
		}
	}
	if !bytes.HasSuffix(data, []byte("\n")) {
		data = append(data, '\n')
	}
	s.stackJob(w, "configure "+sd4lID, func(st *stack.Stack, j *Job) error {
		if err := writeSd4l(file, data); err != nil {
			return err
		}
		j.Logf("Saved %s", filepath.Base(file))
		return restartSd4l(st, j)
	})
}

func writeSd4l(file string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	tmp := file + ".new"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}

// deleteSd4lDevice removes the file of a device and its state: with the
// GUID gone it would come back to Supla as a new device.
func (s *Server) deleteSd4lDevice(w http.ResponseWriter, r *http.Request) {
	st, name, ok := s.sd4lStack(w, r, true)
	if !ok {
		return
	}
	file := sd4lFile(st, name)
	if _, err := os.Stat(file); err != nil {
		jsonError(w, http.StatusNotFound, fmt.Errorf("no device %s", name))
		return
	}
	s.stackJob(w, "configure "+sd4lID, func(st *stack.Stack, j *Job) error {
		if err := os.RemoveAll(sd4lStateDir(st, name)); err != nil {
			return err
		}
		if err := os.Remove(file); err != nil {
			return err
		}
		j.Logf("Removed %s", name)
		return restartSd4l(st, j)
	})
}

// restartSd4l restarts the add-on only when it runs: a stopped one stays
// stopped and reads the files when started.
func restartSd4l(st *stack.Stack, j *Job) error {
	services, err := st.Services(sd4lID)
	if err != nil {
		return err
	}
	var out bytes.Buffer
	st.Stdout = &out
	err = st.Compose(append([]string{"ps", "-q", "--status", "running"}, services...)...)
	st.Stdout = j
	if err != nil {
		return err
	}
	if strings.TrimSpace(out.String()) == "" {
		j.Logf("The add-on is stopped, the change counts from its start")
		return nil
	}
	return st.Compose(slices.Concat([]string{"restart"}, services)...)
}
