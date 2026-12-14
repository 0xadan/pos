# T-DIS-06 — Cierre

**Fecha:** 2026-12-14 · **Base:** 25ab04e · **Aprobó:** el Dueño.

## Qué se hizo
- La parte de Gestión tiene ahora barra lateral con contadores, cabecera con miga y las piezas del diseño Mostrador (`components/gestion/`), con escala ×1,25 a 1920.
- Productos: lista con buscador, chips, código principal y total; la ficha, la ficha pesable y el alta son páginas; tipo en segmentado y rubro fijo por categoría; Aumento masivo con confirmación; Categorías y rubros, Exportar a la balanza y Etiquetas.
- Clientes: chips («Con deuda»), insignia «Debe $… · pasó el límite», alta y edición en un modal, cuenta con saldo corrido y nº de ticket del backend.
- Compras: lista, detalle, Cargar compra, Crear producto y Número repetido. Proveedores con edición en un modal.
- Configuración en 12 secciones, con «Guardar · PIN», una cuenta de cobro editable en un modal y los modales de Datos fiscales, Rubros y Mercado Pago.
- Cobros recibidos: sin nombre de quien paga y con estados vacío y sin conexión.
- Facturación pendiente: «Reintentar ahora», que es seguro y no se repite antes de 30 s; los modales de ARCA usan MarcoModal.
- API nueva: `codigo_principal` y `GET /api/productos/total`; `venta_numero_ticket` y `saldo_despues_centavos`; `POST /api/fiscal/pendientes/{id}/reintentar`.
- PIN de Gestión en la ventanita con teclado; con «PIN bloqueado» queda deshabilitada.
- Correcciones de la revisión: lector (RN-15) en Clientes y Productos, Alt+V, secretos al cancelar y avisos de «Reintentar» y «Pausar».

## Decisiones del Dueño al cierre
- Se mantiene «Pausar / Reanudar la facturación · PIN» en Cobros recibidos.
- Se acepta el tamaño como nueva base: JS 247.316 B y CSS 13.222 B (gzip).

## Evidencia
- `make test`: Vitest 3604 y Go en verde.
- `make lint`: en verde.
- `make test-e2e` completo: 461 (178 + 132 + 151), 0 fallas.
- `make capturas-diseno`: 76 de 76.
- `docs/analisis-funcional.md`: sin cambios.

## Desvíos
Están en `03-a.md`, `03-b.md`, `03-c.md`, `03-d.md` y `03-implementacion.md`.
