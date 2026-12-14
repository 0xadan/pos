# Propuesta 0037 — Teclado del cobro: dígitos escriben el monto, medios con Alt+1…5

- Estado: aprobada por el Dueño (2026-12-14) y aplicada en el documento maestro v3.9
- Detectada en: T-DIS-05 (fidelidad al lienzo, decisión 13 del Dueño, 2026-12-14)
- Sección del documento maestro: 5 (Mapa de Atajos de Teclado), fila «`Espacio`» y RF-27

## Motivo
El Dueño decidió (T-DIS-05, decisión 13, 2026-12-14) que, en el cobro, los dígitos siempre escriben el monto, y que el medio se cambia con `↑`/`↓`, tocándolo o con `Alt+1`…`Alt+5`. La sección 5 dice que `1`…`5` eligen el medio en el modal, así que hoy se contradice con lo implementado. La decisión 13 reemplazó a la 7 del mismo día, que dejaba `1`…`5` como medio con «Recibido» vacío: con eso, al escribir a mano un recibido que empieza con 1–5, el primer dígito elegía medio (riesgo anotado en la bitácora de T-DIS-05).

## Texto actual
> En el modal: `1` Efectivo, `2` Transferencia, `3` QR, `4` Tarjeta, `5` Fiado (`2`, `3` y `4` en modo Manual en PC-1, RF-77); en efectivo, `F5`…`F8` billetes rápidos (se acumulan) y `J` justo; …

## Texto propuesto
> En el modal de cobro, los dígitos escriben el monto. El medio de pago se elige con `↑`/`↓`, tocándolo o con `Alt+1` (Efectivo), `Alt+2` (Transferencia), `Alt+3` (QR), `Alt+4` (Tarjeta) y `Alt+5` (Fiado). Un medio no disponible (sin cuenta, fiado apagado o modo Manual de PC-1, RF-77) avisa con sonido de error. Con el cobro ya enviado el medio no cambia. En efectivo, `F5`…`F8` billetes rápidos (se acumulan) y `J` justo; …

## Impacto
- Requisitos / CP: RF-27 (mapa de atajos) y RN-15 (en el modal, los dígitos son del monto). CP-46 sigue valiendo para las teclas nuevas.
- Tareas del plan: T-DIS-05 (ya implementado, commits 3db5d8e y bf5e3df; la ayuda `H` muestra `Alt+1…5`).
- Código ya hecho: `teclado/caja.ts` (`medioPorAlt`), ayuda `H` y specs `cobro-diseno`, `caja-modos`.
- Desvío registrado: `config/atajos.json` no cambia. Su validación (`shared/atajos`) solo admite el catálogo de acciones del backend y los medios no están ahí. Para poder reasignar `Alt+1…5` del cobro hace falta una acción nueva en ese catálogo (tarea aparte, ver `docs/ideas.md`).
- Conflicto de contexto: `Alt+1…5` también cambia la pestaña del panel lateral (RF-63) cuando no hay cobro abierto. Es el mismo combo con otro significado según el modo, igual que `F6` y `P` en la sección 5.

## Alternativas
- Dejar `1`…`5` como medio solo con «Recibido» vacío (decisión 7 de T-DIS-05). Se descartó porque el primer billete de 5.000 elegía Fiado.
- Dejar la sección 5 como está y documentarlo solo en la ayuda `H`. Se descartó: el maestro quedaría contradicho.
