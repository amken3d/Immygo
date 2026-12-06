package scaffold

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/amken3d/immygo"
)

func TestScaffoldNames(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	for _, name := range []string{"my app", "9app", "", "../x/!"} {
		err := Run(name, "")
		if err == nil {
			t.Errorf("Run(%q) succeeded", name)
			continue
		}
		if name != "" && !strings.Contains(err.Error(), name) {
			t.Errorf("Run(%q) error %q does not name it", name, err)
		}
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("invalid names created %d entries", len(entries))
	}
	if _, err := Files("myapp"); err != nil {
		t.Errorf("Files(\"myapp\"): %v", err)
	}
}

func TestFilesPinVersions(t *testing.T) {
	files, err := Files("myapp")
	if err != nil {
		t.Fatal(err)
	}
	mod := string(files["go.mod"])
	for _, want := range []string{"module myapp\n", "go 1.26\n", "github.com/amken3d/immygo v" + immygo.Version} {
		if !strings.Contains(mod, want) {
			t.Errorf("go.mod lacks %q:\n%s", want, mod)
		}
	}
	if !strings.Contains(string(files["main.go"]), "func New() (") || files["main_test.go"] == nil {
		t.Error("template lacks New() or main_test.go")
	}
}

// The project immygo new writes builds, vets and passes its own tests
// against this checkout of ImmyGo.
func TestScaffoldBuildsAndPasses(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a project with Gio")
	}
	repo, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	files, err := Files("myapp")
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gosum, err := os.ReadFile(filepath.Join(repo, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.sum"), gosum, 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("go", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	run("mod", "edit", "-replace", "github.com/amken3d/immygo="+repo)
	run("mod", "tidy")
	run("vet", "./...")
	run("test", "./...")
}
