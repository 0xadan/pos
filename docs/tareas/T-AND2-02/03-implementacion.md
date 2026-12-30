# Implementación — T-AND2-02

- **Backend:** migración `0140_costo_visto.sql`, `catalogo/servicio/costos_vistos.go`, `POST /api/celular/costos-vistos` (solo Dueño) y ganancia por categoría en la copia del Dueño.
- **Celular:** `lib/mayorista.ts` (cálculo en enteros), `componentes/HojaMayorista.svelte` y el modo Mayorista en `vistas/Escaner.svelte`.
- **PC:** «costo visto» en la comparación de proveedores.
- **Dinero:** `precioDesdeCosto` en Go y TypeScript, con los mismos vectores (`testdata/dinero/precio_desde_costo.json`).
- **Documento:** propuesta 0180 y ADR 0150.
- Sin librerías nuevas: la cámara y `zxing-wasm` ya estaban (ADR 0145).
- **Fuera de la tabla del plan:** `Fab`, `Faltantes`, `stores/copia`, `costosCelular`, `listasApi`, `celular.css` y `e2e/ayudas-camara.ts` (sacada de `celular-productos.spec.ts`).
