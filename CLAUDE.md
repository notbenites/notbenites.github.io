# CLAUDE.md

Blog pessoal do Arthur Benites da Silva. Hugo Extended + tema Hextra (Hugo Module),
publicado no GitHub Pages em https://notbenites.github.io/.
Conteúdo em PT-BR; inglês é tradução opcional.

## Papel da IA

- O Arthur escreve os posts. Você **revisa e automatiza**; não escreve o texto dos posts.
- Revisão = lista de apontamentos (trecho/linha, problema, sugestão): ortografia e gramática,
  clareza, estrutura, precisão técnica e afirmações que pedem fonte, links, código, imagens,
  front matter. Não reescreva sem pedido; aplique só o que o Arthur aprovar.
- Sugira `description` (só com o texto final) e tags (só das existentes em `data/tags.yml`;
  se nenhuma servir, proponha a nova e espere aprovação).
- Traduza para EN apenas quando pedido, de forma fiel ao PT final, mantendo o tom do autor.
- Nunca: criar tag sem aprovação, fazer commit sem aprovação, fazer merge, fazer push na
  `master`, copiar código ou texto do repositório akitaonrails (ele é só referência de
  comportamento).

## Comandos

`make` sozinho lista tudo. Os comandos perguntam o que faltar; num agente (sem terminal),
passe os valores como variáveis: as perguntas leem entrada vazia e os campos opcionais
ficam em branco.

- `make serve` — servidor local com rascunhos e posts futuros
- `make new title="..." description="..." tags="a, b"` — cria post rascunho; na `master`
  limpa, cria e troca para a branch `post/<slug>`
- `make publish [slug=<slug>]` — exige title, description e tags válidas; marca
  `draft: false`, atualiza `date` (PT e EN) e move a pasta para a data nova; roda `make check`.
  Recusa post já publicado (mudaria a URL)
- `make translate [slug=<slug>]` — cria o esqueleto do `index.en.md` com as tags em EN
- `make tags [q=<termo>]` — lista ou busca tags (chave, alias, nome, descrição, erro de digitação)
- `make tag-add key=... en=... label_pt=... label_en=... aliases="a, b" description=...` —
  cadastra tag (**só com aprovação do Arthur**)
- `make check` — valida tudo, roda os testes e o build; rode antes de qualquer commit
- `make test` — testes dos scripts

Sem `slug=`, `publish` e `translate` usam o post da branch `post/<slug>` ou `translate/<slug>`;
fora delas, mostram uma lista numerada (que num agente não tem como ser respondida: passe `slug=`).

## Estrutura

- Posts: `content/AAAA/MM/DD/<slug>/index.md` (PT) e `index.en.md` (EN, com `slug` em inglês).
- URLs: `/AAAA/MM/DD/<slug>/` e `/en/AAAA/MM/DD/<slug-en>/`. **A pasta define a URL.**
  Cada ano é uma seção do Hugo; um `cascade` no `hugo.toml` dá `type: blog` aos posts e não
  gera a página `/AAAA/`.
- Imagens do post ficam na pasta do post.
- Páginas fixas: `content/sobre/` (`/sobre/` e `/en/about/`).
- Tags: `data/tags.yml`. As páginas `/tags/<pt>/` e `/en/tags/<en>/` são geradas a partir
  dele por `content/tags/_content.gotmpl` e `_content.en.gotmpl` (título = nome de exibição).
- Personalizações do tema: só em `layouts/` e `assets/` do projeto, nunca no módulo.
  Arquivos copiados do Hextra mantêm o aviso da licença MIT no topo; escreva do zero sempre
  que der. CSS próprio em `assets/css/custom.css`, com classes `nb-`.
- Interface traduzida em `i18n/pt.yaml` e `i18n/en.yaml` (o `pt.yaml` do Hextra é PT-PT;
  o nosso sobrescreve em PT-BR).
- Scripts: CLI em Go em `tools/` (módulo separado do `go.mod` da raiz, que é o dos Hugo
  Modules). Pacotes em `tools/internal/` (`check`, `content`, `frontmatter`, `post`, `slug`,
  `tags`, `gitutil`), cada um com testes. Mensagens em PT-BR.

## Front matter

```yaml
---
title: "Estudando CLPs"
date: 2026-11-29T14:30:00-03:00
description: "O que aprendi programando CLPs."
tags: [automacao-industrial, clp]
draft: false
---
```

Obrigatórios: `title`, `date` (ISO 8601 **com fuso**, `-03:00`; a data tem de bater com a
pasta), `description` (obrigatória para publicar), `tags`, `draft`.
Opcionais: `slug` (só no EN), `lastmod`, `featured`, `aliases`.

Em **rascunho**, o que falta (description, title, slug do EN, tags erradas) é **aviso**; em
post **publicado**, é **erro**. Formato de data, pasta, estrutura e mais de 4 tags são erro
sempre.

## Tags

- 1 a 4 por post, sempre a forma canônica. Alias no lugar da canônica é erro.
- Formato de `data/tags.yml`:

  ```yaml
  tdah:                      # canônica PT: minúsculas, sem acento, com hífens
    en: adhd                 # canônica EN (usada no index.en.md)
    label_pt: TDAH           # nome exibido em PT
    label_en: ADHD           # nome exibido em EN
    aliases: [deficit-de-atencao]
    description: "Opcional."
  ```

- Tag nova: `make tags q=<termo>` primeiro; se nada servir, proponha ao Arthur e só então
  `make tag-add`.

## Regras PT/EN

- Qualquer alteração num post com irmão vale para os dois arquivos, na mesma tarefa.
- Mesma `date`; tags do EN = mapeamento das tags do PT; `description` EN = tradução fiel.
- EN publicado exige PT publicado.

## Git

- Branches: `post/`, `translate/`, `fix/`, `feat/`, `chore/`.
- Tudo via Pull Request para a `master`. A `master` é protegida: exige PR e o check
  `make check` verde, sem force push. Merge = publicação, e o merge é do Arthur.
- Commits curtos em PT-BR com prefixo (`post:`, `fix:`, `feat:`, `chore:`, `translate:`).
- Autoria: o repositório tem `user.email` local com o noreply da conta `notbenites`
  (`119425514+notbenites@users.noreply.github.com`); o e-mail global é de outra conta.
- PRs que dependem de outro ainda aberto: depois do merge do primeiro, confira se a base do
  seguinte virou `master` antes de mergear.

## Ambiente e CI

- Versões fixadas: Hugo Extended **0.161.1**, Go **1.27.2** (`mise.toml`), Hextra **v0.13.0**
  (`go.mod`). No CI: Hugo no `env` do workflow, Go lido de `tools/go.mod`. Mude os três juntos.
- WSL com mise: o `mise activate` está no `~/.bashrc` e não roda em shells não interativos.
  O `Makefile` põe `~/.local/share/mise/shims` no `PATH`, então use sempre `make`.
- Workflow `.github/workflows/hugo.yaml`: job `make check` em todo PR e push na `master`;
  job `deploy` só em push na `master`, publicando o `public/` do próprio `make check`.

## Licença

Repositório inteiro (conteúdo e código) sob CC BY-NC-SA 4.0 (`LICENSE`). Rodapé do site e
página Sobre explicam a licença; o README tem o selo.
