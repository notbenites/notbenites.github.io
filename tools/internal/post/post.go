// Package post implementa os comandos que criam e alteram posts:
// new, publish e translate.
package post

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/notbenites/notbenites.github.io/tools/internal/check"
	"github.com/notbenites/notbenites.github.io/tools/internal/content"
	"github.com/notbenites/notbenites.github.io/tools/internal/frontmatter"
	"github.com/notbenites/notbenites.github.io/tools/internal/gitutil"
	"github.com/notbenites/notbenites.github.io/tools/internal/slug"
)

// Fuso do blog. Datas são gravadas com o offset explícito (ex.: -03:00).
const TimeZone = "America/Sao_Paulo"

// Env reúne o que os comandos precisam do mundo externo.
type Env struct {
	Root string           // raiz do repositório
	Now  func() time.Time // relógio (injetável nos testes)
	Git  gitutil.Git      // nil = não mexe em branch
	Out  io.Writer        // mensagens para o usuário
}

func (e Env) now() (time.Time, error) {
	loc, err := time.LoadLocation(TimeZone)
	if err != nil {
		return time.Time{}, fmt.Errorf("fuso %s indisponível: %w", TimeZone, err)
	}
	return e.Now().In(loc).Truncate(time.Second), nil
}

func (e Env) printf(format string, a ...any) {
	if e.Out != nil {
		fmt.Fprintf(e.Out, format, a...)
	}
}

func (e Env) rel(path string) string {
	if r, err := filepath.Rel(e.Root, path); err == nil {
		return filepath.ToSlash(r)
	}
	return path
}

func dirFor(root string, t time.Time, s string) string {
	return filepath.Join(root, "content", t.Format("2006"), t.Format("01"), t.Format("02"), s)
}

// NewFields são os dados iniciais de um post. Só o título é obrigatório.
type NewFields struct {
	Title       string
	Description string
	Tags        []string
}

// ParseTags interpreta "llm, Go  automação" como [llm go automacao]:
// separa por vírgula ou espaço, normaliza como slug e remove repetidas.
func ParseTags(s string) []string {
	var out []string
	seen := map[string]bool{}
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
		t := slug.Make(f)
		if t != "" && !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out
}

// New cria content/AAAA/MM/DD/<slug>/index.md como rascunho e, se estiver na
// master com a árvore limpa, cria e troca para a branch post/<slug>.
// Devolve o caminho do arquivo criado.
func New(e Env, f NewFields) (string, error) {
	title := strings.TrimSpace(f.Title)
	if title == "" {
		return "", errors.New("informe o título (ex.: make new title=\"Estudando CLPs\")")
	}
	s := slug.Make(title)
	if s == "" {
		return "", fmt.Errorf("não consegui gerar um slug a partir de %q", title)
	}
	if p, err := content.FindBySlug(e.Root, s); err == nil {
		return "", fmt.Errorf("já existe um post com o slug %q em %s", s, p.Rel())
	}
	now, err := e.now()
	if err != nil {
		return "", err
	}
	dir := dirFor(e.Root, now, s)
	if _, err := os.Stat(dir); err == nil {
		return "", fmt.Errorf("a pasta %s já existe", e.rel(dir))
	}

	if e.Git != nil {
		switchBranch(e, "post/"+s)
	}

	doc, _ := frontmatter.Parse([]byte("---\n---\n"))
	doc.SetString("title", title)
	doc.SetDate("date", now.Format(check.DateLayout))
	doc.SetString("description", strings.TrimSpace(f.Description))
	doc.SetList("tags", f.Tags)
	doc.SetBool("draft", true)
	doc.Body = "\n"

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, content.PTFile)
	if err := doc.WriteFile(path); err != nil {
		return "", err
	}
	e.printf("Criado: %s\n", e.rel(path))
	return path, nil
}

func switchBranch(e Env, name string) {
	branch, err := e.Git.Branch()
	if err != nil {
		e.printf("Aviso: não consegui ler a branch atual (%v); nenhuma branch criada.\n", err)
		return
	}
	clean, err := e.Git.Clean()
	if err != nil {
		e.printf("Aviso: não consegui ler o estado do git (%v); nenhuma branch criada.\n", err)
		return
	}
	switch {
	case branch != "master":
		e.printf("Aviso: você está na branch %q, não na master; continuei nela.\n", branch)
	case !clean:
		e.printf("Aviso: a master tem mudanças não commitadas; não criei a branch %s.\n", name)
	default:
		if err := e.Git.CreateBranch(name); err != nil {
			e.printf("Aviso: não consegui criar a branch %s (%v).\n", name, err)
			return
		}
		e.printf("Branch criada: %s\n", name)
	}
}

// Publish prepara um rascunho para publicação: exige title, description e
// tags, marca draft: false, atualiza date para agora (no PT e no EN, se
// existir) e move a pasta para a data nova. Devolve a pasta final.
func Publish(e Env, slugArg string) (string, error) {
	p, err := content.FindBySlug(e.Root, slugArg)
	if err != nil {
		return "", err
	}
	if !p.HasPT {
		return "", fmt.Errorf("%s não tem index.md", p.Rel())
	}
	pt, err := frontmatter.ReadFile(p.PTPath())
	if err != nil {
		return "", fmt.Errorf("%s: %w", e.rel(p.PTPath()), err)
	}
	if draft, ok := pt.Bool("draft"); ok && !draft {
		return "", fmt.Errorf("%s já está publicado (draft: false); publish só vale para rascunhos, porque mudar a data muda a URL", p.Rel())
	}
	var missing []string
	if t, _ := pt.String("title"); t == "" {
		missing = append(missing, "title")
	}
	if d, _ := pt.String("description"); d == "" {
		missing = append(missing, "description")
	}
	if tags, _ := pt.List("tags"); len(tags) == 0 {
		missing = append(missing, "tags")
	}
	if len(missing) > 0 {
		return "", fmt.Errorf("preencha antes de publicar: %s (em %s)", strings.Join(missing, ", "), e.rel(p.PTPath()))
	}

	var en *frontmatter.Doc
	if p.HasEN {
		if en, err = frontmatter.ReadFile(p.ENPath()); err != nil {
			return "", fmt.Errorf("%s: %w", e.rel(p.ENPath()), err)
		}
	}

	now, err := e.now()
	if err != nil {
		return "", err
	}
	oldDir, newDir := p.Dir(), dirFor(e.Root, now, p.Slug)
	if newDir != oldDir {
		if _, err := os.Stat(newDir); err == nil {
			return "", fmt.Errorf("não dá para mover: %s já existe", e.rel(newDir))
		}
	}

	date := now.Format(check.DateLayout)
	pt.SetBool("draft", false)
	pt.SetDate("date", date)
	if err := pt.WriteFile(p.PTPath()); err != nil {
		return "", err
	}
	if en != nil {
		en.SetDate("date", date)
		if err := en.WriteFile(p.ENPath()); err != nil {
			return "", err
		}
	}

	if newDir != oldDir {
		if err := os.MkdirAll(filepath.Dir(newDir), 0o755); err != nil {
			return "", err
		}
		if err := os.Rename(oldDir, newDir); err != nil {
			return "", fmt.Errorf("não consegui mover %s para %s: %w", e.rel(oldDir), e.rel(newDir), err)
		}
		removeEmptyParents(filepath.Dir(oldDir), filepath.Join(e.Root, "content"))
		e.printf("Movido: %s -> %s\n", e.rel(oldDir), e.rel(newDir))
	}
	e.printf("Publicado: %s (date %s)\n", e.rel(filepath.Join(newDir, content.PTFile)), date)
	e.printf("URL: /%s/%s/\n", now.Format("2006/01/02"), p.Slug)
	return newDir, nil
}

// removeEmptyParents remove pastas vazias de dir para cima, parando em stop.
func removeEmptyParents(dir, stop string) {
	for dir != stop && strings.HasPrefix(dir, stop) {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 0 {
			return
		}
		if os.Remove(dir) != nil {
			return
		}
		dir = filepath.Dir(dir)
	}
}

// Translate cria o esqueleto do index.en.md ao lado do PT: mesma date, tags
// do PT, title/slug/description vazios e draft: true.
func Translate(e Env, slugArg string) (string, error) {
	p, err := content.FindBySlug(e.Root, slugArg)
	if err != nil {
		return "", err
	}
	if p.HasEN {
		return "", fmt.Errorf("%s já existe", e.rel(p.ENPath()))
	}
	if !p.HasPT {
		return "", fmt.Errorf("%s não tem index.md", p.Rel())
	}
	pt, err := frontmatter.ReadFile(p.PTPath())
	if err != nil {
		return "", fmt.Errorf("%s: %w", e.rel(p.PTPath()), err)
	}
	date, _ := pt.String("date")
	if !check.ValidDate(date) {
		return "", fmt.Errorf("date do PT inválida (%q); corrija antes de traduzir", date)
	}
	tags, _ := pt.List("tags")

	en, _ := frontmatter.Parse([]byte("---\n---\n"))
	en.SetString("title", "")
	en.SetString("slug", "")
	en.SetDate("date", date)
	en.SetString("description", "")
	en.SetList("tags", tags)
	en.SetBool("draft", true)
	en.Body = "\n"
	if err := en.WriteFile(p.ENPath()); err != nil {
		return "", err
	}
	e.printf("Criado: %s\n", e.rel(p.ENPath()))
	return p.ENPath(), nil
}

// Candidate é um post oferecido para escolha quando o slug não é informado.
type Candidate struct {
	Post  content.Post
	Title string
}

// SlugFromBranch extrai o slug de branches post/<slug> e translate/<slug>.
func SlugFromBranch(branch string) string {
	for _, prefix := range []string{"post/", "translate/"} {
		if s, ok := strings.CutPrefix(branch, prefix); ok && slug.Valid(s) {
			return s
		}
	}
	return ""
}

// Drafts lista os posts cujo PT ainda é rascunho (candidatos a publish).
func Drafts(root string) ([]Candidate, error) {
	return candidates(root, func(p content.Post, d *frontmatter.Doc) bool {
		draft, ok := d.Bool("draft")
		return !ok || draft
	})
}

// Untranslated lista os posts sem index.en.md (candidatos a translate).
func Untranslated(root string) ([]Candidate, error) {
	return candidates(root, func(p content.Post, _ *frontmatter.Doc) bool { return !p.HasEN })
}

func candidates(root string, keep func(content.Post, *frontmatter.Doc) bool) ([]Candidate, error) {
	posts, _, err := content.Scan(root)
	if err != nil {
		return nil, err
	}
	var out []Candidate
	for _, p := range posts {
		if !p.HasPT {
			continue
		}
		d, err := frontmatter.ReadFile(p.PTPath())
		if err != nil {
			continue // o check aponta o arquivo quebrado
		}
		if keep(p, d) {
			t, _ := d.String("title")
			out = append(out, Candidate{Post: p, Title: t})
		}
	}
	return out, nil
}
