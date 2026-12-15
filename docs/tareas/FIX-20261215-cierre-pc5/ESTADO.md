# Estado — CIERRE-PC-5 (modo backend)

Fase actual: auditoría integrada; H1, H2, H14 corregidos y H3 hecho (iteraciones 3 a 6); faltan H15 y H16 (IMPORTANTES nuevos de la revisión H3), e2e entera, rendimiento, CIERRE-PC-5.md y tag

## Hecho (iteración 1, carril c2, 2026-12-15)
- Paso 2: las 12 tareas de PC-5 están `F7 — cerrada salvo [Frontend]` (T-PC5-09 tildada por error, ver H2).
- Paso 3: `trazabilidad.py --etapa PC-5`: 45/45 RF/RN cubiertos por pruebas de Go.
- Paso 4: `make lint` ✅ (vet, staticcheck, eslint, svelte-check 924 archivos, 0 errores, 0 avisos).
  `make test` ❌ solo por `TestBusquedaTolerante_4000Productos_RNF01` (72 ms con load 14; sola pasa 3/3) → H14; por cortar en Go, Vitest no corrió. El auditor corrió `go test ./... -count=1` en verde (8 min 03 s).
  `make test-e2e`: parte 1 con 168 ✅ y 1 ❌ (`caja-busqueda.spec.ts:503`, el consultor recibió «teclado» en vez de «lector»: ráfaga lenta con load 14); se cortó por timeout de 590 s antes de las partes 2 y 3. Repetir con la máquina menos cargada.
- Paso 5: `docs/tareas/AUDITORIA-PC-5.md`: 0 BLOQUEANTE, 4 IMPORTANTE (H1, H2, H3, H14), 10 MENOR.

## Hecho (iteración 3, carril c2)
- H1 en `corregir/pc-5-1`: las 3 rutas de conciliación y exportación pasaron a `Vedadas`; prueba `shared/permisos/conciliacion_test.go` (falló primero con 200 para el Cajero, ahora 403 `sin_permiso` y el Dueño 200). revisor-seguridad sin hallazgos; Dueño delegado APROBADO (corrió la prueba contra el `rutas.go` viejo: falla). `make test` ✅ (Vitest 3669), `make lint` ✅. CHANGELOG «Corregido».

## Hecho (iteración 4, carril c2)
- H2 en `corregir/pc-5-2`: T-PC5-09 destildada; nota «(cerrada salvo [Frontend]: …)» en 01, 04, 09, 10 y 12 (fiel a FRONTEND-PENDIENTE). `cola.py` (`lista` en `decidir`): una tarea tildada con `cerrada salvo [Frontend]` sigue ofreciendo su pantalla fuera del modo backend; prueba `test_tildada_por_error_con_pantalla_pendiente_se_ofrece_igual` (falla con el `cola.py` de main, 27/27 OK con el arreglo). `make test` ✅ (Go en verde, Vitest 3669, kit 27 OK; 8 min 42 s). Dueño delegado APROBADO. Menor sugerido para la tarea de menores: que `guardarrailes.py` avise de `[x]` con `cerrada salvo [Frontend]`.

## Hecho (iteración 5, carril c2)
- H14 en `corregir/pc-5-3`: `TestBusquedaTolerante_4000Productos_RNF01` ya no mide el reloj; afirma que «yerva playadito 1 kg» trae «Yerba Playadito 1 kg» primero entre 4.001 productos (mutación: con `Tolerante: false` falla con `[]`). Nuevo `BenchmarkBusquedaTolerante_RNF01` (4.000 productos, 5.000 códigos, config de fábrica): 20,3 / 18,9 / 25,8 ms por búsqueda (Ryzen 5 5500U, load 3–6) → insumo para `RENDIMIENTO-PC-5.md` (cubre la parte de benchmark de H11). `make lint` ✅ (svelte-check 924, 0/0). `make test` ✅ en 9 min 06 s (Go 99 paquetes ok, Vitest 122 archivos / 3669, kit 31 OK, instalación ok). CHANGELOG «Corregido». Dueño delegado APROBADO (repitió la prueba, la mutación y el benchmark: 19,4 / 18,2 / 25,2 ms). Revisores: ninguno aparte (solo cambia una prueba; mutación a mano).

## Hecho (iteración 6, carril c2)
- H3 en `corregir/pc-5-4`: revisión tardía de T-PC5-08 y T-PC5-11 con `revisor-dinero`, `-fiscal`, `-seguridad`, `-datos` y `-pruebas` (8 mutaciones, 1 sobrevivió). Resultado en `AUDITORIA-PC-5.md` → «Revisión H3»: 0 BLOQUEANTE, **2 IMPORTANTE nuevos (H15 devoluciones juzgadas por venta y no por pago; H16 NC trabada invisible)**, 4 MENOR (H17 índices a medir, H18 caché de más vendidos, H19 varios de conciliación, H20 borde de 24 h). El carril verificó H15 y H16 leyendo el código. Solo documentos: sin `make test` (no hay código cambiado).

## Próximo paso (orden)
4. H15 en `corregir/pc-5-5` (flujo `corregir`: prueba que falla primero con venta mixta de dos CUIT y devolución de un solo pago; revisor-fiscal y revisor-pruebas; Dueño delegado).
4b. H16 en `corregir/pc-5-6` (NC `RechazadaARCA` o `PendienteCAE` > 24 h → inconsistencia de su CUIT).
5. `make test` y `make test-e2e` enteros en verde; `revisor-rendimiento` sin carga → `RENDIMIENTO-PC-5.md` (incluye T-PC5-11 y medir H17 con historia de varios años).
6. `CIERRE-PC-5.md` (modelo: `CIERRE-PC-4.md`; criterio de la sección 9: oferta en < 5 min, ≥ 50% con costo real y rentabilidad neta con comisiones → validación final), Dueño delegado, tag `backend-pc-5`, `cola.py terminar CIERRE-PC-5`.
Menores H4–H13 y H17–H20 → tarea «menores» que suma el Dueño.
