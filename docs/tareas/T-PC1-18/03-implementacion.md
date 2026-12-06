# Implementación — T-PC1-18

## Pruebas en rojo (antes de implementar)

### Tanda 1 — Datos y dominio
Comando: `cd backend && go test ./migrations/... ./internal/contabilidad/dominio/... ./internal/hardware/dominio/...`

| Prueba | Archivo | Falla por | OK |
| :--- | :--- | :--- | :---: |
| `TestMovimientoCaja0008_MigracionesAnterioresIntactas` | `backend/migrations/movimiento_caja_test.go` | 0001–0007 intactas (pasa esa parte); `falta 0008_movimiento_caja.sql` | ✅ |
| `TestMovimientoCaja_Esquema_ColumnasYChecks` | ídem | `falta la tabla movimiento_caja STRICT` | ✅ |
| `TestMovimientoCaja_Checks_MontoTipoProveedorConcepto` | ídem | los casos válidos: `no such table: movimiento_caja` | ✅ |
| `TestMovimientoCaja_SoloAgregado` | ídem | `no such table: movimiento_caja` | ✅ |
| `TestMovimientoCaja_TurnoCerrado_RechazaInsert` | ídem | `no such table: movimiento_caja` | ✅ |
| `TestCajaTurno_CierreValido` | ídem | 7 casos inválidos "se aceptó" (sin importes, diferencia mal calculada o con el signo al revés, contado negativo o mayor al tope): falta el trigger `caja_turno_cierre_valido`. Los 6 válidos ya pasan | ✅ |
| `TestMigraciones_0008_SobreBaseExistente` | ídem | `la 0008 no quedó aplicada sobre la base existente` | ✅ |
| `TestEsquema_TablasStrict` (M) | `backend/migrations/esquema_test.go` | la lista de tablas no tiene `movimiento_caja` | ✅ |
| `TestValidarMovimiento`, `TestErroresCaja_CodigosYMensajes` | `backend/internal/contabilidad/dominio/movimiento_test.go` | no compila: faltan `PedidoMovimiento`, `MovCaja*`, `ValidarMovimiento` y `Err*` nuevos | ✅ |
| `TestCalcularEsperado_RN22`, `TestDiferencia_ContadoMenosEsperado` | `…/contabilidad/dominio/cierre_test.go` | no compila: faltan `ComponentesEsperado`, `CalcularEsperado`, `Diferencia` | ✅ |
| `TestEfectivoEsperadoTurno_SumaMovimientos` (M) | `…/contabilidad/dominio/clientes_test.go` | no compila: faltan `NuevoEfectivoEsperadoTurno`, `Componentes()` y los 4 campos nuevos | ✅ |
| `TestComponerMovimiento` | `backend/internal/hardware/dominio/interno_test.go` | no compila: faltan `DatosMovimiento`, `ComponerMovimiento`, `ImpresoMovimiento` | ✅ |
| `TestComponerCierre` | `…/hardware/dominio/cierre_test.go` | no compila: faltan `DatosCierre`, `TipoCierre`, `CierreX/Z`, `TotalMedio`, `MovimientoCierre`, `ComponerCierre`, `ImpresoCierre` | ✅ |
| `TestGolden_Escpos` (14 casos nuevos) (M) | `…/hardware/dominio/golden_test.go` | no compila (mismos símbolos). Con stubs vacíos temporales (ya borrados) compila: los casos nuevos fallan por contenido y por "falta testdata/escpos/<caso>.bin"; los 8 de T-PC1-17 siguen en verde | ✅ |

Las pruebas que hoy pasan en `migrations` (0001–0007, `TestCaja0005_*`, reemplazo) siguen en verde con el ayudante `cerrarTurno` nuevo.

### Contrato que esperan las pruebas (para dev-backend)

**Migración `backend/migrations/0008_movimiento_caja.sql`**
- `movimiento_caja` STRICT: `id` INTEGER PK, `turno_id` INTEGER NOT NULL FK `caja_turno`, `usuario_id` INTEGER NOT NULL FK `usuario`, `tipo` TEXT NOT NULL CHECK en `RETIRO|PAGO_PROVEEDOR|GASTO|INGRESO`, `proveedor_id` INTEGER NULL FK `proveedor`, `monto_centavos` INTEGER NOT NULL CHECK 1..10000000000, `concepto` TEXT NULL con `length` ≤ 80, `fecha_hora` y `created_at` TEXT NOT NULL con `GLOB '<patronFecha>'` (texto exacto `columna GLOB '…'`, como en las demás tablas). Exactamente esas 9 columnas.
- CHECK `proveedor_id` NOT NULL si y solo si `PAGO_PROVEEDOR`; `concepto` NOT NULL en `INGRESO`.
- Índice con columnas exactamente `(turno_id, tipo)`.
- Triggers con mensaje que contenga **"solo agregado"**: `UPDATE`, `DELETE` y reemplazo por id (`INSERT OR REPLACE` / `REPLACE`), también desde una conexión con `recursive_triggers` apagado (como `caja_turno_sin_reemplazo`).
- `movimiento_caja_turno_abierto` (BEFORE INSERT): rechaza si el turno no está `ABIERTO` (el FK ya cubre el inexistente).
- `caja_turno_cierre_valido` (BEFORE UPDATE a `CERRADO`): exige esperado, contado y diferencia no nulos; contado 0..10000000000; `diferencia = contado − esperado`. Esperado negativo permitido.
- Queda registrada como `version = 8`, `nombre = '0008_movimiento_caja.sql'`.

**`backend/internal/contabilidad/dominio`**
```go
type TipoMovimiento string
const (
	MovCajaRetiro        TipoMovimiento = "RETIRO"
	MovCajaPagoProveedor TipoMovimiento = "PAGO_PROVEEDOR"
	MovCajaGasto         TipoMovimiento = "GASTO"
	MovCajaIngreso       TipoMovimiento = "INGRESO"
)
type PedidoMovimiento struct {
	Tipo          TipoMovimiento
	MontoCentavos dinero.Centavos
	Concepto      *string
	ProveedorID   *int64
}
// Devuelve el pedido normalizado: concepto recortado (nil si queda vacío),
// largo contado en runas (≤ 80).
func ValidarMovimiento(p PedidoMovimiento) (PedidoMovimiento, error)
// monto fuera de 1..MaxImporteCentavos → ErrMontoInvalido
// INGRESO sin concepto, o concepto > 80 → ErrConceptoInvalido
// PAGO_PROVEEDOR sin proveedor o id ≤ 0 → ErrProveedorInvalido
// RETIRO/INGRESO con proveedor, GASTO, tipo desconocido → *Error con Codigo datos_invalidos

type ComponentesEsperado struct {
	FondoFijoCentavos, PagosEfectivoVentasCentavos, CobrosCCEfectivoCentavos,
	IngresosCentavos, RetirosCentavos, PagosProveedorCentavos, GastosCentavos,
	DevolucionesEfectivoCentavos dinero.Centavos // retiros/pagos/gastos positivos (restan); devoluciones ya negativas (suman)
}
func CalcularEsperado(c ComponentesEsperado) dinero.Centavos
func Diferencia(contado, esperado dinero.Centavos) dinero.Centavos // contado − esperado

// EfectivoEsperadoTurno suma IngresosCentavos, RetirosCentavos,
// PagosProveedorCentavos y GastosCentavos.
func NuevoEfectivoEsperadoTurno(turnoID int64, c ComponentesEsperado) EfectivoEsperadoTurno // Esperado = CalcularEsperado(c)
func (e EfectivoEsperadoTurno) Componentes() ComponentesEsperado
```
Errores (`*Error`, distintos entre sí, mensaje sin jerga):

| Error | Código |
| :--- | :--- |
| `ErrMontoInvalido`, `ErrConceptoInvalido`, `ErrProveedorInvalido`, `ErrContadoInvalido` | `datos_invalidos` |
| `ErrTicketEnCurso` | `ticket_en_curso`; mensaje exacto "Cobrá, cancelá o poné en espera el ticket antes de cerrar." |
| `ErrEsperadoCambio` | `esperado_cambio` |
| `ErrCierreNoExiste` | `no_existe` |

**`backend/internal/hardware/dominio`**
```go
type DatosMovimiento struct {
	Comercio      Comercio
	Tipo          string // "RETIRO" | "INGRESO" | "PAGO_PROVEEDOR"; otro → error
	MontoCentavos dinero.Centavos
	Concepto      string
	Proveedor     string
	Operador      string
	FechaHora     time.Time // UTC → dd/mm/aaaa hh:mm en Buenos Aires
}
func ComponerMovimiento(d DatosMovimiento, columnas int) ([]Linea, error) // columnas ≠ 42/48 → ErrColumnasInvalidas
func ImpresoMovimiento(d DatosMovimiento, columnas int) ([]byte, error)   // = CodificarLineas(ComponerMovimiento)

type TipoCierre string
const (CierreX TipoCierre = "CIERRE_X"; CierreZ TipoCierre = "CIERRE_Z")
type TotalMedio struct { Medio string; MontoCentavos dinero.Centavos } // Medio = PAGO.medio
type MovimientoCierre struct { Tipo string; MontoCentavos dinero.Centavos; Concepto, Proveedor string }
type DatosCierre struct {
	Comercio Comercio; Tipo TipoCierre; TurnoID int64; Apertura, Hasta time.Time
	Operador string; Reimpresion bool; FondoFijoCentavos dinero.Centavos; CantidadVentas int
	VentasPorMedio []TotalMedio
	CobrosCCEfectivoCentavos, IngresosCentavos, RetirosCentavos, PagosProveedorCentavos,
	GastosCentavos, DevolucionesEfectivoCentavos dinero.Centavos
	Movimientos []MovimientoCierre
	EsperadoCentavos, ContadoCentavos, DiferenciaCentavos dinero.Centavos // solo Z
	TicketsEnEspera int                                                 // solo Z
}
func ComponerCierre(d DatosCierre, columnas int) ([]Linea, error) // tipo desconocido → error; columnas → ErrColumnasInvalidas
func ImpresoCierre(d DatosCierre, columnas int) ([]byte, error)
```
Textos que fijan las pruebas (`fila` = dos columnas al ancho, como el ticket):
- Ticket interno: encabezado del comercio (primera línea = nombre centrado en negrita); título centrado y en negrita "RETIRO DE CAJA" / "INGRESO A CAJA" / "PAGO A PROVEEDOR"; una línea con la fecha `dd/mm/aaaa hh:mm`; "Operador: …"; `fila("Monto", "$50.000,00")` después del título; "Proveedor: …" solo en pago; "Concepto: …" solo si hay (si es largo, sigue en otro renglón sin perder palabras). Sin "Ticket Nº" ni "Documento no válido como factura".
- Cierre: título "CIERRE X" / "CIERRE Z Nº 12" centrado y en negrita; "REIMPRESIÓN" centrado solo en la reimpresión; `fila("Apertura", …)`; `fila("Hasta", …)` en X y `fila("Cierre", …)` en Z; "Operador: …"; `fila("Fondo fijo")`, `fila("Cantidad de ventas", "2")`, `fila("Ventas en efectivo")`, `fila("Ventas fiado")`, `fila("Cobros cuenta corriente")`, `fila("Ingresos")`, `fila("Retiros")`, `fila("Pagos a proveedores")`; `fila("Gastos")` y `fila("Devoluciones en efectivo", "-$1.200,00")` solo si no son cero; por movimiento, una línea que empieza con dos espacios, lleva el concepto o el proveedor y termina con el importe (si no entra, se corta el texto, nunca el importe). Solo Z: `fila("Efectivo esperado")`, `fila("Efectivo contado")` y `fila("Faltante", "$200,00")` / `fila("Sobrante", "$100,00")` / "Sin diferencia", en ese orden; una línea que empieza con "Hay N tickets en espera" si N > 0. El X no tiene ninguna línea que empiece con "Efectivo esperado", "Efectivo contado", "Faltante", "Sobrante", "Sin diferencia" ni "Diferencia".
- Todos: ESC @ + ESC t 19 al principio, un solo corte al final, sin `ESC p`, ninguna línea más ancha que 42/48.

**Golden nuevos** (`testdata/escpos/`): `retiro`, `ingreso`, `pago-proveedor`, `cierre-x`, `cierre-z-faltante`, `cierre-z-sobrante`, `cierre-z-reimpresion`, cada uno con sufijo `-42` y `-48` (`.bin` + `.txt`). Se generan solo con:
```
cd backend && go test ./internal/hardware/dominio -run 'TestGolden_Escpos/(retiro|ingreso|pago-proveedor|cierre-)' -args -actualizar
```
Revisar los `.txt`, anotarlos acá y confirmar con `git diff --stat testdata/escpos/` que solo hay archivos nuevos.

### Tanda 2 — Integración
Comando: `cd backend && go test ./internal/contabilidad/... ./internal/hardware/... ./internal/pos/servicio/... ./cmd/server/...`

Sin código nuevo, todos los paquetes tocados **no compilan** porque faltan los símbolos nuevos (`servicio.PublicadorOutbox`, `ConOutbox`, `dominio.DetalleMovimiento`, `ResumenTurno`, `VentasMedio`, `Repositorio.CerrarTurno/ResumenTurno/…`, `hwservicio.FuenteCaja`, `EventoCajaImpresionPedida`, `ObjetoCaja`, `Manejadores.Caja`, el paquete `hardware/adaptadores/contabilidad`). Para verificar el motivo se armaron **stubs temporales** (tipos y métodos vacíos que devuelven `errors.New("stub")`, campo `FuenteCaja` en `Dependencias`) y **ya se borraron**: con ellos compila todo, `go vet` y staticcheck no marcan nada, y cada prueba falla por lo que falta implementar:

| Prueba | Archivo | Falla por (con stubs) | OK |
| :--- | :--- | :--- | :---: |
| `TestRepositorio_InsertarYListarMovimientos_ConNombreProveedor`, `TestRepositorio_ProveedorActivo`, `TestRepositorio_EfectivoEsperado_SumaMovimientos` | `backend/internal/contabilidad/adaptadores/sqlite/movimientos_test.go` (N) | `InsertarMovimiento` / `ProveedorActivo`: stub | ✅ |
| `TestRepositorio_ResumenTurno_SumaPorPagoTurnoID`, `TestRepositorio_ContarBloqueosCierre`, `TestRepositorio_ListarCerrados` | `…/sqlite/cierres_test.go` (N) | `CerrarTurno` / `ContarBloqueosCierre`: stub | ✅ |
| `TestMovimiento_Retiro_DescuentaDelEsperado_CP15`, `_IngresoDeValores_HU18`, `_PagoProveedor_HU20`, `_SinTurno_Rechaza`, `_PulsoCajonYTicketInterno`, `_Atomicidad`, `_SuperaEsperado_SeAcepta` | `backend/internal/contabilidad/servicio/movimientos_test.go` (N) | `RegistrarMovimiento`: stub (no da `ErrSinTurno`, `ErrSinDispositivo`, etc.) | ✅ |
| `TestAcciones_IncluyeCaja`, `TestAuditoria_SinPIN_SeisAcciones`, `TestAuditoria_PreviaZ_NoAudita` | `…/servicio/auditoria_caja_test.go` (N) | `Acciones() = [TURNO_ABIERTO]; falta RETIRO_CAJA…`; servicio stub | ✅ |
| `TestCierreX_SinEsperado_ConDetalle`, `TestPreviaZ_NoGuardaNiAudita`, `TestCierreZ_ConDiferenciaCalculada`, `_EsperadoCambio_409`, `_TicketEnCurso_Rechaza`, `_ConTicketsEnEspera_CP45`, `_SinTurno_Rechaza`, `_Doble`, `TestReimprimirCierre_F6` | `…/servicio/cierres_test.go` (N) | `CerrarZ` / `CierreX` / `PreviaZ`: stub | ✅ |
| `TestEspera_CobrarPausadaDeTurnoAnterior_CP45` (M) | `backend/internal/pos/servicio/espera_test.go` | `CerrarZ: stub` | ✅ |
| `TestHTTP_Movimientos`, `TestHTTP_Cierres`, `TestHTTP_Caja_SinSesionYOrigenAjeno` | `backend/internal/contabilidad/adaptadores/http/caja_test.go` (N) | `404 page not found` (rutas sin montar) | ✅ |
| `TestCaja_Manejador_Imprime`, `TestCaja_Ventana`, `TestCaja_Idempotencia` | `backend/internal/hardware/servicio/manejadores_caja_test.go` (N) | `pasada 1: no había nada vencido` (sin manejador registrado para `CajaImpresionPedida`) | ✅ |
| `TestNuevosManejadores_Valida` caso "sin fuente de caja" (M) | `…/hardware/servicio/manejadores_test.go` | `NuevosManejadores no devolvió error` | ✅ |
| `TestCaja_Constantes`, `TestCajon_PayloadMovimiento` | `…/manejadores_caja_test.go` | con stubs pasan: fijan constantes y que el manejador del cajón **ya** acepta `movimiento_id` (guardia de regresión) | — |
| `TestEventos_NombresCoinciden_PosContabilidadHardware`, `TestFlujo_Retiro_PulsoYTicketInterno`, `TestFlujo_CierreZ_YReimpresion` | `backend/internal/hardware/caja_test.go` (N) + `hardware_test.go` (M: `ConOutbox` y `FuenteCaja` en `nuevoFlujo`) | `RegistrarMovimiento: stub` / `CerrarZ: stub` | ✅ |
| `TestFuenteCaja_DatosMovimiento`, `TestFuenteCaja_DatosCierre` | `backend/internal/hardware/adaptadores/contabilidad/fuente_test.go` (N) | `RegistrarMovimiento: stub` | ✅ |
| `TestCajaCierre_PuntaAPunta` | `backend/cmd/server/cierre_test.go` (N) | `POST /api/caja/movimientos = 404` | ✅ |
| `TestCajaCierre_ReinicioConOutboxPendiente` | ídem | dentro de la ventana: el pulso sale pero el ticket interno no (sin manejador); fuera: los eventos no quedan `PROCESADO` | ✅ |
| `TestCajaCierre_SinInternet` | ídem | `falta …/hardware/adaptadores/contabilidad/fuente.go` | ✅ |

`TestContabilidad_NoImportaCatalogo`, `contabilidad/dominio`, `hardware/dominio` y `migrations` siguen en verde.

### Contrato que esperan las pruebas de la tanda 2 (para dev-backend)
El detalle completo está en el comentario de cabecera de `contabilidad/servicio/caja_ayudas_test.go`, `contabilidad/adaptadores/sqlite/{movimientos,cierres}_test.go`, `contabilidad/adaptadores/http/caja_test.go`, `hardware/servicio/manejadores_caja_test.go` y `hardware/adaptadores/contabilidad/fuente_test.go`. Resumen:

**`contabilidad/dominio` (nuevo)**
```go
var ErrMovimientoNoExiste = &Error{CodigoNoExiste, "…"}
type DetalleMovimiento struct { MovimientoCaja; ProveedorNombre *string; UsuarioNombre string } // MovimientoCaja embebido
type VentasMedio struct { Medio string; MontoCentavos dinero.Centavos }        // PAGO.medio; EFECTIVO neto de vuelto
type ResumenTurno struct {
	TurnoID int64; Apertura, Hasta time.Time; Operador string; CantidadVentas int
	VentasPorMedio []VentasMedio      // solo pagos de ventas, orden por medio ASC, sin medios en cero
	Componentes    ComponentesEsperado
	Movimientos    []DetalleMovimiento // fecha_hora, id ASC
}
func (r ResumenTurno) EsperadoCentavos() dinero.Centavos // = CalcularEsperado(r.Componentes)
type CierreTurno struct { TurnoID int64; Apertura, Cierre time.Time; Operador string
	FondoFijoCentavos, EsperadoCentavos, ContadoCentavos, DiferenciaCentavos dinero.Centavos }
type PreviaCierre struct { Resumen ResumenTurno; EsperadoCentavos, ContadoCentavos, DiferenciaCentavos dinero.Centavos }
type ResultadoCierreZ struct { Resumen ResumenTurno; EsperadoCentavos, ContadoCentavos, DiferenciaCentavos dinero.Centavos
	Cierre time.Time; TicketsEnEspera int }
type ImpresionCierre struct { Resumen ResumenTurno; Cierre *CierreTurno /* nil si abierto */; TicketsEnEspera int /* congelado al cerrar */ }
```

**`contabilidad/adaptadores/sqlite.Repositorio` (nuevo)**
```go
InsertarMovimiento(ctx, q, m dominio.MovimientoCaja) (int64, error)
ObtenerMovimiento(ctx, q, id int64) (dominio.DetalleMovimiento, error)      // inexistente: ErrMovimientoNoExiste
ProveedorActivo(ctx, q, id int64) (string, error)                          // nombre; inexistente o de baja: ErrProveedorInvalido
ListarMovimientosTurno(ctx, q, turnoID int64, hasta time.Time) ([]dominio.DetalleMovimiento, error) // fecha_hora <= hasta
ResumenTurno(ctx, q, turnoID int64, hasta time.Time) (dominio.ResumenTurno, error) // PAGO.created_at y fecha_hora <= hasta; inexistente: ErrSinTurno
CerrarTurno(ctx, q, turnoID int64, esperado, contado, diferencia dinero.Centavos, cierre time.Time) error // no ABIERTO: ErrSinTurno
ContarBloqueosCierre(ctx, q) (int, error) // EnCurso con ítem activo (devuelto < cantidad) + EsperandoPago, todos los dispositivos
ContarPausadas(ctx, q) (int, error)
ListarCerrados(ctx, q, limite int) ([]dominio.CierreTurno, error) // CERRADO, más reciente primero
ObtenerCierre(ctx, q, turnoID int64) (dominio.CierreTurno, error)  // inexistente o abierto: ErrCierreNoExiste
// EfectivoEsperadoTurno ahora suma los 4 tipos de movimiento y el total sale de CalcularEsperado.
```

**`contabilidad/servicio` (nuevo)**
```go
const AccionRetiroCaja, AccionIngresoCaja, AccionPagoProveedor, AccionCierreX, AccionCierreZ, AccionCierreReimpreso // en Acciones()
const EventoCajonAperturaPedida = "CajonAperturaPedida"; EventoCajaImpresionPedida = "CajaImpresionPedida"
const VentanaCajon = 60 * time.Second; VentanaImpresion = 120 * time.Second
const ImpresionMovimiento = "MOVIMIENTO"; ImpresionCierreX = "CIERRE_X"; ImpresionCierreZ = "CIERRE_Z"
type PublicadorOutbox interface { Publicar(ctx, tx db.Ejecutor, tipo string, payload any) (int64, error); Despertar() }
func (s *Servicio) ConOutbox(pub PublicadorOutbox) *Servicio
func (s *Servicio) RegistrarMovimiento(ctx, p dominio.PedidoMovimiento) (dominio.DetalleMovimiento, error) // sesión: ErrSinDispositivo
func (s *Servicio) CierreX(ctx, imprimir bool, hasta *time.Time) (dominio.ResumenTurno, error)            // hasta nil = ahora
func (s *Servicio) PreviaZ(ctx, contado dinero.Centavos) (dominio.PreviaCierre, error)                   // no escribe nada
func (s *Servicio) CerrarZ(ctx, contado, esperadoVisto dinero.Centavos) (dominio.ResultadoCierreZ, error)
func (s *Servicio) ListarCierres(ctx, limite int) ([]dominio.CierreTurno, error)
func (s *Servicio) ReimprimirCierre(ctx, turnoID int64) error                                          // anda sin turno
func (s *Servicio) Movimiento(ctx, id int64) (dominio.DetalleMovimiento, error)                         // para FuenteCaja
func (s *Servicio) ImpresionCierre(ctx, turnoID int64, hasta *time.Time) (dominio.ImpresionCierre, error) // para FuenteCaja
```
Orden de validación en `CerrarZ` que fijan las pruebas: contado (0..máximo, `ErrContadoInvalido`) → sesión → turno abierto (`ErrSinTurno`; el segundo Z también) → bloqueos (`ErrTicketEnCurso`) → `esperado_visto` (`ErrEsperadoCambio`). Un rechazo no escribe, no publica ni despierta. Todos los efectos en una tx; `Despertar` una vez después del commit.

Payloads (JSON, fechas UTC truncadas a ms):
- `CajonAperturaPedida` (de contabilidad): `{"movimiento_id","dispositivo_id","vence_en"}`, `vence_en` = ahora + 60 s. Publicado **antes** que el ticket.
- `CajaImpresionPedida`: `{"tipo","movimiento_id"?,"movimiento_tipo"?,"turno_id","hasta"?,"reimpresion","dispositivo_id","vence_en"}`, `vence_en` = ahora + 120 s. `MOVIMIENTO` lleva `movimiento_id` y `movimiento_tipo` (para nombrar el aviso aunque venza sin leer la fuente); `CIERRE_X` lleva `hasta` (= el del resumen); `CIERRE_Z` sin `hasta`; la reimpresión con `reimpresion = true`. Ningún payload menciona el esperado.

Auditoría (Dueño, dispositivo de la sesión, sin autorizante): movimientos con entidad `movimiento_caja` y detalle `{turno_id, monto_centavos, concepto, proveedor_id}` (nulls explícitos); `CIERRE_X` `{turno_id, hasta, impreso}`; `CIERRE_Z` `{turno_id, esperado_efectivo_centavos, contado_efectivo_centavos, diferencia_centavos, pausadas}`; `CIERRE_REIMPRESO` `{turno_id}`; entidad `caja_turno`, `entidad_id` = turno.

**HTTP** (bajo `ProtegerOrigen` + `sesion.Exigir`): rutas y cuerpos del plan, con estos detalles fijados:
- `POST /api/caja/movimientos` → `201 {id, tipo, monto_centavos, concepto, proveedor_id, proveedor_nombre, fecha_hora}`; `400 datos_invalidos` con el mensaje del error de dominio (monto, concepto, `Elegí un proveedor activo.`); `GASTO`, tipo desconocido, JSON roto o decimales → `400` con `{"error":…}`.
- `resumen` = `{turno_id, apertura, hasta, operador, cantidad_ventas, fondo_fijo_centavos, ventas_por_medio:[{medio, monto_centavos}], cobros_cc_efectivo_centavos, ingresos_centavos, retiros_centavos, pagos_proveedor_centavos, gastos_centavos, devoluciones_efectivo_centavos, movimientos:[{id, tipo, monto_centavos, concepto, proveedor_id, proveedor_nombre, fecha_hora}]}`. El `cierre-x` no tiene ninguna clave que empiece con `esperado`, `diferencia` ni `contado` en todo el árbol.
- `cierre-z/previa`: cuerpo sin `contado_efectivo_centavos`, `null` o fuera de rango → `400 datos_invalidos` con el mensaje de `ErrContadoInvalido`.
- `cierre-z`: falta un campo → `400 datos_invalidos`.
- `GET /api/caja/cierres?limite=10` → lista JSON en la raíz. `POST /api/caja/cierres/{id}/reimprimir` → `202`; abierto o inexistente `404 no_existe` "Ese cierre no existe."; id no numérico `400` o `404`.

**`hardware`**
```go
// hardware/servicio
const EventoCajaImpresionPedida = "CajaImpresionPedida"; const ObjetoCaja = "caja"
type FuenteCaja interface {
	DatosMovimiento(ctx, movimientoID int64) (dominio.DatosMovimiento, error)
	DatosCierre(ctx, turnoID int64, hasta *time.Time) (dominio.DatosCierre, error)
}
// Dependencias.FuenteCaja FuenteCaja (obligatoria); func (*Manejadores) Caja() outbox.Manejador
// hardware.Registrar suma CajaImpresionPedida con Politica{MaxIntentos: MaxIntentosImpresora}
// hardware/adaptadores/contabilidad (archivo fuente.go)
func NuevaFuente(svc *contservicio.Servicio) *Fuente // implementa FuenteCaja
```
- El manejador completa `Comercio`, `Tipo` (cierre, del payload) y `Reimpresion`; la fuente no. `ImpresoMovimiento` / `ImpresoCierre` con `Config.Columnas`; con los datos de los golden sale el `.bin` byte a byte (`retiro-48`, `ingreso-48`, `pago-proveedor-48`, `cierre-x-48`, `cierre-z-faltante-48`, `cierre-z-reimpresion-48`, y `-42`).
- La fuente: `Operador` = nombre del usuario; `Concepto`/`Proveedor` vacíos si no hay; proveedor con el nombre de hoy; en un turno cerrado `Hasta` = cierre (si `hasta` es nil), importes de `caja_turno` y `TicketsEnEspera` congelado al cerrar (aunque después se cobre el pausado).
- Avisos al descartar (objeto `caja`, `DispositivoID` del payload): "No se imprimió el retiro. Revisá la impresora." / "…el ingreso…" / "…el pago a proveedor…" / "No se imprimió el Cierre X. Revisá la impresora." / "No se imprimió el Cierre Z Nº 12. Revisá la impresora y apretá F6 para reimprimir." (también en la reimpresión). Reintento con cualquier error, 6 intentos en 120 s, dedup por id en memoria, payload ilegible / sin `vence_en` / tipo desconocido → Warn y PROCESADO sin intentar.
- El Warn del descarte lleva `evento_id` y `tipo` = `CajaImpresionPedida` (lo busca `TestCajaCierre_ReinicioConOutboxPendiente`).

**`cmd/server/main.go`**: `svcContabilidad.ConOutbox(cola)` y `FuenteCaja: hwcont.NuevaFuente(svcContabilidad)`. Los paquetes del camino de caja (`contabilidad/{dominio,servicio,adaptadores/sqlite}`, `hardware/{dominio,servicio,adaptadores/contabilidad}`) no importan `net`, `net/http`, `net/url`, `crypto/tls`, etc.

### Tanda 3 — Pantalla
Comandos: `cd frontend && pnpm vitest run src/teclado src/lib/cajaApi.test.ts src/lib/proveedores.test.ts src/lib/cierre.test.ts src/stores/impresora.svelte.test.ts` y `pnpm exec playwright test e2e/caja-cierre.spec.ts`.

Vitest: **6 archivos fallan / 5 pasan; 28 pruebas fallan, 734 pasan**. Playwright (copia temporal sin modo serial para ver las 10, ya borrada): **10/10 fallan**. Todas por lo que falta, no por errores de la prueba:

| Prueba | Archivo | Falla por | OK |
| :--- | :--- | :--- | :---: |
| `teclado caja: movimientos y cierres de caja (T-PC1-18)` (19 casos) | `frontend/src/teclado/caja.test.ts` (M) | `expected 'no_disponible' to be 'abrir_retiro'` (ídem `abrir_ingreso`, `abrir_pago_proveedor`, `abrir_declaracion`, `abrir_cierre_x`, `abrir_cierre_z`, `avisar_ticket_en_curso`, `abrir_reimprimir_cierre`); `'ninguna'` en lugar de `proveedor_anterior` / `cierre_anterior`; `retiro: expected false to be true` (`ACCIONES_IMPLEMENTADAS`) | ✅ |
| `letra dentro de una ráfaga… > la misma letra fuera de la ráfaga sí es comando` (cambio a propósito: `r` → `abrir_retiro`) | ídem | `expected 'no_disponible' to be 'abrir_retiro'` | ✅ |
| `acciones de caja de T-PC1-18 habilitadas; G sigue «Próximamente»` | `frontend/src/teclado/mapa.test.ts` (M) | `retiro: … to match object { disponible: true, nota: null }` | ✅ |
| `modos: lectura en los modales de caja de T-PC1-18 (RN-15)` | `frontend/src/teclado/modos.test.ts` (M) | pasan: guardia del destino `'ignorar'` (mecanismo existente); el cableado de cada modal lo prueba la spec | — |
| `cierre: textoDiferencia…`, `textoTicketsEnEspera (CP-45)`, `textos fijos del Cierre Z` | `frontend/src/lib/cierre.test.ts` (N) | `Cannot find module './cierre'` | ✅ |
| `cajaApi: registrarMovimiento`, `cierreX`, `previaZ y cerrarZ`, `listarCierres y reimprimirCierre` | `frontend/src/lib/cajaApi.test.ts` (N) | `Cannot find module './cajaApi'` | ✅ |
| `proveedores: listarActivos`, `crear` | `frontend/src/lib/proveedores.test.ts` (N) | `Cannot find module './proveedores'` | ✅ |
| `impresora: leerAvisoImpresora con objeto caja`, `impresora store: avisos de caja` (5) y 3 aserciones existentes que suman `caja: null` | `frontend/src/stores/impresora.svelte.test.ts` (M) | `expected null to deeply equal {… objeto: 'caja'}`; `expected { ticket: null, cajon: null } to deeply equal { …, caja: null }`; `expected [] to deeply equal ['error','error']` | ✅ |
| `cierre: @PC-1 HU-18 …`, `HU-20 …`, `CP-15 …`, `Z con diferencia calculada`, `CP-45 …`, `esperado cambiado …`, `F6 …`, `RN-15 …`, `sin peticiones externas` | `frontend/e2e/caja-cierre.spec.ts` (N) | `getByRole('dialog', { name: 'Ingreso a caja' \| 'Pago a proveedor' \| 'Retiro de caja' \| 'Cierre Z' \| 'Reimprimir cierre' })` no existe. La preparación por API (cerrar el turno con previa + Z, abrir, ventas efectivo/fiado, cobro CC, 3 movimientos, esperado 1.970.000, lista de cierres) ya pasa contra el backend de la tanda 2 | ✅ |
| `cierre: Z con ticket en curso avisa y no cierra` | ídem | falta el aviso `role="alert"` «Cobrá, cancelá o poné en espera el ticket antes de cerrar.» | ✅ |

`eslint` limpio en los archivos tocados. `tsc` solo marca lo que falta del contrato (módulos `cajaApi`/`proveedores`/`cierre`, `ContextoCaja.ticketConItems`/`pagoProveedorAbierto`/`reimprimirCierreAbierto`, `ObjetoImpresora` `'caja'`).

Pruebas existentes cambiadas **a propósito** (ya no valen con T-PC1-18): `caja.test.ts` (lista de «no disponibles» sin R/Y/X/Z/F2/F6/Alt+I; bloque T-PC1-17 ya no exige F6 `no_disponible`), `mapa.test.ts` (F6 deja de ser «Próximamente»), `impresora.svelte.test.ts` (`avisos` suma `caja: null`), `e2e/caja-modos.spec.ts` (el ejemplo de tecla sin hacer pasa de R a E, recargo) y `e2e/caja-cobro.spec.ts` (F6 habilitada en la ayuda; G sigue «Próximamente»). Con el código actual las dos e2e modificadas fallarían recién al implementar si no se cambiaban.

### Contrato que esperan las pruebas de la tanda 3 (para dev-frontend)
El detalle está en la cabecera de cada archivo de prueba. Resumen:

**`frontend/src/teclado/caja.ts` + `acciones.ts`**
- `AccionCaja` suma: `'abrir_retiro' | 'abrir_ingreso' | 'abrir_pago_proveedor' | 'abrir_declaracion' | 'abrir_cierre_x' | 'abrir_cierre_z' | 'avisar_ticket_en_curso' | 'abrir_reimprimir_cierre' | 'cierre_anterior' | 'cierre_siguiente' | 'proveedor_anterior' | 'proveedor_siguiente'`.
- `ContextoCaja` suma: `ticketConItems?: boolean` (ítems activos en el ticket en curso), `pagoProveedorAbierto?: boolean`, `reimprimirCierreAbierto?: boolean` (van con `modalAbierto: true`).
- Escaneo, turno `abierto`: `retiro`→`abrir_retiro`, `ingreso_valores`→`abrir_ingreso`, `pago_proveedores`→`abrir_pago_proveedor`, `declaracion_caja`→`abrir_declaracion`, `cierre_x`→`abrir_cierre_x`, `cierre_z`→`abrir_cierre_z` o `avisar_ticket_en_curso` si `ticketConItems`. Con ticket en curso (y con texto en el campo) las otras abren igual. `reimprimir_cierres`→`abrir_reimprimir_cierre` con turno `abierto` o `sin_turno` (también con aviso visible); `cargando`/`error` → `ninguna`. Sin turno, las demás → `ninguna`. Repetida, en ráfaga, Ctrl/Meta o sin mapa → `ninguna`. En Búsqueda → `ninguna`. Todo desde el mapa (reasignable).
- Modal genérico (R, Alt+I, F2, X, Z): sin cambios (Enter confirma, Esc/Alt+V cancelan, nada mientras `enviando`). Con `pagoProveedorAbierto`: ↑/↓ (sin modificadores, también repetidas) → `proveedor_anterior`/`proveedor_siguiente`. Con `reimprimirCierreAbierto`: ↑/↓ → `cierre_anterior`/`cierre_siguiente`; con `enviando` → `ninguna`. En el cobro efectivo/fiado F6 sigue siendo `billete_2000`.
- `ACCIONES_IMPLEMENTADAS` suma `retiro`, `pago_proveedores`, `ingreso_valores`, `declaracion_caja`, `cierre_x`, `cierre_z`, `reimprimir_cierres` (no `abrir_cajon`).
- `CajaPC.svelte` marca los 7 modales nuevos como `TipoModal` `'ignorar'` (lector con «Cerrá esta ventana antes de escanear.»).

**`frontend/src/lib/cierre.ts` (N, puro)**
```ts
export type TipoDiferencia = 'sobrante' | 'faltante' | 'sin_diferencia'
export function tipoDiferencia(diferenciaCentavos: number): TipoDiferencia
export function textoDiferencia(diferenciaCentavos: number): string // 'Faltante $200' | 'Sobrante $100' | 'Sin diferencia'; formatearPantalla del absoluto; no seguro → RangeError
export function textoTicketsEnEspera(n: number): string | null      // ≤0 null; 1 'Hay 1 ticket en espera. Pasa al turno siguiente.'; N 'Hay N tickets en espera. Pasan al turno siguiente.'
export const TXT_CERRAR_CAJA = '¿Cerrar la caja? Después hay que abrirla con F.'
export const TXT_Z_CON_TICKET = 'Cobrá, cancelá o poné en espera el ticket antes de cerrar.'
```

**`frontend/src/lib/cajaApi.ts` (N)** — `crearClienteCaja(api)` con `registrarMovimiento({tipo, montoCentavos, concepto, proveedorId})` (concepto recortado; vacío → `null`), `cierreX({imprimir, hasta?})` (manda `hasta: null` si no viene), `previaZ(contado)`, `cerrarZ(contado, esperadoVisto)`, `listarCierres(limite = 10)` (`GET /api/caja/cierres?limite=10`), `reimprimirCierre(turnoId)` (POST sin cuerpo, 202 vacío → `undefined`; id no entero positivo → rechaza sin pedir). Respuestas en camelCase (`turnoId`, `montoCentavos`, `proveedorNombre`, `fechaHora`, `ventasPorMedio`, `cobrosCcEfectivoCentavos`, `esperadoEfectivoCentavos`, `ticketsEnEspera`, …). El `CierreX` devuelto no tiene ninguna clave `esperado*`/`diferencia*`/`contado*` aunque el backend la mandara. Importes no enteros seguros o campos inválidos en un 2xx → `ErrorApi('error_interno', MENSAJE_GENERICO)`. Errores HTTP: `ErrorApi` con código y mensaje del backend (la pantalla decide qué hacer con `esperado_cambio` y `ticket_en_curso`).

**`frontend/src/lib/proveedores.ts` (N)** — `crearClienteProveedores(api)` con `listarActivos()` (`GET /api/proveedores`, descarta `activo:false`, orden del backend, valida `id` entero y `nombre` no vacío) y `crear(nombre)` (`POST /api/proveedores` con `{nombre: recortado, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null}` → `{id, nombre, activo}`; 409 `nombre_repetido` «Ya hay otro con ese nombre.» llega como `ErrorApi`).

**`frontend/src/lib/impresora.ts` + `stores/impresora.svelte.ts`** — `ObjetoImpresora = 'ticket' | 'cajon' | 'caja'`; `leerAvisoImpresora` acepta `objeto: 'caja'` con `numero_ticket: 0`; `estado.avisos` arranca `{ticket: null, cajon: null, caja: null}`; `cerrarAviso('caja')`. El sonido de falla se repite si cambia el **mensaje** de caja (todas llegan con `numero_ticket` 0): retiro y después Cierre Z suenan las dos; la misma repetida no. `AvisoImpresora.svelte` muestra también el de caja (no bloquea).

**Pantalla (Playwright, `e2e/caja-cierre.spec.ts`)**
- Diálogos (`role="dialog"`, nombre): «Retiro de caja», «Ingreso a caja», «Pago a proveedor», «Declaración de caja», «Cierre X», «Cierre Z», «Reimprimir cierre». `indicador-modo` = `MODAL`; Esc vuelve a `ESCANEO` sin tocar el ticket.
- `ModalMovimientoCaja.svelte` (props sugeridas: `tipo: 'RETIRO' | 'INGRESO'`): campos «Monto» (foco) y «Concepto»; Enter → POST y cierra; error del backend en `role="alert"` dentro del modal.
- `ModalPagoProveedor.svelte`: campo «Buscar proveedor» (foco); filas `data-testid="proveedor-fila"` con `aria-selected`; Enter sobre la lista elige → `data-testid="proveedor-elegido"` y foco en «Monto»; botón «Nuevo proveedor» → campo «Nombre del proveedor» (foco) + Enter → alta y elegido (foco en «Monto»); nombre repetido → `role="alert"` «Ya hay otro con ese nombre.» sin cerrar; «Monto», «Concepto»; Enter con proveedor y monto confirma. Expone `moverSeleccion(±1)` y `confirmar()` como los modales de T-PC1-15.
- `ModalDeclaracion.svelte` (prop `modo: 'declaracion' | 'cierre_z'`): paso 1 campo «Efectivo contado» (foco), sin `declaracion-esperado`; Enter → previa → paso 2 con `declaracion-esperado`, `declaracion-contado`, `declaracion-diferencia` (texto de `textoDiferencia`) y `ResumenCierre` (`data-testid="resumen-cierre"`). F2: Enter/Esc cierran sin guardar. Z: Enter → paso 3 con `TXT_CERRAR_CAJA`; Enter → `cerrarZ` → cierra el modal, refresca el turno («Sin turno abierto», botón «Abrir turno (F)») y, si `ticketsEnEspera > 0`, muestra `textoTicketsEnEspera(n)` en el aviso de la caja. 409 `esperado_cambio` → vuelve a pedir la previa con el mismo contado y queda en el paso 2 con el resumen nuevo y el mensaje del backend en `role="alert"`.
- `ResumenCierre.svelte`: totales (fondo, ventas por medio, cobros CC, ingresos, retiros, pagos, devoluciones) y filas `data-testid="cierre-movimiento"` con concepto o proveedor e importe.
- `ModalCierreX.svelte`: al abrir `cierreX({imprimir:false})`; Enter → `cierreX({imprimir:true, hasta: <hasta recibido>})` y cierra; sin ningún texto «esperado», «diferencia» ni «contado».
- `ModalReimprimirCierre.svelte`: filas `data-testid="cierre-fila"` (más reciente primero, `aria-selected`, texto con «Nº <turno>»); ↑/↓; Enter → `reimprimirCierre(turno)` y cierra.
- Z con ticket con ítems: aviso de la caja (`role="alert"`) con `TXT_Z_CON_TICKET`, sin abrir el modal.

**Para dev-backend (impreso, sin tocar por qa):** con la decisión del orquestador sobre el plural, `hardware/dominio/cierre.go` tiene que imprimir «Hay 1 ticket en espera. Pasa al turno siguiente.» cuando N = 1 (hoy siempre plural). Los golden actuales usan N = 2 y no cambian; conviene sumar a `TestComponerCierre` el caso N = 1.

## Bitácora
| Paso | Qué | Resultado |
| :--- | :--- | :--- |
| 1 | qa, tanda 1: pruebas de migración 0008, dominio de contabilidad (validación, esperado, diferencia) y composición de impresos (interno, X/Z, golden) | `migrations`: 8 pruebas fallan por la migración que no existe (las demás en verde); `contabilidad/dominio` y `hardware/dominio`: no compilan por símbolos nuevos (lista arriba) |
| 2 | qa: ayudantes del paquete `migrations` | `cerrarTurno` (caja_test.go) ahora cierra con esperado/contado/diferencia en 0 (lo exige el trigger nuevo); `TestEsquema_TablasStrict` suma `movimiento_caja` |
| 3 | dev-backend, tanda 1: `backend/migrations/0008_movimiento_caja.sql` (tabla STRICT, checks, índice `movimiento_caja_turno_tipo`, triggers `sin_reemplazo`/`sin_update`/`sin_delete`, `movimiento_caja_turno_abierto`, `caja_turno_cierre_valido`) | `go test ./migrations/...` en verde |
| 4 | dev-backend: `contabilidad/dominio` — `movimiento.go` (`TipoMovimiento`, `MovimientoCaja`, `PedidoMovimiento`, `ValidarMovimiento`), `cierre.go` (`ComponentesEsperado`, `CalcularEsperado`, `Diferencia`), `clientes.go` (4 campos nuevos en `EfectivoEsperadoTurno`, `NuevoEfectivoEsperadoTurno`, `Componentes()`), `errores.go` (7 errores nuevos) | en verde |
| 5 | dev-backend: `hardware/dominio` — `interno.go` (`DatosMovimiento`, `ComponerMovimiento`, `ImpresoMovimiento`) y `cierre.go` (`TipoCierre`, `TotalMedio`, `MovimientoCierre`, `DatosCierre`, `ComponerCierre`, `ImpresoCierre`); reutilizan los ayudantes de `ticket.go` sin cambiarlo | en verde |
| 6 | dev-backend: golden nuevos con `-run 'TestGolden_Escpos/(retiro\|ingreso\|pago-proveedor\|cierre-)' -args -actualizar` (28 archivos) y `testdata/README.md` | `git diff --stat testdata/escpos` vacío: solo archivos nuevos (`??`), los 16 de T-PC1-17 intactos |
| 7 | dev-backend: ayudantes de prueba de otros paquetes que cerraban el turno por SQL sin importes (los 6 de "Pendiente"): se agregó `esperado_efectivo_centavos = 0, contado_efectivo_centavos = 0, diferencia_centavos = 0` al `UPDATE` (cambio mínimo, misma línea) | `contabilidad/adaptadores/sqlite`, `contabilidad/servicio`, `pos/servicio` en verde |
| 8 | Comandos: tanda 1 (88 pruebas de nivel superior, 0 fallas); `make test` (Go todo `ok`; Vitest 1090/1090; medir-ram ok); `make lint` (vet, staticcheck, build, eslint, svelte-check: 0 errores) | en verde |
| 9 | qa, tanda 2: pruebas de repositorio, servicio (movimientos, cierres, auditoría), HTTP, manejador `caja`, fuente de caja, flujo hardware, CP-45 en pos y proceso en `cmd/server` (lista y contrato arriba). Stubs temporales para verificar el motivo, ya borrados | sin código nuevo no compilan por los símbolos nuevos; con stubs, cada prueba falla por lo que falta (stub, 404, sin manejador) |
| 10 | dev-backend, tanda 2: `contabilidad/dominio` (`DetalleMovimiento`, `VentasMedio`, `ResumenTurno`, `CierreTurno`, `PreviaCierre`, `ResultadoCierreZ`, `ImpresionCierre`, `ErrMovimientoNoExiste`); `adaptadores/sqlite/movimientos.go` (insertar, obtener, listar, proveedor activo, `componentes` RN-22 compartida) y `cierres.go` (resumen por `PAGO.turno_id`, cerrar, bloqueos, pausadas, cerrados, `PausadasAlCerrar`); `EfectivoEsperadoTurno` ahora usa `componentes` + `NuevoEfectivoEsperadoTurno` | `contabilidad/...` en verde |
| 11 | dev-backend: `contabilidad/servicio` — `eventos.go`, `movimientos.go` (`RegistrarMovimiento`, `Movimiento`), `cierres.go` (`CierreX`, `PreviaZ`, `CerrarZ`, `ListarCierres`, `ReimprimirCierre`, `ImpresionCierre`), `servicio.go` (6 acciones en `Acciones()`, puerto `Repositorio` ampliado, `PublicadorOutbox`, `ConOutbox`); HTTP `caja.go` + 6 rutas en `rutas.go` | en verde |
| 12 | dev-backend: `hardware/servicio` (`FuenteCaja`, `ObjetoCaja`, `EventoCajaImpresionPedida`, manejador `Caja()` con la política del ticket, avisos de caja, `Dependencias.FuenteCaja` obligatoria), `hardware.Registrar` suma el evento, `hardware/adaptadores/contabilidad/fuente.go`, `cmd/server/main.go` (`ConOutbox(cola)`, `FuenteCaja`) | en verde |
| 13 | Comandos: tanda 2 (`go test -count=1 …`: 245 pruebas de nivel superior en esos paquetes, 0 fallas); `make test` (Go todo `ok`; Vitest 1090/1090; medir-ram ok); `make lint` (vet, vet e2e, staticcheck, build, eslint, svelte-check: 0 errores) | en verde |
| 14 | qa, tanda 3: Vitest de teclas (`caja`, `mapa`, `modos`), `cierre.ts`, `cajaApi.ts`, `proveedores.ts`, avisos de caja en el store de impresora; Playwright `caja-cierre.spec.ts` (10 flujos); ajustes a propósito en `caja-modos.spec.ts` y `caja-cobro.spec.ts` (lista y contrato arriba) | Vitest: 28 fallan por lo que falta (módulos, acciones, `caja` en avisos); Playwright: 10/10 fallan por modales/aviso inexistentes; la preparación por API ya anda |
| 15 | dev-frontend, tanda 3: `lib/cierre.ts` (diferencia, tickets en espera, textos fijos), `lib/cajaApi.ts` (6 operaciones, validación de 2xx, X sin claves de esperado), `lib/proveedores.ts` (`crear` con el cuerpo completo y nulls), `lib/impresora.ts` + `stores/impresora.svelte.ts` + `AvisoImpresora.svelte` (objeto `caja`; suena si cambia el mensaje de caja), `teclado/caja.ts` (12 acciones y 3 flags) y `acciones.ts` (7 acciones), componentes `ModalMovimientoCaja`, `ModalPagoProveedor` (buscar → alta → datos), `ModalDeclaracion` (F2/Z en tres pasos, reintento de la previa con 409 `esperado_cambio`), `ResumenCierre`, `ModalCierreX`, `ModalReimprimirCierre`; `CajaPC.svelte` (un `modalCaja` por vez, tipo `'ignorar'` para el lector, aviso de Z con ticket, refresco del turno y aviso de tickets en espera tras el Z) | ver paso 16 |
| 16 | Comandos: tanda 3 (Vitest `src/teclado` + `cajaApi`/`proveedores`/`cierre`/`impresora`: 803 en verde; Playwright `caja-cierre.spec.ts` 10/10); `make test` (Go todo `ok`; Vitest 1171/1171; medir-ram ok); `make lint` (vet, vet e2e, staticcheck, build, eslint, svelte-check: 0 errores); `make test-e2e` (semilla ok; Playwright 94/94) | en verde |
| 17 | dev-backend (ajuste F3): `hardware/dominio/cierre.go` imprime en singular «Hay 1 ticket en espera. Pasa al turno siguiente.» cuando `TicketsEnEspera == 1` (N > 1 mantiene plural; golden con N = 2 intactos) y subtest `CP-45 un ticket en espera en singular` en `cierre_test.go` | `go test -count=1 ./internal/hardware/dominio/...` en verde |

### Revisión de los golden nuevos
- Tickets internos (`retiro`, `ingreso`, `pago-proveedor`): encabezado del comercio, separador, título centrado en negrita, `05/12/2026 14:30` (Buenos Aires), `Operador: Dueño`, separador, `Monto … $X` en negrita, `Proveedor:` solo en el pago, `Concepto:`, separador, corte. Sin "Ticket Nº", sin leyenda fiscal, sin `ESC p`, un solo `GS V 66 0`.
- Cierres: título (`CIERRE X` / `CIERRE Z Nº 12`), `REIMPRESIÓN` centrado en negrita solo en la reimpresión, `Apertura`/`Hasta` (X) o `Cierre` (Z), operador, fondo, cantidad de ventas, ventas en efectivo y fiado, cobros CC, ingresos, retiros, pagos a proveedores, bloque "Movimientos" con `  Ingreso: Cambio del banco`, `  Retiro: Depósito en el banco`, `  Pago: Distribuidora Sur` y su importe a la derecha. Solo Z: esperado, contado y `Faltante $200,00` / `Sobrante $100,00` en negrita, y "Hay 2 tickets en espera. Pasan al turno siguiente." (parte por palabra en 42). El X no tiene esperado, contado ni diferencia.
- PC858 verificado en el `.bin`: `é` 0x82, `ó` 0xA2, `ñ` 0xA4, `º` 0xA7, `Ó` 0xE0; ningún otro byte ≥ 0x80.

## Desvíos del plan
| Desvío | Motivo | ¿Visible para el Dueño? | Aprobado |
| :--- | :--- | :--- | :--- |
| `ImpresoMovimiento` e `ImpresoCierre` además de `Componer*` | Mismo patrón que `ImpresoTicket`; los golden comparan bytes | No | — |
| `NuevoEfectivoEsperadoTurno` y `Componentes()` | Única forma de probar en el dominio que el total sale de `CalcularEsperado` | No | — |
| `TestErroresCaja_CodigosYMensajes` (no estaba en la tabla) | Fija códigos de API del plan (`ticket_en_curso`, `esperado_cambio`, `no_existe`) y el texto del supuesto 2 | No | — |
| CHECK de `concepto` con `length BETWEEN 1 AND 80` (no solo ≤ 80) | El dominio guarda `NULL` si el concepto queda vacío; la base no acepta `''` | No | — |
| Ticket interno: "Monto" en negrita; concepto y proveedor parten por palabra hasta 4 renglones | Legibilidad; las pruebas piden no perder palabras y no pasar el ancho | Sí (impreso) | — |
| Cierre: bloque "Movimientos" con rótulo corto por tipo (`Ingreso:`, `Retiro:`, `Pago:`, `Gasto:`); en el pago, el proveedor en lugar del concepto; "Faltante"/"Sobrante"/"Sin diferencia" en negrita; aviso "Hay N tickets en espera. Pasan al turno siguiente." | Detalle de la propuesta 0010 no fijado por las pruebas; texto del aviso igual al del plan (pantalla) | Sí (impreso) | — |
| Ventas por medio: efectivo y fiado siempre; otros medios (`TRANSFERENCIA`, `QR`, `TARJETA`) solo si vienen, con rótulo propio | Las etapas siguientes suman medios; hoy solo hay efectivo y fiado | No (hoy) | — |
| Ayudantes de prueba de `contabilidad/adaptadores/sqlite`, `contabilidad/servicio` y `pos/servicio` editados por dev-backend | Pedido del orquestador: el trigger nuevo los rompía; cambio mínimo (tres importes en 0) | No | — |
| El adaptador SQLite de `EfectivoEsperadoTurno` todavía no suma movimientos ni usa `NuevoEfectivoEsperadoTurno` | Es de la tanda 2 (repositorio); resuelto en el paso 10 | No | — |
| Tanda 2: el proveedor de las pruebas de contabilidad se da de alta por SQL, no "por el repositorio de catálogo" | `TestContabilidad_NoImportaCatalogo` prohíbe importar catálogo también en pruebas; el alta por API de catálogo se prueba en `cmd/server` (`POST /api/proveedores`) | No | — |
| Tanda 2: `movimiento_tipo` en el payload de `CajaImpresionPedida` (además de `tipo` = `MOVIMIENTO`) | El aviso tiene que nombrar "el retiro" / "el ingreso" / "el pago a proveedor" aun cuando el evento vence sin leer la fuente | No | — |
| Tanda 2: tipos y métodos que el plan no nombraba: `DetalleMovimiento`, `VentasMedio`, `CierreTurno`, `PreviaCierre`, `ResultadoCierreZ`, `ImpresionCierre`, `ErrMovimientoNoExiste`; `Repositorio.ObtenerMovimiento`/`ObtenerCierre`; `Servicio.Movimiento`/`ImpresionCierre` (en lugar de `ResumenDeTurno`) | Hacen falta para la fuente de caja (ticket interno por id, Z con importes congelados y tickets en espera del cierre) | No | — |
| Tanda 2: detalle de `CIERRE_Z` con sufijo `_centavos` (`esperado_efectivo_centavos`, …) en lugar de `esperado`, `contado`, `diferencia` | Igual que el resto de los importes del sistema | No | — |
| Tanda 2: pruebas del manejador `caja` en `manejadores_caja_test.go` (N) en lugar de sumar a `manejadores_test.go`; `TestAcciones_IncluyeCaja` en `auditoria_caja_test.go` en lugar de `servicio_test.go`; flujo de punta a punta de hardware en `hardware/caja_test.go` (N) | Archivos más chicos; `manejadores_test.go` solo suma `FuenteCaja` a `nuevoEntornoHW` y el caso "sin fuente de caja"; `hardware_test.go` solo cablea `ConOutbox` y `FuenteCaja` en `nuevoFlujo` | No | — |
| Tanda 2: `cmd/server` espera el efecto del worker (tick real de 1 s) con un sondeo acotado de 10 s (`esperarQue`, ticker de 20 ms) y lee el outbox con una conexión `mode=ro` aparte | El proceso usa el reloj real; no hay `time.Sleep` | No | — |
| Tanda 2: `TestCajaCierre_SinInternet` es estático (los paquetes del camino de caja no importan red de cliente) + el flujo de `PuntaAPunta` sin servicios externos | No hay un mecanismo existente para interceptar marcados de red en el proceso; el proxy por variables de entorno queda cacheado por proceso | No | — |
| Tanda 2 (dev): `cmd/server/cierre_test.go` corregido en dos líneas: el byte de "Depósito" es `ó` = 0xA2 (la prueba buscaba 0x82, que es `é`), y el alta de proveedor manda los 6 campos (`cuit`, `telefono`, `contacto`, `dias_visita`, `notas` en `null`) porque `POST /api/proveedores` exige el cuerpo completo (T-PC1-05 b) | Errores de la prueba, no del contrato. **Aviso para la tanda 3:** `proveedores.ts crear(nombre)` tiene que mandar el cuerpo completo con nulls | No | — |
| Tanda 2 (dev): `Repositorio.PausadasAlCerrar` (no estaba en el contrato) lee `pausadas` del detalle de la auditoría `CIERRE_Z` del turno | Los tickets en espera "congelados al cerrar" no tienen columna en `caja_turno` (7.2); la auditoría de la misma tx es la única fuente sin agregar columnas | No | — |
| Tanda 2 (dev): `PreviaZ` no exige sesión (solo lee); `ListarCierres` con límite ≤ 0 usa 10 y tope 100; `GET /api/caja/cierres?limite=` no numérico o ≤ 0 → `400`; `reimprimir` con id no numérico → `404 no_existe` | Detalles no fijados por el plan | No | — |
| Tanda 2 (dev): impreso de caja con `tipo` desconocido → Warn y PROCESADO **sin aviso** a la caja (antes de mirar la ventana); avisos de reintento/recuperación de caja: "No se pudo imprimir el retiro. Reintentando…" / "Se imprimió el retiro." (ídem ingreso, pago a proveedor, Cierre X, Cierre Z Nº N) | Las pruebas fijan solo el texto del descarte | Sí (avisos) | — |
| Tanda 3: `src/lib/cierre.test.ts` (N) para los textos puros de la diferencia, el aviso de tickets en espera y la confirmación del Z (el plan los ponía en `cajaApi.test.ts`) | Pedido del orquestador: función pura en `lib/cierre.ts` | No | — |
| Tanda 3: aviso de tickets en espera en singular con N = 1 («Hay 1 ticket en espera. Pasa al turno siguiente.») | Decisión del orquestador; ajustado en pantalla y en el impreso (`hardware/dominio/cierre.go`, paso 17) | Sí (pantalla e impreso) | — |
| Tanda 3: Z en tres pasos (contado → resumen → «¿Cerrar la caja?…» → cierra) | El plan pone la pregunta después del Enter del resumen; el cierre es irreversible | Sí | — |
| Tanda 3: acciones de teclado nuevas no nombradas en el plan (`avisar_ticket_en_curso`, `proveedor_*`, `cierre_*`) y flags `ticketConItems`, `pagoProveedorAbierto`, `reimprimirCierreAbierto` | La decisión de Z con ticket y la navegación de listas quedan puras y probadas con Vitest | No | — |
| Tanda 3: e2e `caja-modos` (ejemplo de tecla sin hacer pasa de R a E) y `caja-cobro` (F6 habilitada en la ayuda) | Ya no valen con T-PC1-18 | No | — |
| Tanda 3 (dev): `caja.test.ts` «acciones implementadas en T-PC1-16» (lista exacta de `ACCIONES_IMPLEMENTADAS`) suma las 7 acciones de T-PC1-18 | El qa no la había ajustado y contradecía el contrato de la tanda 3 (la otra prueba exige las 7) | No | — |
| Tanda 3 (dev): `ModalPagoProveedor` con botón «Cambiar» en el paso de datos (vuelve a la lista) y textos de error locales «Elegí un proveedor.», «No hay proveedores que coincidan.», «No hay proveedores. Creá uno con «Nuevo proveedor».»; los modales de monto avisan «Ingresá un monto mayor a $0.» y el F2/Z «Ingresá el efectivo contado.» si el texto no se entiende (antes de pedir al backend) | Detalle no fijado por el plan; mismo criterio que el cobro CC (T-PC1-15) | Sí (textos menores) | — |
| Tanda 3 (dev): `ResumenCierre` en pantalla con los mismos rótulos que el impreso (efectivo y fiado siempre; gastos solo si hay; movimientos con hora y `Ingreso:`/`Retiro:`/`Pago:`); la lista de F6 muestra fecha del cierre y la diferencia («Faltante $200») | La API de la lista trae la diferencia; ya es posterior al arqueo | Sí | — |
| Tanda 3 (dev): sin mensaje de confirmación en pantalla después de un movimiento, del X impreso o de la reimpresión del Z (el modal se cierra; la impresora y el cajón son la confirmación, y una falla llega por el aviso de caja) | El plan no lo pide | No | — |

## Pendiente para la tanda 2 (aviso del qa) — resuelto en el paso 7
El trigger `caja_turno_cierre_valido` va a romper pruebas de otros paquetes que cierran el turno por SQL solo con `cierre` (sin los tres importes). Hay que pasarles `esperado_efectivo_centavos = 0, contado_efectivo_centavos = 0, diferencia_centavos = 0` (o los valores reales):
- `backend/internal/contabilidad/adaptadores/sqlite/clientes_test.go:264`
- `backend/internal/contabilidad/servicio/ayudas_test.go:264` (`cerrar`)
- `backend/internal/pos/servicio/reimpresion_test.go:206`
- `backend/internal/pos/servicio/espera_test.go:88` y `:563`
- `backend/internal/pos/servicio/ticket_test.go:296`
