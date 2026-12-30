# Revisión — T-AND1-02 (ronda 1, 2026-12-29)

E2E antes de la revisión: `celular`, `celular-productos` y `celular-vender` en verde.

## revisor-alcance — CAMBIOS REQUERIDOS
- **A1 BLOQUEANTE** — «Revisar ahora» en una deuda por transferencia da 403: falta abrir `POST /api/clientes/{id}/transferencia/{eid}/revisar`, con el control de dueño del ajuste 12 en `RevisarEsperaCC` y pruebas desde los dos celulares. → corregir
- **A2 IMPORTANTE** — `celular/lib/productosCelular.ts:120`: imprime siempre la etiqueta clásica y no el modelo predeterminado, como hace la PC (RF-15, supuesto 2 del análisis). → corregir
- **A3 MENOR** — Rutas abiertas sin uso: foto del producto, `impresora/avisos` y `aptitud-cobro-cc`; `foto.ts` sin uso. → cerrar las que no use la corrección de A2; borrar `foto.ts` y su prueba
- **A4 MENOR** — Las rutas `precio-sugerido` y `ventas-resumen` se agregaron por decisión del Dueño (ver `ESTADO.md`).
- **A5 MENOR** — Diferencias con las láminas: informarlas al Dueño en el cierre.

## revisor-caja — CAMBIOS REQUERIDOS
- **C1 IMPORTANTE** — `celular/vistas/Cobrar.svelte:172`: tocar dos veces «Cobrar» (o «Cobrar de nuevo») confirma en efectivo sin elegir medio. Ignorar toques los primeros ~400 ms, con prueba. → corregir
- **C2 IMPORTANTE** — `components/cierre/ModalCierreBloqueado.svelte:207`: «Cancelar igual» no se alcanza con el teclado (`sinFoco`). → corregir
- **C3 IMPORTANTE** — `ModalCierreBloqueado.svelte:188`: el texto sobre Cobros recibidos no es cierto. → espera la respuesta del Dueño
- **C4 MENOR** — `celular/stores/venta.svelte.ts:151`: avisar también si la venta quedó `Confirmada` tarde. → corregir (plata)
- **C5 MENOR** — `venta.svelte.ts:593`: la hoja «Cargar a mano» puede reaparecer con otro ticket. → corregir (plata)
- **C6 MENOR** — `componentes/Hoja.svelte:33`: Atrás del teléfono no cierra las hojas. → corregir
- **C7 MENOR** — `vistas/EsperaCobro.svelte:31`: entrada de historial de más. → corregir con C6
- **C8 MENOR** — `vistas/Carteles.svelte:163`: consultar antes de reintentar un cartel (ajuste 11). → corregir
- **C9 MENOR** — `ModalCierreBloqueado.svelte:137`: el refresco de 3 s puede perder el foco. → corregir
- **C10 MENOR** — El lector puede marcar un motivo con la primera tecla (límite conocido, ADR 0013). → queda anotado

## revisor-datos — CAMBIOS REQUERIDOS
- **D1 IMPORTANTE** — `pos/adaptadores/sqlite/ticket_impreso.go:34`: «ya se pidió el ticket» recorre todo el outbox dentro de la escritura (0,27 s con 1.000.000 de filas en esta PC). Migración 0136 con un índice parcial, eventos como literales en la consulta y una prueba que mire el plan. → corregir
- **D2 MENOR** — `catalogo/servicio/celular.go`, `anotarPrecioBajo`: usar `context.WithoutCancel` para no perder la auditoría si se corta. → corregir
- **D3 MENOR** — `RevisarEsperaCC` sin control de dueño: va con A1.
- **D4 MENOR** — `pago_celular` sin `created_at` (la fecha sale de `pago`: queda así) y sin pruebas de sus disparadores. → sumar las pruebas
- **D5 MENOR** — ADR 0144 y propuesta para 7.2: van en F6.

## revisor-pagos — CAMBIOS REQUERIDOS
- **P1 IMPORTANTE** — Igual que A1.
- **P2 IMPORTANTE** — `celular/lib/cobroDeuda.ts:105`: una clave vieja («no quedó», pero el pedido entró tarde) puede hacer pasar por hecho un cobro nuevo del mismo importe: la plata nueva no se anota. Con una clave previa, consultar `pagos-cuenta/{clave}` antes de mandar; si el pago ya está, avisar «El cobro anterior ya había entrado.» y no dar por hecho el nuevo. → corregir
- **P3 IMPORTANTE** — `contabilidad/servicio/cobro_integrado.go:411`: con un QR de deuda tardío sin resolver, el celular deja cobrar de nuevo. Desde un celular, rechazar todos los medios con 409 «Hay un pago de este cliente sin anotar. Miralo en la PC.» → corregir
- **P4 IMPORTANTE, previo a la tarea** — Una transferencia puede terminar en dos ventas, también en la PC. **Comprobado** con una prueba temporal: dos ventas confirmadas, dos pagos y un solo `id_externo`. Las facturas dobles no se probaron. En cuentas con «ver cobros» el poller lo cierra al traer la transferencia (por lectura). → tarea aparte, a proponer al Dueño
- **P5 MENOR** — Igual que C4.

## revisor-dinero (dinero y fiscal) — CAMBIOS REQUERIDOS
- **M1 BLOQUEANTE** — `celular/componentes/CambiarPrecio.svelte:43`: los botones +5, +10 y +15 % calculan en la pantalla, al centavo y sin el múltiplo (RF-40). Con múltiplo $50, $4.850 + 5 % da $5.092,50 y la PC da $5.100. Lo calcula el backend: `POST /api/celular/productos/{id}/precio-subido`. El piso de costo se aplica solo al Dueño: al Cajero, el número devuelto le revelaría el costo; el guardado ya lo rechaza. → corregir
- **M2 MENOR** — `celular/vistas/Cobrar.svelte`: si falta el DNI (tope de RN-09) o el rubro no está habilitado, el celular no dice cómo seguir. Sumar «Cancelá la venta y cobrala en la PC.» → corregir
- Fiscal: sin hallazgos. Las facturas de los cobros del celular salen por el mismo camino que las de la caja.

## revisor-pruebas — CAMBIOS REQUERIDOS (14 mutaciones, 11 sobrevivieron; son huecos de pruebas, no errores del código)
- **T1 BLOQUEANTE** — `cancelar_celular.go:320-328`: orden todavía pendiente tras cancelar, con y sin `cancelar_igual`, y «dice pagada sin ID de pago».
- **T2 BLOQUEANTE** — `cobro_qr.go:168`: transferencia desde el celular con importe parcial o sin `venta_id` o total.
- **T3 BLOQUEANTE** — `cobro_celular.go:30`, `espera_transferencia.go:249`: espera ajena con candidata y ventana vencida.
- **T4 BLOQUEANTE** — `ventaPendiente.ts:131`: un solo pedido de cobro a la vez.
- **T5 BLOQUEANTE** — `deuda.svelte.ts:481`: cargar a mano con una candidata a la vista.
- **T6 IMPORTANTE** — `pin_celular.go:124`: entrar con el PIN propio no borra los fallos de autorizar.
- **T7 IMPORTANTE** — `cancelar_celular.go:110`: el pago que entra al cancelar queda a nombre de quien vendió.
- **T8 IMPORTANTE** — `ventaPendiente.ts:62`: si no se puede guardar, no sale el cobro.
- **T9 IMPORTANTE** — `ventaPendiente.ts:38`: `DevueltaParcial` y `Anulada`.
- **T10 MENOR** — `celular-vender.spec.ts`: `isVisible()` no espera; fijar un solo camino. `CajeroSinPlata`: varias rutas solo prueban errores o listas vacías.

## revisor-seguridad — CAMBIOS REQUERIDOS (sin bloqueantes)
- **S1 IMPORTANTE** — El celular recibe documento, teléfono y datos fiscales de los clientes (`/api/clientes`, `/{id}`, `/deudores`, `/{id}/cobro-previa`), y la pantalla no los usa. Vaciarlos para un celular. → corregir
- **S2 IMPORTANTE** — `POST /api/clientes/{id}/pagos` acepta TARJETA desde un celular. Rechazar con `tarjeta_en_la_caja`. → corregir
- **S3 MENOR** — `GET /api/caja/ticket/cobro-qr` manda `avisos_cuotas` de otros equipos. → corregir
- **S4 MENOR** — Igual que A3 (`aptitud-cobro-cc`).

## Correcciones de la ronda 1
- **Pruebas de Go (qa-pruebas):** T1, T2, T3, T6, T7 y `CajeroSinPlata` con datos, en archivos `*_revision_test.go`. Pasan con el código actual y cada mutación las hace fallar.
- **Pantallas (dev-frontend):** A2, A3 (`foto.ts`), C1, C2, C4 a C9, M1, M2, P2, T4, T5, T8, T9 y T10. 866 pruebas en verde, eslint y `pnpm check` limpios. Sin e2e todavía.
- **T8, segunda parte:** `AppCelular.svelte` se tragaba el error al guardar, así que en la app el cobro salía igual. Se corrige: sin poder guardar, no se cobra.
- C3: espera la respuesta del Dueño.
- **Backend (dev-backend):** A1/D3, A3/S4, D1 (migración 0136), D2, D4, M1, P3, S1, S2 y S3, cada uno con su prueba. 101 partes, 497 s; las 2 que fallaron (listas de `shared/permisos`) se corrigieron y se repitieron en verde.
- **T8:** sin poder guardar, no se cobra (venta y deuda, todos los medios). 273 pruebas de `src/celular` en verde.
- **E2E con todo corregido:** 23 pruebas en verde (`celular`, `celular-productos`, `celular-vender`).
- **P3, efecto:** también frena confirmar desde el celular una transferencia en espera de ese cliente, hasta que la PC resuelva el pago tardío.
- **S1, resto:** el ticket mandaba el teléfono del cliente al celular. Corregido en el adaptador de `pos` a `contabilidad`, con la prueba en rojo primero.

## Ronda 2 (2026-12-29)
Cada revisor mira solo sus hallazgos corregidos.
- **revisor-dinero:** M1 y M2 RESUELTOS.
- **revisor-alcance:** A1 y A2 RESUELTOS. A3 pedía cerrar también `GET /api/impresora/avisos`: cerrada.
- **revisor-caja:** C1, C2 y C4 a C9 RESUELTOS; C3 espera al Dueño. Restos menores:
  - C6: «¿Cancelar la venta?» (`Vender.svelte:194`) no atrapa Atrás.
  - C8: un cartel cortado que quedó pendiente en la cola se puede encolar dos veces; al salir de Carteles se pierde la marca de cortado.
  - C5: si la PC cancela el ticket con la hoja abierta, «Cargar a mano» no hace nada; se sale con «Cancelar».
  - C4: el aviso de pago tardío lo puede borrar el escaneo siguiente.
  - `atras.test.ts` no prueba el cambio de sección.
- **revisor-pagos:** P1/A1, P2, P3, P5/C4, C5 y T8 RESUELTOS. P3 no traba al celular: la espera se puede cancelar y la PC resuelve el pago.
- **revisor-pruebas:** T1 a T10 RESUELTOS. Faltaban tres pruebas (el código estaba bien) y se sumaron; cada mutación que sobrevivía ahora falla:
  - P3: confirmar una transferencia con un pago tardío sin anotar (`cobro_celular_tardio_test.go`).
  - M1: piso de costo solo para el Dueño, con un costo que de verdad lo ejercita (`celulares_precio_subido_test.go`).
  - T8: venta y deuda de la app se arman en `stores/cobrosApp.ts` y se prueban con el teléfono lleno.
- **revisor-datos:** D1 a D4 RESUELTOS. Menor, se deja: la consulta de pagos tardíos recorre `intento_cobro_cc` sin índice; la tabla solo tiene cobros de deuda por QR.
- **revisor-seguridad:** APROBADO. S1 a S4 RESUELTOS; las dos rutas abiertas en la ronda no dejan deducir el costo ni tocar el cobro de otro equipo.

**Veredicto de F4:** sin bloqueantes ni importantes abiertos. Queda la comparación con las láminas y C3 (espera al Dueño).

## Comparación con las láminas (disenador, 2026-12-29)
Coinciden en estructura, textos y colores, en claro, oscuro y 360×800; el Cierre Z de la PC, en sus siete estados. 5 diferencias importantes y 19 menores, en corrección junto con los restos de la ronda 2:
hojas que no tapaban la barra de abajo, doble cruz en los buscadores, borde doble en la nota, PIN sin «Quedan N intentos», error de más sin turno; y detalles de tamaños, íconos, miles en los importes y avisos flotantes.
- **Servidor:** el PIN del Dueño mal puesto en un celular (cobro a mano y deuda) ahora trae `intentos_restantes`, como al entrar. Lo arma `shared/usuarios` (`ConIntentos`, `ResponderBloqueado`); la caja no cambia. Pruebas en rojo primero; `usuarios`, `pos/adaptadores` y `TestCelular*` de `cmd/server` en verde.
- **Pantallas (dev-frontend):** las 24 diferencias y los restos de la ronda 2 (Atrás en los diálogos, cartel cortado con pendiente en la cola, hoja «Cargar a mano» con el ticket cancelado, aviso de pago tardío, prueba de cambio de sección). 541 pruebas de Vitest en verde, `pnpm check` y eslint limpios, 23 e2e en verde.
- **Quedan distinto de la lámina:** un importe puesto por botón se ve «30.000» sin «,00» (así lo muestra la PC); al tocar el campo se quitan los puntos, para que borrar una cifra no lo vuelva decimal.
- **Piezas nuevas:** `componentes/CampoMonto.svelte`, `lib/montoCampo.ts`, `formatearImpreso` en `lib/dinero.ts`.
- **Al mirar las capturas antes del cierre:** la cruz del buscador seguía afuera de la caja en Productos y en Vender. Corregida (2026-12-30); 296 de Vitest y 23 e2e del celular en verde.
