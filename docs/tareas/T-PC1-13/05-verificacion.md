# Verificación — T-PC1-13 Búsqueda y consultor

Commit base `40f7ed8` · 2026-12-04

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | Pasa: Go 619 pruebas (`-count=1`), Vitest 958/958, `medir-ram_test.sh` 9/9 |
| `make lint` | Pasa (vet, staticcheck también `-tags e2e`, gofmt, eslint, svelte-check 0/0) |
| `make test-e2e` | 66/66 |
| `guardarrailes.py --base 40f7ed8` | 48 archivos, 0 errores, 0 avisos |
| `trazabilidad.py --tarea T-PC1-13` | RF-30 cubierto (1/1); también hay pruebas para RF-01, RF-27, RF-34, RF-63, RN-15, RN-20, CP-25, RNF-01 |
| Benchmark RNF-01 (Ryzen 5 5500U) | nombre 2,5 ms; articulo texto 2,1; referencia "1" 7,9; "7" 0,4; articulo "779" 13,2 y "7" 14,3 (excepción aceptada por el Dueño) |

## Definición de terminado
- Acepta: e2e `búsqueda: Acepta A "yerba" + Enter…` y `consultor: Acepta V + código tecleado…` pasan.
- Gherkin `@PC-1` HU-01 "Letras en modo Búsqueda…" y CP-25 cumplidos.
- Centavos enteros (pack con `BigInt`); offline; sin outbox, idempotencia externa ni RN-21 (solo lectura); sin migraciones; sin cambios de red; documento maestro sin cambios.
- Ayuda `H`: `V` habilitada.
- CHANGELOG, ADR 0015 y cierre: F6.

## Prueba manual del criterio Acepta
1. `make dev-pin` (si falta) y `make dev`; abrir `http://127.0.0.1:5173/`, emparejar y abrir turno con `F`.
2. Si no hay yerbas: escanear/teclear `7793704000928` + `Enter`, "Crear producto ahora" ("Yerba Mate Playadito 1 kg", $4.500) y sacarla con `Supr`.
3. `A`, `yerba`: aparecen resultados. `Enter` agrega el resaltado y vuelve a ESCANEO. Repetir con `M`, `↓` + `Enter`, y con un clic.
4. `A`, `zzzz`, `Enter`: sonido de error y "No hay resultados".
5. Anotar total; `V`, `7793704000928` + `Enter`: nombre y precio. Escanear otro: cambia la ficha. `999999`: "No encontramos ese código.". `Esc`: total igual.
6. `H`: `V` figura habilitada.

## [Persona]
Ninguno en el plan. Seguimiento: volver a medir RNF-01 en la PC del local.

## Veredicto
Listo para cerrar. La prueba manual del Dueño no está hecha.
