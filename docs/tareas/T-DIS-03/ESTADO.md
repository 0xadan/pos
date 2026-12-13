# Estado — T-DIS-03 Diseño «Mostrador»: cobro y sus medios

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | Ninguno: cerrada (Dueño, 2026-12-13). Siguiente zona del rediseño: los 24 modales |
| Plan aprobado | sí (Dueño, 2026-12-13) con las 6 recomendaciones |
| Commit base | 8cbe312 |
| Etapa | Rediseño |
| Marcas | solo capa visual; sin cambio de comportamiento |

## Decisiones del Dueño (2026-12-13, «aprobá todo con tus recomendaciones»)
1. Al abrir el cobro, la lista de medios está fija y no hay ninguno elegido (1–5 como hoy).
2. La espera de QR, transferencia y Point sigue siendo una ventana aparte después de confirmar, con estilo nuevo y todas sus funciones.
3. Atajos visibles con Alt o «Teclas»; se mantienen los textos de hoy; no se agregan «Sin internet» ni «La factura se hace sola».
4. Teclado numérico en pantalla: no entra (a `docs/ideas.md`).
5. Fiado: tres cifras (Debe hoy, Esta compra, Va a deber), «Sin tope» y aviso de límite con PIN; sin «Cambiar» cliente.
6. Cobro de cuenta: última tanda, solo marco, colores y tamaños, con todos sus campos.

Pedido del Dueño: al terminar el rediseño, un relevamiento completo de todo lo hecho contra el diseño de Claude Design.

## Bitácora
| Fecha | Quién | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-13 | Claude Code | F0 | Registro creado; el Dueño pidió arrancar («hacelo») |
| 2026-12-13 | Claude Code | F1-F2 | Análisis (21 puntos, 6 preguntas) y plan en 7 tandas escritos; esperando al Dueño |
| 2026-12-13 | Claude Code | F2 | Plan aprobado por el Dueño con las 6 recomendaciones |
| 2026-12-13 | Claude Code | F3 | Tanda 0 verde (vitest 3084, lint). Capturas: 3 y 2 diferencias de 13–43 px en pantallas distintas en cada corrida (ruido de 1–2 px de borde, no del cambio). Base JS gzip 198.042 B, CSS 9.296 B |
| 2026-12-13 | Claude Code | F3 | Tanda 1 verde (vitest 3107, lint, specs de cobro 195+). Capturas: solo cambian las 12 del cobro (resto ruido ≤ 38 px). JS gzip 198.638 B (+0,3 %) |
| 2026-12-13 | Claude Code | F3 | Tanda 2 verde (vitest, lint, specs de cobro 55 + 105, después del arreglo 39). Corregido el doble borde de «Efectivo recibido» con .sin-aro. Solo cambian capturas del cobro |
| 2026-12-13 | Claude Code | F3 | Tanda 3 verde (vitest 3119, lint, e2e 44 + 125, después del ajuste 68). Foco de campos del cobro = borde azul + halo (.marco-cobro), sin aro separado. JS gzip 199.718 B (+0,8 % sobre la base) |
| 2026-12-13 | Claude Code | F3 | Tanda 4 verde (vitest 3127, lint, e2e 32 + 57). cifrasFiado en centavos, «supera» desde superaLimiteFiado. Capturas: solo cambia el cobro |
| 2026-12-13 | Claude Code | F3 | Tanda 5 verde (vitest 3127, lint, e2e 41 + 57; tras ajustar el botón punteado, 32). «Sumar otro medio» pasa a un botón punteado que despliega los medios: un clic más con mouse, como en el lienzo |
| 2026-12-13 | Claude Code | F3 | Tanda 6 verde (vitest 3127, lint, e2e 7 + 51). Cobro de cuenta sobre MarcoCobro con todos sus campos; se quitó el párrafo «Saldo pendiente», repetido en «Debe $…» de la tarjeta |
| 2026-12-13 | Claude Code | F4 | Revisión: ronda 1 (4 IMPORTANTES corregidos) y ronda 2 sin bloqueantes ni importantes. e2e del cobro 72 en verde |
| 2026-12-13 | Claude Code | F5-F6 | Verificación final verde (test 3133, lint, e2e 379, capturas solo cobro + ruido de hora). CHANGELOG y 06-cierre listos. Esperando al Dueño para el cierre |
| 2026-12-13 | Claude Code | F7 | Cerrada con aprobación del Dueño («tilda y hace commit») |
