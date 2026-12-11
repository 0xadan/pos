# Revisión T-PC3-05 — ronda 1 (en curso)

## Alcance (recibido)
Sin bloqueantes. Trazabilidad 6/6 (RN-09, RF-54, RN-11, RN-16, CP-08, CP-28); maestro sin tocar.
- IMPORTANTE (F6, pendientes): ADR 0041, propuesta 0030, entrada en CHANGELOG, líneas de Red/Arquitectura en CLAUDE.md.
- MENOR: anotar en 03-implementacion.md los desvíos (RubrosCuit.svelte en vez de DatosFiscalesCuit.svelte; archivos extra cobroQR.ts, ticket.ts, CajaPC.svelte, aptitudApi.ts, fiscalApi.ts, dominio/errores.go y factura_manual.go).
- MENOR: la señal de refresco tras emitir (emision.go → Disparar) no tiene prueba propia (dec. 8).
- Comprobar que AUTONOMO.md tenga la nota de Alt+W (dec. 17): sí está en "Para revisar".

## Pendientes de recibir
fiscal, datos, pagos, caja, dinero, pruebas, seguridad (si no llegaron al retomar, relanzarlos).
