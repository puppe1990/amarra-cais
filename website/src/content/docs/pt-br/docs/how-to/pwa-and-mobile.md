---
title: PWA e mobile
description: Teste no seu celular pela LAN, incremente o cache do service worker e passe no checklist do doctor mobile.
sidebar:
  order: 9
---

Apps Amarra são entregues como PWAs instaláveis: manifest, service worker, página offline, ícones e fullscreen. Alguns comandos mantêm essa experiência atualizada enquanto você desenvolve em um celular.

## Teste no seu celular pela LAN

`boot.Print` mostra as URLs **LAN** nas quais o servidor está acessível para testes no celular via Wi‑Fi. Quando o banner já rolou para fora da tela, `GET /health` retorna a mesma lista como `lan_urls` através de `netutil.HealthPayload`:

```bash
curl -s http://localhost:8080/health
```

Use o array `lan_urls` — nunca concatene `APP_URL` e a porta à mão. Em produção `lan_urls` é omitido, já que o app só é acessível no seu host público.

## Incremente o cache do service worker

O service worker faz cache do seu CSS, JS e páginas. Depois de mudar templates ou HTML, incremente o cache dele para que os celulares peguem os novos assets:

```bash
amarra-cais pwa --bump
```

Isso atualiza os assets vendored e incrementa `CACHE_VERSION` em `sw.js`. `amarra-cais dev` incrementa o cache automaticamente sempre que `sw.js` existe, então a iteração local fica atualizada sem um passo manual. O service worker é network-first para `/static/js/` (JS do framework e da app) e `/static/css/`, e esses fetches usam `cache: "no-cache"` para um deploy não ficar preso no cache HTTP do ano passado. Ícones, imagens e o web manifest continuam cache-first e ainda precisam de `--bump`.

## Regras próprias no service worker

`web/static/js/sw.js` é gerado: todo `amarra-cais pwa` (e todo upgrade do framework que pede para rodá-lo) reescreve o arquivo a partir do template embutido, então não edite `sw.js` direto. Guarde as regras específicas do app em `web/sw.custom.js` — o `amarra-cais pwa` injeta esse arquivo no worker gerado e nunca sobrescreve o arquivo-fonte.

O código injetado roda uma vez quando o worker inicia, depois dos helpers do framework, então pode adicionar constantes, entradas de precache ou listeners extras. Para interceptar fetches **antes** dos handlers embutidos (e antes do fallback offline de `navigate`), defina `self.amarraSwFetchBefore(event, request, url)`. Retorne `true` para pular o tratamento do framework — ele só chama `event.respondWith()` quando o hook não retorna `true`:

```js
// web/sw.custom.js
self.amarraSwFetchBefore = (event, request, url) => {
  // Deixe o navegador baixar estes documentos direto; o handler de navigate
  // interceptaria e o Chrome salvaria o arquivo com o nome errado.
  if (/^\/projetos\/\d+\/(pdf|xlsx|docx|dwg|dxf|svg)\//.test(url.pathname)) {
    return true;
  }
  return false; // segue as regras embutidas de network-first/cache-first
};
```

Retornar `true` sem chamar `event.respondWith()` entrega a requisição ao navegador sem tocar nela. Chame `event.respondWith(...)` dentro do hook e retorne `true` para responder você mesmo. Se o hook lançar erro, o erro é logado e os handlers embutidos continuam rodando. Rode `amarra-cais pwa` de novo depois de editar `web/sw.custom.js` para a mudança entrar no `sw.js` (use `--bump` quando os celulares também precisarem descartar os caches).

## Rode as verificações mobile

```bash
amarra-cais doctor --mobile
```

O doctor mobile verifica o markup de flash, o CSP de Google Fonts, `amarra.js`, o cache do service worker (network-first `/static/js/`), o CSS do formulário de chat, o container de scroll `#chat-messages` e o `lan_urls` do health.

:::caution
O CSP padrão bloqueia `fonts.googleapis.com`. O scaffold linka a fonte de título do site de docs (Fraunces) e já libera os dois hosts no `.env` gerado — apague esse `<link>` e as linhas `CSP_STYLE_SRC` / `CSP_FONT_SRC` para voltar ao padrão estrito com fontes do sistema.
:::

## Assets de marca

Os scaffolds entregam a marca do barco da documentação em `web/static/favicon.svg` (ícone da aba), um tile **placeholder neutro** (`pkg/cais/pwa/assets/icon.png`, 512×512), um `icons/icon-512-maskable.png` gerado e o `web/static/img/go-on-cais.jpg` de boas-vindas usado pelo define `cais_logo`. O manifest separa os ícones `any` (192 + 512) do ícone `maskable`. `amarra-cais doctor` avisa enquanto `web/static/favicon.svg`, `web/static/icons/*`, `og.png` e `img/go-on-cais.jpg` ainda forem os padrões entregues. Substitua-os pela sua própria marca antes de publicar; `amarra-cais pwa --force` restaura os assets de marca para os padrões se você precisar de uma folha em branco. O `new` grava o JPG de boas-vindas uma vez — `amarra-cais pwa` atualiza só os assets de runtime e não o recria se o app apagar o arquivo (#382).

## Checklist mobile

1. `amarra-cais doctor --mobile`
2. `amarra-cais pwa --bump`
3. Abra a URL **LAN** do boot no seu celular.
4. Permaneça na página enquanto um stream SSE roda — o Drive faz morph de `#amarra-main`, e uma navegação completa derruba o `EventSource`.

:::tip
Se o celular mostrar uma página obsoleta, force o fechamento do PWA instalado para que o service worker busque os assets novamente após o incremento do cache.
:::

## Relacionados

- [Chat em streaming](/amarra-cais/pt-br/docs/how-to/streaming-chat/) — por que uma página ao vivo não deve navegar no meio do stream.
- [Deploy em produção](/amarra-cais/pt-br/docs/how-to/deploy/) — entregue os assets do PWA ao lado do binário.
- [Referência da CLI](/amarra-cais/pt-br/docs/reference/cli/) — `pwa`, `doctor` e `dev`.
- [Seu primeiro app](/amarra-cais/pt-br/docs/getting-started/your-first-app/) — o scaffold que entrega essa configuração de PWA.
