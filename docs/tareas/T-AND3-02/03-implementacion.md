# Implementación — T-AND3-02

- **Backend:** tres rutas que ya existían, abiertas al Dueño en el celular; la pieza trae `comercio` y `direccion`. La prueba falló primero por esos dos datos vacíos. Sin migración.
- **Imagen:** `lib/publicar/piezaFotos.ts`. Volvió `ajustarTexto`, borrada en T-CERO-10, para repartir el nombre en renglones.
- **Celular:** `vistas/Publicar.svelte`, `lib/publicarCelular.ts` y «Publicar» en las dos pantallas de carteles.
- **Cámara:** `fotoDe` en `vistas/Escaner.svelte`. El disparo espera hasta 2 s la primera imagen: la e2e encontró que, al entrar directo a encuadrar, fallaba.
- **Desvío del flujo escrito:** se entra por Imprimir (lámina `04b`), no por «Más › Ofertas».
- Sin librerías nuevas y sin cambios al documento maestro.
