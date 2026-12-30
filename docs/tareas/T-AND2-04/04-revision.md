# Revisión — T-AND2-04

Revisores: alcance, dinero, pagos, fiscal, datos, seguridad, caja (con diseño), pruebas

Ronda 1, sobre `5a9f3394`: los ocho piden cambios. Todo corregido en `f95b12d4`, salvo lo anotado como desvío. La ronda 2 está al final. Rutas: `B/` = `backend/internal/`, `C/` = `frontend/src/celular/`.

## Bloqueantes
1. **pagos** `B/pagos/servicio/contingencia.go` (`aplicarElegidos`), `C/lib/pasarSinSistema.ts`: «Ninguno de estos» viaja como `null` y `AplicarVinculos` puede unir después el cobro descartado (RN-28.5). → Mandar un «ninguno» explícito y guardar una marca que saque ese pago de la unión sola sin soltar su factura (no sirve `ninguna_en`). La misma marca si había varios candidatos y no se eligió. Migración nueva 0139. Prueba: A y B iguales, C1 y C2; A «ninguno», B elige C1; A sigue esperando.
2. **caja** `C/lib/rutaSinSistema.ts`, `AppCelular.svelte:236`, `vistas/InicioSimple.svelte:48`: con un cobro en duda se puede vender de nuevo desde Inicio simple o reabriendo la app. → Pasar `hayPendiente` y mostrar «No sabemos si una venta quedó hecha. No la cargues de nuevo.».
3. **alcance** `docs/sistema/frontend/celular.md`, `docs/sistema/flujos/venta-desde-celular.md`: dicen que las pantallas no están. Faltan vistas, `sinSistema`, base `pos-ventas`, `lib/ofertas/` y lo de la PC (`ResumenCierre`, `ModalDeclaracion`, `ElegirTransferencia`).
4. **pruebas**: 7 de 8 mutaciones sobreviven. Faltan pruebas de:
   - M1 huella: recibido, marca, lote, cupón, cuotas, sin comprobar, producto, oferta, cantidad y precio (`B/pos/dominio/contingencia_test.go`).
   - M2 `sinLosDisputados`: ticket en espera y pago a mano de la caja.
   - M3 `seUneSolo` con `SinSistema`: devuelto, retenido, sin cobro, «A revisar» por otro motivo.
   - M4 cobro único 5 min antes de la venta: espera, no se une y se ofrece. Bordes 0 y 12 h.
   - M5 venta sin unir en la cuenta A y cobro igual en la B: no figura en `se_facturan`. También `avisado_en`.

## Importantes
5. **pagos, seguridad, dinero, pruebas, alcance** `B/pos/servicio/contingencia.go:385`, `C/stores/sinSistema.svelte.ts:308,342`, `PasarCaja.svelte`: las «por error» se borran del celular sin auditarse si todo vuelve `ya_pasada` o rechazado; con más de 200 ventas se cuentan en cada tanda; y si son lo único guardado, no se pueden pasar ni se ven. → Auditar si `anuladas.Cantidad > 0`, sin repetir en un reintento; mandarlas en una sola tanda; borrarlas solo cuando la caja las registró; dejar pasar un lote solo de «por error». M8 y el reintento, con prueba.
6. **dinero** `C/vistas/CobrarSinSistema.svelte:163`: ofrece cuotas sin el recargo del Dueño (RF-53). → Sin sistema, solo 1 cuota. Anotar en DELEGADO y ADR 0149.
7. **pagos** `cobroSeguro`: promete unión con otro cobro anterior o pasadas las 12 h. → Seguro solo con un único cobro, posterior y dentro de 12 h.
8. **pagos** `sinLosDisputados`: no mira `espera_transferencia_cc` ni `intento_cobro_cc` abiertos. → Tratar como disputado (`CobroAbiertoPara`), con prueba.
9. **pagos, datos** `VentaSinSistemaPara`: sigue frenando ventas ya resueltas (`ninguna_en`, tarjeta de cuenta que no mira cobros), y recorre toda la tabla `pago`. → Exigir espera con `ninguna_en IS NULL`; `FROM venta v INDEXED BY venta_sin_sistema CROSS JOIN pago p`, acotando `fecha_hora`. Mirar el plan con `EXPLAIN QUERY PLAN`. Ojo con el 14: la tarjeta ya facturada en una cuenta equivocada deja de frenar; decidir y probar ese caso.
10. **datos** `aplicarElegidos`: `TransferenciasAElegir` por cada elegido, con el escritor tomado. → Una sola vez antes del bucle, con un conjunto de cobros ya usados.
11. **fiscal** `B/pos/servicio/contingencia.go:432`: un pago digital desde el tope de RN-09 entra sin receptor y no se puede facturar nunca. → `revisar` lo marca, `pasar` acepta el receptor (`validarReceptor`, `GuardarReceptorVenta`); sin él, se rechaza solo esa venta. Prueba con tope bajo. El campo en `PasarCaja` necesita lámina.
12. **fiscal** ídem `mirarVenta`: no avisa ni audita un rubro no habilitado para el CUIT (RF-54, RN-16). → Aviso y `RUBRO_CONFIRMADO` por venta; no bloquea.
13. **fiscal** `aplicarElegidos`: no queda auditado qué cobro se eligió. → Auditar `pago_id`, `cobro_recibido_id` y si otro pago lo esperaba.
14. **fiscal** (menor, se corrige por riesgo de doble factura) `B/pagos/adaptadores/sqlite/cobros_recibidos.go:717`: los 7 días se cuentan desde que se pasó. → Desde `InicioCobro` si `SinSistema`. Prueba con una venta de 9 días.
15. **caja** `C/vistas/Vender.svelte:125`, `sinSistema.svelte.ts:101`: con un ticket en línea abierto, el ticket sin sistema queda inalcanzable; y vive solo en memoria («Actualizar» o Android lo pierden). → Aviso con botón para volver; guardar renglones, vendedor, hora y clave, y recuperarlos en `abrir()`.
16. **pruebas** `B/contabilidad/adaptadores/sqlite/cierres.go:167` (M6): releer un Z después de cerrar otro da el mismo `efectivo_ya_contado`.
17. **fiscal** si la plata nunca entró, la única salida es facturar. → No se programa: el maestro no lo pide (DELEGADO). Va a ADR 0149 y a `PARA-EL-DUENO.md` como pregunta.
18. **alcance** `PARA-EL-DUENO.md`: faltan los tres [Persona] y lo marcado «Miralo vos». Va en F6.

## Menores que se corrigen
- `B/pos/dominio/contingencia.go`: gramos que no cierran con el importe (:89), ajuste mayor que su renglón (:131), pack sin tope (:72). `servicio` :486, ajuste con oferta inexistente.
- `sinLosDisputados`: otra venta igual avisada por otro celular también disputa.
- `HojaPeso.svelte:30`: la vista previa ignora la oferta por kilo. `CobrarSinSistema:174`: decir «Elegí la marca».
- `SinSistema.svelte`: hora de los precios al volver la conexión (:89) y `hecha` que queda al salir (:59). `PasarCaja.svelte:77`: `resultado` viejo. `AppCelular.svelte:127`: «Atrás» en vista simple.
- `PUT …/pendientes`: tope de filas por dispositivo. `AvisoCelulares`: decir si el celular está dado de baja.

## Menores que se anotan como desvío
- Precio distinto no avisado en packs y ofertas; el recordatorio del Point sale solo en «Listo»; cancelar sin motivo (falta en `03-implementacion.md`).

## Ronda 2 (la última), sobre `06dc3bff..f95b12d4`
Aprueban alcance, dinero, pagos, fiscal, datos, seguridad y caja. **Pruebas** pidió cambios: 10 de 46 mutaciones sobrevivían. Se agregaron pruebas y 9 mutaciones repetidas a mano mueren. Sin repetir como mutación: `AppCelular.svelte` (cobro en duda) y `ventasIDB.ts` (borrador), que ahora cubre la e2e.
- Corregido: vista previa del peso, cuotas también en Go, auditoría del cobro elegido que ya no estaba, avisos viejos ya pasados, texto «Elegí la cuenta».
- Desvío: una marcada por error que la caja todavía no registró puede dejar otra venta igual esperando al Dueño (del lado seguro).
- Desvío: en `PasarCaja`, con varios cobros y sin cliente, la hoja del cliente se abre con un botón que no está en 04i.
