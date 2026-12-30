# Estado — T-AND1-02 Productos, cobro, etiquetas y carteles desde el celular

| Campo | Valor |
| :--- | :--- |
| Fase actual | Cerrada salvo [Persona] (2026-12-30) |
| Próximo paso | Que el Dueño pruebe en un celular real (`06-cierre.md`, «Pasos [Persona]») y pasar las láminas al lienzo «POS en el celular». Sigue T-NUE-154 |
| Plan aprobado | sí (Dueño, 2026-12-29) |
| Commit base | 94f617a55384311eb95cb7dfdbe2c391ae4934cd |
| Etapa | AND-1 |
| Marcas | ninguna |
| Riesgo | alto (cobros, estados, migración, PIN) |
| Diseño | aprobado (Dueño, 2026-12-29): `docs/diseno/android/04d-pantallas.html`, `04e-pantallas.html` y `docs/diseno/desde-cero/propuestas-2026-12-29-celulares/`. Falta pasarlas al lienzo «POS en el celular» |
| Revisores previstos | alcance, verificador, disenador, dinero, datos, pagos, fiscal, seguridad, caja, pruebas |

## Preguntas abiertas
- Texto de `Z-Cierre-celular-sin-respuesta`: ¿«Si el pago entra después, la caja te avisa.» en lugar de «…queda en Cobros recibidos para revisar.»? No frena nada.

## Decisiones tomadas en la tarea
- (Dueño, 2026-12-29, heredada de T-AND1-01) Se sigue aunque haya tareas anteriores sin tildar: solo les falta la parte [Persona].
- (Dueño, 2026-12-29) Propuesta 0172 aprobada: el Encargado y la vista simple van en T-AND1-04, no acá. Esta tarea no los programa; sí conviene no cerrarles el paso.
- (Dueño, 2026-12-29) P1: tarea entera, por tandas en orden: base y backend; productos, escáner y etiquetas; carteles; vender; clientes, cobros recibidos, avisos, Faltantes e Inicio.
- (Dueño, 2026-12-29) P3: desde el celular, el Cajero crea productos **y cambia precios** (queda auditado a su nombre). La PC no cambia. Sigue sin ver costos.
- (Dueño, 2026-12-29) P7: el Cierre Z en la PC muestra qué celular tiene la venta a medio hacer y deja cancelarla con motivo, auditado. Lámina antes.
- (Dueño, 2026-12-29) `zxing-wasm` 3.1.9 aprobada; se adelanta de T-AND2-02.
- Por la recomendación del análisis, a informar en la Parada 1: P2 Inicio sin plata para todos; P4 Compras solo con Faltantes; P5 rubro y después categoría; P6 «Consultas» es consultar precios.
- (Dueño, 2026-12-29, Parada 1) Plan y pantallas aprobados. El precio por debajo del costo que pone un Cajero no se guarda y queda anotado el intento. P2, P4, P5 y P6 informadas y sin objeción.
- En `02-plan.md` manda la sección «Ajustes al plan» sobre lo anterior.
- Al cobrar, el celular manda siempre `venta_id` y `total_centavos` (heredada de T-AND1-01).
- `SIM-20261228`, `SIM-20261229` y `docs/diseno/desde-cero/propuestas-2026-12-29/` son del Dueño: no van a ningún commit.

- (Dueño, 2026-12-29, «Lo que vos recomiendes») Láminas del Cierre Z con motivo aprobadas; en el aviso el botón sigue diciendo «Cancelar el cobro».
- (Dueño, 2026-12-29) Se abren al celular «Proveedor», «Vendido en 7 días» y «Sugerido $» (solo Dueño) y el nombre sugerido por código (los dos).
- (Dueño, 2026-12-29) «Cancelar igual» sirve también si el pago informado no coincide con el cobro. El pago tiene que quedar a la vista para revisar y no facturarse solo: se comprueba con una prueba.
- (Dueño, 2026-12-29) Pago ya usado en otra venta: con «Cancelar igual» se cancela y la PC avisa «El pago que informó Mercado Pago ya está en otra venta. Revisalo.» También si ese pago llega después de cancelar sin internet.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-29 | Claude Code | F0 | Inicio |
| 2026-12-29 | investigador-apis | F1 | `01b-investigacion.md`: recomienda `zxing-wasm` 3.1.9 (dependencia nueva: la aprueba el Dueño en la Parada 1) y `wasm-unsafe-eval` solo en la entrada de celulares |
| 2026-12-29 | analista-requisitos | F1 | `01-analisis.md`: 9 riesgos; los más graves, el cajón se abre al vender desde el celular (R1) y un ticket del celular traba el Cierre Z (R2) |
| 2026-12-29 | Dueño | F1 | Respondidas las cuatro preguntas; el Cajero también cambia precios desde el celular (distinto de lo recomendado) |
| 2026-12-29 | Claude Code | F2 | Lanzados arquitecto y dos disenador (láminas de gestión y de venta) |
| 2026-12-29 | disenador | F2 | `04d-pantallas.html`: 21 láminas sin aprobar. Quitar un faltante sí existe (`DELETE /api/productos/{id}/faltante`): falta dibujarlo |
| 2026-12-29 | arquitecto | F2 | `02-plan.md`: 5 tandas, migración 0134, ADR 0144 y 0145, propuesta 0173. R1 a R9 confirmados. El orquestador dejó «Avisos» solo para el Dueño, como el análisis y la lámina |
| 2026-12-29 | Claude Code | F2 | Lanzado qa-pruebas (plan de pruebas) |
| 2026-12-29 | disenador | F2 | `04d`: 24 láminas; notas del turno: tope 200, se acumulan y se marcan como hechas (RF-91). `04e`: 34 láminas, y 3 de la PC en `propuestas-2026-12-29-celulares`. Sin aprobar |
| 2026-12-29 | Claude Code | F2 | A conciliar con el plan: cobros recibidos y clientes son solo lo dibujado (sin unir, facturar ni crear clientes); cancelar desde la PC con un cobro en curso difiere entre lámina (esperar) y plan (cancelar y consultar) |
| 2026-12-29 | qa-pruebas | F2 | `02b-pruebas.md`. Encontró 12 huecos; el orquestador los resolvió en «Ajustes al plan» |
| 2026-12-29 | Claude Code | F2 | Parada 1 presentada; sin código ni commit |
| 2026-12-29 | Dueño | F2 | Plan, láminas y propuesta 0173 aprobados. Maestro v3.49. Sigue en un chat nuevo |
| 2026-12-29 | Claude Code | F3 | Retomada. El árbol coincide con el estado (solo se sumó la propuesta 0173). En paralelo: disenador (ajuste 17) y qa-pruebas (tanda 1, backend) |
| 2026-12-29 | disenador | F3 | Ajuste 17 dibujado (`cancelar-cobro`, `sin-respuesta`). Mostrado al Dueño: **espera su visto bueno**; sin eso no se programa la pantalla del cierre |
| 2026-12-29 | Claude Code | F3 | Tanda 1: pruebas en rojo listas. En paralelo: dev-backend (tanda 1) y qa-pruebas (tanda 2) |
| 2026-12-29 | Claude Code | F3 | Tanda 2: pruebas en rojo listas; dev-frontend en curso contra el contrato. El backend de la 2 espera al de la 1 |
| 2026-12-29 | dev-backend | F3 | Tanda 1, backend en verde. Falta la pantalla del cierre en la PC (espera al Dueño) |
| 2026-12-29 | Claude Code | F3 | En paralelo: dev-backend (tanda 2) y dev-frontend (tandas 3 y 4). La pantalla de la 2 está hecha contra el contrato |
| 2026-12-29 | Claude Code | F3 | Tanda 2: backend en verde. En curso: dev-backend (tandas 3 y 4), dev-frontend (cuatro datos), qa (ajustes de la 5), ruta de lectura para el aviso del cierre |
| 2026-12-29 | Claude Code | F3 | Tandas 3 y 4 con backend y pantalla; pantallas de la 5 y del cierre hechas. En curso: dev-backend (tanda 5). Falta probar todo junto (e2e) y comparar con las láminas |
| 2026-12-29 | Claude Code | F4 | e2e de productos y vender en verde; `celular.spec.ts` adaptada al Inicio nuevo (título de la lámina 04d). Siete revisores en paralelo; el de dinero cubre también lo fiscal |
| 2026-12-29 | Claude Code | F4 | Ronda 1: seis de siete revisores entregaron (falta seguridad). `celular.spec.ts` en verde. Correcciones en curso: dev-backend, dev-frontend y qa-pruebas; detalle en `04-revision.md` |
| 2026-12-29 | Claude Code | F4→F5 | Ronda 2: sin bloqueantes ni importantes abiertos. Comparación con las láminas hecha y corregida. En curso: verificador y documentador. C3 (texto de «Mercado Pago no contesta») espera al Dueño. Falta `make lint` y la PARADA 2 antes del commit |
| 2026-12-29 | Claude Code | F6 | Documentación hecha (ADR 0144 y 0145, propuesta 0174 esperando al Dueño). La verificación encontró dos fallas reales (tablas sin dueño y `pos` leyendo `dispositivo`): corregidas. `make lint` y guardarraíles contra HEAD en verde. Faltan la repetición de Go y el e2e entero |
| 2026-12-29 | Dueño | F6 | Aprobó el texto «Si el pago entra después, la caja te avisa.» (C3) y la propuesta 0174. Aplicados: pantalla, prueba, lámina y maestro v3.50 |
| 2026-12-30 | Claude Code | F5 | Cinco fallas de e2e por una prueba nueva (código de barras repetido): corregida. Un error real y previo de la caja (no reabría la espera del QR de una deuda al recargar): corregido, para commit aparte. En curso: suite entera final |
| 2026-12-30 | Claude Code | F5→F7 | Verificación en verde sobre el estado final |
| 2026-12-30 | Claude Code | F7 | El Dueño aprobó el cierre y anotar T-NUE-154. Tres commits, sin push |
