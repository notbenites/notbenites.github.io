// Comando blog: scripts do blog notbenites. Use pelo Makefile (make new,
// make publish, make translate, make check).
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // fuso America/Sao_Paulo mesmo sem tzdata no sistema

	"github.com/notbenites/notbenites.github.io/tools/internal/check"
	"github.com/notbenites/notbenites.github.io/tools/internal/content"
	"github.com/notbenites/notbenites.github.io/tools/internal/gitutil"
	"github.com/notbenites/notbenites.github.io/tools/internal/post"
)

const usage = `Uso: blog [-root DIR] <comando> [opções]

Comandos:
  new [-title T] [-description D] [-tags "a, b"]
                        cria um post rascunho (pergunta o que faltar)
  publish [-slug SLUG]  prepara um rascunho para publicação
  translate [-slug SLUG] cria o esqueleto do index.en.md
  tags [-q TERMO]        lista as tags cadastradas ou busca as parecidas
  tag-add [-key K] [-en E] [-label-pt L] [-label-en L] [-aliases "a, b"] [-description D]
                        cadastra uma tag (pergunta o que faltar)
  check                 valida posts, front matter e tags
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	global := flag.NewFlagSet("blog", flag.ContinueOnError)
	global.SetOutput(stderr)
	global.Usage = func() { fmt.Fprint(stderr, usage) }
	root := global.String("root", ".", "raiz do repositório")
	if err := global.Parse(args); err != nil {
		return 2
	}
	if global.NArg() == 0 {
		global.Usage()
		return 2
	}
	absRoot, err := filepath.Abs(*root)
	if err != nil {
		fmt.Fprintln(stderr, "erro:", err)
		return 1
	}
	if st, err := os.Stat(filepath.Join(absRoot, "content")); err != nil || !st.IsDir() {
		fmt.Fprintf(stderr, "erro: %s não parece a raiz do blog (sem pasta content/)\n", absRoot)
		return 1
	}
	env := post.Env{Root: absRoot, Now: time.Now, Out: stdout}

	cmd, rest := global.Arg(0), global.Args()[1:]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	var title, desc, tagsArg, slugArg, query string
	var add tagFlags
	switch cmd {
	case "new":
		fs.StringVar(&title, "title", "", "título do post")
		fs.StringVar(&desc, "description", "", "descrição (1 a 2 frases)")
		fs.StringVar(&tagsArg, "tags", "", "tags separadas por vírgula")
	case "publish", "translate":
		fs.StringVar(&slugArg, "slug", "", "slug do post (nome da pasta)")
	case "tags":
		fs.StringVar(&query, "q", "", "termo de busca")
	case "tag-add":
		add.register(fs)
	case "check":
	default:
		fmt.Fprintf(stderr, "comando desconhecido: %q\n\n", cmd)
		global.Usage()
		return 2
	}
	if err := fs.Parse(rest); err != nil {
		return 2
	}

	in := bufio.NewReader(orEmpty(stdin))
	git := gitutil.Exec{Dir: absRoot}
	switch cmd {
	case "new":
		// Pergunta o que não veio por argumento. Sem terminal (CI, agentes),
		// a leitura acaba na hora e os campos opcionais ficam vazios.
		if strings.TrimSpace(title) == "" {
			title = ask(in, stdout, "Título do post: ")
		}
		if desc == "" {
			desc = ask(in, stdout, "Descrição (Enter para deixar em branco): ")
		}
		if tagsArg == "" {
			showKnownTags(absRoot, stdout)
			tagsArg = ask(in, stdout, "Tags separadas por vírgula (Enter para deixar em branco): ")
		}
		env.Git = git
		_, err = post.New(env, post.NewFields{Title: title, Description: desc, Tags: post.ParseTags(tagsArg)})
	case "publish", "translate":
		slugArg, err = resolveSlug(cmd, slugArg, absRoot, git, in, stdout)
		if err != nil {
			break
		}
		if cmd == "publish" {
			_, err = post.Publish(env, slugArg)
		} else {
			_, err = post.Translate(env, slugArg)
		}
	case "tags":
		err = runTags(absRoot, query, stdout)
	case "tag-add":
		err = runTagAdd(absRoot, add, in, stdout)
	case "check":
		return runCheck(absRoot, stdout, stderr)
	}
	if err != nil {
		fmt.Fprintln(stderr, "erro:", err)
		return 1
	}
	return 0
}

func runCheck(root string, stdout, stderr io.Writer) int {
	ps, err := check.Run(root)
	if err != nil {
		fmt.Fprintln(stderr, "erro:", err)
		return 1
	}
	errs, warns := 0, 0
	for _, p := range ps {
		if p.Sev == check.Error {
			errs++
			fmt.Fprintln(stderr, p)
		} else {
			warns++
			fmt.Fprintln(stdout, p)
		}
	}
	if errs > 0 {
		fmt.Fprintf(stderr, "check: %d erro(s), %d aviso(s)\n", errs, warns)
		return 1
	}
	fmt.Fprintf(stdout, "check: ok (%d aviso(s))\n", warns)
	return 0
}

func orEmpty(r io.Reader) io.Reader {
	if r == nil {
		return strings.NewReader("")
	}
	return r
}

func ask(in *bufio.Reader, out io.Writer, prompt string) string {
	fmt.Fprint(out, prompt)
	line, err := in.ReadString('\n')
	if err != nil && line == "" {
		fmt.Fprintln(out) // sem entrada: fecha a linha do prompt
	}
	return strings.TrimSpace(line)
}

// resolveSlug descobre qual post usar quando slug= não foi informado:
// primeiro pela branch atual (post/<slug> ou translate/<slug>), depois
// perguntando numa lista numerada.
func resolveSlug(cmd, slugArg, root string, git gitutil.Git, in *bufio.Reader, out io.Writer) (string, error) {
	if slugArg != "" {
		return slugArg, nil
	}
	if branch, err := git.Branch(); err == nil {
		if s := post.SlugFromBranch(branch); s != "" {
			if _, err := content.FindBySlug(root, s); err == nil {
				fmt.Fprintf(out, "Post da branch atual: %s\n", s)
				return s, nil
			}
		}
	}

	var list []post.Candidate
	var err error
	what := "rascunhos para publicar"
	if cmd == "publish" {
		list, err = post.Drafts(root)
	} else {
		what = "posts sem tradução"
		list, err = post.Untranslated(root)
	}
	if err != nil {
		return "", err
	}
	if len(list) == 0 {
		return "", fmt.Errorf("nenhum dos %s encontrado", what)
	}
	fmt.Fprintf(out, "Escolha um dos %s:\n", what)
	for i, c := range list {
		fmt.Fprintf(out, "  %d) %s  %s\n", i+1, c.Post.Rel(), c.Title)
	}
	answer := ask(in, out, "Número: ")
	n, convErr := strconv.Atoi(answer)
	if convErr != nil || n < 1 || n > len(list) {
		if answer == "" {
			return "", fmt.Errorf("nenhum post escolhido (ou use slug=<slug>)")
		}
		return "", fmt.Errorf("escolha inválida %q: digite um número de 1 a %d", answer, len(list))
	}
	return list[n-1].Post.Slug, nil
}
