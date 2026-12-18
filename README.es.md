<p align="center"><img src="assets/logo.svg" width="120" alt="ara1668 logo"></p>

# ara1668 — Cuaderno de Entomología

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

> Cuaderno de órdenes de insectos e identificación — local, private, trilingual.

## Qué hace

Cuaderno de órdenes de insectos e identificación local y privado. Panel oscuro premium con héroe «specimen pin drawer», interfaz trilingüe EN/PT/ES (inglés por defecto, elección guardada), cero dependencias, solo biblioteca estándar.

- Records: **Specimens** × **Avg size (mm)**, with totals, average, top record and share.
- Built-in calculator: **Specimen condition index** (pts).
- Deterministic offline demo (fictional data, reference date 2026-12-18).

![print](assets/print.png)

![chart](assets/grafico.svg)

## Cómo ejecutarlo

```sh
make check
make demo
make serve
```

Abre http://127.0.0.1:16680 tras `make serve`. CLI: `demo`, `analyze exemplo/items.json`, `grafico [ruta]`, `serve`, `--version`, `--lang en|pt|es`.

## Ejemplo (salida real de la demo)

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

`GET /api/health`, `GET /api/demo`, `POST /api/analyze` con `{"items":[{"name":"x","value":1,"secondary":2}]}`.

## Pruebas

`make check` ejecuta todas las pruebas (incluidas las trilingües), regenera el gráfico y verifica el diff, y corre demo + analyze en el ejemplo.

## Privacidad

Funciona solo en 127.0.0.1. Sin nube, sin telemetría, sin peticiones externas; tus datos no salen de esta máquina.

## Límites honestos

La identificación aquí es apoyo de estudio: confirma la especie con una clave regional y, ante la duda, con un especialista.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
