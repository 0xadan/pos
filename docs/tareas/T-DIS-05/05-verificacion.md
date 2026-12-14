# Verificación — T-DIS-05 Fidelidad al lienzo: caja y cobro

Commit base: `709935c` · Verificado sobre: `ad7d0c2` + árbol de trabajo (CHANGELOG, `06-cierre.md` y propuesta 0037 de otro agente, no contados) · Fecha: 2026-12-14

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ exit 0. Vitest 3254/3254 en 97 archivos; Go ok en todos los paquetes; medir-ram y instalación ok |
| `make lint` | ✅ exit 0. go vet, staticcheck (con y sin tag e2e), build sin CGO, eslint, svelte-check 826 archivos, 0 errores, 0 avisos |
| `make test-e2e` (3 partes) | ✅ exit 0. Parte 1: 136 ok · Parte 2: 139 ok · Parte 3: 123 ok = **398 pasaron, 0 fallas**. Sin reintentos. Parte 3 tardó 11,8 min (la guía dice ~6) |
| Tamaño build (gzip -9) | JS `index-BfFl6R6q.js`: **210.380 B** vs 201.460 → **+4,43 %** (tope +5 %: ✅). CSS `index-CH789oUV.css`: **10.290 B** vs 9.314 → +10,5 % (sin tope fijado; se informa) |
| `guardarrailes.py --base 709935c` | ✅ 0 errores · **4 avisos** (pruebas sin IDs, ver abajo) |
| `trazabilidad.py --tarea T-DIS-05` | ✅ exit 0 · «Cubiertos 0/0»: la tarea no declara RF/CP propios |

## Pruebas sin ID del documento (avisos del guardarraíl)
| Archivo | Qué corresponde (según `docs/analisis-funcional.md`) |
| :--- | :--- |
| `backend/internal/pos/dominio/sumar_item_test.go` | **RF-60** (agrupar escaneos en una línea con cantidad) + **HU-01** (venta rápida por escaneo) + **CP-01**. El «+» es agregar una unidad a una línea agrupable, igual que escanear de nuevo. Hoy cita solo «T-DIS-05 1.2» |
| `backend/internal/pos/servicio/sumar_item_test.go` | Mismo caso: **RF-60 / HU-01 / CP-01** |
| `frontend/src/lib/tecladoNumerico.test.ts` | **RF-67** (billetes rápidos y «Recibido», «Retroceso» borra el importe) y **RF-06** (efectivo con vuelto) |
| `frontend/diseno/capturas.spec.ts` | Herramienta de capturas para el rediseño (`make capturas-diseno`), no prueba un requisito. Sin RF propio; ADR 0028 es la base. Propuesta: aviso aceptado con motivo, o que el Dueño elija un ID |

## Definición de terminado (`.agents/checklists/terminado.md`)
**Requisitos**
- [ ] Descripción y *Acepta*: sin *Acepta* escrito en `02-plan.md`. Decisiones 1–13: ✅ en 11 y 12 (comparación lado a lado, bitácora F3/F4). **❌ decisión 13**: dice «cambia `config/atajos.json`», y el log no muestra ningún cambio a ese archivo. Los medios Alt+1…5 están fijos en código (`frontend/src/teclado/mapa.ts`, `FILAS_MEDIO_COBRO`), fuera del mapa configurable (RF-27 / CLAUDE.md)
- [ ] Gherkin de la etapa: N/A (etapa Rediseño, sin escenarios nuevos)
- [ ] Cada RF/CP con prueba que cita su ID: N/A en `trazabilidad` (0/0), pero **❌ 4 pruebas sin ID** (tabla de arriba)

**Pruebas**
- [x] Dominio de tabla: `sumar_item_test.go` (`TestItemSumable_Tabla`)
- [x] Sistema externo con falso: N/A (no toca ARCA, MP, impresora ni Drive)
- [x] Riesgo alto (`revisor-pruebas`): N/A, no es dinero ni fiscal; el bitácora F4 registra revisores con 0 bloqueantes
- [x] `make test` verde (ver tabla)
- [x] `make lint` verde (ver tabla)
- [x] `make test-e2e` verde: 398 pasaron, 0 fallas (ver tabla)
- [x] Sin ARCA producción, MP real ni impresora real: `POS_EAN/POS_MP/POS_DRIVE=falso` en e2e

**Reglas**
- [x] Centavos int64: N/A para cambios de UI; `/sumar` usa `dinero.ImporteLinea` (`dominio/ticket.go`)
- [x] Idempotencia / outbox: N/A (sin operación externa)
- [x] Sin internet: N/A (`/sumar` es local; «Sin internet» queda para otra tarea, decisión 4)
- [x] RN-21 / auditoría: `SumarItem` no audita (decidido en 02-plan, igual que escanear); verificado: 0 llamadas a auditoría
- [x] Solo agregado, secretos, backend en `127.0.0.1`: sin cambios en esas áreas (diff vacío fuera de `frontend/` y `ticket.go`)
- [x] `guardarrailes.py`: 0 errores (4 avisos, arriba)

**Documentación**
- [ ] Atajos y ayuda `H`: ayuda ✅ (`FILAS_MEDIO_COBRO` en `teclado/mapa.ts`); `config/atajos.json` ❌ (decisión 13)
- [ ] `CHANGELOG.md`: en curso por otro agente (no contado)
- [x] ADR: no hubo decisión técnica nueva (decisiones 1–13 viven en `ESTADO.md`)
- [x] Documento maestro sin cambios: `git diff 709935c..HEAD -- docs/analisis-funcional.md` vacío
- [ ] Registro completo: `06-cierre.md` en curso (no contado). `ESTADO.md` dice «F3 tanda 4», desactualizado (la bitácora ya va en F4)

## Criterio *Acepta* — prueba manual para el Dueño
1. `make dev`, abrir la caja. Escanear «Coca-Cola 2.25L» dos veces. Debería ver una sola línea con «2×», el ticket de arriba hacia abajo y la última línea en amarillo.
2. Tocar esa línea. Debería aparecer ✕ y «+». Tocar «+»: la línea pasa a 3× sin escanear.
3. Seleccionar un pesable: no debería aparecer «+». Seleccionar un genérico de importe libre: tampoco.
4. Cobrar con efectivo, luego con ↑/↓ y con Alt+1…Alt+5: debería cambiar de medio. Con «Recibido» vacío, tipear dígitos escribe el monto; con «Recibido» con valor, los dígitos siguen escribiendo el importe recibido.
5. Abrir `H`: debería ver las filas de medios (Alt+1…5, ↑ ↓, 0…9).

## [Persona] pendiente
- Ninguno registrado en el plan. Pendiente de decisión del Dueño (bitácora tanda 2): pesables grandes (30 px) o como el lienzo.

## Veredicto
**NO LISTO**: (1) decisión 13 sin cambio en `config/atajos.json` (o aprobar el desvío por escrito); (2) citar RF-60/HU-01/CP-01 en los dos `sumar_item_test.go`, RF-67/RF-06 en `tecladoNumerico.test.ts`, y decidir el aviso de `capturas.spec.ts`; (3) actualizar `ESTADO.md`; (4) cerrar CHANGELOG y `06-cierre.md` (otro agente).
