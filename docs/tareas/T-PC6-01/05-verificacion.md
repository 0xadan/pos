# Verificación — T-PC6-01

Commit base: `605c659` · Verificado sobre: `50b32f3` (árbol limpio) · Fecha: 2026-12-16
Nota: `605c659..HEAD` incluye merges de T-PC6-02, 10, 14 y 15 ya integrados en la rama.

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ exit 0. Go: 100 paquetes ok, 0 fallas. Vitest: 122 archivos, 3669 pruebas, 0 fallas. Kit Python: 71 OK. Sin reintentos. |
| `make lint` | ✅ exit 0. vet y staticcheck limpios; svelte-check: 924 archivos, 0 errores, 0 avisos. |
| `make test-e2e` | no aplica (modo backend, sin frontend ni caja) |
| `guardarrailes.py --base 605c659` | ✅ 0 errores, 1 aviso: `backups/servicio/ayudas_test.go` (de T-PC6-14, no bloquea) |
| `trazabilidad.py --tarea T-PC6-01` | ✅ RF-17 cubierto (12 archivos). CP-17 y CP-54 citados en 7 archivos de prueba cada uno (el script solo lista RF-17). |

## Definición de terminado
- [x] *Acepta* y pruebas de punta a punta: `backend/cmd/server/listas_proveedores_test.go` (`TestHTTP_ListasProveedores_DosProveedores_Acepta`).
- [x] RF/CP con ID en prueba: RF-17 (script), CP-17 y CP-54 (`compras_ia/dominio/lista_test.go`, `adaptadores/gemini/lista_hostil_test.go`).
- [x] Dominio de tabla: `compras_ia/dominio/lista_test.go`, `catalogo/dominio/lista_proveedor_test.go`.
- [x] Sistema externo con falso: LLM con `POS_LLM=falso`/`httptest` (`adaptadores/gemini/lista_test.go`).
- [x] Riesgo alto: revisión F4 en dos rondas (`04-revision.md`).
- [x] `make test` y `make lint` en verde; sin ARCA, MP, impresora ni Gemini reales.
- [x] Centavos `int64`: `compras_ia/dominio/lista.go` sin `float`.
- [x] Idempotencia: `clave_solicitud UNIQUE` en `migrations/0049_listas_proveedores.sql`; `lista_token` 409 y `lista_vencida` 410 probados en `compras_ia/servicio/lista_test.go` (`TestServicioConfirmarLista_IdempotenciaYNoPisaCosto`, `TestConfirmarLista_ReintentoTrasVencerConCargaGuardada`).
- [x] Offline de `comparar`: `catalogo/servicio/listas.go` importa solo `dominio`, `db` y `dinero`; `catalogo/servicio/listas_test.go`.
- [x] RN-21: sin PIN según el contrato; solo Dueño en `shared/permisos/rutas.go` (líneas 44–46). Confirmar no toca costos ni precios (`TestServicioConfirmarLista_IdempotenciaYNoPisaCosto` según plan).
- [x] Registros solo agregado: N/A sin DELETE en el registro de cargas (migración 0049).
- [x] Backend en `127.0.0.1`: sin cambios de listener en la tarea.
- [x] Atajos/`H`: N/A (sin teclas nuevas; `L` eliminada en el plan).
- [x] `CHANGELOG.md`: entrada T-PC6-01 presente.
- [x] ADR `docs/decisiones/0067-listas-corredores-ia.md`.
- [x] Maestro sin cambios: `git diff 605c659..HEAD -- docs/analisis-funcional.md` = 0 líneas.
- [x] `FRONTEND-PENDIENTE.md` línea 174 con rutas y contrato.
- [x] Contrato vs código: rutas `leer` y `confirmar` en `compras_ia/adaptadores/http/rutas.go`; `comparar` en `catalogo/adaptadores/http/rutas.go`.

## Criterio *Acepta* — prueba manual para el Dueño (por API, sin pantalla)
1. `make dev` con `POS_LLM=falso`; logueate como Dueño.
2. `POST /api/compras/listas/leer?proveedor_id=N` con un PDF o JPG como cuerpo binario.
3. Debería ver: `200` con `lineas`, y los costos del producto sin cambios.
4. `POST /api/compras/listas/confirmar` con `clave_solicitud` nueva.
5. Debería ver: `201` con `items`; repetir la misma clave da `200` con la misma carga.
6. `GET /api/compras/listas/comparar` muestra el mejor costo unitario por producto.
7. Como Cajero, las tres rutas dan `403 sin_permiso`.

## [Persona] pendiente
- Ninguno para esta tarea (la pantalla queda en `FRONTEND-PENDIENTE.md`).

## Veredicto
**LISTO PARA CERRAR**. Todo en verde; el aviso del guardarraíl es de T-PC6-14 y no bloquea.

## Pantalla (2026-12-18)
- `make test`: verde (Go, Vitest 5346 pruebas, scripts, instalación). `make lint`: verde (staticcheck, eslint, svelte-check 0 errores).
- e2e: `compras-listas.spec.ts` 25 verdes (+1 de capturas, salta sin `POS_CAPTURAS_LISTAS`); `compras-boleta.spec.ts` 29 verdes (se generalizó `ModalElegirProducto`).
