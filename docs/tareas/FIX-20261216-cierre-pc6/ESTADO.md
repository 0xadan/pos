# Estado — CIERRE-PC-6 (modo backend)

Fase actual: en curso — I4 e I1 corregidos; falta la corrección I3 de rendimiento; después, volver a medir, CIERRE-PC-6.md, delegado y tag
Motor: claude · Carril: c1

## Hecho (iteración 1, carril c1, 2026-12-16)
- Paso 2: las 10 tareas abiertas de PC-6 están `F7 — cerrada salvo [Frontend]` (T-PC6-18 además `[Persona]`); T-PC6-08 está en `fuera_de_backend`; T-PC6-07 fuera del alcance.
- Paso 3: `trazabilidad.py --etapa PC-6`: 35/35 cubiertos.
- Paso 4 (en `c088693`): `make lint` ✅ (svelte-check 924, 0/0). `make test` ✅ (5 min 52 s; Go 105 ok, 0 FAIL; Vitest 122/3669; kit 71; instalación ok). `make test-e2e` ✅ entera: 179 + 133 + 151 = 463, 0 fallas, 584 s.
- Paso 5: `AUDITORIA-PC-6.md`: 0 BLOQUEANTE, 2 IMPORTANTE, 8 MENOR. **H1 corregido e integrado** (`corregir/pc-6-1`, merge `388922c8`; `catservicio.CategoriaEn`; registro `FIX-20261216-h1-pc6`; make test ✅ y lint ✅; alcance + datos; Dueño delegado APROBADO). **H2 → MENOR** aceptado por el delegado (endurecer las 7 specs al entrar a `modo: frontend`, `ideas.md`).
- CI de `388922c8` en verde (`ci-verde.sh`, run 49809094976).
- `RENDIMIENTO-PC-6.md` (1 núcleo, base de 3 años; la máquina anda ~1,8x más lenta que en PC-5): 0 BLOQUEANTE, I1–I4 IMPORTANTE, M1–M6 MENOR. Decisión del delegado al final del archivo: corregir **I4 → I1 → I3**; I2 diferido con condición (`ideas.md`).

## Próximo paso (una corrección por iteración, flujo `corregir`, rama `corregir/pc-6-<n>` desde main)
1. ✅ **I4 hecho** (iteración 2, c1, claude): `corregir/pc-6-2`, registro `FIX-20261216-i4-pc6`, make test ✅ (Go 105, Vitest 3669), lint ✅, alcance + datos, Dueño delegado APROBADO. Era: reescribir la consulta de `UltimoZSinBackup` (`backups/adaptadores/sqlite/repositorio.go:328`) para elegir primero el último turno cerrado; prueba roja con muchos turnos cerrados sin fila en `backup` y mucha `log_auditoria`, tiempo acotado. Sin migración. Revisores: alcance, datos.
2. ✅ **I1 hecho** (iteración 3, c1, claude): `corregir/pc-6-3`, registro `FIX-20261216-i1-pc6`, make test ✅ (Go 105, Vitest 3669), lint ✅, alcance + rendimiento (73 → 20,6 ms), Dueño delegado CAMBIOS en el plan y APROBADO el cierre. «Más vendidos» al abrir el turno y al arrancar; el recálculo de la hora quedó MENOR en `ideas.md`. Era: «más vendidos» fuera del pedido de búsqueda (al abrir turno o al arrancar) + precalentar el índice tolerante. Revisores: alcance, rendimiento (y caja si cambia algo visible: no debería).
3. **I3** (`corregir/pc-6-4`): migración nueva con índice `log_auditoria(fecha_hora)` (número con `reservar.py numero migracion`), prueba de EXPLAIN. Revisores: alcance, datos.
4. Volver a medir I1/I3/I4 (`revisor-rendimiento`, solo esas filas) y actualizar `RENDIMIENTO-PC-6.md`.
5. `make test-e2e` entera si algo tocó la caja; `ci-verde.sh`; `CIERRE-PC-6.md` con «En corto» (I2 y los [Persona] para la validación final); Dueño delegado (cierre); tag `backend-pc-6`; `cola.py terminar CIERRE-PC-6`.
