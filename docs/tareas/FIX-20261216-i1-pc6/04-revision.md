# Revisión — I1 de RENDIMIENTO-PC-6

Revisores: alcance, rendimiento

Diff: `git diff main..corregir/pc-6-3` (catalogo/servicio/sinonimos.go, contabilidad/servicio/{servicio,turno}.go, cmd/server/main.go, 3 pruebas nuevas, CHANGELOG, ideas.md, RENDIMIENTO-PC-6.md, registro).

## alcance — 0 BLOQUEANTE, 0 IMPORTANTE
- Solo lo fijado por el delegado: «más vendidos» al abrir el turno y al arrancar, búsqueda precalentada, plazo de 3 s. Sin goroutines, migraciones, dependencias ni API nueva. Maestro sin tocar; `contabilidad` no importa `catalogo` (se inyecta en `main.go`). Pruebas citan RF-87/RNF-01; CHANGELOG en «Corregido»; resto (vencimiento de la hora) como MENOR en RENDIMIENTO-PC-6 e `ideas.md`.
- MENOR 1 (falta probar que un error del aviso no rompe `AbrirTurno`): ya cubierto, el aviso de `TestAbrirTurno_AvisaDespuesDelCommit_I1` devuelve error y la prueba exige el turno abierto. Sin cambio.
- MENOR 2–4 (log de `TurnoAbierto` al arrancar, fase de `ESTADO.md`, texto del CHANGELOG): `ESTADO.md` actualizado; el resto sin cambio.

## rendimiento — 0 BLOQUEANTE, 0 IMPORTANTE (1 núcleo, 4.000 productos, 27.000 ítems en 30 días)
| medida | antes | después |
|---|---|---|
| primera búsqueda del turno | 73–74 ms | **20,6 ms** (máx 21,6) |
| primera búsqueda en frío (proceso nuevo) | 124–137 ms | **32–34 ms** |
| `PrecalentarBusqueda` en la apertura (índices en memoria) | – | 68–70 ms (suma a la apertura) |
| `PrecalentarBusqueda` en frío (suma al arranque) | – | 133–236 ms (plazo 3 s) |
- MENOR 1/2: la apertura de caja suma ~70 ms y el arranque 0,13–0,24 s; aceptable (una vez por turno, no es caja de cobro); en el HDD del local puede ser más, acotado por el plazo.
- MENOR 3: recálculo de la hora dentro del pedido (H18 de PC-5), ya diferido con condición.
- Sin carreras: sin goroutines nuevas; `calcularVendidos` mantiene la regla «uno viejo no pisa uno nuevo»; `alAbrirTurno` se fija antes de servir.

## Mutaciones (a mano, orquestador)
4/4 muertas: sin `ConAlAbrirTurno` en `main.go` (falla la prueba de `cmd/server`, apertura), sin precalentado al arrancar (falla la de `cmd/server`, arranque), precalentar sin guardar en la caché (falla «turno 3 precalentado de nuevo»), `AbrirTurno` sin avisar (falla la de contabilidad).
