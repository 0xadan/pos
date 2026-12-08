# 0028 — Interfaz gráfica rica (no solo atajos) y rediseño futuro en Claude Design

- Estado: aceptada (2026-12-08)
- Tarea: transversal (frontend PC-1 en adelante y futura PWA)
- Requisitos: RN-15, RNF-16, sección 11 (Inventario de pantallas)

## Contexto

La primera versión del frontend (etapa PC-1) quedó funcionando sobre Svelte 5 + Tailwind CSS 4 con soporte completo de atajos de teclado (`config/atajos.json`, RN-15) y lector de códigos de barras. Al revisar la interfaz actual, el Dueño definió dos criterios para el diseño visual y de interacción:

1. **No depender solo de atajos de teclado:** la interfaz tiene que ofrecer controles gráficos visibles y cómodos con mouse/táctil (botones claros, menús/barras de navegación, paneles, tarjetas, estados visuales), sin obligar a memorizar teclas para operar el sistema.
2. **Rediseño visual propio:** el Dueño creará más adelante su propio diseño de interfaz en **Claude Design**, que luego se aplicará sobre el frontend existente.

## Opciones

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A — Interfaz minimalista centrada casi solo en teclado | Menos elementos en pantalla | Obliga a recordar atajos; poco amigable para usuarios nuevos y menos transferible a táctil/PWA |
| B — Interfaz gráfica rica con atajos y lector como aceleradores, preparada para rediseño en Claude Design | Operable 100% con mouse/táctil y a la vez rápida con teclado/lector; prepara el terreno para el rediseño propio y la fase Android | Requiere cuidar que las acciones nuevas siempre tengan control gráfico visible además del atajo |

## Decisión

Se elige la **opción B**:

- Toda pantalla y acción nueva (desde PC-2 en adelante) debe incluir **controles gráficos visibles y clicables** (botones, menús, tarjetas, indicadores de estado), además de respetar los atajos de teclado y el lector (RN-15, RNF-16) como aceleradores opcionales.
- Se mantiene la separación entre lógica (`frontend/src/teclado/`, `frontend/src/stores/`, `frontend/src/lib/`) y capa visual (vistas y componentes Svelte + Tailwind CSS 4) para que, cuando el Dueño entregue el diseño hecho en **Claude Design**, pueda aplicarse sin reescribir la lógica ni romper las pruebas funcionales.

## Consecuencias

- Las próximas tareas que agreguen UI (PC-2, PC-3, PC-4, PC-5, PC-6) no pueden exponer funciones "ocultas" solo por teclado: cada flujo debe poder operarse de punta a punta desde la interfaz gráfica.
- Los atajos de `config/atajos.json` y el comportamiento del lector (RN-15) siguen vigentes y probados; los controles gráficos disparan las mismas acciones.
- Cuando llegue el diseño de Claude Design, se planificará su integración visual sobre los componentes existentes verificando con `make test` y `make test-e2e`.
- Cambios en `CLAUDE.md`: se agrega la regla **Interfaz gráfica (ADR 0028)** en «Reglas que no se rompen» y se regeneran los adaptadores con `python3 scripts/agentes/generar.py`.

## Cómo se revierte

Si el Dueño decidiera otro enfoque visual o herramienta de diseño, se registra un nuevo ADR que reemplace a 0028 y se actualiza la línea correspondiente en `CLAUDE.md`.
