# Verificación — T-DIS-04

Commit base: `5fb1422` · Verificado sobre: HEAD `6af740f` (working tree limpio salvo `scripts/agentes/pc4-completa.sh`, no tarea) · Fecha: 2026-12-14

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ EXIT 0 · Vitest 3447/3447 (111 archivos) · Go todo `ok` · medir-ram y instalación ok |
| `make lint` | ✅ EXIT 0 · go vet, staticcheck, eslint, svelte-check 867 archivos, 0 errores, 0 avisos |
| `make test-e2e` (3 partes) | ✅ 421 pasaron, 0 fallas (178 + 106 + 137); sin reintentos; «Precio» pasó en la corrida completa |
| Tamaño build JS gzip | ❌ 225.495 B vs base 210.380 B = **+7,2 %** (tope +5 %; la integración midió +6,7 %) |
| Tamaño build CSS gzip | 11.748 B vs base 10.290 B = +14,2 % (sin tope definido) |
| `guardarrailes.py --base 5fb1422` | ✅ 192 archivos · 0 errores · 1 aviso (`frontend/src/lib/iniciales.test.ts` sin IDs) |
| `trazabilidad.py --tarea T-DIS-04` | ✅ 0/0: la tarea no declara RF/CP propios (ver abajo) |

## Definición de terminado
- [x] Descripción y *Acepta*: `make test-e2e` en verde (421) y `make test` en verde. Capturas antes/después y controles ≥ 44 px: **no verificado en esta corrida** (no lo pedí ni lo medí).
- [x] Gherkin de la etapa: N/A (etapa Rediseño, sin escenarios `@PC-x`).
- [x] Cada RF/CP cubierto: N/A por trazabilidad. Pruebas nuevas citan IDs (`modales-diseno-b.spec.ts`: RF-20, RF-27, RF-39, RF-69, RN-21, RN-22; `modales-diseno-d.spec.ts`: RF-30, RF-33, RF-38, RF-47, RN-15, RN-21, CP-41).
- [x] Pruebas de dominio y adaptadores: N/A, no toca dominio ni sistemas externos (solo frontend y textos).
- [x] `make test` y `make lint` en verde; `make test-e2e` en verde.
- [x] Ninguna prueba usa ARCA, MP ni impresora real (e2e con adaptadores falsos).
- [x] Importes en centavos: sin cambios de cálculo (la regla de montos no cambió según CHANGELOG).
- [x] Auditoría y PIN RN-21: `G` abre la ventanita del PIN (`modales-diseno-b.spec.ts`, «RF-39, RN-21»); devolución y anulación con PIN (`modales-diseno-d.spec.ts`, «RF-38 RN-21»). Auditoría: `hardware/servicio/auditoria.go` y `pos/servicio/cajon.go` sin cambios; `pos/servicio/devolucion.go` y `servicio.go` sí cambiaron (40 archivos de backend en la tarea, API chicas): revisión de esos cambios **no hecha** por mí.
- [x] `CHANGELOG.md` con la entrada de T-DIS-04 (tanda 0, revisión y cambios de la integración).
- [x] Ayuda `H`: `frontend/src/lib/ayudaColumnas.ts` y specs de ayuda; `config/atajos.json` sin cambios.
- [x] Documento maestro sin cambios: `git diff 5fb1422 HEAD -- docs/analisis-funcional.md` vacío.
- [~] Registro `docs/tareas/T-DIS-04/`: presente (ESTADO, 01–03, 06-cierre en escritura por otro agente).

## Criterio *Acepta* — prueba manual para el Dueño
1. `make dev`, abrir `http://127.0.0.1:5173/` y en la caja tocar `G`: debe abrir la ventanita «PIN del Dueño» con teclado; ingresar PIN incorrecto y ver el aviso.
2. Abrir el cobro de un pesable y el ajuste (`E`/`D`): comparar con el lienzo `docs/diseno` (teclado en pantalla y pestañas Recargo/Descuento).
3. Cierre Z y declaración por billete: ver billetes de $5.000, $200 y $100 y el botón «Solo imprimir (cierre X)».
Debería ver: cada modal con la forma del lienzo, teclado en pantalla operable con mouse y sin cambios en montos ni PIN.

## [Persona] pendiente
- Ninguno en la tarea.

## Veredicto
**NO LISTO**: (1) el JS gzip supera el tope de +5 % (+7,2 %); el Dueño tiene que decidir si acepta ese tope o si se recorta; (2) capturas antes/después y controles ≥ 44 px sin verificar en esta corrida.
