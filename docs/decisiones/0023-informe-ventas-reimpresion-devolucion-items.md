# 0023 — Informe de ventas, consulta y reimpresión desde Alt+T, y líneas de devolución

- Estado: aceptada (2026-12-07)
- Tarea: T-PC1-22
- Requisitos: RF-64, RF-47, RF-35, RF-33, RN-08, RN-13, RN-15, RN-21, RNF-16, HU-17 (parte informe, @PC-1), HU-19 (@PC-1), CP-42

## Contexto
Con la venta, el cobro, la impresora y las devoluciones ya hechas (ADR 0012, 0017, 0018, 0020), T-PC1-22 agrega el informe básico de ventas (RF-64: por día, medio, producto y rubro, con CSV), la búsqueda de cualquier venta desde `Alt+T` con su reimpresión (RF-47, RN-13) y la descarga de los CSV dentro de la ventana Tauri (ADR 0001).

Quedaban cuatro definiciones técnicas:
1. Una devolución guarda solo su monto (`devolucion.monto_centavos`). Para restar cada producto y rubro en el día de la devolución (RN-08) hacen falta sus líneas.
2. Las devoluciones anteriores a esa migración no tienen líneas, y no se pueden reconstruir con seguridad.
3. Los registros son de solo agregado: no se puede rellenar `devolucion` ni borrar nada para "corregir" el informe.
4. El CSV tiene que abrirse bien en una planilla argentina y no debe ejecutar fórmulas.

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| Detalle de devoluciones | Tabla `devolucion_item` (migración `0012_devolucion_items.sql`), una fila por ítem devuelto, en la misma transacción que `devolucion`; suma igual a `monto_centavos` | Recalcular las devoluciones desde `item_venta.devuelto_milesimas` | `devuelto_milesimas` es acumulado: no dice en qué día se devolvió cada parte |
| Devoluciones anteriores a 0012 | No se rellenan. El monto sin líneas va al renglón **«Devoluciones sin detalle»** en Producto y Rubro | Backfill desde `devuelto_milesimas` o reconstruir por prorrateo | Inventar el día y la distribución falsea el informe; el renglón lo deja a la vista |
| Día del período | Día calendario de America/Argentina/Buenos_Aires, convertido a rango UTC `[desde 00:00, hasta+1 00:00)` | Día en UTC | El local cierra el día en hora local; UTC cortaría las ventas de la noche |
| Estados que cuentan | Ventas `Confirmada`, `DevueltaParcial` y `Anulada` por `fecha_hora`; devoluciones de venta por su fecha. Canceladas y en espera no cuentan | Contar también las canceladas | Una venta anulada cuenta en su día y su devolución resta en el día en que se hizo |
| Reintegro sin pagos (fiado) | Si la devolución no tiene pagos que reintegrar, el reintegro es **Fiado** (`sqlite/informe.go`). Supuesto a revisar en PC-2 | Dejarlo fuera del medio | Así el Total por medio cuadra con el Neto |
| CSV | `;` como separador, coma decimal, UTF-8 con BOM, CRLF; celdas que empiezan con `= + - @` (y espacios antes) llevan `'` delante (`shared/csvseguro`) | Coma y punto decimal; sin protección | La planilla argentina usa `;` y coma; el criterio de catálogo ya protege contra fórmulas |
| Descarga en Tauri | Ventana creada en código (`create: false` en `tauri.conf.json`) con `on_download`: acepta solo descargas cuyo origen es el del backend (127.0.0.1); wry guarda en Descargas sin pisar archivos | Servir el CSV por `GET` y abrirlo en una pestaña; guardar en `<POS_DIR_DATOS>/exportaciones` | `on_download` es lo que hace funcionar la descarga en WebKitGTK; el plan B queda para si el ensayo de Mint falla |
| Reimpresión desde Alt+T | `TicketImpresionPedida` con `desde_consulta` y vencimiento a los 120 s; manejador idempotente; auditoría `TICKET_REIMPRESO` sin PIN; 409 si la venta no está confirmada | Reimpresión síncrona en el request | Mantiene el outbox (sin llamar a la impresora dentro de la transacción) y la ventana corta de RN-13 |

## Decisión
1. **Esquema `0012_devolucion_items.sql`.** Tabla `devolucion_item` (`STRICT`, solo agregado con triggers `sin_reemplazo`, `sin_update` y `sin_delete`):
   - `id`, `devolucion_id` FK, `item_venta_id` FK, `cantidad_milesimas > 0`, `monto_centavos` (admite negativos, para recargos y descuentos prorrateados), `created_at`.
   - `UNIQUE (devolucion_id, item_venta_id)`; índice `devolucion_item_item` sobre `item_venta_id`.
   - Índice parcial `item_venta_ajustado` sobre `item_venta (item_ajustado_id)` (corrección de la revisión de datos: sin él, el informe anual hacía un `SCAN` de `item_venta`).
   - Las devoluciones previas no se tocan. El informe no inventa líneas.
2. **Informe en `pos`.** `dominio.ArmarInforme` es puro y usa `ProrratearItemsVenta` (RN-08). Las vistas Día, Medio, Producto y Rubro salen del mismo cálculo, así el CSV coincide con la pantalla y con el JSON. Solo se leen devoluciones `tipo = 'VENTA'`; señas y envases (`SENA`, `ENVASE`) no entran a las devoluciones (RF-35). Producto y Rubro: "Sin rubro" para ítems sin rubro; orden por importe descendente.
3. **Medio.** Pagos `APROBADO` menos reintegros; renglón **«Señas y envases»** negativo al final (cobros de señas y envases dentro de ventas). Total por medio = Neto.
4. **Limitación conocida (devoluciones anteriores a 0012 con señas o envases).** Una devolución de venta anterior a 0012 que incluía una seña o un envase no tiene líneas: su monto va a «Devoluciones sin detalle» en Producto y Rubro, y su reintegro en efectivo va a la fila Efectivo (no a «Señas y envases»). Los totales de Medio y Neto siguen cuadrando; solo cambia en qué renglón aparece la seña de esa devolución. Con devoluciones nuevas (desde 0012) no pasa.
5. **API** (todo en `pos/adaptadores/http`):
   - `GET /api/ventas?desde&hasta&numero_ticket&limite` (tope 200; con número no se manda el período).
   - `POST /api/ventas/{id}/reimprimir` → 202, 404 o 409.
   - `GET /api/informes/ventas?desde&hasta` (JSON).
   - `GET /api/informes/ventas.csv?vista=dia|medio|producto|rubro`.
   - 400 si el período es inválido, tiene año < 2000 o más de 366 días.
   - Backend en `127.0.0.1`.
6. **Reimpresión.** Usa `ReimprimirVenta(id)` con el outbox; la línea «REIMPRESIÓN» y la fecha original salen en el ticket (RF-47). Si falla, el aviso de hardware dice «reimprimilo desde Alt+T» cuando la reimpresión salió de la consulta (propuesta 0014). `TICKET_REIMPRESO` se audita sin PIN (RN-21).
7. **Pantalla.** `Alt+T` (`ModalConsultarVentas`) abre con las ventas de hoy; `Alt+Z` (`ModalInformeVentas`) con pestañas Día, Medio, Producto y Rubro, `←/→` para cambiar y el botón «Descargar CSV» de la pestaña visible. Ambos son modales: el lector se ignora con sonido de error (RN-15, RNF-16). Sin PIN ni turno abierto.
8. **Sin dependencias nuevas** y sin cambios de versiones.

## Consecuencias
- Nueva tabla de registro `devolucion_item` (solo agregado). Hay que sumarla a la lista de registros de 7.2 (propuesta 0015).
- El informe cuadra por construcción: `Neto = Ventas − Devoluciones` en Día y el Total por medio = Neto en Medio.
- Las devoluciones previas a 0012 quedan en «Devoluciones sin detalle» (Producto y Rubro). Se ve en el informe y se explica en la ayuda de la pantalla.
- Pendiente para PC-2: revisar el supuesto del reintegro sin pagos (Fiado).
- Pendiente en el Dueño: prueba manual de la descarga en la ventana Tauri de Linux Mint (`on_download`) y del filtro de fechas `type=date` en WebKitGTK táctil. Si la descarga no dispara, plan B: guardar en `<POS_DIR_DATOS>/exportaciones` (volver a preguntar).
- Cambios en `CLAUDE.md`: **ninguno** (no cambian reglas, stack ni atajos; `Alt+T` y `Alt+Z` ya estaban en `config/atajos.json`).

## Cómo se revierte
1. Quitar la pantalla y las rutas (`informe.go` en `pos/{dominio,servicio,adaptadores/http,adaptadores/sqlite}`), `FiltroPeriodo`, `ModalInformeVentas` y `lib/informesApi.ts`, y volver `reportes` a deshabilitada en `teclado/acciones.ts`.
2. Quitar el `on_download` de `frontend/src-tauri/src/main.rs` y la ventana en código (volver a la de `tauri.conf.json`).
3. La migración `0012` no se edita ni se borra: si hace falta, una migración nueva deja `devolucion_item` sin uso (la vuelta atrás de una actualización restaura el backup previo, RF-74).
