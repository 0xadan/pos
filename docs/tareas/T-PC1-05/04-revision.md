# Revisión — T-PC1-05

## Parte a — ronda 1
Alcance: CAMBIOS REQUERIDOS · Dinero, seguridad, datos: APROBADO.

| # | Sev. | Revisor | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- | :--- |
| 1 | IMPORTANTE | alcance (seguridad: MENOR) | `falta_dueno` mira que exista el usuario, no `pin_hash`; el Dueño aprobó "sin PIN no se cambian precios" | corregir: exigir `pin_hash` no nulo, con prueba sobre arranque real |
| 2 | IMPORTANTE | dinero | `CambiarPrecios` pisa con 0 el costo no enviado | corregir: lo no enviado no cambia, con prueba |
| 3 | IMPORTANTE | datos | `PRECIO_PACK` en `historial_precio.campo` habría que decidirlo antes de publicar 0002 | sin cambio: criterio 14 aprobado (pack auditado, sin historial); se le recuerda al Dueño en el cierre |
| 4 | MENOR | datos | falta prueba `INSERT OR IGNORE` e `INSERT OR REPLACE` en maestros | corregir |
| 5 | MENOR | datos | `COSTO` en historial admite NULL | corregir (CHECK) |
| 6 | MENOR | datos | `telefono`, `contacto`, `dias_visita` sin tope de largo | corregir (CHECK) |
| 7 | MENOR | seguridad | el error "Sobra el dato k" devuelve la clave sin recortar | corregir |
| 8 | MENOR | alcance | dos tablas de desvíos en la bitácora | corregir |
| 9 | MENOR | alcance | ADR 0007 en "propuesta" | se acepta en el cierre |
| 10 | MENOR | alcance | `Repositorio.base` sin uso | ver en parte b |
| 11 | MENOR | dinero | sin tope máximo de importes | anotado: lo decide el Dueño (antes de T-PC1-06) |

Para la parte b: resolución 3 (cambio de tipo con códigos) toca `ModificarProducto`.

## Ronda 2
Alcance (hallazgo 1) y dinero (hallazgo 2): APROBADO. Dinero marcó un MENOR (CambiarPrecios sin cambios tocaba `updated_at`): corregido por el orquestador, con prueba.
