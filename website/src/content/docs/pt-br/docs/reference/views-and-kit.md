---
title: Views e o kit incluso
description: O contrato do loader de templates do Amarra e os componentes de kit embutidos que você pode usar e sobrescrever.
sidebar:
  order: 5
---

O Amarra renderiza HTML no servidor. Os handlers chamam `view.Write`, que resolve um layout mais o corpo de uma página e expande quaisquer tags de kit `<.component>`. O boot carrega todos os templates uma vez com `view.Load`; uma tag `<.component>` desconhecida falha no boot, e não na primeira requisição.

## Contrato do loader de templates

`view.Load` faz glob de `web/templates/` uma vez no boot (`pkg/amarra/view/renderer.go`). O contrato é fixado por `pkg/amarra/view/renderer_contract_test.go`.

| Glob                             | Endereçável como               | Observações                                                                                                              |
| -------------------------------- | ------------------------------ | ------------------------------------------------------------------------------------------------------------------------ |
| `layouts/*.html`                 | `view.Page{Layout: "app"}`     | Plano. Pelo menos um layout é obrigatório.                                                                               |
| `pages/*.html`, `pages/*/*.html` | `view.Page{Name: "blog/post"}` | O Name é o caminho sob `pages/` sem o `.html`. Um nível de aninhamento, então um blog pode manter um arquivo por artigo. |
| `partials/*.html`                | `{{ template "card" . }}`      | Apenas plano. `partials/posts/card.html` nunca é carregado, e o erro aparece em tempo de renderização, não no boot.      |
| `components/*.html`              | override de `<.input>`         | Apenas plano. Kit incluso mais overrides do app, indexados pelo stem do arquivo. Um `<.x>` desconhecido falha no boot.   |

:::caution
`partials/` é apenas plano. Um partial aninhado como `partials/posts/card.html` é ignorado silenciosamente por `view.Load`, e a chamada `{{ template }}` só falha quando a página que precisa dele é renderizada.
:::

## Renderizando uma página

`view.Page` carrega o nome do layout, o nome da página e o map de dados:

```go
view.Write(w, r, h.views, view.Page{
  Layout: "app",
  Name:   "dashboard",
  Data: map[string]any{
    "Title":     h.catalog.T("dashboard.title"),
    "Site":      meta.ForRequest(h.site, r),
    "CSRFToken": csrf.TokenFromRequest(r),
    "Flash":     flashMsg,
  },
}, h.cfg)
```

Requisições Drive ainda renderizam o layout completo para que o `amarra.js` possa fazer morph de `#amarra-main`. Requisições Frame (`Amarra-Frame: <id>`) renderizam apenas o bloco `{{ define "frame:<id>" }}` correspondente.

Os layouts fornecem os marcadores de shell `#amarra-nav`, `#amarra-main` e `#amarra-toast-host`, e carregam um único script em `/static/js/amarra.js`.

## Corpos de página e frames

Toda página define um bloco `content` e pode definir blocos de frame nomeados. O layout renderiza o `content` da página dentro de `#amarra-main`.

```html
{{ define "content" }}
<h1>{{ .Title }}</h1>
<.form action="/items" method="post">
  <.input name="title" label="Title" value="{{ .Item.Title }}" error="{{ fieldError .Errors "title" }}" />
  <.button type="submit">Save</.button>
</.form>
{{ end }}

{{ define "frame:cart" }}
<div id="cart">{{ .CartTotal }}</div>
{{ end }}
```

Uma requisição de frame devolve o bloco `frame:<id>` sozinho, então o Drive pode trocar uma região menor em vez de todo o `#amarra-main`.

## Kit incluso

O kit fica em `web/templates/components/`. Sobrescreva um componente escrevendo um arquivo com o mesmo stem (por exemplo, `locale-toggle.html`); `amarra-cais g component <kit-name>` faz o seed do markup incluso e `amarra-cais g component --list` imprime os nomes que podem ser sobrescritos. Veja [Generators](/amarra-cais/pt-br/docs/reference/generators/).

| Componente      | Finalidade                                                                                            | Atributos documentados                                                                                                                                                                                                                                             |
| --------------- | ----------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `form`          | Shell de formulário                                                                                   | `action`, `method`, `enctype`. Attrs HTML extras (`data-amarra-skip`, `class`, `id`, `target`, `novalidate`) passam para o `<form>`. Injeta `csrf_token` a partir de `.CSRFToken`.                                                                                 |
| `input`         | Input de texto/email/arquivo                                                                          | `name`, `type`, `label`, `value`, `error`; `accept` em inputs de arquivo.                                                                                                                                                                                          |
| `password`      | Input de senha com o olho sobreposto dentro do campo (`amarra-hook="password"`)                       | `name`, `label`, `value`, `error`, `autocomplete`, `required`.                                                                                                                                                                                                     |
| `select`        | `<select>` nativo                                                                                     | As options vão no `.Inner`. `appearance: base-select` progressivo no `input.css` do scaffold atrás de `@supports`. Sem listbox JS.                                                                                                                                 |
| `textarea`      | Input de múltiplas linhas                                                                             | —                                                                                                                                                                                                                                                                  |
| `checkbox`      | Checkbox                                                                                              | —                                                                                                                                                                                                                                                                  |
| `button`        | Botão                                                                                                 | `type` (por exemplo, `type="submit"`).                                                                                                                                                                                                                             |
| `flash`         | Aviso flash de uso único                                                                              | `<.flash />` autocontido é permitido.                                                                                                                                                                                                                              |
| `nav`           | Container de navegação                                                                                | —                                                                                                                                                                                                                                                                  |
| `pagination`    | Paginação de listas                                                                                   | `base`.                                                                                                                                                                                                                                                            |
| `modal`         | Alvo do dialog para o hook `dialog`                                                                   | Boolean `open` emite o atributo `open`; o hook `dialog` promove para `showModal()`, então o re-render de 422 mantém o editor aberto.                                                                                                                               |
| `locale-toggle` | Seletor de locale / idioma: um botão `POST /locale` por locale; marca o idioma ativo (`aria-pressed`) | `current`; `action` opcional (padrão `/locale`); `locales` opcional (`en,pt,es` ou page `.Locales`). `links="pt:/artigo/x,en:/en/artigo/y"` opcional emite `<a hreflang data-amarra-skip>` no lugar dos forms (POST continua o padrão).                            |
| `stat`          | Card de KPI                                                                                           | `label`, `value`; `delta`, `hint`, `href` opcionais.                                                                                                                                                                                                               |
| `empty`         | Estado vazio                                                                                          | `title`, slot de corpo; link `href` ou `action` opcional.                                                                                                                                                                                                          |
| `table`         | Tabela de dados                                                                                       | As linhas vão no slot `.Inner`; `cols` vêm dos dados da página (maps `Field`/`Label`/`Sortable`); `sort`/`dir` para links de ordenação no servidor; `frame` opcional.                                                                                              |
| `filters`       | Formulário de filtro GET                                                                              | `action`; `frame`, `submit`, `clear` href opcionais. Os campos `.Inner` viram query params; inputs ocultos preservam `sort`/`page`.                                                                                                                                |
| `accordion`     | Grupo visual em volta dos collapses                                                                   | O slot são os collapses.                                                                                                                                                                                                                                           |
| `collapse`      | Painel nativo `<details>` / `<summary>`                                                               | `title`; booleano `open`; `name` opcional (mesmo name = grupo exclusivo).                                                                                                                                                                                          |
| `tabs`          | Faixa de abas em volta de `<.tab>`                                                                    | O slot são as abas. O morph do Drive restaura o painel com o `open` do HTML do servidor.                                                                                                                                                                           |
| `tab`           | Painel exclusivo `<details name>`                                                                     | `title`; booleano `open`; `name` opcional (padrão `tabs`). Teclado nativo do `<summary>`.                                                                                                                                                                          |
| `switch`        | Interruptor bool (checkbox estilizado)                                                                | `name`, `label`; booleano `checked`; `value` opcional (padrão `true`). Envia no `<.form>`. Bools de resource continuam checkbox até um follow-up.                                                                                                                  |
| `drawer`        | Painel lateral (`<dialog>` + hook `dialog`)                                                           | `id`, `title` opcional, boolean `open` opcional (mesma promoção de 422 do `<.modal>`). Opener e drawer no mesmo container `amarra-hook="dialog"`. Submit de filtros com `frame` morph a tabela; o drawer fica aberto até fechar. O generator de resource não muda. |
| `tooltip`       | Dica curta em hover e foco de teclado                                                                 | `text`. O slot é o trigger. Não use tooltip para copy obrigatória de form — isso vai no `error` do campo / hint visível.                                                                                                                                           |

O CI compara esta tabela com os stems em `pkg/amarra/view/components/` (`amarra-cais g component --list`). Inclua uma linha ao shippar um componente; remova a linha ao apagar um.

Todo componente tem exatamente um slot: `.Inner`. O `<.form>` injeta o campo CSRF para você, então não adicione outro dentro do slot. Para uploads, use `<.input type="file" accept="image/*" />` dentro de `<.form enctype="multipart/form-data">` e nunca defina `value` em um input de arquivo. Attrs opcionais do tag (`class`, `click`, `enctype`, `accept`, …) viram `$vars` vazias quando omitidas, então um tag do kit dentro de `{{ range }}` não dá 500 na struct da row. Campos de page data continuam no `.` (`<.flash />` lê `.Flash`; `<.pagination>` lê `.HasPrev` / `.Page`).

Os campos do kit usam `:user-invalid` para não pintar vermelho no primeiro paint. Um 422 continua definindo `.Error` / `aria-invalid` no Go; os dois sinais convivem.

## Estilizando o kit

O HTML do kit embutido vive dentro do módulo Go. O `tailwind.config.js` de um scaffold varre `./web/templates/**/*.html`, `./web/static/css/kit-classes.txt` e `pkg/amarra/view/components/**/*.html` do módulo, resolvido com `go list -m -f '{{.Dir}}' github.com/puppe1990/amarra-cais`. Mantenha o arquivo e o glob: sem eles o Tailwind poda toda utilidade usada só pelo kit e `<.input>`, `<.button>` e `<.flash />` ficam sem estilo (#372). O `kit-classes.txt` é o fallback quando o `go list -m` falha — no PaaS o CSS costuma rodar antes do `go: downloading` (#391). O `shippedKitContent()` avisa nessa falha; o `amarra-cais doctor` avisa se o arquivo faltar. Rode `go mod download` antes de `npm run build` quando der. Um app gerado antes desta mudança pode copiar `kit-classes.txt` e `shippedKitContent()` de um `amarra-cais new` novo ou rodar `amarra-cais g component <nome>` para cada componente que usa.

## Interpolação de atributos do kit

Os atributos do kit interpolam como markup comum, então um único valor pode misturar texto estático com dados da página:

```html
<.stat label="Potência" value="{{ .Power }} kWp" />
```

renderiza `5 kWp`. Um `{{ .X }}` sozinho mantém a expressão bruta, então dados que não são string continuam funcionando dentro dos próprios blocos `if`/`range` do componente.

Não coloque uma ação de controle em um valor de atributo: um `{{ if }}` ou `{{ range }}` dentro de um atributo falha no boot em vez de imprimir `{{ … }}` para o usuário.

:::note
Ambas as regras de falha no boot são intencionais. Uma tag `<.x>` desconhecida e uma ação de controle dentro de um valor de atributo param o processo na inicialização, então o erro nunca chega a uma página renderizada.
:::

:::tip
O Drive devolve o layout inteiro enquanto os frames devolvem um bloco — veja [amarra.js](/amarra-cais/pt-br/docs/reference/amarra-js/) para as regras de interrupção e [template helpers](/amarra-cais/pt-br/docs/reference/template-helpers/) para `csrfField`, `linkTo` e os helpers de formulário. A justificativa por trás do modelo HTML-first está em [Views e Drive](/amarra-cais/pt-br/docs/explanation/views-and-drive/).
:::
