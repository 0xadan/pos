# Implementación — T-PC6-21 Modelos de etiqueta del Dueño

## Tandas
1. **Dominio:** `modelo_etiqueta.go`, `svg_modelo.go` (lista blanca, re-serializado, parser numérico estricto), `textos_etiqueta.go`.
2. **Integración:** migración 0059 (provisoria; la renumera `carril.sh integrar`), repo SQLite, servicio, HTTP, permisos, `ImprimirImagen` en el puerto de etiquetas, `ImprimirEtiquetaImagen` en hardware, golden `testdata/escpos/etiqueta-modelo.bin`.
3. **Pantalla, selector:** `modelosEtiquetaApi.ts`, `etiquetaModelo.ts`, `etiquetaModeloRaster.ts`, `SelectorModeloEtiqueta.svelte`, `ColaEtiquetas.svelte`, los dos `ModalEtiquetas`.
4. **Pantalla, modales:** `VistaEtiquetaModelo`, `ModelosEtiqueta`, `SubirModeloEtiqueta`, `ProbarModeloEtiqueta`, `EliminarModeloEtiqueta`, `e2e/etiquetas-modelos.spec.ts`.

## Fuera de la tabla del plan (justificados)
- `ElegirProductoModelo.svelte`: buscador de producto que comparten «Subir» y «Probar».
- `etiquetaModeloMuestra.ts` (+ test): arma «Qué trae», el nombre propuesto y los mensajes del contrato.
- `migrations/esquema_test.go` y `proveedor_impuestos_test.go`: se ajustan por la tabla nueva.
- `AGENTS.md`: copia generada de `CLAUDE.md`. Token `--shadow-papel` en `app.css`.

## Desvíos del plan
- D1, D4, D5 y `alto_px` NULL en la clásica: aceptados por el Dueño delegado (ADR 0077).
- «Probar»: la clásica tiene deshabilitado «Imprimir una de prueba» (el backend la rechaza con `modelo_clasico`); el boceto la mostraba habilitada.
- La tarjeta predeterminada lleva «✓ La que se usa siempre» y todas dicen «Sirve / No sirve para fiambres».
- En la caja el selector se maneja con mouse o táctil (sin foco, para no sacarle el foco al lector).
- «Eliminar» dice «Si era el que se usa siempre, vuelve a usarse «Clásica».» (boceto aprobado).
- «Revisando el modelo…» (estado de espera al validar) no está en el boceto.
