# Cierre — T-PC6-02 Lista de reposición y pedidos al proveedor

Modo backend (§12.2): backend y API cerrados; la pantalla queda en `docs/tareas/FRONTEND-PENDIENTE.md`. Riesgo alto.

## Qué se hizo
- `shared/whatsapp`: normalización del teléfono argentino (paridad con `frontend/src/lib/whatsapp.ts`, vectores compartidos) y enlace `wa.me` con escape de `encodeURIComponent`. Sin red.
- Migración `0047_pedidos_proveedor` (provisoria): tablas STRICT `pedido_proveedor` y `pedido_proveedor_item`, CHECKs por estado, `ENVIADO` inmutable por triggers, solo el `BORRADOR` se borra; índice `compra_item_producto`.
- Catálogo: lista de reposición por rotación (ventas netas × pack de 1 a 90 días, por proveedor y «Sin proveedor», pack sugerido) y pedidos (`BORRADOR` editable/descartable → `ENVIADO` con texto, fecha y usuario congelados). Texto de WhatsApp con nombre de fantasía, bultos, pesables en g/kg y, opcional, último costo y total estimado.
- 7 rutas (`/api/reposicion`, `/api/pedidos*`), solo Dueño (`permisos.Vedadas`). Sin PIN ni auditoría.
- `comercio.json` → nombre de fantasía al arrancar y al guardar la configuración.
- ADR 0064, entrada en CHANGELOG y en `FRONTEND-PENDIENTE.md`.

## Qué quedó fuera
- Pantalla «Reposición y proveedores» y sus Playwright (HU-14, CP-70).
- Agenda y recepción del pedido (`RECIBIDO`/`ANULADO`, `COMPRA.pedido_id`): T-PC6-03. Stock: T-PC6-04. Sugerencias IA (RF-83): T-PC6-09.

## Entrada de CHANGELOG
Ver `CHANGELOG.md` → T-PC6-02.

## Mensaje de commit propuesto
```text
T-PC6-02: lista de reposición y pedidos al proveedor por WhatsApp (backend)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
```
