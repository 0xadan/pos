# Estado — T-DIS-05 Fidelidad al lienzo: caja y cobro

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | Tanda 4 cobro-base con comparación lado a lado |
| Plan aprobado | sí (Dueño, 2026-12-13), con las decisiones 1–10 |
| Commit base | 709935c |
| Etapa | Rediseño |
| Marcas | corrige T-DIS-02 y T-DIS-03; va antes de T-DIS-04 (modales) |

## Pedido del Dueño (2026-12-13)
«No respetás los diseños que hicimos», en general. Ejemplos: en la caja, al seleccionar una línea recién ahí aparecen la X de quitar y el + para sumar uno más; el ticket se llena de arriba hacia abajo (no de abajo hacia arriba).

## Decisiones del Dueño (2026-12-13)
1. Las 41 diferencias que venían de decisiones anteriores (T-DIS-02/03) pasan **como el diseño**: textos del lienzo, teclado numérico, Efectivo elegido al abrir el cobro, cobro de cuenta como el lienzo, espera de QR/transferencia/Point dibujada dentro del cobro. Excepciones: no cambia cuándo se manda la orden (sigue al confirmar) y no se copian textos que prometen algo falso («La factura se hace sola»).
2. Los 62 desvíos de implementación se corrigen todos.
3. Botón + en la línea seleccionada con un endpoint chico nuevo `POST /api/caja/ticket/items/{id}/sumar` (como `supr`), para productos comunes y packs; en pesables y genéricos no aparece.
4. «Sin internet» queda para otra tarea (necesita backend).
5. Ticket de arriba hacia abajo (pedido del Dueño, aunque el lienzo usa column-reverse); X y + solo en la línea seleccionada.
6. Método: cada tanda termina con comparación lado a lado (lienzo vs app) hasta que coincidan.
7. Teclado del cobro: ↑/↓ cambian de medio siempre; 1–5 eligen medio solo mientras «Recibido» está vacío (`config/atajos.json` no cambia).
8. «Factura» con el ticket vacío: se ve como el diseño pero deshabilitada hasta el primer producto (como hoy).
9. Esperas: cuenta regresiva como línea gris chica y «Revisar ahora» como botón secundario, con el estilo del lienzo.
10. Botón +: igual que escanear de nuevo: agrega una unidad (misma forma, unidad o pack) al precio de hoy; si el precio es el mismo suma en la línea, si cambió crea una línea nueva.
11. Pesables en el ticket: como el diseño (fila normal con el detalle de kg), deja sin efecto la decisión 2 de T-DIS-02.
13. Teclado del cobro (reemplaza la 7): los dígitos siempre escriben el monto; el medio se cambia con ↑/↓, tocándolo o con Alt+1 a Alt+5. Cambia la ayuda H; `config/atajos.json` no admite estas teclas (su validación solo acepta el catálogo de acciones del backend): queda documentado en la propuesta 0037 y en ideas (aprobado por el Dueño, 2026-12-14).
12. Método: el programador corre con Opus y un comparador aparte con Fable revisa cada lado a lado contra el lienzo antes de commitear.

## Bitácora
| Fecha | Quién | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-13 | Claude Code | F0 | Registro creado a partir del pedido del Dueño |
| 2026-12-13 | Claude Code | F1 | Relevamiento: 19 pantallas, 112 diferencias (62 desvíos, 41 de decisiones, 7 reglas, 2 pedidos). Dueño decidió «como el diseño» |
| 2026-12-13 | Claude Code | F2 | Plan en tandas 0–6 aprobado con las decisiones 7–10 |
| 2026-12-13 | Claude Code | F3 | Tanda 0 (backend /sumar) commiteada: make test y lint verdes. Tanda 1: ayudas TITULO_COBRO, elegirMedio, elegirCuenta, elegirClienteCC en 31 specs, 262 e2e verdes; las constantes de texto restantes se centralizan en las tandas 3 y 5 |
| 2026-12-13 | Claude Code | F3 | Tanda 2 (caja-ticket) commiteada tras dos pasadas lado a lado: ticket arriba→abajo, X y + solo en la seleccionada, «3×», último amarillo, «Total», panel de pesables como el lienzo. Vitest 3137, lint, e2e 270. Pendiente del Dueño: pesables grandes (30 px) o como el lienzo |
| 2026-12-13 | Claude Code | F3 | Tanda 3 (caja-estados) commiteada: cabecera, campo Código, búsqueda desplegable, vuelto, código inexistente, menús y Teclas como el lienzo (lado a lado en t-dis-05/t3). Vitest 3137, lint, e2e 176 + 161 |
| 2026-12-14 | Claude Code | F3 | Tanda 4 (cobro-base, Opus no; modelo por defecto) y cobro de cuenta (Opus, en paralelo) commiteados juntos: vitest 3220, lint, e2e 261 (cobro) y 28 (cc). Comparador Fable: 11 diferencias en efectivo y 3 del marco común; van en la pasada siguiente con la decisión 13 |
| 2026-12-14 | Claude Code | F3 | Pasada 4b (Opus): decisión 13 (Alt+1…5), 11 diferencias de Fable en efectivo y marco común (velo, título, alto); cobro de cuenta unificado. Vitest 3222, lint, e2e 288. Fiado (Opus, worktree) commiteado en su rama |
| 2026-12-14 | Claude Code | F3 | Mixto (Opus) como el lienzo: «Ya pagado / Falta», menú flotante para sumar medio, teclado en el efectivo del mixto. Vitest 3241, lint, 8 specs. Fiado mergeado. Medios: detenido por el Dueño, avance guardado en t-dis-05-medios (bf5e3df) |
| 2026-12-14 | Claude Code | F4 | Medios mergeados (fdacd8e). Revisores dinero, caja y pruebas: 0 bloqueantes; corregidos Esc en buscador CC y 2 mutaciones sobrevivientes de /sumar. Comparador Fable sobre 29 pantallas: D1–D16 corregidas (menos ✕/Crear producto en 44 px y aviso sin internet). Vitest 3254, lint, e2e 310 |
| 2026-12-14 | Claude Code | F5/F6 | make test (Vitest 3254, Go ok), make lint, e2e 398 (136+139+123) en verde; JS gzip 210.380 B (+4,4 %), CSS 10.290 B. CHANGELOG, 06-cierre, ideas y propuesta 0037 |
| 2026-12-14 | Claude Code | F7 | Dueño aprueba el cierre y la propuesta 0037 (maestro v3.9); botón − queda en ideas; «Cobrar con QR $X» se mantiene |
