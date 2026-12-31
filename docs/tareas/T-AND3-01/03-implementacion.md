# Implementación — T-AND3-01

- **Backend:** `catalogo/servicio/fotos_celular.go` (`GuardarFotoCelular`) y `POST /api/celular/productos/{id}/foto`. La clave y la foto van en la misma transacción. Sin migración.
- **Permisos:** subir, quitar el fondo y volver, solo el Dueño; ver la foto, cualquiera con PIN.
- **Celular:** `lib/fotoRapida.ts`, `componentes/FotoRapida.svelte`, el modo Foto en `vistas/Escaner.svelte` y la foto en `vistas/Ficha.svelte`.
- **Cola:** tipo `FOTO` en `lib/anotaciones.ts` y `stores/anotaciones.svelte.ts`.
- **Documento:** propuesta 0183 (v3.59). El ADR 0151 ya preveía este tipo.
- Sin librerías nuevas.
