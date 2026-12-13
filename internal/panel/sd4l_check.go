package panel

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Check of a channel: the source runs in the container of the add-on, as
// the device would run it, and the output is read the way the parsers of
// supla-device-linux read it.

const sd4lOutputMax = 64 << 10

type sd4lCheckKey struct {
	Name       string   `json:"name"`
	Key        any      `json:"key"`
	Multiplier *float64 `json:"multiplier"`
}

type sd4lCheckValue struct {
	Name  string   `json:"name"`
	Key   string   `json:"key"`
	Raw   any      `json:"raw,omitempty"`
	Value *float64 `json:"value,omitempty"`
	Error string   `json:"error,omitempty"`
}

func (s *Server) checkSd4l(w http.ResponseWriter, r *http.Request) {
	st, _, ok := s.sd4lStack(w, r, false)
	if !ok {
		return
	}
	var req struct {
		Device string         `json:"device"`
		Source map[string]any `json:"source"`
		Parser map[string]any `json:"parser"`
		Keys   []sd4lCheckKey `json:"keys"`
	}
	if err := readJSON(r, &req); err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	args, err := sd4lSourceCommand(req.Source)
	if err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	running := false
	if list, err := st.Containers(ctx); err == nil {
		for _, c := range list {
			running = running || (c.Service == "sd4l" && c.State == "running")
		}
	}
	if !running {
		jsonError(w, http.StatusConflict, errors.New("the add-on is not running, start it to check a channel"))
		return
	}
	// As the device: relative paths are in its state directory.
	dir := "/data"
	if sd4lName.MatchString(req.Device) {
		if fi, err := os.Stat(sd4lStateDir(st, req.Device)); err == nil && fi.IsDir() {
			dir = "/data/state/" + req.Device
		}
	}
	// timeout inside the container: a stopped docker compose exec would
	// leave the command running there.
	cmd := st.Command(ctx, append([]string{"exec", "-T", "-w", dir, "sd4l", "timeout", "-k", "2", "15"}, args...)...)
	var out, stderr limitedBuffer
	out.max, stderr.max = sd4lOutputMax, 4<<10
	cmd.Stdout, cmd.Stderr = &out, &stderr
	runErr := cmd.Run()
	res := map[string]any{"output": out.String(), "truncated": out.cut}
	if runErr != nil {
		msg := strings.TrimSpace(stderr.String())
		var exit *exec.ExitError
		switch {
		case ctx.Err() != nil, errors.As(runErr, &exit) && (exit.ExitCode() == 124 || exit.ExitCode() == 137):
			msg = "no answer in 15 s"
		case msg == "" && errors.As(runErr, &exit):
			msg = fmt.Sprintf("the source ended with code %d", exit.ExitCode())
		case msg == "":
			msg = runErr.Error()
		}
		res["error"] = msg
	}
	parserType, _ := req.Parser["type"].(string)
	res["values"] = sd4lParse(parserType, out.String(), req.Keys)
	writeJSON(w, http.StatusOK, res)
}

// sd4lSourceCommand is what runs in the container for a source. Values
// go as arguments of sh, never into the script itself.
func sd4lSourceCommand(src map[string]any) ([]string, error) {
	str := func(k string) string { v, _ := src[k].(string); return strings.TrimSpace(v) }
	if src == nil || src["use"] != nil {
		return nil, errors.New("a shared source can't be checked here")
	}
	switch t := str("type"); t {
	case "Cmd":
		if str("command") == "" {
			return nil, errors.New("the source has no command")
		}
		return []string{"sh", "-c", str("command")}, nil
	case "File":
		if str("file") == "" {
			return nil, errors.New("the source has no file")
		}
		return []string{"cat", "--", str("file")}, nil
	case "MQTT":
		if str("state_topic") == "" {
			return nil, errors.New("the source has no topic")
		}
		if src["sub_topics"] != nil {
			return nil, errors.New("sources with sub_topics can't be checked here")
		}
		// One message: a retained one, or the first within 10 s. With TLS
		// the certificate is checked with the system CAs; mosquitto_sub
		// can't do without that check.
		return []string{"sh", "-c", `tls=; case "${MQTT_TLS:-off}" in on) tls=1 ;; ` +
			`insecure) echo "TLS without checking the certificate can't be checked here" >&2; exit 1 ;; esac; ` +
			`exec mosquitto_sub -h "$MQTT_HOST" -p "${MQTT_PORT:-1883}" ${tls:+--capath /etc/ssl/certs} ` +
			`${MQTT_USERNAME:+-u "$MQTT_USERNAME"} ${MQTT_PASSWORD:+-P "$MQTT_PASSWORD"} -t "$1" -C 1 -W 10`,
			"sh", str("state_topic")}, nil
	case "HTTP":
		if str("url") == "" {
			return nil, errors.New("the source has no URL")
		}
		args := []string{"sh", "-c", `url=$1; shift; if [ -n "$TOKEN_FILE" ]; then set -- "$@" -H "Authorization: Bearer $(cat "$TOKEN_FILE")"; fi; exec curl -fsS --max-time 15 "$@" -- "$url"`, "sh", str("url")}
		if h, ok := src["headers"].(map[string]any); ok {
			names := make([]string, 0, len(h))
			for k := range h {
				names = append(names, k)
			}
			sort.Strings(names)
			for _, k := range names {
				args = append(args, "-H", fmt.Sprintf("%s: %v", k, h[k]))
			}
		}
		if auth, ok := src["auth"].(map[string]any); ok && auth["type"] == "bearer_file" {
			file, _ := auth["token_file"].(string)
			args[2] = "TOKEN_FILE=" + shellQuote(file) + "; " + args[2]
		}
		return args, nil
	default:
		return nil, fmt.Errorf("unknown source type %q", t)
	}
}

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// stodPrefix is the number std::stod takes from the start of a text.
var stodPrefix = regexp.MustCompile(`^\s*[+-]?(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?`)

// sd4lParse reads the values of the keys as the parsers of sd4l do:
// Simple takes the number at the start of a line (true and false are
// states), Json a number or a text with a number under a key or a JSON
// pointer.
func sd4lParse(parserType, output string, keys []sd4lCheckKey) []sd4lCheckValue {
	var doc any
	var docErr error
	if parserType == "Json" {
		docErr = json.Unmarshal([]byte(output), &doc)
	}
	lines := strings.Split(output, "\n")
	values := []sd4lCheckValue{}
	for _, k := range keys {
		v := sd4lCheckValue{Name: k.Name, Key: fmt.Sprint(k.Key)}
		var raw any
		var num float64
		var err error
		switch parserType {
		case "Json":
			if docErr != nil {
				err = fmt.Errorf("not JSON: %w", docErr)
				break
			}
			raw, err = jsonValue(doc, v.Key)
			if err == nil {
				num, err = jsonNumber(raw)
			}
		default:
			i, perr := strconv.Atoi(v.Key)
			switch {
			case perr != nil || i < 0:
				err = errors.New("the key has to be a line number")
			case i >= len(lines) || (i == len(lines)-1 && lines[i] == ""):
				err = fmt.Errorf("no line %d", i)
			default:
				line := lines[i]
				raw = line
				if line == "true" || line == "false" {
					num = map[bool]float64{true: 1, false: 0}[line == "true"]
				} else if m := stodPrefix.FindString(line); m != "" {
					num, err = strconv.ParseFloat(strings.TrimSpace(m), 64)
				} else {
					err = errors.New("not a number")
				}
			}
		}
		v.Raw = raw
		if err != nil {
			v.Error = err.Error()
		} else {
			if k.Multiplier != nil {
				num *= *k.Multiplier
			}
			if !math.IsNaN(num) && !math.IsInf(num, 0) {
				v.Value = &num
			}
		}
		values = append(values, v)
	}
	return values
}

func jsonValue(doc any, key string) (any, error) {
	if !strings.HasPrefix(key, "/") {
		m, ok := doc.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("no key %s", key)
		}
		v, ok := m[key]
		if !ok {
			return nil, fmt.Errorf("no key %s", key)
		}
		return v, nil
	}
	cur := doc
	for _, part := range strings.Split(key[1:], "/") {
		part = strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
		switch c := cur.(type) {
		case map[string]any:
			v, ok := c[part]
			if !ok {
				return nil, fmt.Errorf("no key %s", key)
			}
			cur = v
		case []any:
			i, err := strconv.Atoi(part)
			if err != nil || i < 0 || i >= len(c) {
				return nil, fmt.Errorf("no key %s", key)
			}
			cur = c[i]
		default:
			return nil, fmt.Errorf("no key %s", key)
		}
	}
	return cur, nil
}

func jsonNumber(v any) (float64, error) {
	switch x := v.(type) {
	case float64:
		return x, nil
	case string:
		if m := stodPrefix.FindString(x); m != "" {
			return strconv.ParseFloat(strings.TrimSpace(m), 64)
		}
		return 0, errors.New("not a number")
	case bool:
		return map[bool]float64{true: 1, false: 0}[x], nil
	default:
		return 0, errors.New("not a number")
	}
}

// limitedBuffer keeps the first max bytes of what is written to it.
type limitedBuffer struct {
	bytes.Buffer
	max int
	cut bool
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if room := b.max - b.Len(); room < len(p) {
		b.cut = true
		if room > 0 {
			b.Buffer.Write(p[:room])
		}
		return len(p), nil
	}
	return b.Buffer.Write(p)
}
