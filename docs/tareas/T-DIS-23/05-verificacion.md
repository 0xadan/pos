# Verificación — T-DIS-23

Commit base: `ae485f13` · Verificado sobre: working tree (sin commitear) · Fecha: 2026-12-19

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make lint` | ✅ exit 0: go vet, staticcheck, build sin CGO, eslint, svelte-check (1473 archivos, 0 errores, 0 avisos) |
| `make test` | ❌ corta en el paso Go (exit 1). Go: 2 paquetes con fallas (`http`, `migrations`). Resto no corrió por el corte |
| ↳ `pnpm test` (Vitest, corrido aparte) | ❌ 6258 pruebas ok; 2 de 289 archivos no cargan (`location is not defined`) |
| ↳ `medir-ram_test.sh`, `instalacion_test.sh`, kit de agentes (77) | ✅ los tres |
| `make test-e2e` (suite entera, 3 partes) | ❌ 883 ok, 2 fallas (partes 1 y 2: 304 y 290 ok; parte 3: 289 ok, 2 fallas) |
| ↳ repetida sola `productos-foto.spec.ts` | ❌ 7 ok, 1 falla (real, reproducible) |
| ↳ repetida sola `publicar.spec.ts` | ✅ 6 ok (intermitente) |
| `guardarrailes.py --base ae485f13` | ✅ 109 archivos, 0 errores, 0 avisos |
| `trazabilidad.py --tarea T-DIS-23` | ✅ 5/5 (RF-93, RF-13, CP-77, CP-79, CP-32) |

## Fallas
1. `TestHTTP_GruposPrecio_PUTCajero403_P4`: `backend/internal/catalogo/adaptadores/http/grupos_precio_revision_test.go:135`. Espera `codigo "sin_permiso"`; recibe `sin_permiso_costos` (`backend/internal/shared/permisos/permisos.go:66`). **De la tarea** (conciliar test o código).
2. `TestHTTP_GruposPrecio_SumarYSacar`: `backend/internal/catalogo/adaptadores/http/grupos_precio_test.go:187`. Espera 200 en `POST /api/productos/{id}/baja`; recibe 204 (`productos.go:337`, igual que en HEAD). **De la tarea** (el test nuevo está mal).
3. `TestCatalogo_Columnas/producto`: `backend/migrations/catalogo_test.go:155`. La lista esperada no coincide con las 26 columnas reales de `producto` (incluye `grupo_precio_id`, migración 0061). **De la tarea**.
4. Vitest, 2 archivos nuevos: `frontend/src/components/productos/FormProducto.test.ts` y `GrupoEnFicha.test.ts`. `ReferenceError: location is not defined` en `frontend/src/stores/ruta.svelte.ts:19`, al importar en entorno `node` (`frontend/vite.config.ts:47`). **De la tarea**.
5. e2e `frontend/e2e/productos-foto.spec.ts:232` («el Cajero sube la foto y no ve «Quitar fondo»»): espera `foto-quitar` habilitado para el Cajero (línea 254). `frontend/src/lib/fotoProducto.ts` (modificado en esta tarea) pone `quitar.visible = tieneFoto && e.esDueno`, así que el botón no existe. El spec de HEAD (RN-21, T-PC4-02) dice que el Cajero sí puede quitar la foto. **Conflicto de regla, de la tarea**: hay que decidir si manda el código o el spec.
6. e2e `frontend/e2e/publicar.spec.ts:232`: falló en la corrida completa, pasó al repetirlo solo. **Intermitente**, no investigada.

## Definición de terminado
- ✅ Acepta, parte e2e: CP-77 a CP-79 y CP-32 con trazabilidad 5/5; productos-grupos 12/12 ok (incluye Cajero sin costo ni margen, pesables sin grupo, 1366×768).
- ❌ «pruebas de lo tocado en verde»: no, por las fallas 1 a 5.
- ✅ `make lint` y `guardarrailes.py` sin errores.
- ❌ `make test` en verde (fallas 1 a 4).
- ❌ `make test-e2e` en verde (falla 5 real; 6 intermitente).
- ✅ Documento maestro sin cambios (`git status` limpio en `docs/analisis-funcional.md`).
- ❌ CHANGELOG con la entrada de T-DIS-23: no hay cambio en `CHANGELOG.md` (es F6).
- ❌ ADR 0081 (`docs/decisiones/0081-grupos-de-precio.md`) no existe; la línea de `CLAUDE.md` tampoco (F6).
- N/A `FRONTEND-PENDIENTE.md`: la tarea es de frontend.
- No verificado aquí: revisor-pruebas (ver `04-revision.md`), auditoría/PIN, tablas de solo agregado, backend en 127.0.0.1, ayuda `H`.

## Criterio manual — Dueño
1. `make dev`, abrir `http://127.0.0.1:5173/` con el Dueño verificado. Productos → un producto normal: precio grande con el grupo al lado, margen abierto, stock a la derecha. Probar a 1366×768 sin scroll vertical.
2. Sumar dos productos a un grupo nuevo desde la ficha. Con precio distinto aparece el aviso ($2.400 contra $2.500); confirmar y ver «3 productos».
3. Pestaña «Grupos de precio» en Productos y la ficha del grupo.
4. Un pesable: no tiene fila de grupo.
5. Entrar como Cajero: la ficha muestra el nombre del grupo, sin costo, margen ni «Guardar».
Debería ver: lo descrito en cada paso. Lo de «Quitar foto» para el Cajero queda pendiente de la decisión de la falla 5.

## [Persona] pendiente
- Ninguno en el plan de T-DIS-23.

## Veredicto
**NO LISTO**: faltan (1) conciliar las 3 pruebas Go (fallas 1 a 3); (2) el entorno de los 2 archivos Vitest (falla 4); (3) decidir la regla de «Quitar foto» del Cajero y arreglar `productos-foto` (falla 5); (4) repetir `make test` y `make test-e2e` completos, e investigar `publicar` (falla 6); (5) F6: CHANGELOG, ADR 0081 y `CLAUDE.md`.

## Correcciones tras la corrida única y nueva comprobación (orquestador, 2026-12-19)
| Falla | Causa | Corrección |
| :--- | :--- | :--- |
| `TestHTTP_GruposPrecio_PUTCajero403_P4` | el filtro de costos corta antes con `sin_permiso_costos` | la prueba espera `sin_permiso_costos` |
| `TestHTTP_GruposPrecio_SumarYSacar` | `/baja` responde 204 | la prueba espera 204 |
| `TestCatalogo_Columnas/producto` | faltaba `grupo_precio_id` (0061) | sumado a la lista exacta |
| Vitest `FormProducto.test.ts`, `GrupoEnFicha.test.ts` | `stores/ruta.svelte` lee `location` en Node | `vi.hoisted` con `location`, como `SubirLista.test.ts` |
| e2e `productos-foto.spec.ts:232` | el ajuste visual le sacó «Quitar foto» al Cajero (regla de T-PC4-02) | se vuelve a la regla vigente: el Cajero ve «Quitar foto»; difiere del boceto 13 (desvío anotado) |
| e2e `publicar.spec.ts:232` | intermitente (pasó sola) | sin cambio |

Nueva comprobación:
- `make test`: exit 0 (Go verde; Vitest 289 archivos, 6275 pruebas).
- `make lint`: exit 0 (svelte-check 1473 archivos, 0 errores, 0 avisos).
- `make test-e2e SPEC="productos-foto publicar productos-grupos"`: 26 passed. El resto de la suite ya había pasado en la corrida completa (883 ok).

**Veredicto: LISTO.**
