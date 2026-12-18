# ara1984 · Food Photography Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Styling, luz e lista de fotos antes de a comida esfriar.**

## O que faz

Planeja um ensaio de comida a partir de prato, luz e ângulo: lista de fotos priorizada, pontos de partida da câmera (abertura, ISO, velocidade, balanço de branco), checklist de styling ajustado ao prato, orientação de props e orçamento realista de minutos para a foto principal acontecer enquanto a comida ainda parece viva.

## Demo (determinística, offline)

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

![Print da interface](assets/print.png)

Gráfico gerado pela própria ferramenta (`./bin/ara1984 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1984 serve        # http://127.0.0.1:19840
./bin/ara1984 --version
make check
```

Depois abra o endereço impresso (só 127.0.0.1). A interface é trilíngue: inglês padrão, com seletor PT/ES e preferência salva.

## API local

| Endpoint | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1984","porta":19840}` |
| `GET /api/demo` | resultado determinístico da demo |
| `POST /api/plan` | cálculo principal, corpo JSON como `exemplo/plan.json` |

Todos os endpoints são JSON local; nada sai da sua máquina.

## Testes

```bash
make check
```

Os testes cobrem os cálculos do núcleo, validação, determinismo do gráfico, a página trilíngue (mesmas chaves i18n em EN/PT/ES) e os três READMEs.

## Privacidade

Local-first: escuta só em 127.0.0.1, zero dependências, sem CDN, sem telemetria, sem rede externa.

## Limites honestos

Ajuda de planejamento com ajustes de partida, não substitui fotometrar sua cena real: a luz muda a cada minuto, e styling fotográfico pode tornar a comida imprópria — nunca sirva comida que ficou exposta ou recebeu produtos não alimentares.

## Licença

MIT © 2026 allyxzs
