# ARA 1176 — Neurodiversity Guide

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

**A heat map of contexts and needs — accommodations that fit.**

Map where support is needed — work, school, home against focus, sensory, communication and routine — and get ranked, practical accommodations. Private and offline.

## What it does

- Heat map of 3 contexts x 4 needs, weighted by intensity
- Built-in catalog of practical accommodations per cell, ranked by your requests
- Coverage score shows how much of the map you have explored
- {"requests":[{"context":"work","need":"sensory","intensity":8}]} — context: work|school|home; need: focus|sensory|communication|routine; intensity 1-10.

## Demo (offline, fictional data, reference date 2026-12-17)

```console
$ ./bin/ara1176 demo
ARA 1176 — Neurodiversity Guide (demo, 2026-12-17)
- work    focus          intensity  6
- work    sensory        intensity  9
- work    communication  intensity  7
- school  focus          intensity  7
- school  communication  intensity  6
- school  routine        intensity  8
- home    sensory        intensity  6
- home    routine        intensity  5
coverage 67% (mapped) · 8 requests · top recommendations: low_light(15) predictable_agenda(15) chunk_tasks(13) visual_schedule(13)
Note: it does not diagnose; it only organizes accommodations to discuss.
```

![print](assets/print.png)

![chart](assets/grafico.svg)

## Run

```console
./bin/ara1176 serve          # http://127.0.0.1:11760/
./bin/ara1176 demo           # offline demo
./bin/ara1176 guide exemplo/pedidos.json
./bin/ara1176 grafico assets/grafico.svg
./bin/ara1176 --version
make check                  # tests + chart diff + demo + example
```

Open http://127.0.0.1:PORT/ — English by default, EN/PT/ES selector with saved preference. Language: Go, standard library only, zero dependencies.

## API (local only)

- `GET /api/health` → `{"ok":true,"agente":"ara1176","porta":11760}`
- `GET /api/demo` → demo summary as JSON
- `POST /api/guide` → summary for your JSON input

## Tests

```console
make test
```

Tests cover the core, the trilingual page (same i18n keys in EN/PT/ES, selector, localStorage, English default) and the three READMEs.

## Privacy

Everything runs on your machine at 127.0.0.1:PORT. No account, no cloud, no telemetry, no external requests; your data never leaves the device.

## Honest limits

Honest limits: a local, private organizer based only on what you write down. It does not diagnose anything and does not replace a health, education or support professional; if you are in crisis or at risk, seek qualified help or local emergency services.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE). Changes: [CHANGELOG.md](CHANGELOG.md).
