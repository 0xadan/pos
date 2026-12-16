# Revisión — T-PC6-05

Revisores: alcance, datos, seguridad, pruebas

Diff revisado: `5b4bf5e..edd0cb9` (backend). Ronda 1; sin BLOQUEANTE ni IMPORTANTE.

## revisor-alcance
- [MENOR] CHANGELOG y FRONTEND-PENDIENTE sin la entrada → se hacen en F6.
- [MENOR] Migración 0050 provisoria → la renumera `carril.sh integrar`.

## revisor-datos
- [MENOR] `FijarNotaVencimiento` no marcaba `updated_at` → **corregido**: marca `updated_at` (sincronización por diferencias, RF-24) sin tocar `precio_actualizado_en`; la firma del repositorio recibe `ahora`. Prueba: `TestNotaVencimiento_GuardarYBorrar` ahora exige `updated_at`.

## revisor-seguridad
- Sin hallazgos (permisos según el plan; X por Configuración con PIN y `CONFIGURACION_CAMBIADA`; nota validada, sin secretos).

## revisor-pruebas (riesgo alto; 8 mutaciones)
- Mueren: `<`→`<=` en el corte, sin filtro de tipo, sin `activo = 1`, migración sin CHECK, `Decodificar` acepta 0, `ActualizarProducto` pisa la nota.
- Sin resultado: orden sin fecha (M6).
- Sobrevivía: `limite < 1` → `< 0` en el servicio → **corregido** con `TestDesactualizados_ValidaPaginado` (limite 0, desde −1, limite −1).
- [MENOR] Respaldo de X a 30 sin prueba → **corregido** con `TestDesactualizados_XPorDefecto` (nil, 0 y −5 → 30; límite exacto y +1 ms).

## Resultado
Todo lo MENOR corregido o diferido a F6 según el plan. No hace falta ronda 2.
