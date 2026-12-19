# Revisión — T-DIS-23 (ronda 1)

Revisores: alcance, datos, dinero, caja (interfaz), pruebas, seguridad. Sin correr pruebas (decisión del Dueño); la prueba de mutación fue en lectura. El lado a lado del disenador va después de las correcciones.

## A corregir
| # | Origen | Sev. | Hallazgo | Corrección |
| :--- | :--- | :--- | :--- | :--- |
| P1 | pruebas | BLOQUEANTE | `ModificarGrupo` con costo sin prueba; `cambiaPrecios` sin comparación sobrevive | pruebas de costo solo, costo+precio, renombre con el mismo precio sin confirmar (servicio, HTTP, cliente) |
| P2 | pruebas | IMPORTANTE | `costo_real` del grupo y margen con costo 0 / precio < costo sin prueba | casos costo 0 y margen negativo |
| P3 | pruebas | IMPORTANTE | sacar por la ruta de otro grupo y producto inexistente sin prueba | `no_esta_en_grupo` y 404 |
| P4 | pruebas | IMPORTANTE | PUT nombre+precio de agrupado y 403 del Cajero por HTTP sin prueba | prueba HTTP; corregir comentario de la e2e |
| P5 | pruebas | IMPORTANTE | `textoGanancia` y `alTomaPrecioDelGrupo` sin prueba | Vitest |
| P6 | pruebas | IMPORTANTE | modales 08/09: columnas intercambiables, «3» fijo, callbacks | aserciones por columna, 2 y 5 filas, clicks |
| P7 | pruebas | IMPORTANTE | índice de nombre: É, Í, Ü sin prueba | casos de tildes |
| P8 | alcance | IMPORTANTE | falta `FormProducto.test.ts` del plan | agregarlo (pesable/precio libre sin grupo, Cajero, variante modal) |
| P9 | pruebas | MENOR | precio negativo en `MargenSobreCosto`, `COSTO_CAMBIADO` con grupo, sin `RENOMBRADO` si no cambia el nombre, `PrecioKg` rechazado, muestra de 4 y `buscar` con `%`, e2e «Sacar» sin esperar | sumar casos y esperar con condición |
| D1 | dinero | IMPORTANTE | aumento toma el `Despues` de la primera fila del grupo | un precio base por grupo en `calcularLote` |
| D2 | dinero | IMPORTANTE | `Cambiados` cuenta hermanos no guardados | contar los guardados |
| D3 | dinero/datos | MENOR | `costo_real` del grupo con regla propia; `tomarDelProductoTx` copia `p.CostoReal` | una sola regla (`costo > 0`) |
| B1 | datos | IMPORTANTE | `columnasProductoPrefijo` sin grupo | comentario en el contrato del repositorio (lecturas de caja sin grupo, a propósito) |
| B2 | datos | IMPORTANTE | el grupo se actualiza aunque nada cambie | saltear si no hay cambios |
| B4 | datos | MENOR | `grupo_precio.id` reutilizable tras borrar (auditoría apuntaría al nuevo) | `AUTOINCREMENT` en esta tabla |
| S3 | seguridad | MENOR | nombre con caracteres de control | rechazarlos |
| S4 | seguridad | MENOR | `producto_id` del alta sin `> 0` | validar |
| C1 | caja | IMPORTANTE | clave de `each` repetible en `ModalConfirmarGrupo` | clave por `id` |
| C2 | caja | IMPORTANTE | «Sumar producto» dice «Nombre o código» pero la lectura suena error (RN-15) | campo de código: la lectura lo llena |
| C3 | caja | IMPORTANTE | pestañas de ~41 px | 44 px |
| C4 | caja | MENOR | orden pestañas / ExportarPLU distinto entre vistas | mismo orden |
| C5 | caja | MENOR | foco inicial de 08/09 en el diálogo | en «Cancelar» |

## Aceptados sin cambio
- Seguridad 1: sin operador en el contexto (workers, importador) no se chequea rol; inalcanzable por HTTP. Se documenta en el ADR 0081.
- Seguridad 2: rol Dueño sin exigir verificado, igual que cambiar un precio suelto (ADR 0081).
- Seguridad 5: la baja por el Cajero saca del grupo y queda auditada.
- Datos 5–7: coherencia nulo/no nulo la garantiza el servicio; Ñ/Ü como `modelo_cartel_nombre_activo`; subconsultas por fila con índice parcial (rendimiento al cierre de etapa).
- Alcance 3–5: «Borrar grupo» sin boceto (lo ve el disenador); `Vedadas` reescrito solo por gofmt; desvíos de `03-implementacion.md` aceptables.
- Alcance 2: archivos extra justificados, anotados en `03-implementacion.md`.

## Correcciones aplicadas (ronda 1)
- Backend: D1, D2 (`cambiarPreciosGrupoTx` devuelve cuántos guardó), D3, B1, B2, B4 (`AUTOINCREMENT`), S3, S4 y comentario de `operador.De`. `go build` y `go vet` limpios.
- Frontend: C1 (`FilaGrupo.id`), C2 (`recibirLectura` en «Sumar producto» y en la ficha del grupo), C3, C4, C5; plural de «Se manda su etiqueta» con un solo producto.
- Pruebas: P1–P8 y P9 salvo `PrecioKg` en grupo (no alcanzable por la API pública) y los clics de 08/09 (Vitest sin DOM: los cubre la e2e). Archivos nuevos `grupos_precio_revision_test.go` (servicio y HTTP) y `FormProducto.test.ts`.

## Lado a lado con los bocetos (disenador)
Veredicto: cambios requeridos. 02 no entraba en 1366×768 (705 px en 657), historial de un renglón, buscador de 07 de ~20 px; más ajustes de tamaño y textos en 01, 05, 06, 07b, 09, 11 y 13. Pares en `../pos-rediseno/T-DIS-23/`. Corrección en curso (dev-frontend).

Decisiones del Dueño (2026-12-19):
- «Guardar nota» solo para el Cajero; el Dueño la guarda con el «Guardar» de la ficha.
- «Quitar fondo manda la foto a Google.» pasa a ayuda del botón «Quitar fondo» (sin texto fijo).
- Contenido neto sigue en g/ml, con el campo más ancho.
