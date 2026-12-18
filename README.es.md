# ara1984 · Food Photography Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Estilismo, luz y lista de fotos antes de que la comida se enfríe.**

## Qué hace

Planifica una sesión de comida desde plato, luz y ángulo: lista de fotos priorizada, puntos de partida de cámara (apertura, ISO, velocidad, balance de blancos), checklist de estilismo ajustado al plato, guía de props y presupuesto realista de minutos para que la foto principal ocurra mientras la comida aún se ve viva.

## Demo (determinista, sin conexión)

```bash
./bin/ara1984 demo
./bin/ara1984 plan exemplo/plan.json
```

```json
{
  "dish": "pasta",
  "shot_list": [
    "hero",
    "overhead_flatlay",
    "detail_texture",
    "process_hands",
    "lifestyle_table",
    "ingredient_story"
  ],
  "aperture": "f/4",
  "iso": 200,
  "shutter": "1/125",
  "white_balance_k": 5500,
  "total_minutes": 64,
  "styling_checklist": [
    "twirl_pasta",
    "garnish_last",
    "wipe_rims",
    "odd_numbers",
    "negative_space"
  ],
  "warnings": []
}
```

![Captura de la interfaz](assets/print.png)

Gráfico generado por la propia herramienta (`./bin/ara1984 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1984 serve        # http://127.0.0.1:19840
./bin/ara1984 --version
make check
```

Luego abre la dirección impresa (solo 127.0.0.1). La interfaz es trilingüe: inglés por defecto, con selector PT/ES y preferencia guardada.

## API local

| Endpoint | Descripción |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1984","porta":19840}` |
| `GET /api/demo` | resultado determinista de la demo |
| `POST /api/plan` | cálculo principal, cuerpo JSON como `exemplo/plan.json` |

Todos los endpoints son JSON local; nada sale de tu máquina.

## Pruebas

```bash
make check
```

Las pruebas cubren los cálculos del núcleo, la validación, el determinismo del gráfico, la página trilingüe (mismas claves i18n en EN/PT/ES) y los tres README.

## Privacidad

Local-first: escucha solo en 127.0.0.1, cero dependencias, sin CDN, sin telemetría, sin red externa.

## Límites honestos

Ayuda de planificación con ajustes de partida, no sustituye medir tu escena real: la luz cambia cada minuto, y el estilismo fotográfico puede volver la comida no comestible — nunca sirvas comida que estuvo expuesta o recibió productos no alimentarios.

## Licencia

MIT © 2026 allyxzs
