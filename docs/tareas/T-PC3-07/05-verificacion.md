# Verificación — T-PC3-07

Commit base: `b8fdf96` · Verificado sobre: `9810f78` + working tree (docs F6) · Fecha: 2026-12-12

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 80 paquetes ok, 0 fallas · Vitest: 61 archivos, 1858 pruebas, 0 fallas |
| `make lint` | ✅ go vet, staticcheck, eslint ok · svelte-check 683 archivos, 0 errores, 0 avisos |
| `make test-e2e` (corrida 1) | ❌ P1 70 ok · P2 67 ok · P3 64 ok, 1 falla, 3 sin correr |
| `make test-e2e SPEC=nota-credito` | ✅ 5/5 (pasa sola) |
| `make test-e2e` (corrida 2, entera) | ❌ igual: P1 70 · P2 67 · P3 64 ok, 1 falla, 3 sin correr |
| Arnés corregido (`nota-credito.spec.ts`: el cobro con `C` manda `cuit_factura`) + `SPEC` afectadas | ✅ 12/12 |
| `make test-e2e` (corrida 3, entera, `/tmp/vf-e2e-3.log`) | ✅ P1 70 · P2 67 · P3 68 = **205/205**, 0 fallas, 334 s |
| `guardarrailes.py --base b8fdf96` | ✅ 96 archivos, 0 errores, 0 avisos |
| `trazabilidad.py --tarea T-PC3-07` | ✅ RF-38 y CP-11 cubiertos (2/2) |
| `git diff b8fdf96 -- docs/analisis-funcional.md` | ✅ vacío |
| migraciones tocadas | ✅ solo `0025` y `0026`, ambas nuevas |

**Falla e2e de las corridas 1 y 2 (resuelta en la 3):** `e2e/nota-credito.spec.ts:179`. `POST /api/caja/ticket/cobrar` responde 409 `cuit_factura_requerido` y la spec espera 200. Causa probable, no aislada: specs previas de la parte 3 dejan CUITs aptos en la base compartida; con C y más de uno, el cobro exige elegir CUIT (`pos/servicio/factura_manual.go:124`) y la spec no lo elige. No es intermitencia. Las 3 specs siguientes de esa parte (líneas 220, 272, 294) no corrieron; en la corrida aislada pasaron. Causa confirmada y corregida en el arnés (sin tocar producción): la spec ahora elige el CUIT de la factura.

## Definición de terminado
- [x] *Acepta* CP-11: `TestCP11NCTotal`, `TestCP11NCParcial`, `TestCP11NCSobreLaCDeEfectivo` y `nota-credito.spec.ts` en verde en la suite entera (corrida 3).
- [x] RF-38 y CP-11 con pruebas que los citan (trazabilidad 2/2). Gherkin `@PC-3` en la spec; escenarios no revisados aparte.
- [x] Dominio de tabla (`nota_credito_test.go`), adaptador falso (`wsfe_nc_test.go`) y golden NC. Revisor de pruebas: 11 mutantes, 0 vivos.
- [x] `make test` y `make lint` en verde.
- [x] `make test-e2e` en verde (corrida 3: 205/205).
- [x] Sin ARCA prod, MP real ni impresora real (la spec usa `POS_ARCA`, `POS_MP` e `POS_IMPRESORA` falsos).
- [x] Centavos y redondeo: revisor dinero APROBADO.
- [x] Idempotencia y outbox: reserva en la transacción, ARCA por `ComprobanteEmisionPedida`; revisores fiscal y datos APROBADO.
- [x] Sin internet: la devolución se confirma con ARCA caído (ESTADO, decisión 6).
- [x] RN-21 y PIN: `DEVOLUCION_REGISTRADA` auditada (decisión 7).
- [x] Secretos: revisor seguridad APROBADO.
- [x] Registros de solo agregado: triggers 0025/0026 y `TestNCMontoYAsociadoInmutables`.
- [x] Backend en `127.0.0.1` (`shared/config/config.go:16`).
- [x] Ayuda `H`: sin teclas nuevas. `CHANGELOG` con la línea de la tarea. ADR 0044 y propuesta 0032 presentes.
- [x] Maestro sin cambios. Guardarraíles sin errores.
- [x] Registro completo (`06-cierre.md` con los números de F5).

## Criterio *Acepta* — prueba manual para el Dueño (CP-11)
1. `make dev`, entrar a `http://127.0.0.1:5173/`. Tener un CUIT con certificado y punto de venta. Si hay dos aptos, el cobro pide elegir uno.
2. Vender $10.000: $6.000 con QR (Manual) y $4.000 en efectivo tocando `C`. Confirmar. Debería ver dos facturas con CAE.
3. En `Alt+T`, devolver $2.000 del QR con PIN. Debería ver «Nota de crédito C Nº …» con CAE, y la factura QR con NC $2.000, saldo $4.000, «Con NC parcial».
4. Devolver los $4.000 restantes del QR. Debería ver la factura «Anulada con NC», saldo $0.
5. Imprimir la NC desde su tarjeta. No abre el cajón; la salida queda en `impresora-falsa.bin`.

[Persona] pendiente: ninguno.

## Veredicto
**LISTO** (2026-12-12, tras la corrida 3). `make test` 80 paquetes Go + 1858 Vitest; `make lint` ok; `make test-e2e` 205/205; guardarraíles 0 errores; trazabilidad RF-38 y CP-11 2/2; maestro sin tocar; migraciones nuevas 0025 y 0026.
