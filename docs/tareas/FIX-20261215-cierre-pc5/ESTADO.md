# Estado — CIERRE-PC-5 (modo backend)

Fase actual: auditoría integrada; H1 corregido (iteración 3); faltan H2, H14 y H3 (IMPORTANTE, uno por iteración), e2e entera, rendimiento, CIERRE-PC-5.md y tag

## Hecho (iteración 1, carril c2, 2026-12-15)
- Paso 2: las 12 tareas de PC-5 están `F7 — cerrada salvo [Frontend]` (T-PC5-09 tildada por error, ver H2).
- Paso 3: `trazabilidad.py --etapa PC-5`: 45/45 RF/RN cubiertos por pruebas de Go.
- Paso 4: `make lint` ✅ (vet, staticcheck, eslint, svelte-check 924 archivos, 0 errores, 0 avisos).
  `make test` ❌ solo por `TestBusquedaTolerante_4000Productos_RNF01` (72 ms con load 14; sola pasa 3/3) → H14; por cortar en Go, Vitest no corrió. El auditor corrió `go test ./... -count=1` en verde (8 min 03 s).
  `make test-e2e`: parte 1 con 168 ✅ y 1 ❌ (`caja-busqueda.spec.ts:503`, el consultor recibió «teclado» en vez de «lector»: ráfaga lenta con load 14); se cortó por timeout de 590 s antes de las partes 2 y 3. Repetir con la máquina menos cargada.
- Paso 5: `docs/tareas/AUDITORIA-PC-5.md`: 0 BLOQUEANTE, 4 IMPORTANTE (H1, H2, H3, H14), 10 MENOR.

## Hecho (iteración 3, carril c2)
- H1 en `corregir/pc-5-1`: las 3 rutas de conciliación y exportación pasaron a `Vedadas`; prueba `shared/permisos/conciliacion_test.go` (falló primero con 200 para el Cajero, ahora 403 `sin_permiso` y el Dueño 200). revisor-seguridad sin hallazgos; Dueño delegado APROBADO (corrió la prueba contra el `rutas.go` viejo: falla). `make test` ✅ (Vitest 3669), `make lint` ✅. CHANGELOG «Corregido».

## Próximo paso (orden)
2. H2 en `corregir/pc-5-2`: destildar T-PC5-09 en el plan y sumar la nota «(cerrada salvo [Frontend]: …)» a 01, 04, 09, 10 y 12.
3. H14 en `corregir/pc-5-3`: sacar el umbral de 50 ms de `make test` (benchmark con 4.000 productos o `POS_MEDIR=1`; une con H11).
4. H3: `/pos:revisar` de T-PC5-08 (dinero, datos, fiscal, seguridad) y T-PC5-11 (datos, pruebas, rendimiento); lo que salga IMPORTANTE se corrige igual.
5. `make test` y `make test-e2e` enteros en verde; `revisor-rendimiento` sin carga → `RENDIMIENTO-PC-5.md`.
6. `CIERRE-PC-5.md` (modelo: `CIERRE-PC-4.md`; criterio de la sección 9: oferta en < 5 min, ≥ 50% con costo real y rentabilidad neta con comisiones → validación final), Dueño delegado, tag `backend-pc-5`, `cola.py terminar CIERRE-PC-5`.
Menores H4–H13 → tarea «menores» que suma el Dueño.
