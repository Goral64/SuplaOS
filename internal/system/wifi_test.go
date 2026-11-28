package system

import (
	"os"
	"reflect"
	"testing"
)

func TestParseTerse(t *testing.T) {
	got := parseTerse("*:Dom\\:5G:72:WPA2\n:back\\\\slash::\n")
	want := [][]string{{"*", "Dom:5G", "72", "WPA2"}, {"", "back\\slash", "", ""}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseTerse = %q", got)
	}
}

func TestParseScan(t *testing.T) {
	rows := parseTerse(`:Dom:40:WPA2
*:Dom:72:WPA2
::90:WPA2
:Kawiarnia:55:--
:Sasiad:72:WPA1 WPA2
`)
	got := parseScan(rows)
	want := []WifiNetwork{
		{SSID: "Dom", Signal: 72, Security: "WPA2", InUse: true},
		{SSID: "Sasiad", Signal: 72, Security: "WPA1 WPA2"},
		{SSID: "Kawiarnia", Signal: 55},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseScan = %+v", got)
	}
}

func TestWifiConnectValidate(t *testing.T) {
	for _, c := range []WifiConnect{{SSID: ""}, {SSID: "Dom", Password: "short"}, {SSID: "123456789012345678901234567890123"}} {
		if c.Validate() == nil {
			t.Errorf("%+v accepted", c)
		}
	}
	for _, c := range []WifiConnect{{SSID: "Kawiarnia"}, {SSID: "Dom", Password: "12345678"}} {
		if err := c.Validate(); err != nil {
			t.Errorf("%+v: %v", c, err)
		}
	}
}

func TestCountryOf(t *testing.T) {
	old := zoneTab
	zoneTab = t.TempDir() + "/zone.tab"
	t.Cleanup(func() { zoneTab = old })
	os.WriteFile(zoneTab, []byte("# comment\nPL\t+5215+02100\tEurope/Warsaw\nDE\t+5230+01322\tEurope/Berlin\tmost of Germany\n"), 0o644)
	for tz, want := range map[string]string{"Europe/Warsaw": "PL", "Europe/Berlin": "DE", "UTC": "", "Europe/Nowhere": ""} {
		if got := CountryOf(tz); got != want {
			t.Errorf("CountryOf(%s) = %q", tz, got)
		}
	}
}

func TestOnlineIn(t *testing.T) {
	for _, c := range []struct {
		rows      string
		addressed bool
		want      bool
	}{
		{"", true, false},
		{"suplaos-hotspot:802-11-wireless:activated\nlo:loopback:activated\n", true, false},
		{"Wired connection 1:802-3-ethernet:activated\n", true, true},
		{"Wired connection 1:802-3-ethernet:activated\n", false, false},
		{"Dom:802-11-wireless:activating\n", true, true},
		{"Wired connection 1:802-3-ethernet:activating\n", false, false},
		{"docker0:bridge:activated\n", true, false},
	} {
		if got := onlineIn(parseTerse(c.rows), c.addressed); got != c.want {
			t.Errorf("%q %v: %v", c.rows, c.addressed, got)
		}
	}
}
