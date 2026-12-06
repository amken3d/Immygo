package nodecanvas

import (
	"errors"
	"testing"
)

func TestStorageMessage(t *testing.T) {
	boom := errors.New("disk full")
	cases := []struct{ op, goos, want string }{
		{"save", "js", "Saving isn't available in the browser"},
		{"load", "js", "Loading isn't available in the browser"},
		{"save", "linux", "save: disk full"},
		{"load", "darwin", "load: disk full"},
	}
	for _, c := range cases {
		if got := storageMessage(c.op, boom, c.goos); got != c.want {
			t.Errorf("storageMessage(%q, _, %q) = %q, want %q", c.op, c.goos, got, c.want)
		}
	}
}
