# Verificación — T-PC1-02

Commit base: `11eb7ab` · Verificado sobre: working tree (HEAD = `11eb7ab`, cambios sin commit) · Fecha: 2026-11-29

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | OK, 0 fallas. Con `go test -count=1 -v ./...`: 371 líneas PASS (con subpruebas), sin FAIL ni SKIP. `dinero`: 15 pruebas de primer nivel, 125 con subpruebas y semillas; cobertura 96,4 % |
| `make lint` | OK (`go vet`, `staticcheck`, `gofmt`) |
| `make test-e2e` | no aplica aún: no hay frontend (llega en T-PC1-08) y la tarea no toca la caja |
| `guardarrailes.py --base 11eb7ab` | OK: 17 archivos, 0 errores, 0 avisos (corrido antes de crear este archivo) |
| `trazabilidad.py --tarea T-PC1-02` | OK: 3/3 (RN-06, RN-08, RF-40) |

No se repitió el fuzz largo en F5; `make test` corre sus semillas (la corrida de 15 s figura en `03-implementacion.md`).

## Definición de terminado

### Requisitos
- [x] Descripción y *Acepta*. Tipos en `dinero.go`; casos: `TestImporteLinea_RN06` ($12.000/kg × 250 g), `TestGramosPorImporte_RN06_CP40` (83 g), `TestMultiplicarDividir_RNF12` (−2,5 → −3), `TestProrratear_SumaExacta_Propiedad_RN08`, `TestRedondearEfectivo_RF40_CP43` ($4.950); formato en `testdata/dinero/formato.json`.
- [x] Escenarios de la etapa, solo la aritmética (HU-02 y HU-18 `@PC-1`). Panel, líneas de venta y cobro quedan para T-PC1-12 y T-PC1-16.
- [x] Cada RF/CP con prueba que cita su ID (`trazabilidad.py`). CP-40 y CP-43 quedan cubiertos **en parte**: la línea del ticket y la línea "Redondeo" no existen todavía. `TestPesablePorImporte_NoSeRecalcula_CP40` es documental: no impide que quien arme la línea recalcule; T-PC1-12 necesita su propia prueba.

### Pruebas
- [x] Pruebas de tabla del dominio: `backend/internal/shared/dinero/*_test.go`.
- N/A Adaptadores falsos: no toca sistemas externos.
- [x] `make test` en verde.
- [x] `make lint` en verde.
- N/A `make test-e2e`: sin frontend.
- [x] Sin ARCA, Mercado Pago ni impresora: el paquete es código puro; las pruebas solo leen archivos locales.

### Reglas
- [x] Centavos `int64`, redondeo en `shared/dinero`, efectivo hacia abajo: `TestSinFloat_RNF12`, `TestRedondearEfectivo_Propiedades_RF40`. La excepción del prorrateo (partes truncadas) la decidió el Dueño (`ESTADO.md`).
- N/A Idempotencia: sin operaciones externas.
- N/A Outbox: sin efectos posteriores.
- [x] Funciona sin internet: código puro.
- N/A Auditoría y PIN: sin acciones de RN-21.
- [x] Sin secretos: `guardarrailes.py` sin errores.
- N/A Tablas de registro: sin SQL.
- N/A `127.0.0.1`: no cambia el servidor (el diff de código existente es un comentario en `flags.go`).
- [x] `guardarrailes.py` sin errores.

### Documentación
- N/A Atajos y ayuda `H`: no hay teclas nuevas.
- [ ] `CHANGELOG.md`: pendiente, F6.
- [ ] ADR 0004 e índice: pendiente, F6. Debe recoger las decisiones de `ESTADO.md` y los hallazgos 3, 4 y 6 de `04-revision.md`. `CLAUDE.md` no necesita cambios por lo visto hasta acá.
- [x] Documento maestro sin cambios (`git diff` vacío). La propuesta del hallazgo 5 (RF-40, importe menor que el múltiplo) queda para F6 en `docs/propuestas/`.
- [ ] Registro completo: falta el cierre (F6). Están 01 a 05 y `ESTADO.md`.

## Criterio *Acepta* — prueba manual para el Dueño
No hay pantalla: se comprueba con las pruebas.

1. En una terminal: `cd /home/arod/Projects/pos/backend`
2. Ejecutar:
   `go test -count=1 -v -run 'ImporteLinea|GramosPorImporte|MultiplicarDividir|RedondearEfectivo_RF40|Prorratear' ./internal/shared/dinero`
3. Buscar en la salida, con `PASS`:
   - `$12.000/kg_×_250_g_=_$3.000`
   - `$1.000_a_$12.000/kg_→_83_g`
   - `−2,5_→_−3`
   - `$4.980_con_múltiplo_$50_→_$4.950,_−$30`
   - `TestProrratear_SumaExacta_Propiedad_RN08` (el prorrateo suma exacto)

Debería ver: ningún `FAIL` y `ok` en la última línea.

Para revisar cómo se ven los importes: abrir `testdata/dinero/formato.json` (columnas `impreso` y `pantalla`).

## [Persona] pendiente
- (ninguno)

## Veredicto
**LISTO PARA CERRAR**: el código y las pruebas cumplen el *Acepta*. Antes del commit, F6 tiene que completar `CHANGELOG.md`, ADR 0004 con su índice, la propuesta sobre RF-40 y el cierre del registro, y agregar al índice de git los archivos sin seguimiento (`04-revision.md`, este archivo).
