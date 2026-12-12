# Revisión — T-PC3-11 (ronda 1, en curso)

## revisor-caja (terminó; sin bloqueantes)
- IMPORTANTE C1 `CuentasCobro.svelte`: cuenta con rubro y facturación apagada figura «Pausada» (`cobrosFacturacion.ts:126-130`); confirmar que el backend distingue pausada de apagada. Checkbox deshabilitado y sin forma de apagar o cambiar rubro sin reanudar.
- IMPORTANTE C2 `CobrosRecibidos.svelte` ~343: el modal PIN de la NC no muestra monto ni número de factura (`comprobante.montoCentavos` disponible).
- IMPORTANTE C3 `CobrosRecibidos.svelte` ~343-351: si la NC falla por otro motivo el modal se cierra y el error queda arriba de la tabla, posiblemente fuera de vista.
- Menores C4–C10: «Pausar» envía el rubro del borrador sin guardar; `$effect` de `factDraft` pisa ediciones al cambiar `cuentas`; rubro dado de baja se ve como «Sin rubro»; `data-testid` por `includes('rubro')` frágil; «Facturar»/«No es venta» sin PIN (coherente con el plan); «Factura descartada: revisar a mano» en infinitivo; controles `size-5` algo chicos para táctil.

## Pendientes de la ronda 1
alcance, pruebas, fiscal, pagos, datos, dinero, seguridad.
