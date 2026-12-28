# Propuesta 0157 — Cobro: poder corregir el documento del cliente mientras no se cobró nada

- Estado: **decidida el 2026-12-27 por el Dueño delegado** (el Dueño pidió «Decidí vos todas las propuestas»). Programada el 2026-12-27 (Tanda 8.6 de la auditoría).
- Decisión: Opción **A** (con «Cambiar» solo mientras no haya nada cobrado; sacar el documento bajo el tope queda para cuando el backend lo acepte, anotado en `docs/tareas/BACKEND-PENDIENTE.md` al programarla).
- Detectada en: auditoría del 2026-12-26, N-30 (Tanda 4; apareció al corregir B-001)
- Sección del documento maestro: ninguna (RN-09 y RF-54 no cambian)
- Lámina del lienzo «POS desde cero» que cambia: K-Receptor («Datos para la factura») y el renglón «Cliente identificado» del cobro
- No toca precios ni plata. Toca a nombre de quién sale la factura

## Motivo

El cajero carga el DNI o el CUIT del cliente al abrir el cobro. Si se equivoca en un número y el cobro se reabre (el QR venció, se canceló o se pasó a mano), la pantalla muestra «Cliente identificado: DNI 28.451.120» y no deja cambiarlo. La factura sale a nombre de otra persona y después hay que hacer una nota de crédito.

La lámina K-Receptor lo dice a propósito: «Una vez cargado no se cambia en este cobro.» El sistema por dentro sí acepta el cambio mientras no haya ninguna parte cobrada. Antes pasaba solo en ventas grandes (sobre el tope de RN-09); desde la corrección de B-001 el documento se guarda también en ventas chicas, así que ahora pasa en todas.

## Antes (hoy, como la lámina)

```
  (i) Cliente identificado: DNI 28.451.120
```

## Opción A — «Cambiar» mientras no haya nada cobrado (recomendada)

```
  (i) Cliente identificado: DNI 28.451.120        [ Cambiar ]
```

- «Cambiar» abre el mismo paso «Datos del cliente para la factura», con el documento cargado para corregirlo.
- Aparece **solo si todavía no se cobró ninguna parte** de esa venta. Con una parte ya cobrada (y quizás ya facturada) el renglón queda como hoy, sin botón: todas las facturas de la venta van al mismo nombre.
- Bajo el tope, además se puede **sacar** el documento (queda a Consumidor Final). Sobre el tope no: ahí el documento es obligatorio.
- La nota de la lámina pasa a decir: «Se puede corregir hasta que se cobre la primera parte.»

## Opción B — Dejarlo como está

No se cambia. Si el documento quedó mal, se cancela el ticket y se arma de nuevo, o se corrige después con nota de crédito y factura nueva (ADR 0124).

## Impacto

- Pantalla: `frontend/src/components/ModalCobro.svelte` (un botón y reusar el paso del receptor) y `frontend/src/lib/fiscalCobro.ts`.
- Backend: ninguno para corregir; para **sacar** el documento bajo el tope hace falta que la apertura acepte «sin documento» de forma explícita (hoy «no mandar nada» significa «dejar el guardado», ADR 0137 punto 4).
- Pruebas: Vitest de la parte pura, un caso en `frontend/e2e/receptor-venta-chica.spec.ts` y, si se permite sacar, una prueba de Go en `pos/servicio`.
- Lienzo: K-Receptor cambia la nota; el cobro suma el botón.
- Documento maestro: sin cambios.
