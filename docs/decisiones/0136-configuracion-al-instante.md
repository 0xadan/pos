# 0136 — La configuración rige al instante y cada sección tiene un solo «Guardar»

- Estado: aceptada (pedida por el Dueño, 2026-12-26)
- Tarea: T-NUE-152 (propuesta 0149)
- Cambia: ADR 0025 (momento de aplicación) y ADR 0013 (atajos)

## Contexto

Redondeo, fiado, más usados, búsqueda, agrupar escaneos, IA, umbral del lector y teclas regían recién al reiniciar. El cartel «Se aplica al reiniciar el programa.» quedaba fijo en todas las secciones.

## Decisión

1. Los servicios leen esas llaves en cada uso, de `flags.Vigente`; el mapa de teclas, de un puntero atómico. Todas las llaves editables son `AplicaInstante`.
2. «Más usados» (cantidad y días) vale desde el próximo turno: la lista se fija al abrirlo (RF-63).
3. Se saca el cartel. Si el servidor guardó pero no pudo aplicar, el resultado del guardado lo dice esa vez.
4. Cada sección de Configuración tiene un solo «Guardar», arriba a la derecha. Guarda por partes lo que cambió, en orden, y se detiene en la primera que falla; lo ya guardado queda.
5. No hay guardado automático: un dato fiscal o un importe a medio escribir quedaría grabado y auditado.

## Consecuencias

- `pendiente_reinicio` sigue en la API; en la práctica es `false`.
- Con un Cajero operando, cambiar varias partes juntas puede pedir el PIN más de una vez.
