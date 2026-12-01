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

## Parte b (diff contra a2c2984)

Veredictos: alcance, datos, dinero, seguridad y fiscal (CUIT): APROBADO. Sin bloqueantes. Una ronda.

| # | Sev. | Revisor | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- | :--- |
| b1 | IMPORTANTE | fiscal | `shared/cuit` parece validación fiscal completa y no mira prefijos | corregido (comentario y pruebas); fiscal volvió a revisar: APROBADO |
| b2 | MENOR | seguridad | `detalle_json` de pack sin unidades | corregido |
| b3 | MENOR | seguridad | cambiar solo las unidades de un pack con precio no se audita | corregido en el cierre (decisión delegada por el Dueño), con prueba |
| b4 | MENOR | datos | respaldo `traducirUnico` sin prueba | corregido |
| b5 | MENOR | alcance | cambiar pack en producto de baja sin prueba | corregido (se permite; se le avisa al Dueño) |
| b6 | MENOR | alcance | CHANGELOG incompleto | corregido |
| b7 | MENOR | alcance | no hay consulta por API de los códigos de un producto | queda para T-PC1-10/20; se le avisa al Dueño |
| b8 | MENOR | alcance, seguridad | ESTADO/ADR/cierre desactualizados; criterio 400 al mover a producto inexistente | F6 |
| b9 | MENOR | dinero | `unidades_por_pack` sin tope | sumar al pendiente del tope de importes (antes de T-PC1-06) |
| b10 | MENOR | fiscal | comentario de cabecera de `cuit_test.go` sin la salvedad | anotado |
