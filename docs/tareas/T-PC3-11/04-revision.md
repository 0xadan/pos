# Revisión — T-PC3-11 (ronda 1, en curso)

## revisor-caja (terminó; sin bloqueantes)
- IMPORTANTE C1 `CuentasCobro.svelte`: cuenta con rubro y facturación apagada figura «Pausada» (`cobrosFacturacion.ts:126-130`); confirmar que el backend distingue pausada de apagada. Checkbox deshabilitado y sin forma de apagar o cambiar rubro sin reanudar.
- IMPORTANTE C2 `CobrosRecibidos.svelte` ~343: el modal PIN de la NC no muestra monto ni número de factura (`comprobante.montoCentavos` disponible).
- IMPORTANTE C3 `CobrosRecibidos.svelte` ~343-351: si la NC falla por otro motivo el modal se cierra y el error queda arriba de la tabla, posiblemente fuera de vista.
- Menores C4–C10: «Pausar» envía el rubro del borrador sin guardar; `$effect` de `factDraft` pisa ediciones al cambiar `cuentas`; rubro dado de baja se ve como «Sin rubro»; `data-testid` por `includes('rubro')` frágil; «Facturar»/«No es venta» sin PIN (coherente con el plan); «Factura descartada: revisar a mano» en infinitivo; controles `size-5` algo chicos para táctil.

## Pendientes de la ronda 1
pruebas, fiscal, pagos, dinero, seguridad.

## revisor-alcance (terminó; sin bloqueantes; trazabilidad 6/6)
- IMPORTANTE A1: faltan ADR 0047 y 0048, línea en CLAUDE.md y CHANGELOG (F6; el código ya los cita).
- IMPORTANTE A2: confirmar en F6 que no hay atajo nuevo que deshabilitar en la ayuda H.
- Menores: tope RN-09 cableado desde `features` al arrancar (anotar en ADR 0047); NC parcial solo por API (anotar); falta `03-implementacion.md` (desvíos: falso/pagos.go, `QuitarMP` apaga facturación, nombre de test Vitest); confirmar con revisor-pruebas el trigger de NC y la carrera worker→venta mixta.

## revisor-datos (terminó; sin bloqueantes)
- IMPORTANTE D1 `pagos/adaptadores/sqlite/cobros_recibidos.go:18-26` (también `fiscal/adaptadores/sqlite/nota_credito.go:130`, `fiscal/servicio/facturacion_cobro.go:38`): los subselects sobre `comprobante_fiscal` por `cobro_recibido_id` no pueden usar el índice parcial (excluye `Descartado`) y recorren la tabla. Arreglo: índice `comprobante_fiscal_cobro (cobro_recibido_id) WHERE cobro_recibido_id IS NOT NULL` (migración 0031, aún sin mergear) y un solo subselect.
- Menores: D2 `ConfigurarFacturacionCobros` exige rubro nuevo aunque la cuenta ya tenga uno (`facturacion_cobros.go:100-110`); D3 prueba de que reconectar no reactiva; D4 `VincularCobroRecibido` AFacturar→AFacturar depende del trigger (comentario/prueba); D5 doble clic en Facturar: confirmar que el worker trata el choque del índice único como idempotente.
