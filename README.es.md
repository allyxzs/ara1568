# ARA 1568 · Guía de Integridad Académica

[English](README.md) · [Português](README.pt-BR.md) · **Español**

![ARA 1568 Guía de Integridad Académica demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1568 logo" width="96" align="left">

**Un escritorio de citas que comprueba que tus afirmaciones se apoyan en fuentes.**

Plagiarism, citation and academic integrity guide — escritorio de citas de la biblioteca · solo local. Todo funciona en tu máquina: solo biblioteca estándar, cero dependencias, sin telemetría, sin red externa, sin CDN. Tus entradas nunca salen de `127.0.0.1`.

<br clear="left">

![La página local](assets/print.png)

## Qué hace

- Nota de integridad por cobertura de citas, citas de paráfrasis, fuentes revisadas por pares, proporción de comillas, similitud y declaración de IA.
- Alertas nombradas para las trampas clásicas: paráfrasis sin cita, texto lleno de comillas, fuentes débiles, IA no declarada.
- Guía de hábitos de estudio, deliberadamente no es un detector de plagio: puntúa conteos que tú proporcionas, localmente.
- **Trilingual interface** — complete EN (default) / PT / ES page with a visible selector and the preference saved in `localStorage`; READMEs in the three languages.

![Puntuaciones de la demo determinista, generadas por el propio agente](assets/grafico.svg)

## Ejemplo real (demo determinista)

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

Input format: `{"works":[...]}`: cada uno con `id`, `title`, `totalClaims`, `citedClaims`, `paraphrases`, `paraphrasesCited`, `totalWords`, `quotedWords`, `sources`, `peerReviewedSources`, `similarityPct`, `aiUsed`, `aiDisclosed`.

```console
./bin/ara1568 review exemplo/works.json
./bin/ara1568 review exemplo/works.json --json
```

## Cómo ejecutar

Requires Go 1.22+. Sin instalación, sin dependencias, sin cuenta. El servidor escucha solo en `127.0.0.1:15680`.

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

| Ruta | Descripción |
|---|---|
| `GET /` | Página trilingüe (EN/PT/ES) |
| `GET /api/health` | `{"ok":true,"agente":"ara1568","porta":15680}` |
| `GET /api/demo` | Deterministic demo analysis |
| `POST /api/review` | Main analysis (JSON body as above) |

La entrada inválida devuelve HTTP 400 con un mensaje `error` claro.

## Pruebas

```console
make test
```

12 pruebas cubren las reglas del núcleo, la validación, la demo y el gráfico deterministas, el contrato HTTP y la regla trilingüe (diccionarios EN/PT/ES con las mismas claves, selector + preferencia guardada + inglés por defecto en el HTML servido, y los tres README enlazándose).

## Privacidad

Todo funciona en tu máquina: solo biblioteca estándar, cero dependencias, sin telemetría, sin red externa, sin CDN. Tus entradas nunca salen de `127.0.0.1`.

## Límites honestos

Esta guía enseña hábitos de cita; no es un detector de plagio, no es asesoramiento jurídico y no juzga la originalidad ni las reglas de tu institución. Tu docente, biblioteca y oficina de integridad son la autoridad.

## Licencia

MIT: ver [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
