package content

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, root, rel, data string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScan(t *testing.T) {
	root := t.TempDir()
	write(t, root, "content/_index.md", "x")
	write(t, root, "content/sobre/index.md", "x")
	write(t, root, "content/2026/11/29/b-post/index.md", "x")
	write(t, root, "content/2026/11/29/b-post/index.en.md", "x")
	write(t, root, "content/2026/11/29/b-post/img.png", "x")
	write(t, root, "content/2026/11/29/a-post/index.md", "x")
	write(t, root, "content/2026/10/01/so-en/index.en.md", "x")
	write(t, root, "content/2026/11/solto.md", "x")
	write(t, root, "content/2026/11/29/solto.md", "x")

	posts, strays, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range posts {
		flags := ""
		if p.HasPT {
			flags += "P"
		}
		if p.HasEN {
			flags += "E"
		}
		got = append(got, p.Rel()+":"+flags)
	}
	want := "content/2026/10/01/so-en:E content/2026/11/29/a-post:P content/2026/11/29/b-post:PE"
	if strings.Join(got, " ") != want {
		t.Errorf("posts = %v\nquero %s", got, want)
	}
	if len(strays) != 2 {
		t.Errorf("strays = %+v, quero 2", strays)
	}
}

func TestFindBySlug(t *testing.T) {
	root := t.TempDir()
	write(t, root, "content/2026/11/29/um/index.md", "x")
	write(t, root, "content/2026/11/28/dup/index.md", "x")
	write(t, root, "content/2026/11/29/dup/index.md", "x")

	p, err := FindBySlug(root, "um")
	if err != nil || p.Date() != "2026-11-29" {
		t.Errorf("FindBySlug(um) = %+v, %v", p, err)
	}
	if _, err := FindBySlug(root, "nada"); err == nil {
		t.Error("esperava erro para slug inexistente")
	}
	if _, err := FindBySlug(root, "dup"); err == nil || !strings.Contains(err.Error(), "mais de um") {
		t.Errorf("esperava erro de slug duplicado, veio %v", err)
	}
	if _, err := FindBySlug(root, ""); err == nil {
		t.Error("esperava erro para slug vazio")
	}
}
