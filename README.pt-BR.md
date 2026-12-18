<p align="center"><img src="assets/demo.gif" alt="ARA 1632 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1632 logo" width="120"></p>

# ARA 1632 — Caderno da Estação Meteorológica

**Temperatura, pressão e umidade — o barômetro conta a tendência.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1632/actions/workflows/ci.yml/badge.svg)

## O que faz

ARA 1632 registra leituras da estação meteorológica caseira: temperatura, pressão e umidade ao longo do dia, tendência de pressão da primeira à última leitura, médias, amplitudes e classes de pressão.

- barometer dial cluster — dark premium dashboard, glass cards, neon accent #e879f9
- Inputs: Temperatura, Pressão, Umidade
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interface

![ARA 1632](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1632 demo
./bin/ara1632 log exemplo/exemplo.json
./bin/ara1632 grafico assets/grafico.svg
./bin/ara1632 serve   # http://127.0.0.1:16320
make check
```

## Demo determinística

```text
ARA 1632 — Caderno da Estação Meteorológica (demo, 2026-12-18)
- Morning              1018.00 hPa   alta pressão
- Midday               1015.00 hPa   alta pressão
- Afternoon            1010.00 hPa   estável
- Evening              1006.00 hPa   estável
- Night                1002.00 hPa   baixa pressão
5 registros · média 1010.20 · maior Morning · menor Night
```

## Exemplo de entrada

[`exemplo/exemplo.json`](exemplo/exemplo.json) — Dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1632","porta":16320}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/log` | analyze `{"items":[...]}` |

## Testes

```bash
make check
```

## Privacidade

Roda só em 127.0.0.1; seus dados nunca saem desta máquina. Sem telemetria, sem CDN, sem contas.

## Limites honestos

Caderno caseiro — a tendência de pressão é apoio de observação, não previsão oficial; consulte serviços oficiais para alertas.

MIT · Copyright (c) 2026 allyxzs
