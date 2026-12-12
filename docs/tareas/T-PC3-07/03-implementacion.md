# Implementación — T-PC3-07 Nota de Crédito total y parcial

## Tanda 1 — dominio (backend) — hecha
- Rojo (qa-pruebas): `fiscal/dominio/nota_credito_test.go`, `fiscal/adaptadores/wsfe/cliente_nc_test.go`, `fiscal/adaptadores/falso/wsfe_nc_test.go`, `hardware/dominio/golden_nota_credito_test.go` → los 4 paquetes no compilaban (símbolos faltantes).
- Verde (dev-backend): `fiscal/dominio/{wsfe,comprobante,emision}.go`, `nota_credito.go` (`RepartirNC`, `EstadoTrasNC`, códigos), cliente WSFE (`<CbtesAsoc>` tras `CondicionIVAReceptorId`, lectura en `FECompConsultar`), falso (asociado; 10151 si no fue emitido), `hardware/dominio/factura.go` (NC) y golden `nota-credito-c-{42,48}`. Los golden de la Factura C no cambiaron. `go build/vet/test ./...` en verde (66 paquetes).
- Desvíos: dos pruebas viejas «tipo 13 no soportado» pasaron a tipo 12 (`dominio/wsfe_test.go`, `servicio/wsfe_test.go`).
- Para la tanda 2: `RepartirNC` devuelve `*dominio.Error` (400: `elegir_comprobante`, `comprobante_no_corresponde`, `nota_credito_obligatoria`, `datos_invalidos`; 409: `nc_supera_saldo`, `corresponde_nota_credito`); candidatas digitales con `PagoID != 0`, la `C` con `Medio == ""`; el adaptador SQLite debe cargar `Asociado` (`CbteFch` yyyymmdd) y `CbteAsociadoID` al leer una NC; `Total` lo decide pos (incluye «queda sin remanente»); los mensajes usan el medio tal cual.

## Tanda 3a — pantalla, lógica y componentes (frontend) — hecha (en paralelo)
- Rojo: `lib/notaCredito.test.ts` (27), `lib/devolucionesApi.test.ts` (7), `lib/comprobantesApi.test.ts` (+4).
- Verde (dev-frontend): `lib/notaCredito.ts`, `comprobantesApi.ts`, `devolucionesApi.ts`, `ComprobantesVenta.svelte`, `ModalConsultarVentas.svelte`. Vitest 1855, svelte-check y eslint en verde.
- `data-testid`: `btn-hacer-nc-{id}`, `saldo-{id}`, `nc-con-cae-{id}`, `comprobante-{id}`, `estado-{id}`, `nc-asociado-{id}`, `btn-imprimir-nc-{id}`, `btn-entregue-digital-{id}`, `btn-no-la-quiso-{id}`, `panel-devolucion`, `nc-bloqueo`, `btn-confirmar-devolucion`, `nc-eleccion-{medio}`, `nc-factura-{medio}-{comprobanteId}`, `nc-sin-{medio}`, `nc-auto-{medio}`, `resumen-nc`, `aviso-devolucion`, `devolucion-total`.
- Desvíos: el bloque de reparto aparece también con un solo medio si está en modo `elegir`; aviso previo al PIN «Elegí la factura de {Medio} que anula la devolución.»; la ayuda `H` no se tocó; «Entregué digital» de la NC registra `DIGITAL` sin abrir WhatsApp.
- Falta: spec Playwright `e2e/nota-credito.spec.ts` (después de la tanda 2).

## Tanda 2 — integración (backend) — hecha
- Rojo (qa-pruebas): 39 pruebas nuevas en `migrations`, `fiscal/servicio`, `fiscal/adaptadores/http`, `contabilidad/servicio`, `pos/servicio` (arnés `nuevoEntornoNC`), `pos/adaptadores/{http,fiscal}`, `hardware/adaptadores/fiscal`.
- Verde (dev-backend): migración `0025_nota_credito.sql` (tabla `devolucion_nc`, triggers de alta, reintento y asociado); `fiscal` (sqlite `nota_credito.go`, `servicio/nota_credito.go` con plan en lectura y reserva en la transacción, `AplicarNC` en la transacción del CAE, HTTP con campos nuevos); `pos` (puerto `NotasCredito`, devolución, auditoría con tramos en snake_case, HTTP 400/409); `contabilidad` (V1: `CargoDeVenta`, imputación del `AJUSTE` a su cargo); `hardware` (`Factura` admite 13; `FacturasDeVenta` ignora NC); `cmd/server/main.go`. `make test` en verde.
- Pruebas viejas cambiadas (chocaban con 0025): `migrations/comprobante_fiscal_test.go` (NC ahora cuelga de una factura con CAE), `imputacion_cc_test.go`, `esquema_test.go`, `entrega_comprobante_test.go`.
- Desvíos: (1) `Total` implícito («queda sin remanente») solo si ningún tramo trae `comprobante_id` ni `sin_nota_credito`; con `total: true` explícito se ignoran. (2) Sin `NotasCredito` falso en `pos/adaptadores/falso`: con `notas == nil` no hay NC. (3) Tramos de `DEVOLUCION_REGISTRADA` en snake_case (antes nombres Go; sin lectores).
- No cubierto por prueba: `facturacion_con_error` sin `ultimo_error` (CUIT sin alta); el golden por HTTP con `FakeImpresora` se cubre en tres tramos. `-race` completo de `pos/servicio` y `fiscal` no terminó en plazo (las pruebas de NC sí pasan con `-race`).
- e2e: `POS_ARCA=falso`, CUIT con certificado y PV, venta digital con receptor o efectivo + `C`.

## Tanda 3b — Playwright — hecha
- `frontend/e2e/nota-credito.spec.ts` (5): CP-11 parcial y resto; total con dos comprobantes (transferencia + `C`); elección entre dos facturas del mismo medio; bloqueo `PendienteCAE` (con `page.route`, el WSFE falso no demora); imprimir y entrega de la NC. 5/5; `consultar-ventas*.spec.ts` 7/7.
- `ajustes-devoluciones.spec.ts:571` falla por `falta_punto_venta` (CUIT de prueba sin PV): decisión del Dueño delegado en `04-revision.md` (se corrige el arnés en F4).
- No cubierto en e2e: tarjeta «Sin nota de crédito» y `PendienteCAE` real (Vitest y pruebas de servicio/HTTP lo cubren).
- Contabilidad de la rama: se tocaron `docs/tareas/T-PC3-06/ESTADO.md` (formato para `estado.py`) y `AUTONOMO.md`.
