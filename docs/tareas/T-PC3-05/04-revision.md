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

## Pendientes de recibir
fiscal, pagos, caja, dinero, pruebas, seguridad (si no llegaron al retomar, relanzarlos).
