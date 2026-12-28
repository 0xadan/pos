# 0064 — Lista de reposición por rotación y pedidos al proveedor por WhatsApp

- Estado: aceptada (2026-12-15; decisión del Dueño delegado, siempre la opción conservadora). Backend en T-PC6-02; pantalla pendiente (`docs/tareas/historial/FRONTEND-PENDIENTE-2026-12.md`).
- Tarea: T-PC6-02
- Requisitos: RF-18 (lista de reposición), RF-90 (pedido al proveedor por WhatsApp), RN-05 (stock apagado: la rotación sale de las ventas), RN-21 (sin PIN ni auditoría; solo Dueño), CP-70, HU-14.

## Contexto
RF-18 pide una lista de reposición semanal y RF-90 un pedido por proveedor con el texto listo para WhatsApp. El maestro no fija la fórmula exacta, el formato del texto, cómo se tratan los packs ni qué pasa al enviar a un proveedor sin teléfono. Con el stock apagado (RN-05) no hay existencias: la única señal es lo vendido.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Sugerencia = lo vendido neto en la ventana, por proveedor, y pedido guardado (`BORRADOR` → `ENVIADO` inmutable) | Offline, sin IA, explicable; deja rastro de lo pedido para la recepción (T-PC6-03) | No anticipa estacionalidad ni stock real |
| B. Sugerencia con stock mínimo/máximo | Más precisa | Necesita stock (RN-05 lo apaga hasta T-PC6-04) |
| C. Solo armar el texto sin guardar el pedido | Más simple | Sin historial ni base para la agenda y la recepción de T-PC6-03 |

## Decisión
Opción A.
1. **Ventana:** los últimos `dias` días locales (Buenos Aires), hoy incluido; 7 por defecto, de 1 a 90. Se convierte a `[desde, hasta)` en UTC sobre `venta.fecha_hora`.
2. **Rotación:** por producto, `Σ (cantidad − devuelto) × pack` de las líneas de ventas `Confirmada` y `DevueltaParcial`; entran solo productos activos `NORMAL` o `PESABLE` con suma positiva (los de precio libre no se reponen). Orden: vendido, tickets, nombre y id. La cantidad sugerida es lo vendido.
3. **Pack sugerido:** el de la última compra si es mayor que 1; si no, el único pack mayor que 1 de sus códigos de barra; si no, 1. Un pesable siempre 1.
4. **Cantidades:** milésimas; un `NORMAL` se pide en unidades enteras (múltiplo de 1000); tope 999.999.999 milésimas y pack de 1 a 9999.
5. **Texto:** `<Nombre de fantasía> — Pedido dd/mm/aaaa` (sin nombre, solo `Pedido dd/mm/aaaa`) y un renglón `- <Producto> x <cantidad>` por ítem, con «(B bultos x U)» si la cantidad es múltiplo exacto del pack y pesables en g o kg. Sin la opción «Incluir último costo» no lleva ningún importe; con ella, el último costo por unidad y el total estimado (`dinero.ImporteLinea`, con control de desborde).
6. **Enlace:** `https://wa.me/549XXXXXXXXXX?text=<texto>` con el escape de `encodeURIComponent`; teléfono normalizado igual que `frontend/src/lib/whatsapp.ts` (vectores compartidos en `backend/internal/shared/whatsapp/testdata/telefonos.json`). Sin teléfono válido no hay enlace (`url_whatsapp: null`), nunca `wa.me/?text=`; el pedido se puede enviar igual y el texto queda para copiar (CP-70).
7. **Estados (`PEDIDO_PROVEEDOR.estado`, columna simple, no es una máquina de 7.4):** `BORRADOR` (editable y descartable) → `ENVIADO` (inmutable: texto, fecha y usuario congelados; los costos ya no se informan) → `RECIBIDO` o `ANULADO` (los usa T-PC6-03). Triggers de la migración 0047 lo respaldan en la base.

## Consecuencias
- Todo es local y sin internet: el backend nunca abre WhatsApp, solo arma el enlace.
- Un segundo `enviar` responde `409 pedido_ya_enviado`; la pantalla recupera el pedido con `GET /api/pedidos/{id}`.
- Cuando se encienda el stock (T-PC6-04), la sugerencia puede descontar existencias: eso es otra decisión.
- Las sugerencias con IA (RF-83) quedan en T-PC6-09.

## Cómo se revierte
Las rutas son nuevas y solo del Dueño: se quitan del registro y de `permisos.Vedadas`. Las tablas quedan (migraciones solo hacia adelante).
