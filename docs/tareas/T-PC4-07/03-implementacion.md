# Implementación — T-PC4-07 Antigüedad del fiado y saldo vencido

## Tanda 1 — pruebas de Go (rol qa-pruebas, F3, antes del código)

Solo archivos `*_test.go` (más una edición mínima de pruebas existentes, abajo). Cada prueba cita RF/CP en su encabezado.

| Prueba | Archivo | Rojo por |
| :--- | :--- | :--- |
| `TestCalcularAntiguedad_{CP62,BordePlazo,DiaCalendarioBA,SinDeuda,PorSigno,AjusteDevolucion,EmpateYOrden,TramosSumanSaldo}` | `contabilidad/dominio/antiguedad_test.go` | compilación (`dominio.Antiguedad`) |
| `TestValidarCliente_Plazo` | `contabilidad/dominio/clientes_test.go` | compilación (`PlazoDias`, `CambiarPlazo`) |
| `TestMigracion0036_{PlazoDias,ExistentesEnNull}` | `migrations/cliente_plazo_test.go` | aserción (falta 0036 / columna) |
| `TestRepositorio_PlazoYMovimientosAntiguedad` | `contabilidad/adaptadores/sqlite/clientes_test.go` | compilación |
| `TestServicio_{ActualizarSinPlazoNoLoToca,TramosSumanSaldoSQL,DevolucionFiadoTramosExactos,DeudoresOrden,DeudoresOrdenDesempate,MinDiasSobreDeudaMasVieja,PlazoGeneralEnCaliente,CobroCCAntiguedadEnTx}` | `contabilidad/servicio/antiguedad_test.go` | compilación |
| `TestHTTP_ClienteAntiguedadYPlazo` | `contabilidad/adaptadores/http/clientes_test.go` | aserción (faltan campos, sin `orden`) |
| `TestCobroFiado_ConVencido_CP63` | `pos/servicio/cobro_vencido_test.go` | compilación (`Cliente.Antiguedad`) |
| `TestFlags_FiadoPlazoDias` | `shared/flags/flags_test.go` | compilación (`Features.FiadoPlazoDias`) |
| `TestConfiguracion_GuardarPlazoFiado` | `shared/configuracion/servicio_test.go` | compilación |
| `TestServer_DeudoresPlazoDeFeatures` | `cmd/server/clientes_test.go` | aserción (`unknown field "fiado_plazo_dias"` / sin `plazo_efectivo_dias`) |

Confirmado el rojo de migraciones, HTTP y `cmd/server` (corren y fallan por aserción). Los demás paquetes no compilan hasta que exista el código de producción (`go vet` lo confirma). La confirmación completa queda para el orquestador cuando dev termine.

## Firmas asumidas (el código tiene que cumplirlas)
- `dominio.Antiguedad{Tramo0a30Centavos, Tramo31a60Centavos, TramoMas60Centavos, VencidoCentavos dinero.Centavos; DiasDeudaMasVieja int; DeudaMasViejaDesde *time.Time}`; `CalcularAntiguedad(movs []MovimientoCC, plazoDias int, ahora time.Time) Antiguedad` (valor, sin error; no exige orden de entrada).
- `Cliente.PlazoDias *int`, `Cliente.PlazoEfectivoDias int`, `Cliente.Antiguedad dominio.Antiguedad` (valor); `DatosCliente.PlazoDias *int`, `DatosCliente.CambiarPlazo bool`. `ValidarCliente` valida 1–365 (error `datos_invalidos`, mensaje «El plazo de pago tiene que estar entre 1 y 365 días.»); el repo `InsertarCliente/ActualizarCliente` guardan `plazo_dias` (actualizar solo con `CambiarPlazo`).
- `(*Repositorio).MovimientosParaAntiguedad(ctx, q, ids []int64) (map[int64][]dominio.MovimientoCC, error)`: fecha_hora ASC, id ASC, solo los ids pedidos.
- `(*Servicio).ConPlazoFiado(func() int)` (nil = 30); `ListarDeudores(ctx, minDias int, orden string)`: `""`/`"saldo"` o `"antiguedad"`; otro valor y `minDias < 0` dan `datos_invalidos`. `min_dias` filtra por `DiasDeudaMasVieja`; `Deudor.DiasDeuda` sigue siendo el del último movimiento.
- `flags.Features.FiadoPlazoDias int` (`fiado_plazo_dias`), opcional (ausente = 30), 1–365; catálogo `{PC-4, editable, AplicaInstante}`.
- JSON de cliente: `plazo_dias`, `plazo_efectivo_dias`, `antiguedad{tramo_0_30_centavos, tramo_31_60_centavos, tramo_mas_60_centavos, vencido_centavos, dias_deuda_mas_vieja, deuda_mas_vieja_desde}`; deudores: `min_dias` inválido (negativo o no número) → «Los días mínimos no son válidos.»; `orden` inválido → «El orden de la lista no es válido.».

## Pruebas existentes tocadas (cambio de contrato, no se debilitó nada)
- `contabilidad/servicio/clientes_test.go`: las dos llamadas a `ListarDeudores` pasan `""` como `orden`.
- `shared/flags/flags_test.go`: `features105` y `esperado105` suman `fiado_plazo_dias: 30` (10.5 lo lista); `edicion_test.go`: el catálogo lo espera editable al instante.
- Pendiente para dev: `config/features.json` con `"fiado_plazo_dias": 30` y `contabilidad/adaptadores/sqlite/clientes_test.go:72` comenta la firma vieja (solo comentario).
