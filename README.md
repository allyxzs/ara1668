<p align="center"><img src="assets/logo.svg" width="120" alt="ara1668 logo"></p>

# ara1668 — Entomology Notebook

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

> Insect orders and identification notebook — local, private, trilingual.

## What it does

Local-first insect orders and identification notebook. Dark premium dashboard with a specimen pin drawer hero, trilingual EN/PT/ES interface (English by default, choice saved), zero dependencies, standard library only.

- Records: **Specimens** × **Avg size (mm)**, with totals, average, top record and share.
- Built-in calculator: **Specimen condition index** (pts).
- Deterministic offline demo (fictional data, reference date 2026-12-18).

![print](assets/print.png)

![chart](assets/grafico.svg)

## Quick start

```sh
make check
make demo
make serve
```

Open http://127.0.0.1:16680 after `make serve`. CLI: `demo`, `analyze exemplo/items.json`, `grafico [path]`, `serve`, `--version`, `--lang en|pt|es`.

## Example (real demo output)

```json
{
  "agent": "ara1668",
  "name": "Entomology Notebook",
  "reference_date": "2026-12-18",
  "items": [
    {
      "name": "Coleoptera",
      "value": 42,
      "secondary": 12
    },
    {
      "name": "Lepidoptera",
      "value": 35,
      "secondary": 28
    },
    {
      "name": "Hymenoptera",
      "value": 51,
      "secondary": 9
    },
    {
      "name": "Diptera",
      "value": 28,
      "secondary": 6
    },
    {
      "name": "Hemiptera",
      "value": 19,
      "secondary": 11
    },
    {
      "name": "Orthoptera",
      "value": 14,
      "secondary": 32
    }
  ],
  "summary": {
    "agent": "ara1668",
    "count": 6,
    "total": 189,
    "average": 31.5,
    "top": "Hymenoptera",
    "top_value": 51,
    "top_share_pct": 27.0,
    "secondary_average": 16.33,
    "reference_date": "2026-12-18"
  }
}
```

## API

`GET /api/health`, `GET /api/demo`, `POST /api/analyze` with `{"items":[{"name":"x","value":1,"secondary":2}]}`.

## Tests

`make check` runs the full test suite (including trilingual checks), regenerates the chart and diffs it, and runs demo + analyze on the example.

## Privacy

Runs only on 127.0.0.1. No cloud, no telemetry, no external requests; your data never leaves this machine.

## Honest limits

Identification here is a study aid: confirm species with a regional key and, when in doubt, a specialist.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
