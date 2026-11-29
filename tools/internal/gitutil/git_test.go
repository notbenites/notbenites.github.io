package gitutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestExec(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git não instalado")
	}
	dir := t.TempDir()
	g := Exec{Dir: dir}
	for _, args := range [][]string{
		{"init", "-q", "-b", "master"},
		{"config", "user.email", "teste@example.com"},
		{"config", "user.name", "Teste"},
		{"commit", "-q", "--allow-empty", "-m", "init"},
	} {
		if _, err := g.run(args...); err != nil {
			t.Fatal(err)
		}
	}

	if b, err := g.Branch(); err != nil || b != "master" {
		t.Fatalf("Branch = %q, %v", b, err)
	}
	if c, err := g.Clean(); err != nil || !c {
		t.Fatalf("Clean = %v, %v", c, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "novo.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if c, _ := g.Clean(); c {
		t.Error("arquivo novo deveria deixar a árvore suja")
	}
	if err := g.CreateBranch("post/teste"); err != nil {
		t.Fatal(err)
	}
	if b, _ := g.Branch(); b != "post/teste" {
		t.Errorf("Branch depois do checkout = %q", b)
	}
	if _, err := (Exec{Dir: t.TempDir()}).Branch(); err == nil {
		t.Error("esperava erro fora de um repositório git")
	}
}
