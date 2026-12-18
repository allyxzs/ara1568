# ARA 1568 · Guia de Integridade Acadêmica

[English](README.md) · **Português** · [Español](README.es.md)

![ARA 1568 Guia de Integridade Acadêmica demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1568 logo" width="96" align="left">

**Uma mesa de citações que confere se suas afirmações se apoiam em fontes.**

Plagiarism, citation and academic integrity guide — mesa de citações da biblioteca · só local. Tudo roda na sua máquina: só biblioteca padrão, zero dependências, sem telemetria, sem rede externa, sem CDN. Suas entradas nunca saem de `127.0.0.1`.

<br clear="left">

![A página local](assets/print.png)

## O que faz

- Nota de integridade por cobertura de citações, citações de paráfrases, fontes revisadas por pares, proporção de aspas, similaridade e declaração de IA.
- Alertas nomeados para as armadilhas clássicas: paráfrase sem citação, texto cheio de aspas, fontes fracas, IA não declarada.
- Guia de hábitos de estudo, deliberadamente não é detector de plágio: pontua contagens que você fornece, localmente.
- **Trilingual interface** — complete EN (default) / PT / ES page with a visible selector and the preference saved in `localStorage`; READMEs in the three languages.

![Notas da demo determinística, geradas pelo próprio agente](assets/grafico.svg)

## Exemplo real (demo determinística)

```console
$ ./bin/ara1568 demo
ARA 1568 — Academic Integrity Guide (demo, 2026-12-18)
- Copy-paste essay (fictional)  score 19.23  flagged  [uncited_claims, uncited_paraphrase, high_similarity, quote_heavy, weak_sources, ai_undisclosed]
- Blog-style analysis (fictional)  score 69.91  review  [uncited_claims, weak_sources, ai_undisclosed]
- First-year report (fictional)  score 72.27  review  [uncited_claims, uncited_paraphrase]
- Rivers and Cities (fictional)  score 93.8  sound
- Literature review (fictional)  score 96.71  sound
- Lab notebook summary (fictional)  score 96.87  sound
6 items · average 74.8 · flagged 3 · top Lab notebook summary (fictional)
next: cite_claims, cite_paraphrases, add_peer_sources, reduce_quotes, disclose_ai, consult_instructor
```

Input format: `{"works":[...]}` — cada um com `id`, `title`, `totalClaims`, `citedClaims`, `paraphrases`, `paraphrasesCited`, `totalWords`, `quotedWords`, `sources`, `peerReviewedSources`, `similarityPct`, `aiUsed`, `aiDisclosed`.

```console
./bin/ara1568 review exemplo/works.json
./bin/ara1568 review exemplo/works.json --json
```

## Como rodar

Requires Go 1.22+. Sem instalação, sem dependências, sem conta. O servidor escuta só em `127.0.0.1:15680`.

```console
./bin/ara1568 demo            # offline deterministic demo (fictional data, 2026-12-18)
./bin/ara1568 review exemplo/works.json
./bin/ara1568 grafico         # deterministic SVG chart
./bin/ara1568 serve           # http://127.0.0.1:15680/
./bin/ara1568 --version
make test
make check                   # tests + chart diff + demo + example
```

CLI accepts `--lang en|pt|es` for its title line; the page and READMEs cover the three languages fully.

## API local

| Rota | Descrição |
|---|---|
| `GET /` | Página trilíngue (EN/PT/ES) |
| `GET /api/health` | `{"ok":true,"agente":"ara1568","porta":15680}` |
| `GET /api/demo` | Deterministic demo analysis |
| `POST /api/review` | Main analysis (JSON body as above) |

Entrada inválida retorna HTTP 400 com mensagem `error` clara.

## Testes

```console
make test
```

12 testes cobrem as regras do núcleo, validação, demo e gráfico determinísticos, o contrato HTTP e a regra trilíngue (dicionários EN/PT/ES com as mesmas chaves, seletor + preferência salva + inglês padrão no HTML servido, e os três READMEs se linkando).

## Privacidade

Tudo roda na sua máquina: só biblioteca padrão, zero dependências, sem telemetria, sem rede externa, sem CDN. Suas entradas nunca saem de `127.0.0.1`.

## Limites honestos

Este guia ensina hábitos de citação; não é detector de plágio, não é aconselhamento jurídico e não julga originalidade nem as regras da sua instituição. Professor, biblioteca e comissão de integridade são a autoridade.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
