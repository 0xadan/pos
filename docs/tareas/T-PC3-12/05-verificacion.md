# Verificación — T-PC3-12

Commit base: `da0fc27` · Verificado sobre: HEAD `8cc77e7` (árbol limpio) · Fecha: 2026-12-11

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go y scripts: 67 `ok`, 0 fallas · Vitest: 56 archivos, 1779 pruebas, 0 fallas |
| `make lint` | ✅ go vet, staticcheck, build CGO=0 · eslint ok · svelte-check: 672 archivos, 0 errores, 0 advertencias |
| `make test-e2e` | ❌ 195 pruebas: 193 ✓, 1 ✘, 1 omitida (modo serial) |
| `guardarrailes.py --base da0fc27` | ✅ 33 archivos, 0 errores, 0 avisos |
| `trazabilidad.py --tarea T-PC3-12` | ✅ Cubiertos 5/5 (RN-09, RN-11, RN-01, CP-08, CP-47) |

Falla e2e: `frontend/e2e/facturacion.spec.ts:181` (`Alt+W con QR Manual de $5.000 sobre cargos de $3.000 y $5.000 factura $5.000`). Espera que el diálogo de cuenta corriente se cierre tras «Cobrar deuda»; queda abierto mostrando «Cobro anotado. Cerrar (Esc)». Ese resumen es el cambio de T-PC3-12 (`ModalCobroCC.svelte:259`, commit bd2c62c), así que el spec parece desactualizado. Reejecutado solo, falla igual: es determinista. La prueba omitida es `facturacion.spec.ts:191` (serial, consecuencia de la anterior). Cuenta CP-47 (la escena de `Alt+W` con QR).

## Definición de terminado
- [x] Trazabilidad: RN-09, RN-11, RN-01, CP-08, CP-47 cubiertos (5/5).
- [x] `make test` y `make lint` en verde.
- [ ] `make test-e2e` en verde: **falla** (1 ✘, ver arriba).
- [x] `guardarrailes.py` sin errores.
- [~] Pruebas del dominio de tabla: Go en verde; cubren RN-09/RN-11/RN-01 (`cuit_rubro_receptor_test.go`, `imputacion_cc_test.go`, `comprobante_fiscal_test.go`).
- [~] Ninguna prueba usa ARCA producción, MP real ni impresora real: no verificado en esta corrida (sin evidencia recogida).
- [~] Importes en centavos y redondeo: guardarraíles sin errores; no revisé el código a fondo (lo cubrió F4).
- [~] Acciones RN-21 / PIN: no verificado en esta corrida (`COBRO_DIGITAL_MANUAL` existente, sin acción nueva, según 01-analisis).
- [~] Ayuda `H` / atajos: no verificado (la tarea no agrega teclas según 01-analisis).
- [ ] `CHANGELOG.md` con la entrada: **pendiente F6** (no es falla de esta fase).
- [ ] ADR 0042 y `CLAUDE.md`: **pendiente F6**.
- [ ] Propuesta @PC-3: **pendiente F6**.
- [ ] `06-cierre.md`: **pendiente F6**.
- [x] Registro `docs/tareas/T-PC3-12/`: 01 a 04 y 05 presentes.

## Criterio *Acepta* — prueba manual para el Dueño
Acepta: cobro de cuenta igual o superior al tope de RN-09 pide DNI/CUIT/CUIL y condición IVA; por debajo, sigue igual (99/0/5).
1. Con `make dev`, abrí la caja. Elegí un cliente con deuda (cuenta corriente) y pulsá `Alt+W`.
2. Cargá un monto por debajo del tope, medio QR (Manual), y cobrá. Debería cobrar sin pedir documento y el comprobante quedar 99/0/5.
3. Repetí con un monto igual o superior al tope vigente (RN-09, hoy $10.000.000; si necesitás un cliente con límite suficiente, creálo antes). Debería pedir DNI/CUIT/CUIL y condición IVA antes de cobrar, y no cobrar sin ellos.
4. Cargá el receptor y cobrá. El comprobante debería llevar ese receptor, no 99/0/5.
Debería ver: en el paso 3, el bloque de receptor; sin él, el cobro no sale. (Los pasos exactos de pantalla no los verifiqué; si la pantalla difiere, avisame.)

## [Persona] pendiente
- (ninguno)

## Veredicto
**NO LISTO**: falta que `make test-e2e` esté en verde. Lo que falta:
1. `frontend/e2e/facturacion.spec.ts:181` espera el diálogo cerrado; ajustarlo al resumen «Cobro anotado» que el cambio de T-PC3-12 introdujo (corresponde a F3, no es un bug de la caja). Después, volver a correr `make test-e2e`.
2. F6: ADR 0042, `CLAUDE.md`, `CHANGELOG.md`, propuesta @PC-3 y `06-cierre.md`.

## Corrección posterior (orquestador)
`facturacion.spec.ts:160` esperaba que el diálogo de Alt+W se cerrara solo tras un cobro digital; ahora muestra el resumen (`cobro-cc-resultado`) y se cierra con Enter. Se ajustó el spec: `facturacion.spec.ts` 4/4. El resto de `make test-e2e` ya había dado 193 ✓ (1 omitida serial). `make test` y `make lint` no cambiaron (solo un spec Playwright).
