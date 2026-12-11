# Cierre — T-PC3-12 Receptor en el cobro de cuenta (`Alt+W`)

## Qué se hizo
- **Receptor en el cobro de deuda (`Alt+W`)** (RN-09, RN-11, CP-08, CP-47): desde $10.000.000 de lo que se factura del cobro, la caja pide DNI, CUIT o CUIL y condición frente al IVA antes de cobrar. Sin esos datos, el cobro no se registra. Efectivo y fiado no piden documento. Debajo del tope, cobra como antes (99/"0"/5).
- **Monto que cuenta**: lo facturable imputado (FIFO sobre cargos no facturados), no el abono entero. `>=` con el tope; tope 0 = nunca pide.
- **Guardado**: el receptor va a `movimiento_cc` (migración `0022`, solo hacia adelante, con triggers de forma y de solo `PAGO`). El trigger de inmutabilidad se recreó con las columnas nuevas. El tope viaja en el evento `CobroCCFacturacionPedida` como `tope_centavos` (0 = apagado, ausente = evento anterior).
- **Aptitud antes de cobrar**: `GET /api/clientes/{id}/aptitud-cobro-cc?medio=&monto=`, solo lectura. La caja muestra el bloque de receptor cuando hace falta. Si la consulta falla sin internet, cobra igual y, si el backend responde `falta_receptor`, abre el bloque y reenvía.
- **Fiscal**: si el comprobante llega al tope sin receptor, no se crea, no hay reintento y queda un `Warn` con `pago_id` (sin documento). Lo visible llega con T-PC3-08.
- **Revisión F4 (ronda 1)**: 0 bloqueantes, 0 importantes; 6 menores corregidos (ver `04-revision.md`).
- **Documentación F6**: ADR 0042 (reemplaza el punto 21 del ADR 0041), `CLAUDE.md` (reglas «Receptor, rubros y tope» y «Facturación por pago»), CHANGELOG, propuesta 0031 al Dueño (escenario `@PC-3`), índices de decisiones y propuestas, y la skill `arca-wsfev1`. El maestro no se tocó.

## Decisiones tomadas (Dueño delegado + abogado del diablo)
Plan aprobado en la 3.ª consulta, con dos vueltas de cambios (`docs/tareas/T-PC3-12/ESTADO.md`). Las decisiones que el Dueño delegado tomó en lugar del Dueño:
1. Monto = lo facturable imputado; `>=`; tope 0 nunca pide (pero guarda si el receptor viene).
2. Receptor en `movimiento_cc` (no en `pago`, no en el payload del evento). Documento fuera de logs, auditoría y outbox.
3. Tope leído en la transacción del POST y enviado en el evento; ausente = evento viejo = 99/"0"/5.
4. Bajo el tope, el receptor enviado se ignora sin validarlo. Efectivo o facturable 0: nunca se pide ni se guarda.
5. Endpoint de aptitud (opción a) para que la caja pida el receptor antes de cobrar; el backend siempre manda.
6. Sin auditoría nueva (`COBRO_DIGITAL_MANUAL` igual); sin teclas nuevas.
7. Escenario `@PC-3` del maestro: no se edita; se propone (0031) y se cubre con pruebas propias citando RN-09, CP-08 y CP-47.
8. Errores: un error de dominio responde su código con 400; cualquier otro, 500 sin eco del documento.

## Resultados de la verificación (05-verificacion.md y corrección posterior)
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go y scripts: 67 `ok` · Vitest: 56 archivos, 1779 pruebas (verificado antes del ajuste del spec) |
| `make lint` | ✅ go vet, staticcheck, eslint, svelte-check 0 errores |
| `make test-e2e` | ⚠️ Una falla (`facturacion.spec.ts:181`), corregida después: el spec esperaba que el diálogo cerrara tras un cobro digital, y ahora queda el resumen «Cobro anotado» (`cobro-cc-resultado`). Se ajustó el spec: `facturacion.spec.ts` 4/4. **La suite completa no se volvió a correr después del ajuste** (en la corrida anterior, 193 ✓ y 1 omitida serial) |
| `trazabilidad.py --tarea T-PC3-12` | ✅ 5/5: RN-09, RN-11, RN-01, CP-08, CP-47 |
| `guardarrailes.py` | ✅ 0 errores |

Sin verificar en esta corrida: que ninguna prueba use ARCA producción, MP real o la impresora real (sin evidencia recogida en 05-verificacion.md); acciones RN-21 y PIN (sin acción nueva).

## Qué quedó fuera
- Aviso visible y estado «A revisar» del comprobante omitido por falta de receptor: **T-PC3-08**.
- Homologación del tipo de documento por condición IVA: **T-PC3-10**.
- CUIT sugerido por margen del tope anual: **T-PC3-09**.
- Cobros recibidos sin venta (RN-23) y su `rubro_id`: **T-PC3-11**.
- Notas de crédito para corregir un receptor equivocado: **T-PC3-07**.
- `Alt+W` con QR, Point o Transferencia integrados: sin cambio (sigue Manual, RF-77).

## Entrada de CHANGELOG
Ya está en `CHANGELOG.md`, sección «Agregado», con el título «T-PC3-12: cobro de deuda con `Alt+W` identifica al cliente». Se corrigió también la línea «Lo que no cambia» de T-PC3-05, que ya no es cierta.

## Para revisar
1. **Propuesta 0031 (escenario `@PC-3` del cobro de cuenta)**: pendiente de aprobación del Dueño real. Hasta entonces, el maestro queda por detrás del código en ese punto. No se edita por cuenta propia.
2. **`make test-e2e` completo no re-corrido** después del ajuste del spec `facturacion.spec.ts`. Conviene correrlo antes de subir la rama.
3. **Comprobante omitido sin aviso visible** hasta T-PC3-08. En el flujo normal el POST lo impide, pero si ocurre, el único rastro es el log.
4. **Regla de condiciones IVA 1, 4 y 6 (exigen CUIT)**: sigue «a confirmar en homologación» (T-PC3-10, ADR 0041 #12).
5. **Documento del cliente en claro** en `movimiento_cc.receptor_doc_nro`, igual que `venta.receptor_doc_nro`. Necesario para facturar; no va a logs ni a auditoría.
6. **Precarga de CUIL como CUIT (tipo 80)**: un CUIL de 11 dígitos se precarga como 80, no como 86. Menor, sin corregir (ADR 0041 #17).
7. **Receptor equivocado en un comprobante ya emitido**: se corrige con nota de crédito (T-PC3-07), no editando el comprobante.
8. **Cobros anteriores a este cambio**: quedan con receptor NULL y se facturan 99/"0"/5, como antes. No se identifican retroactivamente.
9. **Menores aceptados de la revisión**: M2b y M2c (mutantes equivalentes vivos), y la tabla de paridad sola no mata la mutación M4 (la mata `AbonosViejosRegularizados`).

## Pasos [Persona]
- Ninguno. Las pruebas del criterio *Acepta* las cubren las pruebas de Go y el e2e de `Alt+W` (CP-08, CP-47), y no se piden a mano en tareas cerradas.

## Mensaje de commit propuesto
```text
T-PC3-12: receptor en el cobro de cuenta (Alt+W)

Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
```

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente (el orquestador lo hace con la aprobación del Dueño). Propuesta 0031: pendiente.
