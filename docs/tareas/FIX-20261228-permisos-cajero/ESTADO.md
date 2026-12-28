# Estado — los permisos del cajero no servían en la caja

Fase actual: cerrada, aprobada por el Dueño (2026-12-28) · rama `agentes/auditar` · motor claude. Solo `frontend/`.
Origen: `docs/sistema/HALLAZGOS.md` (tanda 10). Requisito: RN-21, ADR 0087 («Con permiso no se pide PIN»).

## Qué pasaba
El Dueño podía darle a un cajero permiso para descuentos o para abrir el cajón, y el servidor lo respetaba, pero la
pantalla no leía esos permisos: pedía el PIN igual y no dejaba seguir sin escribirlo.

## Plan
- `stores/operador`: lee los permisos del Cajero que opera; los relee al cambiar, al reconectar y ante `pin_requerido`.
- `lib/ventanaPin`: `sinPinPara`, Dueño verificado o Cajero con ese permiso.
- `ModalAjuste` y la tecla `G` lo usan. Si el Dueño saca el permiso con la caja abierta, el PIN aparece ahí mismo.
- Sin cambios en el servidor ni en el diseño (es la misma ventana que ve el Dueño verificado).

## Hecho
- Pruebas en rojo primero: 9 de Vitest y una e2e (`operador-cajero.spec.ts`), que mostró el campo del PIN con el permiso puesto.
- Arreglo hecho; Vitest 7.382 en verde, Go en verde, `make lint` en verde (con el control de documentación).
- E2E: las specs afectadas y `usuarios.spec.ts`, en verde.
- Revisión: `revisor-seguridad` y `revisor-caja`, sin hallazgos que frenen.

## Queda igual, a propósito
- Devoluciones: el campo del PIN se ve aunque haya permiso, porque pasada la mitad de la venta hace falta. Se puede dejar vacío.
- Si los permisos llegan justo mientras se escribe el PIN, el campo desaparece; alcanza con tocar «Aplicar».
