# Revisión — T-PC1-22

## Ronda 1
alcance APROBADO · dinero APROBADO · datos, caja y seguridad CAMBIOS REQUERIDOS

| Sev. | Revisor | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- |
| BLOQ | datos | Falta índice en `item_venta.item_ajustado_id` (informe anual > 20 s) | corregir en 0012 |
| IMP | datos | Faltan ADR 0023 y propuesta 0015 | F6 |
| IMP | seguridad | Fórmulas en CSV con espacios/saltos iniciales | usar el criterio de catálogo desde `shared` |
| IMP | caja, alcance | Buscar por número queda limitado al período | con número no se manda el período |
| IMP | caja | Año a medio tipear dispara error en `Alt+Z` | consultar solo con año >= 2000 |
| IMP | caja | `type=date` sin probar en WebKitGTK táctil | prueba manual [Dueño] |
| MENOR | varios | Tope 200 sin aviso; `P` sin foco en fila; foco tras Reimprimir; puerto en `on_download` | corregir |
| MENOR | dinero | Supuesto Fiado = sin pago; devoluciones viejas con seña | anotar en ADR 0023 |
| MENOR | varios | Descarga Tauri sin probar; `0,250` vs `0,25`; `Alt+T` fijo en el aviso; lector con códigos con letras | anotado, sin cambio |

## Ronda 2
datos, seguridad y caja APROBADO. Caja señaló que faltaba e2e de reimpresión: ya existe (`consultar-ventas.spec.ts`, botón y `P`).
