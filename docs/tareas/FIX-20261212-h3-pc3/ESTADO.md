# Estado — Corrección H3 de PC-3 (`AUDITORIA-PC-3.md`, fila 3)

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | Ninguno. Mergeada a `main`. Sigue: H2 (`corregir/pc-3-4`) |
| Rama | `corregir/pc-3-3` |
| Commit base | `bc4c548` |
| Riesgo | alto (fiscal: RN-09), sin cambio de comportamiento |
| Requisitos | RN-09, CP-08, RN-23 (tope), ADR 0041, ADR 0047 |
| Tarea de origen | T-PC3-05 (RN-09 en la apertura), T-PC3-11 (tope en cobros recibidos) |

## Qué era
La regla RN-09 («monto igual o superior al tope exige receptor; tope 0 = nunca») está escrita en varios lugares sin un vector común:
1. `backend/internal/fiscal/dominio/receptor.go:16` `ExigeIdentificacion` (canónica; `contabilidad` la recibe inyectada en `main.go:380`).
2. `backend/internal/pos/servicio/validacion_fiscal.go:126` (apertura del cobro).
3. `backend/internal/pagos/dominio/facturacion_cobro.go:55` (`ElegibleRN23`).
4. `frontend/src/lib/cobro.ts:521` (`exigeReceptor`).
5. (no listado en la auditoría, mismo módulo que la canónica) `backend/internal/fiscal/dominio/cobro_recibido.go:88`.

## Plan (corto; triage del Dueño delegado: inyectar en `pos` y `pagos` + vector, sin cambiar comportamiento)
1. **Vector** `testdata/fiscal/rn09_tope.json`: casos `{monto, tope, exige}` con bordes tope−1, =, +1, tope 0 (monto 0 y grande), monto 0 con tope > 0. Lo leen:
   - Go: `fiscal/dominio` prueba `ExigeIdentificacion` contra el vector (`// RN-09`, `CP-08`).
   - Vitest: `cobro.test.ts` prueba `exigeReceptor` contra el mismo vector. El frontend conserva su copia (no puede importar Go), atada al vector.
2. **`pos`**: `ConTopeReceptor(tope func() dinero.Centavos, exige func(monto, tope dinero.Centavos) bool)`. `validacion_fiscal.go` usa la regla inyectada en lugar de `tope > 0 && monto >= tope`. `main.go` pasa `fiscaldominio.ExigeIdentificacion` (como en `contabilidad`). Se actualizan los 5 llamados (main + pruebas). Sin regla conectada (`nil`) → no hay tope conectado tampoco (se inyectan juntos).
3. **`pagos`**: `dominio.ReglaTope func(monto, tope dinero.Centavos) bool`; `ElegibleRN23(c, cfg, tope, exige, ahora)` usa la regla inyectada. `ConFacturacionCobros(pub, tope, exige)` la guarda y la pasa en los dos llamados de `cobros_recibidos.go`. `main.go` pasa `fiscaldominio.ExigeIdentificacion`. Con regla `nil` (sin facturación conectada) el tope es 0 por construcción y no se evalúa.
4. **`fiscal/dominio/cobro_recibido.go:88`**: usa `ExigeIdentificacion` (mismo módulo; el `nil` = ilegible sigue fallando cerrado).
5. **Pruebas que fallan antes** (reproducen la duplicación): en `pos/servicio` y `pagos/dominio`, una regla espía inyectada que dice «exige» por debajo del tope tiene que cambiar el resultado (hoy no compila / no se consulta). Las pruebas existentes de RN-09, CP-08 y RN-23 tienen que seguir verdes sin tocar sus valores esperados.
6. CHANGELOG («Corregido»/interno), fila 3 de `AUDITORIA-PC-3.md`.

### Cambios de la vuelta 1 (Dueño delegado: APROBADO con 3 condiciones; abogado del diablo: 5 hallazgos → CAMBIOS)
- **A1 (abogado 1):** dos copias más, en el mismo alcance: `pagos/servicio/facturacion_cobros.go:249` (`FacturarCobroAMano`) usa la regla inyectada (el `tope == nil` sigue fallando cerrado antes) y `frontend/src/lib/cobrosFacturacion.ts:135` (`sobreTope`) llama a `exigeReceptor` de `cobro.ts` (el `topeCentavos === null` sigue aparte).
- **A2 (delegado 1, abogado 2 y 4): regla `nil` = falla cerrado, nunca pánico.** En `pos`, `ConTopeReceptor` recibe las dos y, si la regla es `nil` con tope > 0 (por ejemplo, el congelado en la venta), se exige receptor. En `pagos`, `ElegibleRN23` con regla `nil` y tope > 0 da `MotivoTope`; con tope 0 no se evalúa. Si una prueba existente se rompe, se inyecta la regla en su armado; no se cambian valores esperados.
- **A3 (abogado 4):** `cobros_recibidos.go:626` sigue pasando tope 0 a propósito (el tope lo decide el worker); no se toca.
- **A4 (delegado 2, abogado 3):** `cmd/server/tope_receptor_arranque_test.go` se extiende: `ConTopeReceptor` con `fiscaldominio.ExigeIdentificacion` en `Args[1]`, y una prueba igual para `ConFacturacionCobros` (`main.go:328`).
- **A5 (abogado 5):** los `tope == 0` que no son la regla (`validacion_fiscal.go:138` receptor opcional con tope apagado, `contabilidad/servicio/clientes.go:258`) quedan intactos; una prueba fija que con tope 0 y regla espía «siempre exige» el receptor sigue siendo opcional y no se consulta la regla.
- **A6 (delegado 3):** las pruebas nuevas citan `RN-09` y `CP-08` (y `RN-23` en `pagos`); el vector incluye el caso literal de CP-08: 1.000.000.000 y 999.999.999 centavos contra tope 1.000.000.000.
- **Punto 4** (`fiscal/dominio/cobro_recibido.go:88`): incluido; se conserva el `c.TopeCentavos == nil ||` antes.

### Vuelta 2: APROBADO por el Dueño delegado, con 2 precisiones
- **P1:** A2 vale también para `FacturarCobroAMano`: con tope legible > 0 y regla `nil` devuelve `ErrCobroSobreTope`. Un único ayudante en `pagos/servicio` para la semántica del `nil`.
- **P2:** prueba con regla espía en `FacturarCobroAMano` (`RN-09`, `RN-23`) y Vitest de `accionesCobro` con bordes tope−1, = y +1 (`RN-09`, `CP-08`). Confirmar que importar `cobro.ts` desde `cobrosFacturacion.ts` no arma un import circular.
- Alcance cerrado en 7 lugares: una copia más se anota y se consulta.

Archivos de código: `pos/servicio/validacion_fiscal.go`, `pos/servicio/servicio.go`, `pagos/dominio/facturacion_cobro.go`, `pagos/servicio/{facturacion_cobros,cobros_recibidos,servicio}.go`, `fiscal/dominio/cobro_recibido.go`, `cmd/server/main.go`, `frontend/src/lib/cobrosFacturacion.ts`. Sin migraciones, sin cambios de API ni de pantalla.

## Pruebas (rojo → verde)
- Rojo: con las firmas viejas no compilan `pos/servicio`, `pos/adaptadores/http`, `pagos/...` (`too many arguments` en `ConTopeReceptor`, `ConFacturacionCobros`, `ElegibleRN23`) y fallan `TestMain_CablaTopeReceptor` y `TestMain_CablaReglaFacturacionCobros` (1 argumento / 2 argumentos). El vector Go y Vitest dan verde desde el principio: la regla ya era igual en todos lados; lo que se prueba es que quede atada.
- Nuevas: `pos/servicio/regla_rn09_test.go` (espía que exige/no exige, `nil` falla cerrado, tope 0 no consulta), `fiscal/dominio/rn09_vector_test.go`, `TestElegibleRN23_ReglaInyectada`, `TestFacturarAMano_ReglaRN09Inyectada`, `cmd/server/tope_receptor_arranque_test.go` (AST: `fiscaldominio.ExigeIdentificacion` en las dos llamadas), Vitest: vector en `cobro.test.ts` y bordes en `cobrosFacturacion.test.ts`. Ningún valor esperado existente cambió.

## Arreglo
- `pos`: `ConTopeReceptor(tope, exige)` + `exigeIdentificacion` (tope ≤ 0 = no; `nil` con tope > 0 = exige).
- `pagos`: `dominio.ReglaTope`, `dominio.SuperaTope` (misma semántica del `nil`, un solo ayudante, P1), `ElegibleRN23(…, exige, ahora)`, `ConFacturacionCobros(pub, tope, exige)`, `FacturarCobroAMano` con `SuperaTope`.
- `fiscal/dominio/cobro_recibido.go:88`: `nil || ExigeIdentificacion(...)`.
- `main.go`: las dos llamadas pasan `fiscaldominio.ExigeIdentificacion`.
- Frontend: `cobrosFacturacion.ts` usa `exigeReceptor` de `cobro.ts` (sin ciclo de imports).

## Verificación
- `make lint` exit 0 (go vet, staticcheck, eslint, svelte-check 0/0).
- `make test` exit 0: Go sin FAIL (81 paquetes ok), Vitest 67 archivos / 1992 pruebas.
- `make test-e2e SPEC="e2e/cobros-recibidos-facturacion.spec.ts e2e/caja-apertura.spec.ts e2e/cobro-cc-receptor.spec.ts"`: 17 passed. La suite entera se corre en el cierre de PC-3, después de H2.
- Tras los menores de ronda 1: `go vet` y `go test` de `pos/servicio`, `pos/adaptadores/http` y `pagos/...` en verde.

## Revisión (ronda 1)
- `revisor-fiscal`: 0 bloqueantes; 1 importante (CHANGELOG, fila de la auditoría y ESTADO sin hacer → hechos). Menores: import de `fiscaldominio` en el grupo de la biblioteca estándar en 5 pruebas → movido; falta `quieroNada` en el caso `nil` → agregado; el «tope ≤ 0» repetido en `SuperaTope` y `exigeIdentificacion` → desvío aceptado (A2/A5: no consultar la regla con tope 0).
- `revisor-pagos`: 0 bloqueantes, 0 importantes. Menores: con regla `nil` `completarMotivos` diría `MotivoTope` (consecuente con fallar cerrado; lo impide la prueba de arranque); el `tope == 0` de receptor opcional queda aparte (A5).
- `revisor-pruebas`: 0 bloqueantes, 0 importantes. 8 mutaciones, 7 detectadas; sobrevive una copia idéntica en `fiscal/dominio/cobro_recibido.go:88` (mismo valor; solo la detectaría una prueba de estructura, no necesaria). El borde «monto = tope» de `FacturarCobroAMano` con la regla real ya lo cubre `TestFacturarAManoRechazaTopeEIlegible`.
- `revisor-alcance`: 0 bloqueantes, 0 importantes; 7 lugares cubiertos, sin API, pantalla, migraciones ni maestro.

## Cierre
- Veredicto del Dueño delegado (cierre): **APROBADO**. Comprobó por su cuenta `TestMain_Cabla*`, `go test` de `pos/servicio`, `pagos/...` y `fiscal/dominio`, `go vet` y Vitest (149). Aceptó la mutación sobreviviente de `cobro_recibido.go:88` (copia de igual valor) y dejar la suite e2e entera para el cierre de PC-3.
- Mensaje de commit: `T-PC3-05: corrige RN-09 escrita en siete lugares (regla única inyectada y vector compartido)`.

## Bitácora
| Fecha | Agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-12 | autónomo | plan | Rama y plan corto; consulta al Dueño delegado + abogado del diablo. |
| 2026-12-12 | Dueño delegado | plan v1 | APROBADO con 3 condiciones; abogado del diablo 5 hallazgos → CAMBIOS (A1–A6). |
| 2026-12-12 | Dueño delegado | plan v2 | APROBADO con precisiones P1 y P2. |
| 2026-12-12 | autónomo | reproducir/arreglar | Rojo (compilación y arranque), arreglo, verde. |
| 2026-12-12 | revisores | revisar | fiscal, pagos, pruebas y alcance: 0 bloqueantes; 1 importante de documentación, hecho; menores aplicados o aceptados. |
| 2026-12-12 | Dueño delegado | cierre | APROBADO. Commit y merge `--no-ff` a `main`. |
