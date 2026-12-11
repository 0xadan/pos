# Revisión T-PC3-05 — ronda 1 (en curso)

## Alcance (recibido)
Sin bloqueantes. Trazabilidad 6/6 (RN-09, RF-54, RN-11, RN-16, CP-08, CP-28); maestro sin tocar.
- IMPORTANTE (F6, pendientes): ADR 0041, propuesta 0030, entrada en CHANGELOG, líneas de Red/Arquitectura en CLAUDE.md.
- MENOR: anotar en 03-implementacion.md los desvíos (RubrosCuit.svelte en vez de DatosFiscalesCuit.svelte; archivos extra cobroQR.ts, ticket.ts, CajaPC.svelte, aptitudApi.ts, fiscalApi.ts, dominio/errores.go y factura_manual.go).
- MENOR: la señal de refresco tras emitir (emision.go → Disparar) no tiene prueba propia (dec. 8).
- Comprobar que AUTONOMO.md tenga la nota de Alt+W (dec. 17): sí está en "Para revisar".

## Datos (recibido)
Sin bloqueantes.
- IMPORTANTE D1: rubro dado de baja (`rubro.deleted_at`) deja su fila en `cuit_rubro`; si era el único del CUIT, pasa de "factura todo" a "no factura nada" sin aviso. Corregir en servicio (`condiciones.go:161`, filtrar `rubro.deleted_at IS NULL`) sin migración nueva.
- MENOR: trigger `venta_receptor_forma` no cubre INSERT; sin índice `cuit_rubro(rubro_id)`; `RubrosHabilitados` lee `ObtenerFiscal` fuera de `tx` (rubros.go:50-70); confirmar prueba de EsperandoPago con receptor ya cargado.

## Seguridad (recibido)
Sin bloqueantes ni importantes.
- BAJO: `confirmo_rubro: true` saltea validación sin PIN ni rastro (validacion_fiscal.go:66, dec. 4 del plan); dejar rastro en el detalle de VentaConfirmada o anotar riesgo aceptado.
- BAJO: DNI/CUIT en claro en `venta.receptor_doc_nro` (necesario); no debe ir a logs ni auditoría (hoy no va).
- INFO: cablear `topeReceptor` en main.go (si falta, tope 0 = apagado): prueba de arranque.

## Dinero (recibido)
Sin críticos ni altos; tope `>=` con `tope>0` coherente en backend, frontend y worker.
- BAJO: `validacion_fiscal.go:218-221` ignora el error de `CalcularRecargoCuotas` (subestimaría el monto): propagarlo.
- BAJO: `cobro_parcial.go ~369` `confirmarIntegrado` no revalida el tope (supuesto frágil, anotar).
- DUDA: `ModalCobro.svelte:240` `montoDe(tramoEfectivo)` ¿neto de vuelto? Confirmar.
- Confirmar prueba de borde `monto == tope` y `tope-1` en `apertura_cobro_test.go`.

## Caja (recibido)
Sin bloqueantes. Tres medios (a corregir):
- C1: input `docNro` en ModalCobro.svelte (~1860) sin `data-texto-libre="true"`: una ráfaga del lector puede cargar un EAN-8 como DNI (CP-37/38).
- C2: `receptorForzado`/`receptorVisible` (~243, 262): con aptitud `null` (offline) y backend `falta_receptor` el bloque del receptor no aparece y el cobro queda trabado; además detecta por regex del mensaje: usar el código de error `falta_receptor`.
- C3: aviso «Cobrar igual / Elegir otra cuenta» sin foco automático ni mención en la ayuda H; Enter solo dispara falla.
Bajos: C4 `aplicarAptitud` pisa `cuentaId` tras carga async; C5 backend no debe confiar en el booleano `confirmo_rubro` global; C7 `GET /api/rubros` en serie (usar Promise.all); C8 `doc_tipo` desconocido descartado en silencio; C9 diálogo RubrosCuit sin trampa de foco.
Pruebas faltantes: Playwright para C1 y C2.

## Pagos (recibido)
Sin bloqueantes; validación dentro de la tx antes de llamar a MP; idempotencia y estados intactos.
- MEDIO P1: receptor guardado en EnCurso aunque no se necesite (tramo bajo el tope) → `ErrReceptorFijado` en el tramo 2 si cambia (validacion_fiscal.go:100-110,125-127). Guardar solo si `exige`; confirmar con dec. 11 del plan.
- BAJO P2: `ConfirmoRubro` sin rastro (igual que seguridad); P3: cuenta ausente en el mapa → CUIT "" saltea rubros (validacion_fiscal.go:238), cortar con `ok`; P4: aptitud y apertura leen tope en vivo distinto si no está congelado (el backend manda); P5: fijar con prueba que `parteSinPago==0` en confirmarIntegrado.

## Pendientes de recibir
fiscal, pagos, caja, dinero, pruebas, seguridad (si no llegaron al retomar, relanzarlos).
