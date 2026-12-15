package stack

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// A backup of SuplaDroid (Supla on an Android phone) has the manifest of a
// full backup with "app": "supladroid" and the version of its Cloud. Only
// its Supla database, dumps/supla.sql, is taken: the rest (its secrets,
// certificate and the phone device) belongs to the phone.

const suplaDroidDump = "dumps/supla.sql"

// FromSuplaDroid tells whether the backup was made by SuplaDroid.
func (m *Manifest) FromSuplaDroid() bool { return m.App == "supladroid" }

// checkSuplaDroid reads a backup of SuplaDroid through: it has to hold the
// database of Supla, from a Cloud not newer than the one installed here.
func (s *Stack) checkSuplaDroid(tr *tar.Reader, m *Manifest) error {
	found := false
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("the backup is damaged: %w", err)
		}
		if path.Clean(hdr.Name) == suplaDroidDump && hdr.Typeflag == tar.TypeReg {
			found = true
		}
		if _, err := io.Copy(io.Discard, tr); err != nil {
			return fmt.Errorf("the backup is damaged: %w", err)
		}
	}
	if !found {
		return errors.New("the backup of SuplaDroid has no Supla database")
	}
	if s.IsInstalled(SuplaID) {
		return s.checkCloud(m, s.State.Addons[SuplaID].Package)
	}
	return nil
}

// checkCloud refuses a database of a newer Cloud than that of the package:
// the Cloud updates its database only forward.
func (s *Stack) checkCloud(m *Manifest, p *Package) error {
	have := s.cloudVersion(p)
	if m.Cloud == "" {
		return nil
	}
	// An old install pinned the image without its version.
	if have == "" {
		return fmt.Errorf("the backup is from Supla Cloud %s, the version here is not known: update Supla first", m.Cloud)
	}
	if versionNewer(strings.TrimPrefix(m.Cloud, "v"), have) {
		return fmt.Errorf("the backup is from Supla Cloud %s, this one is %s: update Supla first", m.Cloud, have)
	}
	return nil
}

// cloudVersion is the version of Supla Cloud in a package, or in the
// catalog without one: the tag of its image.
func (s *Stack) cloudVersion(p *Package) string {
	ref := s.Catalog[SuplaID].Images["supla-cloud"].Image
	if p != nil && p.Images["supla-cloud"] != "" {
		ref = p.Images["supla-cloud"]
	}
	ref, _, _ = strings.Cut(ref, "@")
	if i := strings.LastIndex(ref, ":"); i >= 0 && !strings.Contains(ref[i:], "/") {
		return strings.TrimPrefix(ref[i+1:], "v")
	}
	return ""
}

// importSuplaDroid loads the Supla database of a backup of SuplaDroid. A
// Supla installed here keeps its options, its data is backed up first;
// otherwise Supla is installed with new passwords. The other add-ons, the
// CA and the settings of the device stay as they are.
func (s *Stack) importSuplaDroid(file string, m *Manifest, opt ImportOptions) error {
	fmt.Fprintf(s.stdout(), "Backup of SuplaDroid %s from %s, Supla Cloud %s\n", m.Version,
		m.Created.Local().Format("2006-01-02 15:04"), m.Cloud)
	if err := s.mkdir(s.BackupDir()); err != nil {
		return err
	}
	a := s.Catalog[SuplaID]
	installed := s.IsInstalled(SuplaID)
	// Restore takes a gzipped dump, a new database a plain one.
	dump := filepath.Join(s.BackupDir(), ".restore-supla.sql")
	if installed {
		dump += ".gz"
	}
	if err := extractDump(file, opt.Password, dump, installed); err != nil {
		os.Remove(dump)
		return err
	}
	defer os.Remove(dump)

	if installed {
		if err := s.Restore(SuplaID, dump); err != nil {
			return err
		}
	} else {
		if err := s.checkCloud(m, newInstallPackage(s, a)); err != nil {
			return err
		}
		fmt.Fprintln(s.stdout(), "Installing Supla")
		if err := s.Install(SuplaID, nil); err != nil {
			return err
		}
		fmt.Fprintln(s.stdout(), "Loading the database")
		if err := s.Compose("up", "-d", a.Backup.Service); err != nil {
			return err
		}
		if err := s.loadNew(a, dump); err != nil {
			return err
		}
		fmt.Fprintln(s.stdout(), "Starting Supla")
		if err := s.Up(); err != nil {
			return err
		}
	}
	for _, ip := range m.Addresses {
		if ip != "" {
			fmt.Fprintf(s.stdout(), "Warning: devices registered with SuplaDroid connect to %s, set the address of this device in them\n", ip)
		}
	}
	return nil
}

// definerRe matches the owner of procedures, triggers and views. SuplaDroid
// has the database user supla@localhost, SuplaOS supla@%: without the
// clause they belong to the user that loads them.
var definerRe = regexp.MustCompile("DEFINER=`[^`]*`@`[^`]*`")

// dropDefiners copies a dump without the owners. mariadb-dump writes them
// in lines of definitions only (/*!50017 DEFINER=...*/, CREATE DEFINER=...),
// lines of data are not touched.
func dropDefiners(w io.Writer, r io.Reader) error {
	br := bufio.NewReader(r)
	for {
		line, err := br.ReadBytes('\n')
		if bytes.HasPrefix(line, []byte("/*!")) || bytes.HasPrefix(line, []byte("CREATE")) {
			line = definerRe.ReplaceAll(line, nil)
		}
		if _, werr := w.Write(line); werr != nil {
			return werr
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// extractDump writes the Supla database of a backup of SuplaDroid to dst,
// gzipped or not.
func extractDump(file, password, dst string, gzipped bool) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	tr, _, err := OpenFullBackup(f, password)
	if err != nil {
		return err
	}
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return errors.New("the backup of SuplaDroid has no Supla database")
		}
		if err != nil {
			return err
		}
		if path.Clean(hdr.Name) != suplaDroidDump || hdr.Typeflag != tar.TypeReg {
			continue
		}
		out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		var w io.Writer = out
		var gz *gzip.Writer
		if gzipped {
			gz = gzip.NewWriter(out)
			w = gz
		}
		err = dropDefiners(w, tr)
		if gz != nil {
			if cerr := gz.Close(); err == nil {
				err = cerr
			}
		}
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		return err
	}
}
