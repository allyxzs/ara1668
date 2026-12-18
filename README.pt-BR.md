<p align="center"><img src="assets/logo.svg" width="120" alt="ara1668 logo"></p>

# ara1668 — Caderno de Entomologia

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

> Caderno de ordens de insetos e identificação — local, private, trilingual.

## O que faz

Caderno de ordens de insetos e identificação local e privado. Dashboard escuro premium com herói “specimen pin drawer”, interface trilíngue EN/PT/ES (inglês padrão, escolha salva), zero dependências, só biblioteca padrão.

- Records: **Specimens** × **Avg size (mm)**, with totals, average, top record and share.
- Built-in calculator: **Specimen condition index** (pts).
- Deterministic offline demo (fictional data, reference date 2026-12-18).

![print](assets/print.png)

![chart](assets/grafico.svg)

## Como rodar

```sh
make check
make demo
make serve
```

Abra http://127.0.0.1:16680 após `make serve`. CLI: `demo`, `analyze exemplo/items.json`, `grafico [caminho]`, `serve`, `--version`, `--lang en|pt|es`.

## Exemplo (saída real da demo)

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

`GET /api/health`, `GET /api/demo`, `POST /api/analyze` com `{"items":[{"name":"x","value":1,"secondary":2}]}`.

## Testes

`make check` roda todos os testes (incluindo os trilíngues), regenera o gráfico e confere o diff, e executa demo + analyze no exemplo.

## Privacidade

Roda só em 127.0.0.1. Sem nuvem, sem telemetria, sem requisições externas; seus dados não saem desta máquina.

## Limites honestos

A identificação aqui é apoio de estudo: confirme a espécie com chave regional e, em dúvida, com especialista.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
