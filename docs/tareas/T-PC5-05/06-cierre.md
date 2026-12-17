# Cierre — T-PC5-05

Mensaje de commit: `T-PC5-05: visor del cliente por WebSocket (backend)`

- Cerrada salvo [Frontend].
- Sin revisores por subagente (ver ESTADO.md).

## Pantalla (modo frontend, 2026-12-17)

Mensaje de commit: `T-PC5-05: pantalla del visor del cliente`

### Qué se hizo
- Tanda 0 (backend): `VisorTicket` suma `descuento_centavos` (≤ 0) y `recargo_centavos` (≥ 0); `items` sin líneas `AJUSTE` ni suprimidas. Σ filas + descuento + recargo = total.
- Tanda 1 (pantalla): `#/visor-cliente` a pantalla completa (`views/VisorCliente.svelte`, `components/visor/FilaVisor.svelte`), lógica pura en `lib/visor.ts`, GET en `lib/visorApi.ts`, estado en `stores/visor.svelte.ts`; cableado aditivo en `App.svelte`, `ruta.svelte.ts` y `conexion.svelte.ts`. Estados: «¡Bienvenido!», lista + total (últimas filas enteras, última destacada, «N artículos»), renglones de descuento y recargo, aviso «Escaneá el QR de la caja» (monto solo si es una parte), «¡Gracias!» 5 s, «Sin conexión» a los 5 s sin WebSocket, flag apagado.
- Tanda 2: e2e `visor-cliente.spec.ts` (HU-13 @PC-5, CP-16, descuento, apagado). El backend e2e trae `visor_cliente_enabled` encendido (`frontend/e2e/servidor.sh`): el flag no se edita desde Configuración.
- F4 ronda 1: interlineado del dibujo (`leading-[normal]`), token de borde, y «¡Gracias!» solo cuando el QR cubre el total (pago mixto: solo se quita el aviso).

### Diferencias para el Dueño
- Sin artboard: renglones «Descuento −$X» / «Recargo $X» arriba del total; «El visor del cliente está apagado.» en el molde de «Sin conexión».
- Con agrupación (RF-60) la fila destacada es la última, que puede no ser la que cambió.
- QR que paga solo una parte de un pago mixto: no muestra «¡Gracias!» (la venta sigue abierta); si el QR es la última parte, el visor pasa directo a «¡Bienvenido!» sin «¡Gracias!» cuando llega primero el aviso del QR.
- Menores de la comparación: «✓» más fino que en el dibujo y anchos de texto por la letra Inter (≤ 3 px).
- Sigue pendiente (anotado en FRONTEND-PENDIENTE): dispositivo VISOR con token propio.

### Sin ADR ni propuesta
No hubo decisión técnica nueva ni cambio al documento maestro. Sin teclas nuevas (la ayuda `H` no cambia).
