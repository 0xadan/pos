# Estado — los 18 errores de la simulación SIM-20261229

Fase actual: cerrada · rama `agentes/auditar` · motor claude · commit base `9cd93170`.
Origen: `docs/tareas/SIM-20261229/ERRORES.md`. Plan aprobado por el Dueño el 2026-12-29.

## Decisiones del Dueño (2026-12-29)
- **M3:** el nombre que coincide exacto va primero; el resto sigue como hoy, con los que deben arriba.
- **M1, factura con número y fecha falsa:** si ARCA confirma que no tiene ese número y pasaron 10 minutos del último
  intento, se reenvía el mismo número con la fecha de hoy. Lleva una migración que permite solo ese caso.
- **G1:** se cierran también la baja y la reactivación de categorías para el Cajero. Crear y renombrar rubros y dar de
  baja un producto quedan como están (documentados).
- **PIN bloqueado con la hora adelantada:** se anota, no se toca.

## Errores
| | Estado | Prueba que lo cuida |
| :--- | :--- | :--- |
| G1 | Corregido | `catalogo/adaptadores/http/categorias_cajero_test.go`, `shared/permisos/permisos_test.go` |
| G2 | Corregido. Además, en algunos cortes repetir el comando no pedía el PIN | `cmd/server/restaurarbackup_cortes_test.go` |
| M1 | Corregido | `fiscal/servicio/hora_corregida_test.go`, `shared/outbox/hora_corregida_test.go`, `migrations/fecha_adelantada_test.go` |
| M7 | Corregido. Misma causa en el cajón, los tickets y la espera de Mercado Pago | `hora_corregida_test.go` de `backups`, `hardware` y `pagos` |
| M2 | Corregido | `pos/dominio/ofertas_todas_las_combinaciones_test.go` |
| M3 | Corregido | `frontend/src/lib/iniciales.test.ts` |
| M4 | Corregido en las siete pantallas y en la deuda de cada proveedor | `frontend/e2e/lecturas-fallidas.spec.ts`, `lib/asistenteVista.test.ts` |
| M5 | Corregido, también al editar un renglón de boleta o de lista | `lib/compra.test.ts`, `lib/lista.test.ts` |
| M6 | Corregido, también con QR, transferencia y Point, y si el ticket ya se cobró en la otra pestaña | `frontend/e2e/cobro-ticket-cambiado.spec.ts`, `pos/servicio/cobro_test.go`, `pos/adaptadores/http/cobro_qr_test.go` |
| L1 | Corregido | `shared/servidor/json_test.go`, `ofertas/dominio/oferta_test.go` |
| L2 | Corregido | `cmd/server` (`TestCrearBackupCLI`) |
| L3 | Corregido en caja, cliente, producto y Hoy | `frontend/e2e/importes-largos.spec.ts` |
| L4 | Corregido, en dos renglones | `lib/tanda86Plata.test.ts`, `frontend/e2e/importes-largos.spec.ts` |
| L5 | Corregido | `lib/espera.test.ts` |
| L6 | Corregido | `lib/productoRapidoCuenta.test.ts` |
| L7 | Corregido | `frontend/e2e/detalles-pantalla.spec.ts` |
| L8 | Corregido | `frontend/e2e/detalles-pantalla.spec.ts` |
| L9 | Corregido. Suma `GET /api/impresora/avisos`, de solo lectura | `hardware/servicio/manejadores_test.go`, `hardware/adaptadores/http/rutas_test.go`, `stores/impresora.svelte.test.ts` |

## Revisión de la tanda 1 (datos, seguridad, fiscal y dinero): todo corregido, con prueba
- Datos: la cola recorría toda la tabla en cada vuelta; la espera de Mercado Pago seguía mostrando la fecha falsa.
- Seguridad: reponer sin marca podía borrar la base en uso; ahora la guarda aparte.
- Fiscal: «Destrabar» no soltaba el número; con el reloj atrasado se cambiaba una fecha buena; faltaba un aviso.
- Dinero: con una venta cruzada terminada se cobraba más que antes; en una oferta de grupo el total dependía del orden
  de escaneo.

## Revisión de la tanda 2 (caja y pagos): sin graves; todo atendido
- Etiquetas aplica solos los pedidos que esperaban la lectura; el cobro se cierra si la caja ya tiene otro ticket;
  «Cobrar de nuevo» no repite el monto viejo.

## Revisión de la tanda 3
- Caja: en Hoy, «$456.789,50» todavía quedaba bajo «Ver el turno»; el costo de millones se cortaba en la ficha; un aviso
  de impresora cerrado durante el corte volvía a salir. Los tres, corregidos y con prueba.
- Seguridad: aprobada. `crear-backup` también terminaba callado si fallaba la carpeta o la frase: corregido.

## Queda anotado, sin corregir
- Si un cajón se descarta y otro pedido de cajón sale bien después, el aviso del primero se borra. Ya era así en la
  pantalla; al reconectar pasa lo mismo.
- Un PIN bloqueado con la hora adelantada queda bloqueado hasta la fecha falsa (por lectura de
  `shared/usuarios/bloqueo.go`; no se probó).
- Si la primera factura de una serie quedó en trámite y al reenviarla el reloj está atrasado, puede salir con esa fecha.
  Con facturas anteriores en la serie no pasa.
- `REVERTIR` de una actualización sigue sin la marca «aplicando», a propósito (ADR 0083, enmienda).

## Pruebas que se cambiaron porque exigían el error
- `pos/servicio/fallas_reloj_test.go`: con la hora atrasada 2 h pedía que la venta quedara trabada (M1, M7). Se sumó el
  atraso corto, que sigue esperando.
- `e2e/caja-espera.spec.ts`: «En espera» contaba renglones (L5).
- `stores/cobroSinRespuesta.test.ts`: si la caja ya tiene otro ticket, el cobro se cierra (M6).

## Verificación (2026-12-29)
- e2e entera: 1.114 pruebas, 1 falla por el texto de L5; corregida, su archivo pasó entero.
- `make test` y `make lint`: verdes.

## Arreglo aparte, aprobado por el Dueño después del cierre (2026-12-29)
- El Cajero ya no puede, por pedido directo, dar de baja o reactivar un rubro ni reactivar un producto. Lo cuidan
  `catalogo/adaptadores/http/categorias_cajero_test.go` y `shared/permisos/permisos_test.go`.
