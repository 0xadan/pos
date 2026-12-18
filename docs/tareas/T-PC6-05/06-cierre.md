# Cierre — T-PC6-05

## Qué se hizo
- Backend de vencimientos y precios desactualizados (RF-36, RF-45, parte de precio de HU-15), modo backend: cerrada salvo [Frontend].
- Migración provisoria `0052_producto_nota_vencimiento.sql` (columna `nota_vencimiento`, 1–120 letras); `carril.sh integrar` la renumera.
- Dominio puro: `DesdeParaDesactualizado`, `DiasSinCambio` (piso de 24 h) y `ValidarNotaVencimiento`.
- Lista de desactualizados (solo Dueño, `GET /api/productos/desactualizados`) con X en cada consulta; X editable 1–365 por Configuración con PIN y auditoría `CONFIGURACION_CAMBIADA`.
- Nota de vencimiento por ruta propia (`PUT /api/productos/{id}/nota-vencimiento`, sin PIN); el `PUT` completo de producto no la toca.
- Revisión (F4): sin BLOQUEANTE ni IMPORTANTE; los MENOR se corrigieron (`updated_at` en la nota y pruebas de paginado y de X por defecto).
- No se toca `docs/analisis-funcional.md`, no hay ADR ni atajos nuevos.

## Qué quedó fuera
- Auditoría de la anulación y la otra mitad de HU-15 (RF-46): T-PC6-06.
- Pantalla, campo de nota en la ficha y X en Configuración: [Frontend], en `docs/tareas/FRONTEND-PENDIENTE.md`.
- Fechas de vencimiento por lote, descuentos o bloqueos por vencimiento; «dejar así»; aviso en `salud/avisos`.

## Entrada de CHANGELOG
```markdown
- T-PC6-05: **vencimientos y precios desactualizados** (solo por dentro; la pantalla llega después).
  - Nota corta de vencimiento por producto (hasta 120 letras), sin PIN y sin cambiar el precio.
  - Lista de productos con el precio sin tocar hace más de X días (solo Dueño), el más viejo primero.
  - X (`precio_desactualizado_dias`, 30 por defecto) se cambia desde Configuración con PIN, al instante y auditado.
  - **Aviso:** `precio_desactualizado_dias` tiene que estar entre 1 y 365, o el programa no arranca (revisar `/var/lib/pos/config/features.json`).
```

## Mensaje de commit propuesto
```text
T-PC6-05: vencimientos y precios desactualizados

Nota de vencimiento por producto (ruta propia, sin PIN), lista de precios
sin cambio hace más de X días (solo Dueño) y X editable 1–365 con PIN.
Migración provisoria 0050 (se renumera al integrar). Pantalla diferida en
FRONTEND-PENDIENTE.md.
```

## Pendientes
- [Frontend] hecho el 2026-12-18: pantalla Control, nota en la ficha y X en Configuración, con e2e.
- Diferencias para el Dueño: ver `04-revision.md` → Pantalla.
- T-PC6-06: auditoría de la anulación y cierre de HU-15 (RF-46).
- Integración: renumerar la migración 0052 si ya hay otra con ese número.

## Pasos [Persona]
- (ninguno)

## Aprobación
- Dueño delegado aprobó: sí (2026-12-16 backend; 2026-12-18 pantalla, tras 1 vuelta de CAMBIOS) · Commit: ver merge de `tarea/T-PC6-05`

## Mensaje de commit (pantalla)
T-PC6-05: pantalla Control, nota de vencimiento y días X (cierre)
