# Estado — CIERRE-PC-5 (modo backend)

Fase actual: cerrado — Dueño delegado APROBADO, tag `backend-pc-5`; falta el OK del Dueño real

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

## Hecho (iteración 7, carril c2)
- H15 en `corregir/pc-5-5`: la devolución sin NC se juzga por medio digital devuelto (`leerTramos` en `fiscal/adaptadores/sqlite/conciliacion.go`, `TramoDevolucion` y `SinNC` en el dominio, filtro por `CUITs()` en el servicio). Tramo facturado = lo devuelto supera lo cobrado del medio sin Factura C con CAE (propia o del cobro recibido vinculado); con NC = alguna `devolucion_nc` contra la factura de un pago del medio; CUIT = el menor de esas facturas (el pago negativo no identifica su origen). Prueba roja primero: 3 de 5 casos fallaban (CUIT A en vez de B, falso positivo con factura descartada, NC contra otra factura tapaba el QR). Contrato JSON sin cambios de campos; nota de semántica en FRONTEND-PENDIENTE y precisión en ADR 0056 #5. revisor-fiscal: 0 bloq/0 imp (menores tomados: facturado por monto, casos nuevos, ADR); revisor-pruebas: 3 mutaciones sobrevivían → se sumaron 3 pruebas (dos tramos, medio con un pago sin factura con borde 100000/100001, cobro recibido vinculado) y las 4 mutaciones (filtro, `dev > sinFactura` quitado y `>=`, rama cobro recibido) mueren. `make test` ✅ (Go 99 ok, Vitest 122/3669, kit 31 OK; 487 s), `make lint` ✅ (svelte-check 924, 0/0). Dueño delegado APROBADO (comprobó la prueba roja contra main y `go test ./internal/fiscal/...` en verde en la rama; observación menor para H19: `sinFactura` no descuenta devoluciones anteriores sin NC).

## Hecho (iteración 8, carril c2)
- H16 en `corregir/pc-5-6`: `leerNCSinCAE` trae las NC (tipo 13) nacidas en el mes (`created_at`) en `PendienteCAE` o `RechazadaARCA`, con su devolución (`devolucion_nc`); `Conciliar` las reporta como `rechazado` o `pendiente_vencido` (> 24 h) de su CUIT, pantalla `contingencia`, `Inconsistencia.NotaCredito` → JSON `nota_credito: true` (campo nuevo, omitido en las demás; nota en FRONTEND-PENDIENTE y precisión en ADR 0056 #5). Una devolución con NC trabada no suma `devolucion_sin_nc`. Prueba roja primero (3 casos fallaban). Pruebas: 5 casos de estado/tiempo (incluye 24 h justas), filtro por CUIT, mes siguiente, NC de cobro recibido, contrato HTTP. Mutaciones (`>=` 24 h; sacar `RechazadaARCA` de la consulta): mueren. revisor-fiscal: 0 bloq/0 imp, 4 menores (tomado: `Scan` sin chequear en la prueba; el resto a H19/menores: CSV sin columna de comprobante, consulta doble, «Vencido» de 5 días no distinguido). `make test` ✅ (Go 99 ok, Vitest 122/3669; 7 min 35 s), `make lint` ✅ (svelte-check 924, 0/0). Dueño delegado APROBADO (reprodujo el rojo contra e8b4e5e en una copia y corrió fiscal/servicio H15+H16, http, dominio y sqlite en verde).

## Hecho (iteración 9, carril c2)
- `make test-e2e` entera (565 s, load 1–6): 458 ✅, 2 ❌, 3 sin correr. (1) `facturacion-pendiente.spec.ts:118` falla siempre (2/2): `ventaRechazada` cobra por `page.request` antes de que el `POST /api/caja/ticket/escanear` que mandó la página llegue al ticket → 409 `ticket_vacio` → **H21 IMPORTANTE**, corregido en `corregir/pc-5-7` (espera la opción del producto en el listbox «Ticket»; spec sola 3/3 ✅). (2) `caja-cobro.spec.ts:810` (aserción en `:914`) intermitente (modal «Cobrar» no cerró en 5 s con 3 partes en paralelo; sola pasa) → **H22 MENOR**, sin tocar. `make lint` ✅ (svelte-check 924, 0/0). CHANGELOG «Corregido» (H21). Dueño delegado: CAMBIOS (la causa escrita decía WebSocket; es una carrera entre dos POST) → corregido el texto (442e606) → segunda vuelta: **APROBADO** (Dueño delegado: solo texto y prueba; la caja no tiene la carrera por `abrirModalCobro`, `cobroCaja.svelte.ts:107-120`; H22 queda MENOR).

## Hecho (iteración 10, carril c2, rama `cierre/PC-5-final` desde `334734d`)
- `make test` ✅ (7 min 07 s; Go 99 ok, Vitest 122/3669, instalación ok, kit 31 OK). `make lint` ✅ (svelte-check 924, 0/0). `make test-e2e` ✅ entera en una corrida: 179 + 133 + 151 = 463, 0 fallas (9 min 43 s; H22 no volvió).
- `revisor-rendimiento` (load 2–3, 1 núcleo, base de 3 años) → `RENDIMIENTO-PC-5.md`: 0 bloqueantes; H11 cumplido (11–15 ms); H17 medido (320 ms; 170 con índices); M2 primera búsqueda del turno 44–46 ms → R1 de PC-5 diferido con condición; R2 (índices conciliación) diferido con condición (`docs/ideas.md`).
- `CIERRE-PC-5.md` escrito; menores de PC-5 a `ideas.md` para la tarea «menores».

- Dueño delegado: **APROBADO** (trazabilidad 45/45, pruebas de H1/H14/H15/H16, guardarraíles 0 errores, maestro intacto). Observación: R1 con poco margen, medir en el local.

## Próximo paso
Ninguno en el cierre (tag `backend-pc-5` puesto, `cola.py terminar CIERRE-PC-5`).
Menores H4–H13, H17–H20 y H22 → tarea «menores» que suma el Dueño.

## Cierre completo con pantallas (2026-12-18, carril c1, motor claude)
- Rama `cierre/PC-5`. `make test` ✅ (Go 104 ok, Vitest 266/5996), `make lint` ✅ (svelte-check 1390, 0/0), e2e entera ✅ 854 (301+268+285), guardarraíles 0 errores.
- Auditoría con pantallas: H23 (importante), H24, H25 corregidos; H26–H32 a `docs/ideas.md`. Cajero simulado y rendimiento: sin bloqueantes. Detalle en `CIERRE-PC-5.md` (sección 2026-12-18).
- CI de GitHub no arranca por facturación → sin tag `etapa-pc-5` (orden del Dueño). Falta: veredicto del Dueño delegado, `carril.sh integrar cierre/PC-5`, `cola.py terminar CIERRE-PC-5`.
