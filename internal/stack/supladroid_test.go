package stack

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// droidLoaded is the dump of suplaDroidBackup as it is loaded: without the
// owner of the trigger, the data as it was.
const droidLoaded = "load supla-db: -- SuplaDroid dump\n/*!50017 */ /*!50003 TRIGGER x */\nCREATE  PROCEDURE p()\nINSERT INTO t VALUES\n('DEFINER=`a`@`b`');\n"

// suplaDroidBackup writes a backup as SuplaDroid makes it.
func suplaDroidBackup(t *testing.T, cloud string, withDump bool) string {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	must(t, addBytes(tw, "manifest.json", []byte(`{"format": 1, "app": "supladroid", "version": "0.2.5", "cloud": "`+cloud+
		`", "created": "2026-12-15T10:00:00Z", "hostname": "supladroid", "addresses": ["192.168.1.77"], "arch": "arm64",`+
		` "addons": ["supla"], "account": "jan@example.com"}`)))
	must(t, addBytes(tw, "conf/secrets", []byte("DB_PASSWORD=x\n")))
	if withDump {
		must(t, addBytes(tw, "dumps/supla.sql", []byte("-- SuplaDroid dump\n/*!50017 DEFINER=`supla`@`localhost`*/ /*!50003 TRIGGER x */\n"+
			"CREATE DEFINER=`supla`@`localhost` PROCEDURE p()\nINSERT INTO t VALUES\n('DEFINER=`a`@`b`');\n")))
	}
	must(t, addBytes(tw, "phone/state", []byte("x")))
	tw.Close()
	gz.Close()
	file := filepath.Join(t.TempDir(), "supladroid-20261215-100000.tar.gz")
	must(t, os.WriteFile(file, buf.Bytes(), 0o600))
	return file
}

func TestSuplaDroidCheck(t *testing.T) {
	s := newStack(t)
	// The version of SuplaDroid is not one of SuplaOS, and it has no state.yaml.
	m, err := s.CheckFullBackup(suplaDroidBackup(t, "v26.11.01", true), ImportOptions{Version: "0.19.0"})
	if err != nil || !m.FromSuplaDroid() || m.Cloud != "v26.11.01" {
		t.Fatalf("check: %v %+v", err, m)
	}
	if _, err := s.CheckFullBackup(suplaDroidBackup(t, "v26.11.01", false), ImportOptions{}); err == nil {
		t.Error("a backup without the database accepted")
	}
	// The Cloud of the catalog is 26.11.01: a newer database is refused.
	fakeCompose(s)
	must(t, s.Install("supla", nil))
	if _, err := s.CheckFullBackup(suplaDroidBackup(t, "v26.12.01", true), ImportOptions{}); err == nil ||
		!strings.Contains(err.Error(), "update Supla first") {
		t.Errorf("newer Cloud: %v", err)
	}
	// An old install, its image pinned without the version.
	s.State.Addons["supla"].Package = &Package{Images: map[string]string{"supla-cloud": "supla/supla-cloud@sha256:abc"}}
	if _, err := s.CheckFullBackup(suplaDroidBackup(t, "v26.11.01", true), ImportOptions{}); err == nil ||
		!strings.Contains(err.Error(), "not known") {
		t.Errorf("unknown Cloud: %v", err)
	}
}

func TestSuplaDroidImportNew(t *testing.T) {
	s := newStack(t)
	must(t, s.Install("mosquitto", nil))
	calls := fakeCompose(s)
	var out bytes.Buffer
	s.Stdout = &out
	must(t, s.Import(suplaDroidBackup(t, "v26.11.01", true), ImportOptions{Version: "0.19.0"}))
	if !s.IsInstalled("supla") || !s.IsInstalled("mosquitto") {
		t.Errorf("add-ons %v", s.State.Addons)
	}
	if !slices.Contains(*calls, droidLoaded) {
		t.Errorf("calls %q", *calls)
	}
	if !strings.Contains(out.String(), "connect to 192.168.1.77") || strings.Contains(out.String(), "jan@") {
		t.Errorf("output %q", out.String())
	}
	if _, err := os.Stat(filepath.Join(s.Dir(), "var/phone")); err == nil {
		t.Error("files of the phone restored")
	}
	left, _ := filepath.Glob(filepath.Join(s.BackupDir(), ".restore-*"))
	if len(left) > 0 {
		t.Errorf("left behind %v", left)
	}
}

func TestSuplaDroidImportInstalled(t *testing.T) {
	s := newStack(t)
	must(t, s.Install("supla", map[string]string{"SUPLA_HOST_ADDRESS": "10.0.0.5"}))
	calls := fakeCompose(s)
	must(t, s.Import(suplaDroidBackup(t, "v26.11.01", true), ImportOptions{}))
	if s.Values(s.Catalog["supla"])["SUPLA_HOST_ADDRESS"] != "10.0.0.5" {
		t.Error("the options of Supla changed")
	}
	if !slices.Contains(*calls, droidLoaded) {
		t.Errorf("calls %q", *calls)
	}
	// The data before is kept as a backup of Supla.
	if b, _ := filepath.Glob(filepath.Join(s.BackupDir(), "supla-*.sql.gz")); len(b) != 1 {
		t.Errorf("backups %v", b)
	}
}
