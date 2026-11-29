# notbenites

Blog pessoal de Arthur Benites da Silva: posts detalhados sobre estudos e
projetos. Escrito em português; algumas traduções para inglês.

**Site:** https://notbenites.github.io/

Feito com [Hugo](https://gohugo.io/) Extended e o tema
[Hextra](https://github.com/imfing/hextra) (como Hugo Module), publicado no
GitHub Pages por GitHub Actions.

## Rodando localmente

Requisitos: Hugo Extended **0.161.1** e Go **1.27.2**. As versões estão
fixadas em [`mise.toml`](mise.toml); com o [mise](https://mise.jdx.dev/):

```bash
mise install
make serve   # http://localhost:1313/ (mostra rascunhos)
```

## Comandos

`make` sozinho lista todos os comandos.

| Comando | O que faz |
|---|---|
| `make serve` | Servidor local com rascunhos e posts futuros. |
| `make new` | Cria um post rascunho (pergunta título, descrição e tags) e, na `master`, a branch `post/<slug>`. |
| `make publish` | Publica um rascunho: confere descrição e tags, marca `draft: false`, atualiza a data e move a pasta. |
| `make translate` | Cria o esqueleto do `index.en.md` com as tags já em inglês. |
| `make tags q=<termo>` | Lista ou busca as tags cadastradas. |
| `make tag-add` | Cadastra uma tag em `data/tags.yml`. |
| `make check` | Valida posts e tags, roda os testes e o build. O CI roda o mesmo em todo PR. |
| `make test` | Testes dos scripts (Go, em `tools/`). |

`publish` e `translate` encontram o post pela branch `post/<slug>` ou mostram
uma lista; `slug=<slug>` também funciona.

## Estrutura

```
content/AAAA/MM/DD/<slug>/index.md      post em PT  → /AAAA/MM/DD/<slug>/
content/AAAA/MM/DD/<slug>/index.en.md   tradução    → /en/AAAA/MM/DD/<slug-en>/
content/sobre/                          página Sobre (PT e EN)
data/tags.yml                           cadastro de tags controladas
layouts/, assets/                       personalizações do tema
tools/                                  scripts em Go (CLI usado pelo Makefile)
```

Detalhes das regras (front matter, tags, pares PT/EN, fluxo git) estão no
[`CLAUDE.md`](CLAUDE.md).

## Licença

[![CC BY-NC-SA 4.0](https://licensebuttons.net/l/by-nc-sa/4.0/88x31.png)](https://creativecommons.org/licenses/by-nc-sa/4.0/deed.pt-br)

Todo o conteúdo e o código deste repositório estão sob a licença
[Creative Commons Atribuição-NãoComercial-CompartilhaIgual 4.0 Internacional](LICENSE).

Os arquivos copiados do tema Hextra (`layouts/_partials/language-switch.html`,
`layouts/_partials/tags.html` e `layouts/blog/single.html`) mantêm a licença
MIT original, com o aviso de copyright no início de cada um.
