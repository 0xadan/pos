# Revisión — T-PC6-05

Revisores: alcance, datos, seguridad, pruebas, caja, disenador

Diff revisado: `5b4bf5e..edd0cb9` (backend). Ronda 1; sin BLOQUEANTE ni IMPORTANTE.

## revisor-alcance
- [MENOR] CHANGELOG y FRONTEND-PENDIENTE sin la entrada → se hacen en F6.
- [MENOR] Migración 0052 provisoria → la renumera `carril.sh integrar`.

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

## Pantalla (modo frontend, 2026-12-18)
- revisor-alcance: sin BLOQUEANTE; IMPORTANTE (CHANGELOG y FRONTEND-PENDIENTE sin entrada) → **corregido**.
- revisor-caja: sin BLOQUEANTE. La barra lateral usa `NAV_GESTION` con ícono, así que Control se abre sin atajo (ADR 0028). MENOR corregido: la nota sin `num`. MENOR que quedan: error de «Ver más» reemplaza la tabla; constante propia del mensaje de X.
- disenador (`diseno-comparacion.md`): corregidos el texto de la insignia (ahora la nota), el lugar del campo X (solo, a la izquierda, al final) y el contador rojo con espacios al final. Quedan para el Dueño: insignia al lado del título (el dibujo la pone en la miga), «Cambiar días» y «Guardar nota» unos px más grandes, categoría en gris, aviso de error 2 px más bajo, sin pestaña «Auditoría» (T-PC6-06), Esc desde la ficha vuelve a Productos.
- Las capturas de los otros 11 estados las sacó el disenador con una spec fuera del repo; la spec del repo saca las 3 de Control.
