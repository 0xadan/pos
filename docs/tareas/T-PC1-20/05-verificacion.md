# Verificación — T-PC1-20

Commit base: `ebdf376` · Verificado sobre: working tree · Fecha: 2026-12-06

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 56 paquetes ok, 4173 pruebas pass, 0 fallas; Vitest 1301/1301 (39 archivos); medir-ram ok |
| `make lint` | ✅ vet, staticcheck, eslint y svelte-check: 0 errores, 0 avisos |
| `make test-e2e` | ✅ 109 passed (4,6 min), 0 fallas; no apareció el intermitente de `caja-espera.spec.ts:300`, no hizo falta repetir |
| `guardarrailes.py --base ebdf376` | ✅ 0 errores, 1 aviso (`openfoodfacts/redireccion_interna_test.go` sin IDs RF/CP) |
| `trazabilidad.py --tarea T-PC1-20` | ✅ 5/5: RF-12, RF-13, RF-15, RF-40, CP-13 |

## Definición de terminado
**Requisitos**
- [x] Acepta (CP-13 + aumento 10%): `e2e/productos-etiquetas.spec.ts` (:138, :214, :268).
- [x] Gherkin PC-1 solo: trazabilidad 5/5; `Alt+E` habilitada en `H`, sin teclas de etapas posteriores habilitadas (`mapa.test.ts`).
- [x] RF/CP con prueba que cita ID: salida de trazabilidad.
**Pruebas**
- [x] Dominio de tabla: `catalogo/dominio/ean_test.go`, `importador_test.go`.
- [x] Adaptadores falsos: `catalogo/adaptadores/falso/`, `POS_EAN=falso`, `POS_IMPRESORA=falso`, goldens `testdata/escpos/etiqueta-*`.
- [x] test / lint / e2e en verde (tabla).
- [x] Sin red ni impresora reales: `TestSinEANReal` (`cmd/server/sin_ean_real_test.go`) + `e2e/servidor.sh` con `POS_EAN=falso`.
**Reglas**
- [x] Centavos int64, precio calculado hacia arriba (RF-40), `$` sin redondeo: pruebas de aumento y `precio_sugerido_test.go`.
- [x] Idempotencia: N/A, sin operación externa de cobro; OFF solo lectura con caché `CACHE_EAN`.
- [x] Outbox: N/A, la cola de etiquetas es tabla propia (`COLA_ETIQUETA`), no efecto post-venta.
- [x] Offline: e2e "EAN sin conexión" (alta sigue con campos vacíos).
- [x] RN-21 / PIN: revisado en F4 (`04-revision.md`); no repetí la auditoría.
- [x] Secretos: guardarrailes sin errores.
- [x] Solo agregado: trigger en `cola_etiqueta` (`etiquetas_ean_test.go`).
- [x] `127.0.0.1`: sin cambios de red; OFF limitado a https del mismo host.
- [x] guardarrailes sin errores.
**Documentación**
- [x] Ayuda `H` con `Alt+E`: `mapa.test.ts`, `caja.test.ts`.
- [ ] `CHANGELOG.md`: pendiente de F6 (sin entrada de T-PC1-20).
- [ ] ADR 0021 (último existente: 0020): pendiente de F6; revisar si hay que tocar `CLAUDE.md` (`POS_EAN`, OFF) y regenerar adaptadores.
- [x] Documento maestro sin cambios (`git status` limpio sobre `docs/analisis-funcional.md`).
- [x] Registro 01, 01b, 02, 03, 04 y 05 presentes.

## Criterio *Acepta* — prueba manual para el Dueño
Preparación: `make dev` (usa adaptadores falsos; para OFF real arrancar con `POS_EAN=openfoodfacts`). Abrir http://127.0.0.1:5173/.
1. CP-13: en la caja, escanear o tipear un EAN que no existe y elegir "Crear producto ahora". Debería ver Nombre y Marca completados y el foco en Costo. Cargar costo y precio y guardar.
2. Sin internet (cortar la red): repetir con otro EAN. Debería ver el aviso "No pudimos buscar los datos del código. Cargalos a mano." y poder guardar igual.
3. Aumento: abrir "Productos", ir a Aumento, filtrar una categoría (ej. Bebidas), poner 10 % y mirar la vista previa (precios nuevos redondeados hacia arriba). Aplicar y confirmar.
4. Abrir un producto afectado: el historial de precios muestra el cambio.
5. `Alt+E` en la caja: la cola lista las etiquetas de los productos del aumento. Debería ver cada una pendiente. `Enter` imprime, `Supr` descarta, `Esc` cierra.
6. Con un cobro abierto, `Alt+E` no debe abrir nada.

## [Persona] pendiente
- Ninguno obligatorio.
- Opcional: imprimir una etiqueta real en la TM-T20II (`POS_IMPRESORA=/dev/epson-pos`) y revisar tamaño, precio por kg/100 g y acentos.
- Opcional: comprobar con un EAN real una respuesta de Open Food Facts (`POS_EAN=openfoodfacts`, con internet) y que nombre y marca vengan bien.

## Veredicto
**LISTO PARA CERRAR** (verificación técnica). Falta en F6: entrada de `CHANGELOG.md` y ADR 0021 (más `CLAUDE.md` si corresponde).
