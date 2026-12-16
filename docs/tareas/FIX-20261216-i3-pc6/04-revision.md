# Revisión — I3 de RENDIMIENTO-PC-6 (índice por fecha en log_auditoria)

Revisores: alcance, datos, rendimiento

Diff: `git diff main..corregir/pc-6-4` (migración 0056, `shared/auditoria/consulta_sqlite.go`, prueba interna nueva, CHANGELOG, registro).

## Ronda 1 (075131e3: solo el índice)
- **alcance** — 0 B / 0 I. MENOR: anotar la reserva del número (hecho: `reservar.py numero migracion` → 0056, provisorio); completar ESTADO (hecho); los números del CHANGELOG salen de una medición temporal (quedan en ESTADO).
- **datos** — 0 B / 0 I. Migración solo hacia adelante, no toca los triggers de solo agregado. Planes: `EventosControl` y `UltimoZSinBackup` mejoran (SEARCH por el índice), `PausadasAlCerrar` igual. MENOR: con el índice, el TEMP B-TREE de un período ancho puede costar más → lo confirmó rendimiento como BLOQUEANTE. MENOR: la prueba compara el texto exacto del plan (sin ANALYZE es determinista; aceptado).
- **rendimiento** — **BLOQUEANTE (RNF-01)**: con el índice el planner siempre ordena todo el rango: 30 días recientes 0,3 → 45 ms, 1 año 0,3 → 569 ms, todo 0,2 → 1.170 ms. IMPORTANTE: la medición del carril solo probó una semana. Creación del índice: 0,81 s con 500.000 filas en SSD (tolerable una vez; en el local, con muchas menos filas).

## Ronda 2 (a9a1ad79: elegir el plan)
Sin cambiar el contrato (orden `id DESC`, cursor por `id`): `usarIndiceFecha` cuenta por el índice, con tope, las filas del período y las posteriores, y el plan por rowid usa `+a.fecha_hora` (el de siempre). Pruebas: planes de las dos variantes, regla de elección y mismas filas con los dos planes (con reloj corrido).
- **datos** — 0 B / 0 I. Sondeos y consulta en la misma `EnLectura`; `INDEXED BY` falla visible si faltara el índice (no pasa: 0056). MENOR: los sondeos no cuentan los filtros de acción/usuario (mismo costo que antes; aceptado); los sondeos cuestan < 1 ms.
- **rendimiento** — BLOQUEANTE resuelto (recientes y anchos 3–7 ms). IMPORTANTE: con tope de 2.000 filas, 7 días viejos (~4.900 filas) seguía en 259 ms (como main).

## Ronda 3 (a1f7a873: regla por costo)
Índice si el período tiene < 10.000 filas y las posteriores superan 8 veces las del período (ordenar ~2,4 µs/fila contra saltear ~0,3 µs/fila); el segundo sondeo cuenta hasta 8×período+1. Casos de borde exactos en `TestUsarIndiceFecha_I3` (16.001 contra 16.000 posteriores).
- **rendimiento** (500.000 filas, ~700/día, contra `Servicio.Consultar`): 7 días recientes 2,0 ms · 30 días recientes 3,0 · 1 año 2,8 · todo 2,9 · 1 día viejo 3,7 · **7 días viejos 19–20 ms (main 133–259)** · 14 días viejos 38,5 (main ~130) · página siguiente 7 días viejos 19,9 · 1 mes viejo (~21.000 filas) 159 ms (igual que main). Sin regresiones.
  - Lo que queda (el revisor lo marcó IMPORTANTE contra un presupuesto propio de 10 ms; el carril lo pasa al Dueño delegado como **límite aceptado**, máximo de rondas alcanzado): períodos viejos de 1–2 semanas en 20–40 ms y uno viejo de más de 10.000 filas igual que antes. Es el panel del Dueño (RF-46), no la caja; RNF-01 mide la caja. Con la historia real del local (50–200 acciones por día, 3,5–14 veces menos que la medición) un mes viejo queda por debajo del tope y entra por el índice.

## Resultado
0 BLOQUEANTE · 0 IMPORTANTE abiertos en el alcance de I3 (el residual de rendimiento va al Dueño delegado como límite) · MENOR aceptados: texto exacto del plan en la prueba, sondeos sin los filtros.
