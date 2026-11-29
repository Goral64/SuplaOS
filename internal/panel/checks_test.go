package panel

import (
	"testing"
	"time"

	"github.com/Goral64/SuplaOS/internal/stack"
)

// A restart of the panel (as after an update of SuplaOS) keeps the last
// check of Supla and of the images.
func TestChecksSurviveRestart(t *testing.T) {
	cfg := Config{Root: t.TempDir(), Addons: "../../addons", Checks: t.TempDir() + "/checks.json"}
	s := New(cfg)
	when := time.Date(2026, 11, 29, 18, 0, 0, 0, time.UTC)
	s.images.mu.Lock()
	s.images.images = map[string]stack.Image{"sd4l": {Version: "26.9.2-2", Checked: true}}
	s.images.checked = when
	s.images.supla = &stack.SuplaUpdate{State: stack.SuplaAvailable, Tag: "v26.11"}
	s.images.mu.Unlock()
	s.saveChecks()

	s = New(cfg)
	if got := s.suplaUpdateState(); got != "available" {
		t.Errorf("supla: %q", got)
	}
	if images, state := s.addonImages([]string{"sd4l"}); state != "none" || images["sd4l"].Version != "26.9.2-2" {
		t.Errorf("images: %v %q", images, state)
	}
	if !s.images.checked.Equal(when) {
		t.Errorf("checked: %v", s.images.checked)
	}
	// No file yet: nothing checked, no error.
	if s := New(Config{Root: t.TempDir(), Addons: "../../addons", Checks: t.TempDir() + "/none.json"}); s.suplaUpdateState() != "" {
		t.Error("state without a file")
	}
}
