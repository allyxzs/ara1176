# ARA 1176 — Guia de Neurodiversidade

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

**Um mapa de calor de contextos e necessidades — adaptações que cabem.**

Mapeie onde o apoio é necessário — trabalho, escola, casa contra foco, sensorial, comunicação e rotina — e receba adaptações práticas ranqueadas. Privado e offline.

## O que faz

- Mapa de calor de 3 contextos x 4 necessidades, ponderado por intensidade
- Catálogo embutido de adaptações práticas por célula, ranqueado pelos seus pedidos
- Pontuação de cobertura mostra quanto do mapa você explorou
- {"requests":[{"context":"work","need":"sensory","intensity":8}]} — context: work|school|home; need: focus|sensory|communication|routine; intensity 1-10.

## Demo (offline, dados fictícios, data de referência 2026-12-17)

```console
$ ./bin/ara1176 demo
ARA 1176 — Guia de Neurodiversidade (demo, 2026-12-17)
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

## Como rodar

```console
./bin/ara1176 serve          # http://127.0.0.1:11760/
./bin/ara1176 demo           # offline demo
./bin/ara1176 guide exemplo/pedidos.json
./bin/ara1176 grafico assets/grafico.svg
./bin/ara1176 --version
make check                  # tests + chart diff + demo + example
```

Abra http://127.0.0.1:PORT/ — inglês por padrão, seletor EN/PT/ES com preferência salva. Language: Go, standard library only, zero dependencies.

## API (só local)

- `GET /api/health` → `{"ok":true,"agente":"ara1176","porta":11760}`
- `GET /api/demo` → demo summary as JSON
- `POST /api/guide` → summary for your JSON input

## Testes

```console
make test
```

Os testes cobrem o núcleo, a página trilíngue (mesmas chaves i18n em EN/PT/ES, seletor, localStorage, inglês padrão) e os três READMEs.

## Privacidade

Tudo roda na sua máquina em 127.0.0.1:PORT. Sem conta, sem nuvem, sem telemetria, sem requisições externas; seus dados não saem do aparelho.

## Limites honestos

Limites honestos: organizador local e privado, baseado só no que você registra. Não diagnostica nada e não substitui profissional de saúde, educação ou apoio; em crise ou risco, procure ajuda qualificada ou emergência local.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE). Changes: [CHANGELOG.md](CHANGELOG.md).
