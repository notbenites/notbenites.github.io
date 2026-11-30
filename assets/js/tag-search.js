// Busca por #tag dentro da busca do site (Hextra/FlexSearch).
//
// Não copia nada do tema: envolve a função pública window.hextraSearch.search
// (que a janela de busca do Hextra chama a cada tecla) e:
//   - "#tdah"        -> posts da tag (a forma canônica, o nome, os aliases e a
//                       forma no outro idioma valem; começo da palavra também)
//   - "#go #llm"     -> posts com todas as tags (busca cruzada)
//   - "#go concorr"  -> posts da tag cujo título/descrição contém o texto
//   - "#"            -> lista todas as tags
//   - "tdah" (sem #) -> busca normal do Hextra + sugestão "ver a tag TDAH"
//   - busca sem #    -> no fim, "Buscar na web" (DuckDuckGo, só neste site),
//                       em destaque quando o blog não acha nada
// Com o campo vazio, mostra uma dica com as tags clicáveis.
//
// Os dados vêm de <lang>.tag-search.json (layouts/_partials/tag-search/).
// Textos traduzidos chegam pelo template (layouts/_partials/custom/head-end.html).

(function () {
  const DATA_URL = {{ .dataURL | jsonify }};
  const TEXT = {
    hint: {{ .hint | jsonify }},
    cross: {{ .cross | jsonify }},
    postOne: {{ .postOne | jsonify }},
    postMany: {{ .postMany | jsonify }},
    seeTag: {{ .seeTag | jsonify }},
    allTags: {{ .allTags | jsonify }},
    web: {{ .web | jsonify }},
    webEmpty: {{ .webEmpty | jsonify }},
    webVia: {{ .webVia | jsonify }},
  };
  const SITE_HOST = {{ .siteHost | jsonify }};

  function webURL(query) {
    return 'https://duckduckgo.com/?q=' + encodeURIComponent('site:' + SITE_HOST + ' ' + query);
  }
  const MAX_CHIPS = 12;

  let dataPromise = null;
  let optionId = 0;

  function loadData() {
    if (!dataPromise) {
      dataPromise = fetch(DATA_URL)
        .then((r) => r.json())
        .then((d) => {
          d.tags.forEach((t) => {
            t.norm = t.terms.map(normalize).filter(Boolean);
            t.words = [];
            t.norm.forEach((n) => n.split('-').forEach((w) => w && t.words.push(w)));
          });
          return d;
        })
        .catch((err) => {
          dataPromise = null;
          throw err;
        });
    }
    return dataPromise;
  }

  // Mesma regra dos slugs do blog: minúsculas, sem acento, só [a-z0-9] e hífens.
  function normalize(s) {
    return String(s || '')
      .normalize('NFD')
      .replace(/[̀-ͯ]/g, '')
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/^-+|-+$/g, '');
  }

  function plural(n) {
    return (n === 1 ? TEXT.postOne : TEXT.postMany).replace('%d', n);
  }

  function nextId() {
    return 'nb-tag-opt-' + optionId++;
  }

  // Tags que casam com o termo: exato primeiro; senão, começo da tag ou de
  // uma das palavras dela ("#auto" acha "automacao-industrial").
  function matchTags(data, term) {
    if (!term) return data.tags;
    const exact = data.tags.filter((t) => t.norm.includes(term));
    if (exact.length) return exact;
    return data.tags.filter(
      (t) => t.norm.some((n) => n.startsWith(term)) || t.words.some((w) => w.startsWith(term))
    );
  }

  // Uma linha por tag: "Tags > N posts" em cima e o nome embaixo. O match
  // repete o título sem trecho, e o Hextra não desenha uma segunda linha.
  // (Sem "#" no título: o Hextra destaca o texto digitado, e o "#" ficava azul.)
  function tagGroup(tag) {
    return {
      id: nextId(),
      route: tag.url,
      title: tag.label,
      breadcrumbs: [TEXT.allTags, plural(tag.count)],
      matches: [{ id: nextId(), route: tag.url, title: tag.label, content: '' }],
    };
  }

  function postGroup(data, url, crumbs) {
    const p = data.posts[url];
    return {
      id: nextId(),
      route: url,
      title: p.title,
      breadcrumbs: crumbs,
      matches: [{ id: nextId(), route: url, title: p.title, content: p.desc || p.date }],
    };
  }

  function tagSearch(data, query) {
    const tokens = query.trim().split(/\s+/);
    const tagTerms = tokens.filter((t) => t.startsWith('#')).map((t) => normalize(t.slice(1)));
    const text = normalize(tokens.filter((t) => !t.startsWith('#')).join(' '));

    // "#" sozinho (ou "#" + começo de uma tag ambígua): lista de tags.
    if (tagTerms.length === 1) {
      const found = matchTags(data, tagTerms[0]);
      if (found.length !== 1) return found.map(tagGroup);
    }

    // Uma lista de tags por termo; o post precisa ter ao menos uma de cada.
    const sets = tagTerms.map((term) => matchTags(data, term));
    if (sets.some((s) => !s.length)) return [];
    const postSets = sets.map((s) => new Set(s.flatMap((t) => t.posts)));
    let urls = [...postSets[0]].filter((u) => postSets.every((set) => set.has(u)));
    if (text) {
      urls = urls.filter((u) => {
        const p = data.posts[u];
        return normalize(p.title + ' ' + p.desc).includes(text);
      });
    }
    // Mais novos primeiro.
    urls.sort((a, b) => data.posts[b].ts - data.posts[a].ts);

    const chosen = sets.map((s) => s[0]);
    const label = chosen.map((t) => '#' + t.label).join(' + ');
    const groups = [];
    if (chosen.length === 1 && !text) groups.push(tagGroup(chosen[0]));
    urls.forEach((u) => groups.push(postGroup(data, u, [label, data.posts[u].date])));
    return groups;
  }

  // Busca normal que é o nome de uma tag: sugere a tag no topo.
  function suggestion(data, query) {
    const term = normalize(query);
    if (!term) return [];
    const exact = data.tags.filter((t) => t.norm.includes(term));
    return exact.map((t) => {
      const title = TEXT.seeTag.replace('%s', t.label).replace('%t', '#' + t.norm[0]);
      return {
        id: nextId(),
        route: t.url,
        title: title,
        breadcrumbs: [TEXT.allTags, plural(t.count)],
        matches: [{ id: nextId(), route: t.url, title: title, content: '' }],
      };
    });
  }

  // Último resultado: a mesma busca no DuckDuckGo, só neste site. Quando o
  // blog não achou nada, vira o único resultado, com destaque (id nb-web-empty-*).
  function webGroup(query, empty) {
    const title = (empty ? TEXT.webEmpty : TEXT.web).replace('%s', query);
    const id = (empty ? 'nb-web-empty-' : 'nb-web-') + optionId++;
    return {
      id: id,
      route: webURL(query),
      title: title,
      breadcrumbs: [TEXT.webVia],
      matches: [{ id: id + '-m', route: webURL(query), title: title, content: '' }],
    };
  }

  function wrapSearch() {
    const hs = window.hextraSearch;
    if (!hs || hs.__nbTags) return;
    const original = hs.search.bind(hs);
    hs.search = async function (query) {
      optionId = 0;
      const q = String(query || '').trim();
      let data = null;
      try {
        data = await loadData();
      } catch (err) {
        console.warn('[tag-search]', err);
      }
      if (q.startsWith('#')) return data ? tagSearch(data, q) : [];
      const results = (data ? suggestion(data, q) : []).concat(await original(query));
      if (q) results.push(webGroup(q, results.length === 0));
      return results;
    };
    hs.__nbTags = true;
  }

  // O link do DuckDuckGo abre em outra aba (clique ou Enter, que o Hextra
  // transforma em clique).
  function watchWebLinks(dialog) {
    const list = dialog.querySelector('.hextra-search-results');
    if (!list) return;
    new MutationObserver(() => {
      list.querySelectorAll('a[id^="nb-web-"]').forEach((a) => {
        a.target = '_blank';
        a.rel = 'noopener';
      });
    }).observe(list, { childList: true });
  }

  // Dica com o campo vazio: texto + tags mais usadas como botões.
  function buildHint(dialog, input) {
    const viewport = dialog.querySelector('[data-search-viewport]');
    if (!viewport || dialog.querySelector('.nb-search-hint')) return;
    const box = document.createElement('div');
    box.className = 'nb-search-hint';
    const p = document.createElement('p');
    p.textContent = TEXT.hint;
    const p2 = document.createElement('p');
    p2.className = 'nb-search-hint-sub';
    p2.textContent = TEXT.cross;
    const chips = document.createElement('div');
    chips.className = 'nb-search-chips';
    box.append(p, p2, chips);
    viewport.insertAdjacentElement('afterend', box);

    loadData()
      .then((data) => {
        data.tags.slice(0, MAX_CHIPS).forEach((t) => {
          const b = document.createElement('button');
          b.type = 'button';
          b.className = 'nb-search-chip';
          b.textContent = '#' + t.label;
          b.addEventListener('click', () => {
            input.value = '#' + t.norm[0] + ' ';
            input.dispatchEvent(new Event('input', { bubbles: true }));
            input.focus();
          });
          chips.appendChild(b);
        });
        if (!data.tags.length) chips.hidden = true;
      })
      .catch(() => { chips.hidden = true; });

    const update = () => { box.hidden = input.value.trim() !== ''; };
    input.addEventListener('input', update);
    new MutationObserver(update).observe(dialog, { attributes: true, attributeFilter: ['open'] });
    update();
  }

  document.addEventListener('DOMContentLoaded', () => {
    wrapSearch();
    const dialog = document.getElementById('hextra-search-dialog');
    const input = dialog && dialog.querySelector('.hextra-search-input');
    if (dialog && input) {
      buildHint(dialog, input);
      watchWebLinks(dialog);
    }
  });
})();
