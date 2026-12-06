# Cierre — T-PC1-18 Caja: movimientos y cierres

Estado: **lista para aprobación del Dueño (F7)**. Todo lo automático está en verde (`make test`, `make lint`, `make test-e2e`, `guardarrailes.py`, `trazabilidad.py`).

## Qué se hizo
- **Base de datos (`backend/migrations/0008_movimiento_caja.sql`):** tabla `movimiento_caja` (`STRICT`, solo agregado con triggers `sin_reemplazo`, `sin_update`, `sin_delete`, y `movimiento_caja_turno_abierto`), índice `(turno_id, tipo)` y trigger `caja_turno_cierre_valido` que exige `esperado_efectivo_centavos`, `contado_efectivo_centavos` y `diferencia_centavos = contado − esperado` al cerrar.
- **Contabilidad (`backend/internal/contabilidad/`):**
  - Dominio (`movimiento.go`, `cierre.go`, `clientes.go`, `errores.go`): validación de movimientos (`RETIRO`, `INGRESO`, `PAGO_PROVEEDOR`, rechazando `GASTO` por API), fórmula completa de `CalcularEsperado` (RN-22), `Diferencia` (`contado − esperado`) y estructuras de resumen y cierre.
  - Repositorio SQLite (`movimientos.go`, `cierres.go`, `clientes.go`): inserción y listado con nombre de proveedor (solo lectura sobre `proveedor`, sin importar `catalogo`), resumen del turno por `PAGO.turno_id` (tickets pausados cuentan en el turno donde se cobran), detección de bloqueos (`EnCurso` con ítems activos o `EsperandoPago`), lista de últimos cierres y lectura de `pausadas` congelado al cerrar desde `CIERRE_Z`.
  - Servicio y HTTP (`movimientos.go`, `cierres.go`, `eventos.go`, `caja.go`, `rutas.go`): `POST /api/caja/movimientos`, `POST /api/caja/turno/cierre-x` (sin esperado), `POST /api/caja/turno/cierre-z/previa` (`F2`, sin guardar ni auditar), `POST /api/caja/turno/cierre-z` (protegido con `esperado_visto` → `409 esperado_cambio`), `GET /api/caja/cierres` y `POST /api/caja/cierres/{turno_id}/reimprimir` (`F6`). Seis acciones de auditoría sin PIN (RN-21).
- **Hardware e impresos (`backend/internal/hardware/` + `testdata/escpos/`):**
  - Composición de ticket interno (11.1) y Cierre X/Z (propuesta `0010`, incluyendo «REIMPRESIÓN» y singular/plural en tickets en espera), más 28 archivos golden nuevos (42 y 48 columnas, PC858) sin alterar los 16 golden de T-PC1-17.
  - Publicación en la misma transacción de `CajonAperturaPedida` (60 s, reutilizando el manejador del cajón con `movimiento_id`) y `CajaImpresionPedida` (120 s, nuevo manejador `Caja()` con `FuenteCaja` y avisos por WebSocket con objeto `caja`).
- **Frontend (`frontend/src/`):**
  - Atajos `R`, `Alt+I`, `Y`, `F2`, `X`, `Z` y `F6` habilitados en Escaneo y en ayuda `H` (`Z` figura como `"Cierre Z"` hasta T-PC1-25; `G` sigue «Próximamente»; `F6` en efectivo sigue siendo `$2.000`).
  - Modales `ModalMovimientoCaja`, `ModalPagoProveedor` (con alta rápida **Nuevo proveedor**), `ModalDeclaracion` (`F2`/`Z` con recarga automática ante `409 esperado_cambio`), `ResumenCierre`, `ModalCierreX` y `ModalReimprimirCierre`, todos protegidos contra lecturas del lector (RN-15), con foco en el diálogo y 100 % offline.
- **Documentación:** `CHANGELOG.md`, ADR `0019`, propuestas `0009` y `0010` al documento maestro (sin editarlo). `CLAUDE.md` queda sin tocar hasta que el Dueño apruebe la propuesta `0009`.

## Qué quedó fuera
- Backup local automático al confirmar el Cierre Z (RN-07) → T-PC1-25 (el punto de enganche quedó señalado en `contabilidad/servicio/cierres.go`).
- Devoluciones en efectivo, señas, envases y tecla `G` (abrir cajón con PIN) → T-PC1-19.
- Aumento masivo, historial y etiquetas de HU-06 → T-PC1-20.
- Pantalla completa de ABM de proveedores y compras → T-PC1-21.
- Informes (`Alt+Z`) y consulta/reimpresión (`Alt+T`) → T-PC1-22.
- Arqueo por cuenta de cobro, transferencia/QR/tarjeta Manual y conciliación por lote → T-PC1-23.
- Carga de `GASTO` (la tabla y la fórmula ya lo contemplan; sin pantalla ni alta por API en esta tarea).
- Usuario Cajero y arqueo ciego entre operadores (`U`) → T-PC4-02; merma (CP-15) → T-PC5-07; avisos de salud / WhatsApp en Z → PC-4; agenda de pagos → T-PC6-03.

## Propuestas pendientes de aprobación
- `docs/propuestas/0009-cajon-en-movimientos-de-caja.md`: ampliar RF-39 para que el pulso al cajón también salga en retiro (`R`), ingreso (`Alt+I`) y pago a proveedor (`Y`). **Al aprobarse**, hay que actualizar la sección **Hardware** de `CLAUDE.md` y correr `python3 scripts/agentes/generar.py`.
- `docs/propuestas/0010-contenido-cierres-x-z.md`: agregar a la sección 11.1 el contenido impreso de los Cierres X y Z (totales por concepto + detalle de movimientos; X sin esperado; Z con esperado, contado, diferencia y aviso de tickets en espera; línea «REIMPRESIÓN» en `F6`).

*(Ninguna edita `docs/analisis-funcional.md` hasta la aprobación explícita del Dueño; luego se aplican en commit aparte con `POS_DOC_APROBADO=1`.)*

## Desvíos del plan para aprobar
Según `03-implementacion.md` (columna «¿Visible para el Dueño?») y `04-revision.md`:

| Desvío | Por qué | Decisión del Dueño |
| :--- | :--- | :--- |
| Ticket interno: `"Monto"` en negrita; concepto y proveedor parten por palabra hasta 4 renglones | Legibilidad sin perder palabras ni pasar el ancho de 42/48 columnas | Aprobar o pedir cambio |
| Cierre impreso: bloque `"Movimientos"` con rótulo corto (`Ingreso:`, `Retiro:`, `Pago:`, `Gasto:`); en pago sale el proveedor en vez del concepto; `"Faltante"`/`"Sobrante"`/`"Sin diferencia"` en negrita | Detalle visual de la propuesta `0010` no fijado por el plan | Aprobar o pedir cambio |
| Aviso de tickets en espera en singular cuando N = 1 (`"Hay 1 ticket en espera. Pasa al turno siguiente."`) en pantalla e impreso | El hueco 17 usaba siempre plural; ajustado en F3 para lectura natural | Aprobar o pedir cambio |
| Cierre Z en tres pasos: contado → resumen → `"¿Cerrar la caja? Después hay que abrirla con F."` → cierra | Confirmación explícita después de ver la diferencia, porque el cierre es irreversible | Aprobar o pedir cambio |
| Avisos de reintento y recuperación de impresora para objeto `caja` (`"No se pudo imprimir el retiro. Reintentando…"` / `"Se imprimió el retiro."`, ídem ingreso, pago, X y Z) | El plan fijaba solo el mensaje de descarte | Aprobar o pedir cambio |
| `ResumenCierre` en pantalla con los mismos rótulos del impreso (movimientos con hora y tipo) y lista de `F6` con fecha del cierre y diferencia (`"Faltante $200"`) | Coherencia visual entre pantalla y papel; la lista de `F6` es posterior al cierre | Aprobar o pedir cambio |
| `ModalPagoProveedor`: botón `"Cambiar"` para volver a elegir proveedor y avisos locales de validación (`"Elegí un proveedor."`, `"Ingresá un monto mayor a $0."`, `"Ingresá el efectivo contado."`, etc.) | Consistencia con los modales previos (T-PC1-15) antes de llamar al backend | Aprobar o pedir cambio |
| En ayuda `H`, `Z` figura como `"Cierre Z"` en lugar de `"Cierre Z (cierre + backup)"` | No prometer backup hasta que se implemente en T-PC1-25 (hallazgo bloqueante de `revisor-caja`) | Aprobar |

## Revisión
- Ronda 1: `revisor-alcance`, `revisor-dinero`, `revisor-datos`, `revisor-pagos` y `revisor-seguridad` **APROBADOS**; `revisor-caja` pidió cambios (descripción `"Cierre Z"` en ayuda `H`, foco en `ModalCierreX` y `ModalReimprimirCierre`, limpieza en `alCerrarZ` y reintento de carga en `ModalPagoProveedor`).
- Ronda 2: `revisor-caja` **APROBADO** sin hallazgos.
- Verificación (`05-verificacion.md`): `make test` (Go 44 paquetes `ok`, Vitest 1.171/1.171, `medir-ram_test.sh` 9/9 `ok`), `make lint` limpio, `make test-e2e` (Playwright 95/95, 11 en `caja-cierre.spec.ts`), `guardarrailes.py` (118 archivos, 0 errores/avisos), `trazabilidad.py --tarea T-PC1-18` (8/8 cubiertos).

## Entrada de CHANGELOG
```markdown
- T-PC1-18: ya podés registrar movimientos de efectivo en la caja, hacer la declaración ciega (`F2`) y emitir los cierres `X`, `Z` y reimpresiones (`F6`), todo sin internet.
  - **Retiro (`R`), ingreso (`Alt+I`) y pago a proveedor (`Y`):** con la caja abierta podés registrar salidas o entradas de efectivo (incluso con un ticket en curso, sin tocarlo). En `R` el concepto es opcional; en `Alt+I` el concepto es obligatorio; en `Y` elegís un proveedor activo (o creás uno nuevo ahí mismo con **Nuevo proveedor** cargando solo el nombre) y podés agregar un concepto opcional. Los tres abren el cajón e imprimen un ticket interno con el tipo, el monto, el concepto o proveedor, el operador y la fecha y hora, quedando en la auditoría sin pedir PIN. Si cargás mal un movimiento, se compensa con un movimiento contrario (no se borra).
  - **Declaración de caja (`F2`):** con la caja abierta cargás el efectivo contado y ves el resumen del turno con el efectivo esperado y la diferencia (**Sobrante**, **Faltante** o **Sin diferencia**), sin guardar nada ni cerrar el turno.
  - **Cierre X (`X`):** muestra los totales por medio y el detalle de los movimientos del turno hasta ese momento, sin mostrar el efectivo esperado ni la diferencia (mantiene el arqueo ciego). Apretás `Enter` para imprimirlo o `Esc` para volver.
  - **Cierre Z (`Z`):** cierra el turno abierto (si hay un ticket con productos o un cobro abierto, te avisa «Cobrá, cancelá o poné en espera el ticket antes de cerrar.»). Cargás el efectivo contado, revisás el resumen con la diferencia y confirmás («¿Cerrar la caja? Después hay que abrirla con F.»). Si el esperado cambió mientras revisabas el resumen, te vuelve a mostrar el resumen actualizado antes de cerrar. Al confirmar, cierra el turno, imprime el Cierre Z con su número de turno y, si dejaste tickets en espera (`F3`), te avisa cuántos pasan al turno siguiente (después abrís la caja con `F` y los retomás con `Q`). Todavía no hace el backup local automático al cerrar (llega en `T-PC1-25`).
  - **Reimprimir Cierre Z (`F6`):** en Escaneo (con o sin turno abierto), lista los últimos 10 cierres Z ordenados del más reciente al más antiguo con su fecha y diferencia; elegís con `↑`/`↓` y `Enter` lo reimprime con la línea «REIMPRESIÓN». En el cobro en efectivo, `F6` sigue siendo el billete rápido de `$2.000`.
  - **Ayuda `H`, lector y fallas de impresora:** la ayuda `H` ya muestra habilitadas `R`, `Alt+I`, `Y`, `F2`, `X`, `Z` y `F6` (`G` sigue pendiente). Todas estas ventanas ignoran el lector de códigos con sonido de error. Si falla la impresora al imprimir un ticket interno o un cierre, el movimiento o el cierre queda guardado igual y la caja te avisa (si no salió un Z, lo reimprimís con `F6`).
```

## Mensaje de commit propuesto
```text
T-PC1-18: movimientos y cierres de caja
```

*(Nota para el commit: no incluir los archivos sin seguimiento ajenos a la tarea: `backend/server`, `backend/cmd/server/server`, `docs/propuestas/plan-respaldo-ia-agy.md` y `testdata/starpos/VENTAS_*.csv`. Las propuestas `0009` y `0010` van en `docs/propuestas/` sin tocar `docs/analisis-funcional.md`.)*

## Prueba manual recomendada (con `make dev`)
Con `make dev` (impresora falsa en `.dev-data/impresora-falsa.bin`) y entrando a `http://127.0.0.1:5173/`:
1. Abrir turno con `F` y fondo `$20.000`.
2. Apretar `Alt+I`, cargar `$10.000` con concepto `"Cambio del banco"` y confirmar (`Enter`). Apretar `F2`, ingresar `$30.000` → verificar `"Sin diferencia"` y cerrar con `Esc`.
3. Apretar `Y` → elegir `"Nuevo proveedor"`, crear `"Distribuidora Sur"`, ingresar `$40.000` y confirmar (`Enter`).
4. Apretar `X` → verificar que figura `"Cambio del banco"`, `"Distribuidora Sur"` y que **no** muestra efectivo esperado ni diferencia; apretar `Enter` para imprimir.
5. Apretar `R`, cargar `$5.000` y confirmar (`Enter`). Verificar que `.dev-data/impresora-falsa.bin` creció con los tres movimientos (pulso + ticket interno) y el Cierre X.
6. Vender `$1.700` en efectivo pagando con `$2.000`; luego armar otro ticket y ponerlo en espera con `F3`.
7. Apretar `Z` con un contado menor al esperado → ver `"Faltante $…"` y el resumen; confirmar (`Enter` → `"¿Cerrar la caja? Después hay que abrirla con F."` → `Enter`) → verificar el aviso `"Hay 1 ticket en espera. Pasa al turno siguiente."` y que la caja pide abrir turno con `F`.
8. Abrir un turno nuevo con `F`, apretar `Q`, retomar el ticket en espera y cobrarlo en efectivo.
9. Apretar `F6`, seleccionar el último Cierre Z y apretar `Enter` → verificar que `.dev-data/impresora-falsa.bin` suma el Z con la línea `"REIMPRESIÓN"`.
10. Repetir `R` y `X` sin conexión a internet: deben funcionar igual.

## Pasos [Persona]
- (ninguno propio de T-PC1-18). La verificación física en la Epson TM-T20II real de los tickets internos y cierres X/Z puede hacerse junto con la prueba `[Persona]` pendiente de `T-PC1-17`.

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente
- Desvíos de la tabla: pendiente
- Propuestas 0009 y 0010 (y posterior actualización de `CLAUDE.md` por 0009): pendiente
