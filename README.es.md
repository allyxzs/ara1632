<p align="center"><img src="assets/demo.gif" alt="ARA 1632 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1632 logo" width="120"></p>

# ARA 1632 — Cuaderno de la Estación Meteorológica

**Temperatura, presión y humedad — el barómetro cuenta la tendencia.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1632/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1632 registra lecturas de la estación meteorológica casera: temperatura, presión y humedad durante el día, tendencia de presión de la primera a la última lectura, promedios, rangos y clases de presión.

- barometer dial cluster — dark premium dashboard, glass cards, neon accent #e879f9
- Inputs: Temperatura, Presión, Humedad
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interfaz

![ARA 1632](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1632 demo
./bin/ara1632 log exemplo/exemplo.json
./bin/ara1632 grafico assets/grafico.svg
./bin/ara1632 serve   # http://127.0.0.1:16320
make check
```

## Demo determinista

```text
ARA 1632 — Cuaderno de la Estación Meteorológica (demo, 2026-12-18)
- Morning              1018.00 hPa   alta presión
- Midday               1015.00 hPa   alta presión
- Afternoon            1010.00 hPa   estable
- Evening              1006.00 hPa   estable
- Night                1002.00 hPa   baja presión
5 registros · promedio 1010.20 · mayor Morning · menor Night
```

## Ejemplo de entrada

[`exemplo/exemplo.json`](exemplo/exemplo.json) — Datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1632","porta":16320}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/log` | analyze `{"items":[...]}` |

## Pruebas

```bash
make check
```

## Privacidad

Se ejecuta solo en 127.0.0.1; tus datos nunca salen de esta máquina. Sin telemetría, sin CDN, sin cuentas.

## Límites honestos

Cuaderno casero — la tendencia de presión es apoyo de observación, no pronóstico oficial; consulta servicios oficiales para alertas.

MIT · Copyright (c) 2026 allyxzs
