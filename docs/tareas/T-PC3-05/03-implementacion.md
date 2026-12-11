# Implementación — T-PC3-05

## Tandas 1 y 2a (resumen)
- Tanda 1 (dominio): `rubros.go`, `receptor.go`, `politica.go` en verde; stubs borrados.
- Tanda 2a (integración): migración 0021, `validacion_fiscal.go` (rubros → tope congelado → receptor, misma tx y antes de MP), puerto `CuitsFacturables` + `RubrosHabilitados`/`CondicionesIVA`, `tope_centavos` en `VentaConfirmada`. Todo en verde.
- Desvíos de 2a: dec. 11 afinada (en `EnCurso` sin receptor nuevo se conserva el guardado solo si algún comprobante llega al tope); `adaptadores/fiscal` lee las tablas directo (provisorio, 2b lo pasa a `fiscal/servicio`); `Repartidor` no propaga el tope y `ConTopeReceptor` no está en `main.go` (2b).
- `TestMigracion0021_TopeCongelado_Inmutable_Dec12` ya pasa hoy (`go test ./migrations` en verde).

## Tanda 2b — pruebas (QA)
`go vet ./...` limpio; `go test ./...` falla solo en las pruebas nuevas (aserción, 404 de ruta o función stub vacía).

| Archivo | Pruebas | Cubre | Rojo por |
| :--- | :--- | :--- | :--- |
| `fiscal/servicio/condiciones_test.go` | `TestCondiciones_Refresco` (7: respaldo sin llamar a ARCA, persiste clase C con plazo ≤ 10 s, 1 vez/día, +24 h reemplaza entera, falla conserva, no bloquea) | RN-11, dec. 8 | stub `Listar` vacío y `Disparar` no llama |
| `fiscal/servicio/facturacion_receptor_test.go` | `TestFacturacion_ConReceptor` (96/DNI/5 y 80/CUIT/6, reentrega 2× = 1 fila, inmutable, sin documento en logs), `_SobreTopeSinReceptor` (los demás se crean, Warn con venta_id y pago_id) | RN-09, RN-11, dec. 16 | comprobante sale 99/"0"/5; crea el que no debía |
| mismo | `TestFacturacion_ExistentesSinRubros` (CP-07 y CP-35, con/sin/0 tope, `cuit_rubro` cargado), `_CobroCCSinCambios` (99/"0"/5 aunque el evento traiga tope) | regresión, dec. 17 | **ya pasan** (guardas de regresión) |
| `fiscal/adaptadores/http/rubros_test.go` | `TestRubrosCUIT_PINyAuditoria` (401, 409 `pin_requerido`, 403, 400 `rubros_vacios`/`datos_invalidos`, 404, guarda, audita sin PIN, sin cambios no audita, Origin ajeno), `TestCondicionesIVA_API` | RN-21, dec. 2, 8 | 404: la ruta no existe |
| `pos/servicio/repartidor_tope_test.go` | `TestRepartidor_PropagaTopeCentavos` (valor, 0, ausente) | dec. 12 | el payload derivado no lleva el tope |
| `pos/servicio/apertura_cobro_comprobante_test.go` | `TestAperturaCobro_TopeCongelado_HastaElComprobante`: QR con DNI → comprobante 96/DNI/5 con el tope subido; el tope congelado manda si baja | dec. 12 | comprobante 99/"0"/5 (sin receptor); el 2.º caso ya pasa |
| `pos/adaptadores/http/aptitud_cobro_test.go` | `GET /api/caja/ticket/aptitud-cobro`: `_CP28_RN09`, `_TopeCero`, `_Condiciones`, `_PrecargaInvalida` (DV malo e inventado → null), `_ReceptorFijado`, `_Errores` | CP-28, CP-08, dec. 10, 11 | 404: la ruta no existe |
| `pos/adaptadores/fiscal/adaptador_test.go` | `_CondicionesIVA_OfflineNoLlamaAWSFE` (respaldo sin caché, 0 llamadas a WSFE), `_RubrosHabilitados` | dec. 2, 8 | adaptador devuelve vacío; rubros ya pasa |

### Contratos y stubs (dev-backend los llena)
- `fiscal/servicio/stubs_t_pc3_05_2b.go` (borrar al implementar `condiciones.go`): `FuenteCondiciones`, `Condiciones`, `NuevasCondiciones(base, fuente, reloj)`, `Listar(ctx, q)`, `Disparar(cuit)` (no bloquea), `Esperar()`, `(*Servicio).ConCondiciones`. `ClienteWSFE` ya cumple `FuenteCondiciones`.
- Rutas nuevas: `GET`/`PUT /api/fiscal/cuits/{cuit}/rubros` (`{rubro_ids, pin}`), `GET /api/fiscal/condiciones-iva` → `{"condiciones":[{id,descripcion}]}`, `GET /api/caja/ticket/aptitud-cobro` (forma en el encabezado del test). Códigos como las rutas fiscales actuales: 409 `pin_requerido` (no 401/403 del plan), 403 `pin_incorrecto`, 400 `rubros_vacios`.
- `VentaFacturacionPedida` suma `tope_centavos` y el manejador copia el receptor de `venta.receptor_*` al comprobante. `pos/adaptadores/fiscal` debe devolver el respaldo {1,4,5,6} cuando no hay caché.
- Cambios en pruebas existentes: `cobro_test.go` (http) suma opciones `puertoFiscal` y `topeReceptor`. `conReceptor` baja el trigger `venta_receptor_estado` solo en la base temporal (el fixture nace Confirmada).
- Pendiente: Vitest y Playwright (tanda 3). Faltó probar la señal de refresco tras la emisión (`emision.go`): `Disparar` se prueba aparte.

## Tanda 2b — implementación (dev-backend) — en verde
`go test ./...` (66 paquetes), `go vet` y `staticcheck` limpios. `stubs_t_pc3_05_2b.go` borrado.
- `fiscal/servicio/condiciones.go`: caché `arca_condicion_iva` (respaldo {1,4,5,6}), `Disparar` en gorutina propia (fuera de la cola por serie), timeout 10 s, una vez cada 24 h (mira `actualizado_at`); reemplaza entera en una tx; si falla queda lo persistido. Suma `Servicio.CondicionesIVA` y `RubrosHabilitados` (la lectura salió de `adaptadores/fiscal`).
- `fiscal/servicio/rubros.go`: `RubrosDelCuit`/`GuardarRubros` (PIN, auditoría `rubros_cuit`, vacío rechazado, sin cambios no escribe ni audita).
- `fiscal/adaptadores/http`: `GET`/`PUT .../rubros` y `GET /api/fiscal/condiciones-iva` (400 `rubros_vacios`; PIN como las rutas existentes: 409/403).
- `facturacion.go`: lee `tope_centavos` del payload y el receptor de `venta.receptor_*`; la política lo copia al comprobante al crearlo. Los reintentos ya leían del comprobante.
- `emision.go`: `Emisor.ConCondiciones`; `facturar` dispara el refresco tras guardar el CAE, sin bloquear.
- `pos/servicio/aptitud_cobro.go` + `pos/adaptadores/http/aptitud_cobro.go`: `GET /api/caja/ticket/aptitud-cobro` (409 `sin_ticket`). Puerto `Repositorio` suma `ListarCuentasCobroActivas` y `LeerDocumentoCliente`.
- `repartidor.go` propaga `tope_centavos`; comentario en `confirmarIntegrado` (nota del Dueño delegado).
- `cmd/server/main.go`: un único `ClienteWSFE` para emisión y refresco; `ConCondiciones` en servicio y emisor; `ConTopeReceptor` desde `arca_tope_consumidor_final_centavos`.

### Desvíos
- `PoliticaDigitales.Log` nil ahora usa `slog.Default()` (antes sin log): el Warn de dec. 16 sale también desde `NuevaPoliticaConReceptor`, que no setea Log.
- Las descripciones de condiciones en `aptitud-cobro` salen de una tabla fija en `pos/servicio` (el puerto devuelve solo Id); `GET /api/fiscal/condiciones-iva` sí usa las persistidas.
- La señal de refresco tras emitir no tiene prueba propia (`Disparar` sí); el cableado `facturar` → `Disparar` es una línea. Queda para el revisor-pruebas.
- Un refresco fallido no marca el día: se reintenta en la próxima emisión (acotado por el timeout y un solo vuelo).

## Tanda 3 — pruebas (QA) — rojas
eslint limpio. Stub: `frontend/src/lib/cobroValidacionStub.ts` (lanza «no implementado»); dev-frontend mueve las 4 funciones a `lib/cobro.ts`, cambia el import en `cobro.test.ts` a `./cobro` y borra el stub.

| Archivo | Pruebas | Cubre | Rojo por |
| :--- | :--- | :--- | :--- |
| `src/lib/cobro.test.ts` (describes nuevos al final) | `cuentaPreseleccionada` (primera apta en orden, ninguna, sin dato), `avisoRubro` (nombres, sin faltantes → null), `exigeReceptor` (1.000.000.000 sí, 999.999.999 no, tope 0 no), `validarDocumento` (DNI 7/8, puntos, CUIT/CUIL con DV, DV malo, largo) | RF-54, RN-16, RN-09, RN-11, CP-08, CP-28 | stub: 18 fallan «no implementado» (65 previas pasan) |
| `e2e/validacion-cobro.spec.ts` | CP-28 aviso + «Cobrar igual»/«Elegir otra cuenta»; CP-28 preselección (A no apta, B apta → B); CP-08 tope exacto pide documento y condición, 9.999.999,99 no; RN-15 lector ignorado con sonido; Configuración rubros con PIN | CP-28, CP-08, RN-15, RN-21, ADR 0028 | corre y falla en el 1.º: hoy se preselecciona la cuenta no apta (Expected "" / Received "1"); el resto no corre (serial) |

- Contrato de pantalla en el encabezado del spec (testids `aviso-rubro`, `bloque-receptor`, `aviso-sin-rubros`; etiquetas «Tipo de documento», «Número de documento», «Condición frente al IVA»; botones «Cobrar igual», «Elegir otra cuenta», «Rubros habilitados», «Guardar rubros»). Botones y campos nuevos ≥ 44 px.
- Siembra e2e: no hace falta endpoint nuevo. El spec crea CUITs (20333333334 solo Almacén, 20222222223 sin filas, 20555555556 para Configuración), cuentas MANUAL de transferencia y productos por API, y fija rubros con `PUT /api/fiscal/cuits/{cuit}/rubros`. Da de baja las cuentas activas previas (corre última por orden alfabético).
- Supuestos a verificar: categoría «Fiambrería» tiene rubro Fiambrería y «General» rubro Almacén; `GET /api/fiscal/cuits/{cuit}/rubros` devuelve los ids; «Cobrar igual» no cierra el modal de cobro.
- La prueba RN-15 y el caso «debajo del tope» ya cumplen hoy (guardas de regresión).

## Tanda 3 — implementación (dev-frontend) — en verde
`lib/cobro.ts` (cuentaPreseleccionada, avisoRubro, exigeReceptor, validarDocumento), `aptitudApi.ts`, `ModalCobro` (aviso de rubro, «Cobrar igual»/«Elegir otra cuenta», bloque receptor), `RubrosCuit.svelte` en Configuración. Stub borrado. Vitest cobro 83/83, svelte-check y eslint limpios, e2e `validacion-cobro` 5/5.
