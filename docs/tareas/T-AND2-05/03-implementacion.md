# Implementación — T-AND2-05

- **Backend:** migración `0141_anotacion_celular.sql`, `catalogo/servicio/anotaciones.go` y `POST /api/celular/anotaciones`. Faltantes, etiquetas, listas y notas del turno separaron su parte `Tx` para entrar en la misma transacción que la clave.
- **Celular:** la cola en `stores/anotaciones.svelte.ts`; la usan las fichas, la cámara, Inicio (notas) y la calculadora de pack. «Datos en el celular» muestra lo que falta subir y lo rechazado.
- **Documento:** propuesta 0181 (v3.57) y ADR 0151. Lámina 04l.
- **Fuera de la tabla del plan:** `lib/anotarProducto.ts` (lo comparten las fichas y la cámara), `stores/copia.svelte.ts` (proveedores sin conexión), `lib/mayorista.ts`, `lib/avisos.ts` y `AppCelular.svelte` (enganches).
- Sin librerías nuevas.
