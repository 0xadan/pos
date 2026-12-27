# Propuesta 0149 — Stock en un renglón, un solo «Guardar» por sección y sin carteles de más

- Estado: pedida por el Dueño (2026-12-26, mirando la ficha del producto, la caja y Configuración); programada; aplicada al maestro (v3.37)
- Tarea: T-NUE-152
- Secciones del documento maestro: RF-02, RF-18, RF-19, RF-36, 10.4 (tabla de auditoría) y HU-14

## Motivo

El bloque de stock repetía datos, mezclaba stock con vencimiento y pedía un motivo en cada ajuste. En Configuración el cartel de reiniciar no se iba. El cartel «Quitaste… Deshacer» molestaba en la caja.

## Texto propuesto

- **RF-02:** la caja deja de ofrecer «Deshacer» al quitar un renglón: se vuelve a cargar el producto. Descartar un ticket en espera se sigue pudiendo deshacer.
- **RF-18:** al empezar a controlar un producto, «Avisar en» arranca en 5; se puede cambiar o vaciar (vacío: no avisa).
- **RF-19:** el ajuste de stock no pide motivo; queda anotado como «Conteo», con quién y cuándo.
- **RF-36:** la fecha de vencimiento no se puede poner en un producto que controla stock y no tiene. Al agotarse, deja de avisar que vence.
- **Configuración:** un solo «Guardar» por sección, arriba a la derecha. Todo rige al instante, sin reiniciar (ADR 0136).

## Impacto

- La API no cambia: el ajuste sigue llevando motivo y `POST …/items/{id}/restaurar` sigue existiendo, sin uso en la caja.
- Un producto que controla stock pero nunca se contó sigue avisando el vencimiento.
- Sin control de stock, la fecha se puede poner siempre.

## Nota (2026-12-27): el ajuste de stock no pide motivo, pero la API lo exige

La pantalla no pide motivo y manda «Conteo» (`MOTIVO_AJUSTE` en `frontend/src/lib/stock.ts`). El backend sigue exigiendo el motivo (`ValidarAjusteStock` en `backend/internal/catalogo/dominio/stock.go`) y, si llega vacío, responde «Escribí el motivo del ajuste.». Se decidió dejarlo así (auditoría, recomendación 12, B-064): el ajuste siempre queda anotado como «Conteo», con quién y cuándo.