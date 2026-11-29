package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/notbenites/notbenites.github.io/tools/internal/post"
	"github.com/notbenites/notbenites.github.io/tools/internal/slug"
	"github.com/notbenites/notbenites.github.io/tools/internal/tags"
)

// showKnownTags imprime as tags cadastradas antes da pergunta do make new.
func showKnownTags(root string, out io.Writer) {
	reg, err := tags.Load(root)
	if err != nil {
		return
	}
	if reg.Len() == 0 {
		fmt.Fprintln(out, "Nenhuma tag cadastrada ainda (para cadastrar: make tag-add).")
		return
	}
	var keys []string
	for _, t := range reg.Search("") {
		keys = append(keys, t.Key)
	}
	if len(keys) > 40 {
		fmt.Fprintf(out, "%d tags cadastradas (veja make tags q=<termo>).\n", len(keys))
		return
	}
	fmt.Fprintf(out, "Tags cadastradas: %s\n", strings.Join(keys, ", "))
}

func runTags(root, q string, out io.Writer) error {
	reg, err := tags.Load(root)
	if err != nil {
		return err
	}
	usage, err := post.TagUsage(root)
	if err != nil {
		return err
	}
	list := reg.Search(q)
	switch {
	case reg.Len() == 0:
		fmt.Fprintln(out, "Nenhuma tag cadastrada ainda. Para cadastrar: make tag-add")
		return nil
	case len(list) == 0:
		fmt.Fprintf(out, "Nenhuma tag parecida com %q. Se for mesmo nova: make tag-add\n", q)
		return nil
	case q == "":
		fmt.Fprintf(out, "%d tag(s) cadastrada(s):\n", len(list))
	default:
		fmt.Fprintf(out, "Tags parecidas com %q:\n", q)
	}
	for _, t := range list {
		n := usage[t.Key]
		posts := fmt.Sprintf("%d posts", n)
		if n == 1 {
			posts = "1 post"
		}
		fmt.Fprintf(out, "  %s  (en: %s)  %s / %s  · %s\n", t.Key, t.EN, t.LabelPT, t.LabelEN, posts)
		if len(t.Aliases) > 0 {
			fmt.Fprintf(out, "      aliases: %s\n", strings.Join(t.Aliases, ", "))
		}
		if t.Description != "" {
			fmt.Fprintf(out, "      %s\n", t.Description)
		}
	}
	return nil
}

type tagFlags struct {
	key, en, labelPT, labelEN, aliases, description string
}

func (f *tagFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&f.key, "key", "", "tag canônica em PT (ou o nome, que vira slug)")
	fs.StringVar(&f.en, "en", "", "tag em inglês")
	fs.StringVar(&f.labelPT, "label-pt", "", "nome exibido em PT")
	fs.StringVar(&f.labelEN, "label-en", "", "nome exibido em EN")
	fs.StringVar(&f.aliases, "aliases", "", "aliases separados por vírgula")
	fs.StringVar(&f.description, "description", "", "descrição curta")
}

func confirm(in *bufio.Reader, out io.Writer, prompt string, def bool) bool {
	a := strings.ToLower(ask(in, out, prompt))
	switch a {
	case "s", "sim", "y", "yes":
		return true
	case "n", "nao", "não", "no":
		return false
	}
	return def
}

func runTagAdd(root string, f tagFlags, in *bufio.Reader, out io.Writer) error {
	reg, err := tags.Load(root)
	if err != nil {
		return err
	}
	if len(reg.Problems()) > 0 {
		return fmt.Errorf("%s tem problemas; corrija antes (make check mostra quais)", tags.File)
	}

	name := strings.TrimSpace(f.key)
	if name == "" {
		fmt.Fprintln(out, "A tag vai no front matter e na URL (/tags/tdah/): minúsculas, sem acento, com hífens.")
		fmt.Fprintln(out, "O nome é como ela aparece no site (TDAH, Automação industrial).")
		fmt.Fprintln(out)
		name = ask(in, out, "Tag ou nome em PT (ex.: tdah ou \"Automação industrial\"): ")
	}
	key := slug.Make(name)
	if key == "" {
		return errors.New("tag vazia; nada cadastrado")
	}
	if k, kind := reg.Resolve(key); kind == tags.Canonical {
		return fmt.Errorf("a tag %q já existe", key)
	} else if kind == tags.Alias {
		return fmt.Errorf("%q já é alias da tag %q; use %q", key, k, k)
	}
	if similar := reg.Suggest(key); len(similar) > 0 {
		fmt.Fprintf(out, "Já existem tags parecidas: %s\n", strings.Join(similar, ", "))
		if !confirm(in, out, "Cadastrar mesmo assim? [s/N] ", false) {
			fmt.Fprintln(out, "Cancelado; nada cadastrado.")
			return nil
		}
	}

	defLabel := key
	if name != key {
		defLabel = name // o usuário digitou o nome, com acentos e maiúsculas
	}
	t := tags.Tag{Key: key}
	t.EN = slug.Make(f.en)
	if t.EN == "" {
		t.EN = slug.Make(askDefault(in, out, "Tag em inglês (vai em /en/tags/...)", key))
	}
	t.LabelPT = strings.TrimSpace(f.labelPT)
	if t.LabelPT == "" {
		t.LabelPT = askDefault(in, out, "Nome no site em PT (com acentos/maiúsculas)", defLabel)
	}
	t.LabelEN = strings.TrimSpace(f.labelEN)
	if t.LabelEN == "" {
		t.LabelEN = askDefault(in, out, "Nome no site em EN", labelFromEN(t, key))
	}
	aliases := f.aliases
	if aliases == "" {
		aliases = ask(in, out, "Aliases separados por vírgula (Enter para nenhum): ")
	}
	t.Aliases = post.ParseTags(aliases)
	t.Description = strings.TrimSpace(f.description)
	if t.Description == "" {
		t.Description = ask(in, out, "Descrição (Enter para deixar em branco): ")
	}
	if err := reg.Validate(t); err != nil {
		return err
	}

	fmt.Fprintf(out, "\n%s:\n  en: %s\n  label_pt: %s\n  label_en: %s\n", t.Key, t.EN, t.LabelPT, t.LabelEN)
	if len(t.Aliases) > 0 {
		fmt.Fprintf(out, "  aliases: [%s]\n", strings.Join(t.Aliases, ", "))
	}
	if t.Description != "" {
		fmt.Fprintf(out, "  description: %s\n", t.Description)
	}
	if !confirm(in, out, fmt.Sprintf("Gravar em %s? [S/n] ", tags.File), true) {
		fmt.Fprintln(out, "Cancelado; nada cadastrado.")
		return nil
	}
	if err := tags.Add(root, t); err != nil {
		return err
	}
	fmt.Fprintf(out, "Tag %q cadastrada em %s.\n", t.Key, tags.File)
	return nil
}

func askDefault(in *bufio.Reader, out io.Writer, label, def string) string {
	if v := ask(in, out, fmt.Sprintf("%s [%s]: ", label, def)); v != "" {
		return v
	}
	return def
}

// labelFromEN sugere o nome em inglês: o mesmo do PT se a tag for igual nos
// dois idiomas; senão, a tag EN legível, em maiúsculas se o nome PT for sigla.
func labelFromEN(t tags.Tag, key string) string {
	if t.EN == key {
		return t.LabelPT
	}
	words := strings.ReplaceAll(t.EN, "-", " ")
	if t.LabelPT != "" && t.LabelPT == strings.ToUpper(t.LabelPT) {
		return strings.ToUpper(words)
	}
	if words == "" {
		return words
	}
	return strings.ToUpper(words[:1]) + words[1:]
}
