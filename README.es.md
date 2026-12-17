# ARA 1176 — Guía de Neurodiversidad

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

**Un mapa de calor de contextos y necesidades: ajustes que encajan.**

Mapea dónde se necesita apoyo — trabajo, escuela, casa frente a concentración, sensorial, comunicación y rutina — y recibe ajustes prácticos ordenados. Privado y sin conexión.

## Qué hace

- Mapa de calor de 3 contextos x 4 necesidades, ponderado por intensidad
- Catálogo integrado de ajustes prácticos por celda, ordenado por tus solicitudes
- La cobertura muestra cuánto del mapa has explorado
- {"requests":[{"context":"work","need":"sensory","intensity":8}]} — context: work|school|home; need: focus|sensory|communication|routine; intensity 1-10.

## Demo (sin conexión, datos ficticios, fecha de referencia 2026-12-17)

```console
$ ./bin/ara1176 demo
ARA 1176 — Guía de Neurodiversidad (demo, 2026-12-17)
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

## Cómo ejecutar

```console
./bin/ara1176 serve          # http://127.0.0.1:11760/
./bin/ara1176 demo           # offline demo
./bin/ara1176 guide exemplo/pedidos.json
./bin/ara1176 grafico assets/grafico.svg
./bin/ara1176 --version
make check                  # tests + chart diff + demo + example
```

Abre http://127.0.0.1:PORT/ — inglés por defecto, selector EN/PT/ES con preferencia guardada. Language: Go, standard library only, zero dependencies.

## API (solo local)

- `GET /api/health` → `{"ok":true,"agente":"ara1176","porta":11760}`
- `GET /api/demo` → demo summary as JSON
- `POST /api/guide` → summary for your JSON input

## Pruebas

```console
make test
```

Las pruebas cubren el núcleo, la página trilingüe (mismas claves i18n en EN/PT/ES, selector, localStorage, inglés por defecto) y los tres README.

## Privacidad

Todo corre en tu máquina en 127.0.0.1:PORT. Sin cuenta, sin nube, sin telemetría, sin peticiones externas; tus datos no salen del dispositivo.

## Límites honestos

Límites honestos: organizador local y privado, basado solo en lo que registras. No diagnostica nada y no sustituye a un profesional de salud, educación o apoyo; en crisis o riesgo, busca ayuda cualificada o emergencias locales.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE). Changes: [CHANGELOG.md](CHANGELOG.md).
