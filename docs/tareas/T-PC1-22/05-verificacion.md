# Verificación — T-PC1-22

Commit base: `891eb33` · Verificado sobre: working tree (sin commitear) · Fecha: 2026-12-07

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | OK. Go ok en todos los paquetes. Vitest: 41 archivos, 1358 pruebas, 0 fallas |
| `make lint` | OK. vet, staticcheck, build CGO=0, eslint, svelte-check (610 archivos, 0 errores) |
| `make test-e2e` | OK. 122 pasaron, 0 fallas (5,0 min) |
| `guardarrailes.py --base 891eb33` | OK. 62 archivos, 0 errores, 0 avisos |
| `trazabilidad.py --tarea T-PC1-22` | OK. 2/2: RF-64 (13 archivos), CP-42 (7 archivos) |

## Definición de terminado
- [x] Acepta CP-42: `pos/dominio/informe_test.go`, `pos/servicio/informe_test.go`, `e2e/informe-ventas.spec.ts`.
- [x] Gherkin solo de PC-1: `Alt+T` y `Alt+Z` figuran en `config/atajos.json` y `teclasVerificar.ts`.
- [x] Dominio de tabla: `pos/dominio/informe_test.go` (8 casos `TestInforme_*`).
- [N/A] Sistema externo: la tarea no toca ARCA, MP, terminal, balanza, impresora ni LLM.
- [x] `make test`, `make lint` y `make test-e2e` en verde. Ninguna prueba usa ARCA, MP, impresora real ni Open Food Facts.
- [x] Centavos int64: sin `float` en los archivos `informe*.go` ni en `shared/dinero/formato.go`.
- [x] Sin internet: informe y CSV salen de la base local (`e2e/offline.spec.ts`).
- [x] RN-21: `TICKET_REIMPRESO` sin PIN (`pos/servicio/reimpresion.go`, `cmd/server/rn21_test.go`).
- [x] Registro de solo agregado: `0012_devolucion_items.sql` (`migrations/devolucion_item_test.go`).
- [x] Backend en 127.0.0.1: `shared/config/config.go`.
- [x] CSV contra fórmulas: `shared/csvseguro`, usado por catálogo e informe.
- [N/A] Secretos: la tarea no agrega credenciales.
- [x] Documento maestro sin cambios (`git status`).
- [ ] CHANGELOG con la entrada de T-PC1-22: pendiente, F6.
- [ ] ADR 0023 y propuestas 0014 y 0015: pendientes, F6 (hoy no existen).
- [ ] Registro completo: falta cerrar en F6 (01 a 04 están).

## Criterio *Acepta* — prueba manual para el Dueño
1. `make dev`, abrir `http://127.0.0.1:5173/`. Hacer 3 ventas (mixta, fiada, con descuento), una seña y una devolución parcial.
2. Apretar `Alt+Z`. Debería ver: Día, Medio, Producto y Rubro; los totales = ventas menos devoluciones.
3. Exportar el CSV de cada pestaña y abrirlo en LibreOffice. Debería ver: mismos totales que la pantalla, con CRLF.
4. `Alt+T`, buscar un ticket viejo, reimprimir con `P`. Debería ver: el aviso de reimpresión; con impresora apagada, el error y la venta sin cambios.
5. Cortar la red y repetir el paso 2. Debería ver: el mismo informe, sin errores.
6. Con un modal abierto, pasar el lector. Debería ver: lectura ignorada con sonido de error.

## [Persona] pendiente
- [ ] Filtro "Desde/Hasta" (`type=date`) en WebKitGTK táctil.
- [ ] Descarga CSV dentro de la ventana Tauri en Linux Mint (`on_download`).

## Veredicto
**NO LISTO**: faltan los puntos de F6 (CHANGELOG, ADR 0023, propuestas 0014 y 0015, cierre del registro) y los dos [Persona]. Lo automático está en verde.
