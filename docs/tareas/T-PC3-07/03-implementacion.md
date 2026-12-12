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

## Tanda 2 — integración (backend) — pendiente
