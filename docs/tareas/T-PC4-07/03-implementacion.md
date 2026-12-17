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

## Tanda 2 — código de Go (rol dev-backend, F3)
- Nuevo: `migrations/0036_cliente_plazo_dias.sql`, `contabilidad/dominio/antiguedad.go` (`CalcularAntiguedad`, clasifica por signo, ajuste con venta baja su cargo, resto FIFO, días con `CalcularDiasDeudaBA`).
- Modificado: `dominio/clientes.go` (plazo, validación 1–365), `sqlite/clientes.go` (`plazo_dias` en insertar, actualizar con `CambiarPlazo` y los 3 SELECT; `MovimientosParaAntiguedad`), `servicio/servicio.go` (puerto y `ConPlazoFiado`, nil o fuera de rango = 30), `servicio/clientes.go` (`conAntiguedad` con el `q` de cada operación; `ListarDeudores(ctx, minDias, orden)`), `http/clientes.go` (`plazo_dias` ausente/null/número con `json.RawMessage`, `orden`, salida nueva), `shared/flags` (`FiadoPlazoDias`, opcional, 1–365, catálogo PC-4 editable al instante), `config/features.json`, `cmd/server/main.go` (`ConPlazoFiado` después de `vigentes`).
- Desvíos: ninguno de diseño. `ResumenClienteEn` (puerto de pos) no calcula antigüedad (no está en el plan).
- Arreglos mínimos a pruebas (errores de armado, sin debilitar nada): `migrations/clientes_cc_pagos_test.go` suma la columna `plazo_dias` a `cliente` (10 columnas); `pos/servicio/cobro_vencido_test.go` convierte `monto` a `dinero.Centavos` (no compilaba); `sqlite/clientes_test.go` abre un turno para los CARGO/PAGO (CHECK de `movimiento_cc` exige `turno_id`).
- Resultado: `make test` y `make lint` en verde.

## Modo frontend — tanda 1: pruebas rojas
Archivos (solo pruebas y datos de prueba; sin código de `src/`):
- `frontend/src/lib/fixtures/clienteAntiguedad.json` (copiado de `TestHTTP_ClienteAntiguedadYPlazo`, CP-62).
- `frontend/src/lib/clientesApi.test.ts` (+8 casos), `whatsapp.test.ts` (+4, CP-63) y `clientesVista.test.ts` (+12; se saca la prueba de `textoDiasDeuda`; el fixture `cliente()` suma `plazoDias`, `plazoEfectivoDias` y `antiguedad`).
- `frontend/e2e/clientes-vencido.spec.ts` (8 casos: Deudores 1366/1920, Filtro, Vacía, Error, backend real con (1), plazo y ClienteVencido).
- Ajustes: `gestion-diseno-b.spec.ts` y `caja-clientes.spec.ts` (`filtro-mas-30-dias`, clic en la fila, sin «Hoy»).

Rojo confirmado (`pnpm vitest run` de los tres archivos): 24 fallos nuevos por el motivo correcto: `plazoDias`/`antiguedad` `undefined`, ruta sin `&orden=`, `plazo 0/366` sin error previo, y `urlWhatsAppRecordatorio`, `celdaTramo`, `insigniaVencidoFila`, `textoAvisoVencido`, `textoVacioDeudores`, `parsearPlazo`, `indicacionPlazo` y `plazoGeneral` que no existen. El e2e compila (`playwright test --list`: 8 tests); no se corrió.

Contratos que las pruebas fijan donde el plan no daba la firma (dev puede pedir cambiarlos):
- `celdaTramo(centavos: number | null): string`; `insigniaVencidoFila(a: Antiguedad | null)`; `textoAvisoVencido(a: Antiguedad | null, saldo?)`.
- `parsearPlazo(txt)` devuelve `{ ok: true, valor: number | null } | { ok: false, error: string }`.
- `indicacionPlazo(null)` = «General»; `plazoGeneral(clientes)` = plazo efectivo del primer cliente sin plazo propio, o `null`.
- `Antiguedad` se exporta de `clientesApi.ts`. El campo «Plazo de pago (días)» usa `placeholder="30 (general)"`.

## Modo frontend — tanda 1: verde
Código: `clientesApi.ts`, `clientesVista.ts`, `whatsapp.ts`, `ListaClientes.svelte`, `ModalCliente.svelte`, `ClienteFicha.svelte`, `ModalAsignarCliente.svelte`. No se tocó `backend/`, `CajaPC`, `components/caja/` ni configuración. Las pruebas rojas no se cambiaron.

- `make test-frontend`: 127 archivos y 3746 pruebas en verde; eslint y svelte-check con 0 errores y 0 avisos.
- `make test-e2e SPEC="e2e/clientes-vencido.spec.ts e2e/gestion-diseno-b.spec.ts e2e/caja-clientes.spec.ts"`: 17 de 17 en verde (8 de `clientes-vencido`).
- Capturas (1366×768, y Deudores también a 1920×1080) en `$TMPDIR/capturas-t1/`, sacadas con una spec temporal que ya se borró.

Desvíos del plan:
1. `ClienteFicha` pide `clientesApi.obtener(id)` junto con `listarMovimientos(id)` y toma el cliente del primero: la spec parcha `GET /api/clientes/{id}` y no la ruta de movimientos. El plan no lo decía.
2. Los filtros «Más de 30 días» y «Más de 60 días» son botones con `aria-pressed` propios (como el chip de 7 días que había); el orden usa `Chips` (`role=radio`), no `aria-pressed`.
3. `mapearAntiguedad` también da `null` si falta `dias_deuda_mas_vieja` o si algún tramo no es entero seguro. Con saldo ≤ 0 no exige que los tramos sumen.
4. Si el JSON no trae `plazo_dias` ni `plazo_efectivo_dias` (fixtures viejos), el mapeador deja `null`.
5. En las capturas de Deudores, las tarjetas muestran los números de la base de e2e, no los del dibujo (diferencia 1 del plan).
6. Ruta del error de plazo: debajo de la grilla, en las dos columnas (como `ClienteEditarPlazoError`).
7. Pendiente para el comparador (`disenador`): el modal de cliente usa los tamaños de campo de `campo-chico` y no los 56 px del dibujo de plazo.
Correcciones de la comparación (tanda 1): nombre del deudor 17 px/600, teléfono 14 px/700, «—» de los tramos en `tinta-3`, «Reintentar» en `error-texto` con borde currentColor y borde de 2 px en el plazo con error (el alto de 56 px ya era el de los demás campos).
Capturas rehechas con `animations: 'disabled'`, mouse fuera, tarjetas mockeadas ($44.071,50 / 6 / 48, solo en las capturas), DeudoresFiltro con 30 días + mayor saldo (Rosa, María, Juan, Carlos) y DeudoresError sin filtro de días.
Verde otra vez: 3746 pruebas de Vitest y 17 e2e de las tres specs; la spec temporal de capturas se borró.

## Modo frontend — tanda 3: plazo del fiado en Opciones (zona `pantalla-configuracion`, 2026-12-17, carril c3)
- Rojo primero: `src/components/configuracion/Flags.test.ts` (nuevo, 4 casos; 2 fallaban sin el campo) y un caso nuevo en `e2e/configuracion.spec.ts` (rangos 0, 366, «1,5» y «abc» con el error bajo el campo y sin PIN; 45 con PIN, `GET /api/configuracion` da 45, sin aviso de reinicio, la ficha de un cliente sin plazo propio muestra «45 (general)»; al final vuelve al valor original).
- Código: `Flags.svelte` suma «Plazo de pago del fiado (días)» (`flag-fiado_plazo_dias`, id `flag-plazo-fiado`) en la tercera fila, a la izquierda, con `CampoGestion` (error «✕ El plazo de pago tiene que estar entre 1 y 365 días.» bajo el campo, `aria-invalid`, `aria-describedby`). Reusa `parsearPlazo` y `MENSAJE_PLAZO` de `clientesVista`; vacío también es error (el general es obligatorio). Se manda con el resto de los flags en «Guardar · PIN» solo si el catálogo lo trae editable.
- Comparación contra `almacen/render/ConfigOpcionesPlazo.png` (captura propia a 1366×768, `$TMPDIR`): igual en el contenido. Corregido: el `mt-[0.5em]` de la fila de casillas (8 px de más; el dibujo no lo tiene). Queda la diferencia ya listada del marco de gestión (barra lateral y botón «Guardar · PIN» en Mostrador).
- Verde: `make test-frontend` 147 archivos / 4022 pruebas, eslint y svelte-check 0/0; `make test-e2e SPEC="e2e/configuracion.spec.ts"` 7/7 y `e2e/gestion-diseno-c.spec.ts` 8/8.

## Tanda 2: zona `caja` (aviso de vencido en la banda del cliente)
- Archivos: `frontend/src/lib/vencidoCaja.ts` (+ `.test.ts`, 5 pruebas), `frontend/src/views/CajaPC.svelte` (cableado con `$effect`), `frontend/src/components/caja/CajaTicket.svelte` (insignias `aviso-deuda-cliente` «Debe $X» y `aviso-vencido-cliente`), `frontend/e2e/caja-cliente-vencido.spec.ts` (5 casos; el primero saca la captura).
- Pruebas: Vitest 4073/4073 (154 archivos); e2e `caja-cliente-vencido` + `caja-clientes` + `clientes-vencido` = 18/18.
- Desvíos: los casos 2 y 3 usan una Coca-Cola en vez de un genérico de importe libre (límite $10.000 con saldo $9.000 para que pida PIN). El spec nuevo usa nombres sin «Juan»/«María» para no pisar las filas que busca `caja-clientes.spec.ts`. `aviso-deuda-cliente` pasó del recuadro «Deuda en cuenta corriente: … (límite …)» a la insignia «Debe $X» (con «· pasó el límite» en rojo), como dice el plan; las aserciones existentes siguen en verde.
