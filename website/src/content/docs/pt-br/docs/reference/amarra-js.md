---
title: amarra.js
description: O contrato HTML público para Drive, frames e os builtins de amarra-hook inclusos.
sidebar:
  order: 6
---

`amarra.js` é o único script que um app gerado inclui (`/static/js/amarra.js`). Ele alimenta o **Drive** (interceptando navegações e fazendo morph da página) e os comportamentos embutidos de `amarra-hook`. O HTMX não é uma dependência pública.

## Como o Drive funciona

O Drive intercepta **todos os cliques e submits same-origin por padrão** — não existe atributo de opt-in. `<a>`, `<form>`, `{{ linkTo }}` e `<.form>` do kit são todos capturados, transformados em um `fetch` com o header `Amarra-Drive: true` mais CSRF, e a resposta faz morph de `#amarra-main`.

O primeiro carregamento, o `curl` e os crawlers recebem o layout completo. Remova um elemento do Drive com `data-amarra-skip`.

O Drive morfa só `#amarra-main`. Para atualizar um nó do shell (badge da nav, contador), a resposta inclui `<template data-amarra-outlet="id">…</template>` fora do main; depois do morph, o Drive copia o template para `#id` com `replaceChildren` (sem scripts). Helpers: `view.Outlet("id", inner)` / `{{ outlet "id" .N }}`. Resposta sem o template deixa o nó como está. Ids ausentes são ignorados.

Uma requisição que troca o **shell** do layout (login, signup, logout) precisa mudar o marcador `data-amarra-shell` no `<body>` — o scaffold emite `auth`/`app` a partir de `.Site.LoggedIn`. O Drive compara o valor e faz navegação completa em vez de morfar `#amarra-main`, para a página não ficar dentro do shell anterior (#249).

O layout renderiza `<meta name="csrf-token">`, e o Drive envia `X-CSRF-Token` em suas requisições (em par com o cookie double-submit `cais_csrf`).

Depois de um morph, `applyHead` copia um conjunto fechado do `<head>` da resposta para o `document.head`: `link[rel=canonical]`, `link[rel=alternate][hreflang]`, `meta[name=description]`, `meta[property^="og:"]`, `meta[name^="twitter:"]` e `script[type="application/ld+json"]` (JSON-LD via `textContent`). Tag que existia só na página anterior some. Stylesheets, preloads e outros scripts ficam no layout (#403).

## Scripts e reuso no morph

Um nó com o mesmo `id` nas duas respostas é o mesmo nó do DOM depois do morph: listeners JS e propriedades expandidas sobrevivem, enquanto `value`/atributos vêm do HTML novo e atributos `data-*` gravados só pelo JS são removidos. Tags `<script>` inline não rodam num morph; coloque o comportamento num script estático do layout e faça delegação em `document` uma vez atrás de uma flag em `window`, ou teardown antes do reinit (`removeEventListener`, `disconnect`, `cloneNode`) no `amarra:morphed`.

Não use `dataset.ready` como guarda de inicialização: o morph remove o atributo `data-*`, então a guarda não pula o reinit e `addEventListener` empilha um segundo listener. Os hooks embutidos seguem `updated` → `disconnect` → `connect`.

## Atributos

| Atributo                        | Aplica-se a               | Efeito                                                                                    |
| ------------------------------- | ------------------------- | ----------------------------------------------------------------------------------------- |
| `data-amarra-skip`              | `<a>`, `<form>`           | Remove esse elemento do Drive; ele navega ou envia normalmente.                           |
| `data-amarra-shell`             | `<body>`                  | Marcador de shell (`auth` / `app`); valor diferente na resposta força navegação completa. |
| `data-amarra-confirm`           | click / submit            | Pede confirmação (o texto é o valor) antes de executar a requisição.                      |
| `data-amarra-method`            | link                      | Usa este método HTTP para o link (por exemplo, `delete`).                                 |
| `data-amarra-disable-with`      | submit / button           | Rótulo para o qual o controle muda enquanto sua requisição está em andamento.             |
| `data-amarra-frame`             | link / form               | Aponta para um frame nomeado em vez do morph padrão de `#amarra-main`.                    |
| `data-amarra-outlet`            | `<template>`              | Depois do morph de `#amarra-main`, copia o template para `#id` no shell (#397).           |
| `amarra-click`                  | element                   | Vincula uma ação de click.                                                                |
| `amarra-change`                 | element                   | Vincula uma ação de change.                                                               |
| `amarra-submit`                 | element                   | Vincula uma ação de submit.                                                               |
| `amarra-debounce`               | element                   | Aplica debounce à ação vinculada.                                                         |
| `amarra-hook`                   | element                   | Anexa um hook embutido pelo nome (veja abaixo).                                           |
| `amarra-live`                   | element                   | Habilita o elemento no hub Live via WebSocket.                                            |
| `<amarra-frame loading="lazy">` | elemento `<amarra-frame>` | Elemento de frame; `loading="lazy"` o adia até que seja necessário.                       |

## Hooks embutidos (`amarra-hook`)

Defina `amarra-hook="<name>"` em um container para ativar um comportamento embutido.

| Hook        | Markup esperado                                                                                                                                                                                | Comportamento                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| ----------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `bulk`      | container `amarra-hook="bulk"`, `input[data-amarra-bulk-all]`, checkboxes das linhas `input[data-amarra-bulk-row]`, `[data-amarra-bulk-bar]` + `[data-amarra-bulk-count]` opcionais            | Selecionar tudo na página atual. O header mostra `indeterminate` quando algumas linhas estão selecionadas, e a barra opcional aparece quando a contagem é maior que zero. A ação em si continua um POST/DELETE do Drive com os ids selecionados.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `clipboard` | `data-amarra-copy`                                                                                                                                                                             | Copia o texto informado para a área de transferência.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `dialog`    | container `amarra-hook="dialog"`, `a\|button[data-amarra-dialog-open]`, `dialog[data-amarra-dialog-target]` com `<amarra-frame>` interno opcional, `button[data-amarra-dialog-close]` opcional | `<dialog>` nativo via `showModal()` (Esc, focus trap, `::backdrop`). `aria-modal="true"` na conexão; o foco volta para o opener ao fechar. Um `href` ou `data-amarra-dialog-src` no opener é copiado para o `<amarra-frame>` interno (ou `[data-amarra-dialog-body]`); setar `src` carrega o fragmento via `Amarra-Frame`. `preventDefault` roda antes para o Drive não morfar `#amarra-main`. Modal estática sem href continua como está. `<.modal>` e `<.drawer>` renderizam os alvos. Um `<dialog open>` vindo do servidor é promovido a `showModal()` na conexão (o re-render de 422 mantém o editor aberto). Um morph que derruba `open` libera o top layer (o 303 depois de salvar), então o clique continua funcionando. |
| `dropdown`  | container `amarra-hook="dropdown"`, `button[data-amarra-dropdown-button aria-expanded]`, `div[data-amarra-dropdown-menu hidden]`                                                               | Ações de linha / menus de overflow. O clique alterna; Esc e cliques fora fecham; um clique em item de menu fecha após agir.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `nav`       | container nav `amarra-hook="nav"` com as listas de classes `data-amarra-nav-on` / `data-amarra-nav-off`                                                                                        | Ressincroniza o link ativo após um morph do Drive. Compara `a.pathname === location.pathname` (query ignorada), define `aria-current="page"` e roda na conexão, em `amarra:morphed` e em `popstate`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `password`  | controle mais `data-amarra-password-for` opcional                                                                                                                                              | Alterna `type` e `aria-pressed`. Usa como fallback o `input` irmão mais próximo quando `data-amarra-password-for` está ausente; troca `aria-label` via `data-amarra-label-show` / `data-amarra-label-hide`. Os ícones aceitam `data-amarra-password-icon` (`data-cais-password-icon` é um alias legado).                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `reveal`    | controle com `data-amarra-reveal-show` e `data-amarra-reveal-target`                                                                                                                           | Mostra ou oculta o alvo quando o valor do controle corresponde — sem ida e volta ao Drive.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `select`    | `<select>` — o kit `<.select>` / `fieldSelect` emitem `amarra-hook="select"`, e qualquer `<select>` cru é auto-melhorado                                                                       | Combobox com busca por default: o controle nativo fica no DOM (valor, `required`, iOS) mas é clipado, e um trigger + listbox filtrada é injetado, gravando a escolha de volta e disparando `change`. Ponteiros grossos mantêm o picker do SO. Opt-out com `data-amarra-select-search="false"`; o placeholder da busca vem de `data-amarra-select-search-placeholder` (default por `document.documentElement.lang`).                                                                                                                                                                                                                                                                                                             |
| `sidebar`   | botão `amarra-hook="sidebar"` com `data-amarra-sidebar-target="#amarra-nav"`                                                                                                                   | Toggle da rail off-canvas. Define `data-amarra-sidebar-open` no painel, sincroniza `aria-expanded` e fecha com Esc ou clique fora.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `theme`     | controle com `amarra-hook="theme"`                                                                                                                                                             | Alterna `html.light`, persiste `localStorage["amarra-theme"]` e atualiza o meta `theme-color` opcional.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `tour`      | container `amarra-hook="tour"`, `[data-amarra-tour-start]`, N x `[data-amarra-tour-step]` com `data-amarra-tour-title` / `data-amarra-tour-text`                                               | Passo a passo por data-attribute: escurece a tela e ilumina cada passo na ordem do DOM com um balão (Anterior / Próximo → Concluir / pular / `n / total`). O app entrega só a copy; o hook cuida do overlay, do reposicionamento no scroll/resize (rAF) e do teclado (`→`/`Enter`, `←`, `Esc`). Passos invisíveis são ignorados e o foco volta ao botão de início.                                                                                                                                                                                                                                                                                                                                                              |

O CI compara esta tabela com `register(...)` em `pkg/amarra/js/hook.mjs`. Inclua uma linha ao registrar um builtin; remova a linha ao apagar um.

### Exemplos de hook

```html
<div amarra-hook="clipboard" data-amarra-copy="hi">Copy</div>

<button
  type="button"
  amarra-hook="password"
  data-amarra-password-for="#password"
  data-amarra-label-show="Show password"
  data-amarra-label-hide="Hide password"
>
  Show
</button>

<select
  amarra-hook="reveal"
  data-amarra-reveal-show="access_keys"
  data-amarra-reveal-target="#aws-keys"
>
  <option value="default_chain">Default chain</option>
  <option value="access_keys">Access keys</option>
</select>
<div id="aws-keys" hidden>…keys…</div>

<button
  type="button"
  amarra-hook="theme"
  data-amarra-theme-key="app-theme"
  data-amarra-theme-color="#f5f5f4"
  data-amarra-theme-color-off="#0f172a"
  data-amarra-theme-on-label="Dark mode"
  data-amarra-theme-off-label="Light mode"
>
  Light mode
</button>

<div amarra-hook="tour">
  <button type="button" data-amarra-tour-start>Como funciona</button>
  <section data-amarra-tour-step data-amarra-tour-title="Resumo" data-amarra-tour-text="…">
    …
  </section>
  <section data-amarra-tour-step data-amarra-tour-title="Filtros" data-amarra-tour-text="…">
    …
  </section>
</div>

<!-- Qualquer <select> ganha busca por default; opte por sair ou defina o placeholder: -->
<.select name="distribuidora" label="Distribuidora">
  <option value="">Selecione…</option>
  <option value="cpfl">Grupo CPFL</option>
  <option value="enel">Enel</option>
</.select>
<select name="estados" data-amarra-select-search-placeholder="Filtrar estados">…</select>
<select name="nativo" data-amarra-select-search="false">…</select>
```

O hook `theme` é configurável por elemento:

| Atributo                                                     | Padrão         | Finalidade                                      |
| ------------------------------------------------------------ | -------------- | ----------------------------------------------- |
| `data-amarra-theme-key`                                      | `amarra-theme` | Chave do `localStorage`.                        |
| `data-amarra-theme-class`                                    | `light`        | Classe alternada no `html`.                     |
| `data-amarra-theme-color` / `data-amarra-theme-color-off`    | —              | Hex para o meta `theme-color`.                  |
| `data-amarra-theme-on-label` / `data-amarra-theme-off-label` | —              | Troca o texto do botão (mantém `aria-pressed`). |

Um scaffold novo já embarca esse toggle na sidebar e a paleta em CSS variables — o `input.css` declara `--amarra-ink` / `-foam` / `-copper` / `-tide` (`:root` escuro, `html.light` claro) e o `tailwind.config.js` lê como `rgb(var(--amarra-*) / <alpha-value>)`, então a troca de classe re-tematiza o kit em vez de uns poucos overrides.

## Snippet de FOUC do tema

Coloque isto no `<head>` do layout antes do CSS para que um tema claro armazenado não pisque escuro. Se você definir um `data-amarra-theme-key` personalizado, copie essa chave para o snippet para que a restauração corresponda.

```html
<script nonce="{{ .CSPNonce }}">
  try {
    if (localStorage.getItem("amarra-theme") === "light")
      document.documentElement.classList.add("light");
  } catch (e) {}
</script>
```

:::note
A Content Security Policy em `script-src` é `'self'` mais um nonce por requisição (`view.Write` injeta `.CSPNonce`). Veja o [modelo de segurança](/amarra-cais/pt-br/docs/explanation/security-model/).
:::

:::tip
`amarra-live` é opt-in e só é necessário para páginas em tempo real; o CRUD fica no Drive. Veja [Formulários e validação](/amarra-cais/pt-br/docs/how-to/forms-and-validation/) para o lado do formulário no contrato.
:::
