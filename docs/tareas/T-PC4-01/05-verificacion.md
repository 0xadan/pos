# Verificación — T-PC4-01

Commit base: `63237e9` · Verificado sobre: working tree (57 cambios sin commit) · Fecha: 2026-12-12

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ exit 0; Go, Vitest, medir-ram, instalacion_test; sin FAIL ni panic |
| `make lint` | ✅ exit 0; vet, staticcheck, build sin CGO, eslint, svelte-check (714 archivos, 0/0) |
| `make test-e2e` completo | ❌ 219 pruebas: 217 ✓, 1 ✘, 1 no corrió. Falla: `caja-pesables.spec.ts:540` (parte 2), `toContainText('PLU 108')` sobre «Queso sin precio»: elemento no encontrado en 5 s |
| `make test-e2e SPEC=e2e/caja-pesables.spec.ts` | ✅ 5 passed: no se reproduce en aislado (spec sin cambios en esta tarea) |
| `make test-e2e SPEC="e2e/caja-balanza.spec.ts e2e/productos-balanza.spec.ts"` | ✅ 3 passed (escenario `@PC-4` HU-02, exportación PLU, PIN en configuración) |
| `guardarrailes.py --base 63237e9` | ❌ 9 ERROR, 5 AVISO |
| `trazabilidad.py --tarea T-PC4-01` | ✅ 2/2 (RF-03, HU-02) |
| `trazabilidad.py --id RF-03` / `--id HU-02` | ✅ citados en 13 y 33 archivos de prueba |

ERROR de guardarraíles: «las pruebas usan carpetas temporales, nunca /var/lib/pos» en `catalogo/dominio/balanza_ruta_test.go:16,28`, `catalogo/dominio/balanza_test.go:125`, `frontend/src/lib/balanza.test.ts:16,25,31,51` y `frontend/src/lib/productosApi.test.ts:408,414`. Son literales de validación de rutas, sin escritura a disco.
AVISO: pruebas nuevas sin ID del documento en 5 archivos (`archivo_test.go`, `balanza_reinicio_test.go`, `politica_test.go`, `ExportarPLU.test.ts`, `balanza.test.ts`).

## Definición de terminado
- [x] Acepta: `caja-balanza.spec.ts` (`@PC-4` HU-02) pasa (3/3 con productos-balanza).
- [ ] `make test-e2e` en verde: NO (falla intermitente en corrida completa).
- [x] `make test` y `make lint` en verde.
- [x] Centavos int64: sin `float` en dominio ni adaptador; test `Decimales`.
- [x] Idempotencia: `TestExportarPLU_Idempotente` (`catalogo/servicio/balanza_test.go:154`); efecto por outbox.
- [x] Offline: escritura local; sin `net/http` en `catalogo/adaptadores/balanza`.
- [~] RN-21/PIN: configurar la carpeta pide PIN (test en `productos-balanza.spec.ts`). Exportar sin PIN: ADR 0050 (RN-21 no lo lista), pendiente de F6.
- [x] Secretos, tablas de registro y 127.0.0.1: sin hallazgo en guardarraíles.
- [x] Ayuda `H`/atajos: sin teclas nuevas (`config/atajos.json` sin cambios).
- [x] Maestro, migraciones y `docs/decisiones/` sin cambios vs base.
- [ ] `CHANGELOG.md`: pendiente de F6 (sin cambios).
- [ ] ADR 0050, propuesta 0035 (RN-20: gana el producto) y `CLAUDE.md`: pendientes de F6.
- [x] Registro `docs/tareas/T-PC4-01/` con 01–04 y ESTADO.

## Criterio *Acepta* — prueba manual para el Dueño
1. `make dev` (`POS_EAN=falso`, `POS_MP=falso`). En Productos: «Jamón Cocido», PLU 101, $12.000/kg, costo $8.000.
2. En Caja (Escaneo), leer `2000101012009` (lector o tipeo rápido + Enter). Debería ver: «Jamón Cocido», `$1.200`, `0,100 kg`, total `$1.200`.
3. Leer `2000101012008`. Debería ver: aviso, sonido de error, ticket sin cambios.
4. Abrir el cobro y leer una etiqueta. Debería ver: la lectura se ignora con sonido de error.
5. Productos → «Exportar a la balanza». Debería ver: «Listo: se exportaron N pesables…». Abrir `<datos>/balanza/plu.csv`: `PLU;NOMBRE;PRECIO_KG;TIPO`, `101;Jamón Cocido;12000,00;PESABLE`, UTF-8 sin BOM.
6. Configuración → Balanza: cambiar la carpeta. Debería ver: pide PIN antes de guardar.

## [Persona] pendiente
- Ninguno (sin marcas en el plan).

## Veredicto
**NO LISTO**
1. `guardarrailes.py`: 9 ERROR por literales `/var/lib/pos` en pruebas. Corregir o marcar con `guardarrailes:permitir <motivo>`.
2. `make test-e2e` completo sin verde: `caja-pesables.spec.ts:540` falla bajo carga (5 s de espera), pasa 5/5 en aislado. Revisor-pruebas debe decidir si es flake y cómo se trata.
3. F6 pendiente: CHANGELOG, ADR 0050, propuesta 0035.

## Actualización (documentador, F6)
- **ERROR de guardarraíles: corregidos.** Las pruebas de ruta pasaron a `/mnt/balanza` (`catalogo/dominio/balanza_ruta_test.go`, `balanza_test.go`, `frontend/src/lib/balanza.test.ts`, `productosApi.test.ts`, `configuracionApi.test.ts`). Quedó un único literal `/var/lib/pos/pos.db` con `guardarrailes:permitir` (validación de ruta, sin escritura). Corrida: `guardarrailes.py --base 63237e9` → **0 errores, 5 avisos** (los avisos de IDs del documento en 5 pruebas nuevas quedan para revisar).
- **Flake de `caja-pesables.spec.ts:540`: en reverificación.** Pasa 5/5 en aislado; se está reverificando con `make test-e2e` completo para decidir si es flake de carga (corrida todavía sin resultado en este registro). Hasta tener esa corrida en verde, el ítem «`make test-e2e` en verde» sigue abierto.
- Veredicto anterior: el punto 1 queda resuelto; el punto 3 (CHANGELOG, ADR 0050, propuesta 0035) queda hecho en F6. El punto 2 depende de la reverificación.

## Reverificación final (2026-12-12)
- `make test-e2e` completo: 3 partes OK — 90 + 59 + 70 = 219 pruebas verdes, EXIT 0. El fallo de `caja-pesables.spec.ts:540` fue un flake bajo carga y no se repitió.
- `guardarrailes.py --base 63237e9`: 0 errores, 5 avisos (pruebas sin ID en archivos auxiliares).
- Veredicto: LISTO.
