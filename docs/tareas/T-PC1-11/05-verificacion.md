# Verificación — T-PC1-11 Caja II: modos de teclado y lector

> Producido por `verificador` (solo lectura) y guardado por el orquestador.

Commit base: `0c383270024d0f5be5f50471557b613fa999e982` · working tree sin commit · 2026-12-03

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | OK. Go 2635 PASS (con subpruebas), 0 FAIL, 0 SKIP; Vitest 848/848 (21 archivos); `medir-ram_test.sh` ok |
| `make lint` | OK. go vet, staticcheck, build sin CGO, gofmt, eslint; svelte-check 515 archivos, 0 errores |
| `make test-e2e` | OK. Playwright 41/41 (`caja-modos` 17, `caja-apertura` 10, `caja-ticket` 4, otras 10) |
| `guardarrailes.py --base 0c38327…` | OK. 51 archivos, 0 errores, 0 avisos |
| `trazabilidad.py --tarea T-PC1-11` | OK. 5/5: RN-15, RF-27, CP-25, CP-37, CP-38 |

## Definición de terminado
- [x] *Acepta*: CP-25 (`caja.test.ts`; e2e `caja-modos.spec.ts:171`), CP-37 (`modos.test.ts`; e2e `:225`, `:258`), CP-38 (`modos.test.ts`; e2e `:286`). Parciales aprobados: CP-25 sin resultados (T-PC1-13); CP-37 con genérico, fondo fijo y tipo `cobro` en Vitest (E2E con cobro real en T-PC1-16).
- [x] Escenarios @PC-1 de HU-01 en la parte de esta tarea.
- [x] Pruebas de tabla, `make test`, `make lint`, `make test-e2e`; sin ARCA, MP ni impresora real.
- [x] Dinero, idempotencia, outbox, RN-21, tablas: sin cambios que los afecten. Offline en verde. Sin secretos. Backend en `127.0.0.1`; ruta nueva con sesión y origen probados.
- [x] `config/atajos.json` y ayuda `H`. Documento maestro sin cambios.
- [ ] CHANGELOG, ADR 0013, propuesta de RN-15, `06-cierre.md` (F6); tilde y commit (F7).

## Criterio *Acepta* — prueba manual para el Dueño
1. `make dev-pin`, después `make dev`; abrir `http://127.0.0.1:5173/` y emparejar con el PIN. Sin lector USB: `sleep 4; wtype -d 5 7790895000997 -k Return` y pasar el foco al navegador (comando no probado).
2. Sin turno, escanear: error y "Abrí la caja con F antes de escanear."
3. `F`, `20000`, `Enter`: turno abierto, indicador ESCANEO.
4. CP-38: `999999` + `Enter`, "Crear producto ahora", escribir algo en Nombre y escanear: Código toma lo leído, Nombre intacto, no confirma, ticket igual. Completar precio y `Enter`.
5. CP-01: `3*`, escanear, `02` + `Enter` + importe + `Enter`, escanear de nuevo: una línea x4 y Pan.
6. CP-25: `M`, escribir `Rexona`: queda en Buscar, ningún comando. Escanear: suma y la búsqueda sigue. `Esc`. Repetir con `A` y `B`.
7. CP-37: `02` + `Enter` y escanear: error, "Cerrá esta ventana antes de escanear.", importe vacío, total igual.
8. `H`: ayuda completa; escanear con ella abierta se ignora; cerrar con `H` o `Esc`.
9. `V`: "Todavía no está disponible."; `Esc`.

Opcional: pasos 4 a 7 con el lector real en Mint con Tauri.

## [Persona] pendiente
Ninguno.

## Veredicto
Parte técnica en verde. Falta documentación (F6) y la Parada 2.
