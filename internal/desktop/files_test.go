package desktop

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBackupRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	const snapshot = `{"cards":{"one":"Una tarjeta ñ"}}`
	if err := writeBackup(path, snapshot); err != nil {
		t.Fatal(err)
	}
	if got, err := readBackup(path); err != nil || got != snapshot {
		t.Fatalf("got %q (%v), want %q", got, err, snapshot)
	}
	if err := writeBackup(path, `{}`); err != nil {
		t.Fatal(err)
	}
	if got, err := readBackup(path); err != nil || got != `{}` {
		t.Fatalf("replacement: got %q (%v), want {}", got, err)
	}
	if err := os.WriteFile(path, []byte{0xff, 0xfe}, 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := readBackup(path); got != "" || err == nil {
		t.Fatalf("invalid UTF-8 accepted: %q (%v)", got, err)
	}
	if got, err := readBackup(path + ".missing"); got != "" || err == nil {
		t.Fatalf("missing file accepted: %q (%v)", got, err)
	}
}
