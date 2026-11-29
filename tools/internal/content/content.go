// Package content localiza os posts em content/AAAA/MM/DD/<slug>/.
package content

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	PTFile = "index.md"
	ENFile = "index.en.md"
)

var (
	reYear = regexp.MustCompile(`^[0-9]{4}$`)
	reTwo  = regexp.MustCompile(`^[0-9]{2}$`)
)

// Post é a pasta de um post (page bundle).
type Post struct {
	Root             string // raiz do repositório
	Year, Month, Day string // vindos da pasta
	Slug             string // nome da pasta
	HasPT, HasEN     bool
}

// Rel devolve o caminho da pasta relativo à raiz do repositório.
func (p Post) Rel() string {
	return filepath.ToSlash(filepath.Join("content", p.Year, p.Month, p.Day, p.Slug))
}

// Dir devolve o caminho absoluto (ou relativo à raiz informada) da pasta.
func (p Post) Dir() string { return filepath.Join(p.Root, filepath.FromSlash(p.Rel())) }

// PTPath e ENPath devolvem os caminhos dos arquivos (existindo ou não).
func (p Post) PTPath() string { return filepath.Join(p.Dir(), PTFile) }
func (p Post) ENPath() string { return filepath.Join(p.Dir(), ENFile) }

// Date devolve a data da pasta no formato AAAA-MM-DD.
func (p Post) Date() string { return p.Year + "-" + p.Month + "-" + p.Day }

// Stray é um arquivo ou pasta dentro de content/AAAA/ fora da estrutura esperada.
type Stray struct {
	Rel string
	Msg string
}

// Scan percorre content/ e devolve os posts (ordenados por data e slug) e o
// que estiver fora da estrutura content/AAAA/MM/DD/<slug>/.
func Scan(root string) ([]Post, []Stray, error) {
	contentDir := filepath.Join(root, "content")
	years, err := os.ReadDir(contentDir)
	if err != nil {
		return nil, nil, fmt.Errorf("não consegui ler %s: %w", contentDir, err)
	}
	var posts []Post
	var strays []Stray
	rel := func(parts ...string) string {
		return filepath.ToSlash(filepath.Join(append([]string{"content"}, parts...)...))
	}

	for _, y := range years {
		if !y.IsDir() || !reYear.MatchString(y.Name()) {
			continue // páginas como sobre/ e _index.md ficam fora das regras de post
		}
		months, err := os.ReadDir(filepath.Join(contentDir, y.Name()))
		if err != nil {
			return nil, nil, err
		}
		for _, m := range months {
			if !m.IsDir() || !reTwo.MatchString(m.Name()) {
				strays = append(strays, Stray{rel(y.Name(), m.Name()), "esperava uma pasta de mês (MM) aqui"})
				continue
			}
			days, err := os.ReadDir(filepath.Join(contentDir, y.Name(), m.Name()))
			if err != nil {
				return nil, nil, err
			}
			for _, d := range days {
				if !d.IsDir() || !reTwo.MatchString(d.Name()) {
					strays = append(strays, Stray{rel(y.Name(), m.Name(), d.Name()), "esperava uma pasta de dia (DD) aqui"})
					continue
				}
				slugs, err := os.ReadDir(filepath.Join(contentDir, y.Name(), m.Name(), d.Name()))
				if err != nil {
					return nil, nil, err
				}
				for _, s := range slugs {
					if !s.IsDir() {
						strays = append(strays, Stray{rel(y.Name(), m.Name(), d.Name(), s.Name()), "arquivo solto: cada post precisa estar na própria pasta (<slug>/index.md)"})
						continue
					}
					p := Post{Root: root, Year: y.Name(), Month: m.Name(), Day: d.Name(), Slug: s.Name()}
					p.HasPT = fileExists(p.PTPath())
					p.HasEN = fileExists(p.ENPath())
					posts = append(posts, p)
				}
			}
		}
	}
	sort.Slice(posts, func(i, j int) bool {
		if posts[i].Date() != posts[j].Date() {
			return posts[i].Date() < posts[j].Date()
		}
		return posts[i].Slug < posts[j].Slug
	})
	return posts, strays, nil
}

// FindBySlug encontra o post pelo slug (nome da pasta PT).
func FindBySlug(root, slug string) (Post, error) {
	slug = strings.Trim(strings.TrimSpace(slug), "/")
	if slug == "" {
		return Post{}, fmt.Errorf("informe o slug do post (ex.: make publish slug=estudando-clps)")
	}
	posts, _, err := Scan(root)
	if err != nil {
		return Post{}, err
	}
	var found []Post
	for _, p := range posts {
		if p.Slug == slug {
			found = append(found, p)
		}
	}
	switch len(found) {
	case 0:
		return Post{}, fmt.Errorf("nenhum post com o slug %q em content/AAAA/MM/DD/", slug)
	case 1:
		return found[0], nil
	default:
		var dirs []string
		for _, p := range found {
			dirs = append(dirs, p.Rel())
		}
		return Post{}, fmt.Errorf("mais de um post com o slug %q: %s", slug, strings.Join(dirs, ", "))
	}
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}
