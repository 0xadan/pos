# Plan — T-PC4-07 Antigüedad del fiado y saldo vencido

Estado: **aprobado (Dueño delegado)** (v2: cambios del abogado del diablo aplicados)

## Resumen (lo que ve el Dueño)
- Cada cliente con deuda trae su saldo repartido en tramos (0–30, 31–60 y más de 60 días) y el **saldo vencido** según su plazo. El plazo es el general `fiado_plazo_dias` (30) o uno propio del cliente. Se calcula al vuelo, sin internet y sin tocar los movimientos.
- La lista de deudores de RF-71 se pide ordenada por la deuda más vieja (`orden=antiguedad`). El cobro de cuenta (`Alt+W`) conserva su orden por saldo. La búsqueda de `W` y la ficha traen el monto vencido para el aviso, que no bloquea: el límite sigue pidiendo PIN como hoy.
- Modo backend: se cierra Go + API. La pantalla queda diferida (tramos, «Vencido», aviso, `wa.me`, campo de plazo).
- Se prueba con `make test`: tabla del cálculo con CP-62, integración SQLite, HTTP y flags. No hay e2e nuevo porque no hay pantalla.
- **Riesgo: alto** (migración y cálculo de dinero). Cabe en una sesión.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0036_cliente_plazo_dias.sql` | nuevo | `ALTER TABLE cliente ADD COLUMN plazo_dias INTEGER CHECK (plazo_dias IS NULL OR plazo_dias BETWEEN 1 AND 365)` (7.2) |
| `backend/internal/contabilidad/dominio/antiguedad.go` | nuevo | `Antiguedad` y `CalcularAntiguedad(movs, plazoDias, ahora)` (RF-86); días con `CalcularDiasDeudaBA` |
| `backend/internal/contabilidad/dominio/clientes.go` | modif. | `DatosCliente.PlazoDias *int` + `CambiarPlazo bool` (cero = no cambia); `Cliente.PlazoDias *int`, `PlazoEfectivoDias int`, `Antiguedad`; validación 1–365 |
| `backend/internal/contabilidad/adaptadores/sqlite/clientes.go` | modif. | `plazo_dias` en insertar, en actualizar (solo con `CambiarPlazo`) y en los 3 SELECT; `MovimientosParaAntiguedad(ctx, q, ids)` |
| `backend/internal/contabilidad/servicio/servicio.go` | modif. | Puerto `Repositorio.MovimientosParaAntiguedad`; `ConPlazoFiado(func() int)` (nil = 30, el valor por defecto de 10.5) |
| `backend/internal/contabilidad/servicio/clientes.go` | modif. | `conAntiguedad(ctx, q, []Cliente)` con el `q` de cada operación (lector o tx) en Crear, Obtener, Listar, Actualizar, Movimientos, Deudores y CobrarCC; `ListarDeudores(ctx, minDias, orden)` |
| `backend/internal/contabilidad/adaptadores/http/clientes.go` | modif. | `plazo_dias` en POST/PUT (PUT: ausente = no cambia, `null` = general); `orden` en deudores; salida con `plazo_dias`, `plazo_efectivo_dias`, `antiguedad` |
| `backend/internal/shared/flags/{flags,catalogo}.go` | modif. | `FiadoPlazoDias` (`fiado_plazo_dias`): si falta vale 30 (única clave opcional en `exigirCampos`); fuera de 1–365 da error; catálogo `{"fiado_plazo_dias","PC-4",true,AplicaInstante}` |
| `config/features.json` | modif. | `"fiado_plazo_dias": 30` |
| `backend/cmd/server/main.go` | modif. | `svcContabilidad.ConPlazoFiado(func() int { return vigentes.Actual().FiadoPlazoDias })` (después de crear `vigentes`) |

`pos` no cambia: el PIN del límite es el de PC-1 y no mira el vencido.

## Diseño
- **Módulo:** `contabilidad` (cliente y cuenta corriente), más `shared/flags` para el plazo general. No hay puertos externos nuevos: todo es local (offline por construcción).
- **Datos:** migración `0036` (reservada). Es la columna de 7.2 tal cual, sin ADR. No se tocan `movimiento_cc` ni `imputacion_cc` (solo agregado). El cálculo no se guarda. Usa el índice `movimiento_cc_cliente_fecha (cliente_id, fecha_hora, id)`.
- **Cálculo (`CalcularAntiguedad`; huecos 1 y 2 → opción a):**
  1. Clasifica por **signo del importe** (RN-01), no por tipo: `monto > 0` es cargo y `monto < 0` es crédito. Un `SALDO_INICIAL` negativo (a favor) es crédito.
  2. Cada `AJUSTE` negativo con `venta_id` descuenta primero del `CARGO` del mismo cliente con ese `venta_id`, hasta lo que le quede pendiente. El resto va al pozo.
     - Verificado: `pos/servicio/devolucion.go` pasa `VentaID: &ventaID` con `ventaID := v.ID` (la venta original) y `RegistrarDevolucionEnTx` lo copia al `AJUSTE`.
     - Las devoluciones de seña o envase llevan `venta_id` nil y no generan fiado.
  3. Pozo = resto de esos ajustes + los demás créditos. Se descuenta de los cargos de más viejo a más nuevo (`fecha_hora`, `id`).
  4. Con saldo ≤ 0 todo da cero. Si no, cada parte pendiente cae en su tramo según los días de calendario de Buenos Aires (`0–30`, `31–60`, `>60`) y es vencida si los días superan el plazo. Fecha futura = 0 días.
     - Verificado: `CalcularDiasDeudaBA` pasa las dos fechas a `America/Argentina/Buenos_Aires` y resta fechas de calendario, no horas.
  5. Invariante: los tramos suman el saldo (enteros, sin redondeo). `DiasDeudaMasVieja` son los días del cargo pendiente más viejo.
- **Límite conocido (según el maestro):** un `AJUSTE` positivo es un cargo y cuenta desde su propia fecha, como dice RF-86 («días desde la fecha de su cargo»). No hereda la fecha de una deuda anterior.
- **Plazo efectivo:** `cliente.plazo_dias` si no es NULL; si no, el `fiado_plazo_dias` vigente, que se lee en cada llamada (cambio en caliente). Rango 1–365 (hueco 4: a).
- **Deudores (hueco 5):**
  - La consulta SQL actual no se recorta: es `HAVING saldo > 0` sin `LIMIT`, y el filtro se aplica en Go después de calcular. Se agrega el cálculo de antigüedad y se filtra al final.
  - `min_dias` filtra por `dias_deuda_mas_vieja`.
  - Orden por defecto (`orden` ausente o `saldo`): `saldo DESC, id ASC`, igual que hoy (`Alt+W`).
  - Con `orden=antiguedad`: `dias_deuda_mas_vieja DESC, saldo DESC, id ASC` (lista de RF-71).
  - `dias_deuda` y `ultimo_movimiento` quedan.
- **Escritura:**
  - `POST /pagos`, `POST` y `PUT` de cliente calculan la antigüedad dentro de la misma transacción de escritura, antes del commit (lee con el `tx`, no con el pool de lectura).
  - Edición del plazo (hueco 3: a): sin PIN ni auditoría, igual que el límite.
  - Cambiar `fiado_plazo_dias` va por Configuración, con PIN y `CONFIGURACION_CAMBIADA`, que ya existen.
- **Aviso con `W` (hueco 6: a):** sale en la salida de cliente (búsqueda, ficha, deudores). Sin endpoint nuevo.
- **Baja o fiado apagado (hueco 7):** la baja no aparece en deudores, como hoy. Las escrituras siguen rechazadas con `ErrFiadoDeshabilitado`.
- **`wa.me` (hueco 9: a):** el texto lo arma el frontend con `vencido_centavos`.
- **Flag (hueco 8):** si falta en `features.json`, vale 30 y arranca. Solo un valor fuera de 1–365 (o no entero) corta el arranque. `Serializar` lo escribe siempre.
- **Estados 7.4 / outbox:** ninguno.
- **Frontend:** diferido.
- **Carriles:** migración 0036 reservada. Sin zonas calientes.

## Contrato de la API
Objeto **cliente** (en todas las respuestas que hoy lo traen), campos nuevos:
- `"plazo_dias": 45 | null`: plazo propio; `null` = usa el general.
- `"plazo_efectivo_dias": 30`
- `"antiguedad"`: `{ "tramo_0_30_centavos": 300000, "tramo_31_60_centavos": 300000, "tramo_mas_60_centavos": 0, "vencido_centavos": 300000, "dias_deuda_mas_vieja": 40, "deuda_mas_vieja_desde": "2026-11-04T13:00:00.000Z" | null }`

Con saldo ≤ 0 todo vale 0, los días 0 y `deuda_mas_vieja_desde` es `null`. «Vencido» = `vencido_centavos > 0`.

| Ruta | Pide | Devuelve | Errores (código y mensaje al usuario) | PIN / permiso |
| :--- | :--- | :--- | :--- | :--- |
| `GET /api/clientes?q=&incluir_bajas=` | — | `{ "clientes": [cliente] }` | igual que hoy | sesión |
| `GET /api/clientes/{id}` | — | `{ "cliente": cliente }` | `404 no_existe` «Ese cliente no existe.» | sesión |
| `POST /api/clientes` | `+ "plazo_dias": 1..365 \| null` (ausente = general) | `201 { "cliente" }` | `400 datos_invalidos` «El plazo de pago tiene que estar entre 1 y 365 días.»; `409 no_disponible` «La cuenta corriente está deshabilitada.» | sesión (PIN solo con saldo inicial, igual que hoy) |
| `PUT /api/clientes/{id}` | `+ "plazo_dias"`: ausente = no cambia; `null` = usa el general; número = propio | `{ "cliente" }` | el mismo 400 de plazo; los de hoy | sesión, sin PIN |
| `GET /api/clientes/deudores?min_dias=N&orden=saldo\|antiguedad` | `min_dias` ≥ 0 sobre `dias_deuda_mas_vieja`; `orden` por defecto `saldo` | `{ "deudores": [{ "cliente", "ultimo_movimiento", "dias_deuda" }] }` | `400 datos_invalidos` «Los días mínimos no son válidos.» / «El orden de la lista no es válido.» | sesión |
| `GET /api/clientes/{id}/movimientos`, `POST /api/clientes/{id}/pagos` | igual | `cliente` con antigüedad (en pagos, la de después del cobro, leída en la tx) | igual que hoy | igual que hoy |
| `GET /api/configuracion` / `PUT /api/configuracion/flags` | `fiado_plazo_dias` entero | catálogo con `{clave:"fiado_plazo_dias", etapa:"PC-4", editable:true, aplica:"instante"}` | `400 datos_invalidos` «Hay un dato que no es válido.» (fuera de 1–365) | PIN del Dueño + auditoría (ya existe) |
- Eventos de WebSocket: ninguno nuevo.

## Pantalla diferida (solo en modo backend)
- **Lista de deudores** (pantalla de clientes), con `orden=antiguedad`:
  - columnas por tramo y marca «Vencido» con el monto;
  - botón `wa.me` con «… tiene $X vencidos» (`frontend/src/lib/whatsapp.ts`), deshabilitado sin teléfono; nunca envía solo.
  - Pruebas en pantalla: @PC-4 HU-07 «Lista de deudores con saldo vencido» y CP-63 (texto del enlace y caso sin teléfono).
- **Aviso al asignar con `W`** (`ModalAsignarCliente`): «Tiene $X vencidos», sin bloquear y sin sonido de error. Pruebas: @PC-4 HU-07 «Aviso…» y CP-63.
- **Ficha del cliente:** campo «Plazo de pago (días)»; vacío = general.
- **Configuración:** etiqueta de `fiado_plazo_dias` en `Flags.svelte`.
- `ModalCobroCC` (`Alt+W`) no cambia. Sin teclas nuevas ni cambios en `H`.

## Plan de pruebas
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestCalcularAntiguedad_CP62` | tabla | RF-86, CP-62 (6.000 = 3.000 + 3.000 + 0, vencido 3.000, 40 d), @PC-4 HU-07 | `contabilidad/dominio/antiguedad_test.go` |
| `TestCalcularAntiguedad_BordePlazo` | tabla | CP-62: 30 días exactos no vence y 31 sí; cambio de tramo en 30/31 y 60/61; plazo propio 60 → vencido 0 | idem |
| `TestCalcularAntiguedad_DiaCalendarioBA` | tabla | RF-86: cargo 23:30 BA (02:30Z) y hoy 00:10 BA = 1 día; los dos entre 00:00 y 03:00 UTC del mismo día UTC pero de días BA distintos; fecha futura = 0 | idem |
| `TestCalcularAntiguedad_SinDeuda` | tabla | CP-62: saldo 0 y a favor → todo 0, `desde` nil | idem |
| `TestCalcularAntiguedad_PorSigno` | tabla | RN-01: `SALDO_INICIAL` de hace 90 d → +60; `SALDO_INICIAL` negativo es crédito; `AJUSTE > 0` es cargo con su propia fecha (límite conocido) | idem |
| `TestCalcularAntiguedad_AjusteDevolucion` | tabla | RN-01/RF-86: el ajuste con `venta_id` baja su cargo nuevo, no el viejo; el excedente sigue FIFO; `AJUSTE < 0` sin venta va FIFO | idem |
| `TestCalcularAntiguedad_EmpateYOrden` | tabla | RN-01: mismo `fecha_hora` → por `id`; el orden de entrada no importa | idem |
| `TestCalcularAntiguedad_TramosSumanSaldo` | tabla (500 casos, semilla fija) | RF-21/RF-86: Σ tramos = saldo > 0; vencido ≤ saldo; sin negativos | idem |
| `TestValidarCliente_Plazo` | tabla | 7.2/10.5: 0 y 366 dan error; 1, 365 y nil ok | `contabilidad/dominio/clientes_test.go` |
| `TestMigracion0036_PlazoDias` | integración | CHECK: NULL, 1 y 365 ok; 0 y 366 fallan; filas viejas en NULL | `backend/migrations/cliente_plazo_test.go` |
| `TestRepositorio_PlazoYMovimientosAntiguedad` | integración | ida y vuelta de `plazo_dias`; sin `CambiarPlazo` no cambia; movimientos ordenados | `contabilidad/adaptadores/sqlite/clientes_test.go` |
| `TestServicio_ActualizarSinPlazoNoLoToca` | integración | hueco 3: un llamador viejo de `ActualizarCliente` (`DatosCliente` sin plazo) mantiene `plazo_dias` = 45 | `contabilidad/servicio/antiguedad_test.go` |
| `TestServicio_TramosSumanSaldoSQL` | integración | RF-21: con movimientos reales del repositorio (cargos, pagos, ajuste, `SALDO_INICIAL` positivo y otro cliente con `SALDO_INICIAL` a favor), Σ tramos = `saldo_centavos` del SQL | idem |
| `TestServicio_DevolucionFiadoTramosExactos` | integración | RF-86: venta fiada vieja + venta fiada nueva, devolución real de la nueva vía `RegistrarDevolucionEnTx` → tramos y vencido exactos (el viejo sigue vencido entero) | idem |
| `TestServicio_DeudoresOrden` | integración (reloj falso) | @PC-4 HU-07: con `orden=antiguedad` Juan (CP-62) va antes que un cliente con deuda nueva y mayor; sin `orden`, por saldo como hoy | idem |
| `TestServicio_MinDiasSobreDeudaMasVieja` | integración | RF-71/RF-86: `min_dias` usa la deuda más vieja aunque haya un pago reciente; nada se recorta antes de calcular | idem |
| `TestServicio_PlazoGeneralEnCaliente` | integración | 10.5: `ConPlazoFiado` de 30 a 60 → vencido 0 sin reiniciar; el plazo propio gana | idem |
| `TestServicio_CobroCCAntiguedadEnTx` | integración | el `cliente` de `CobrarCuentaCorriente` trae la antigüedad de después del pago | idem |
| `TestListarDeudores` existente | integración | sigue igual (orden por saldo por defecto) | `contabilidad/servicio/clientes_test.go` |
| `TestHTTP_ClienteAntiguedadYPlazo` | integración HTTP | contrato: `antiguedad`; POST/PUT `plazo_dias` (ausente no cambia, `null` = general, 0/366 → 400 con su mensaje); `orden` inválido → 400 | `contabilidad/adaptadores/http/clientes_test.go` |
| `TestCobroFiado_ConVencido_CP63` | integración | CP-63, @PC-4 HU-07 aviso: con 3.000 vencidos, límite 20.000 y saldo 6.000, fiado de 2.000 sin PIN y de 15.000 con PIN | `pos/servicio/cobro_vencido_test.go` |
| `TestFlags_FiadoPlazoDias` | tabla | 10.5: si falta → 30; 0, 366 y 1.5 → error; 30 ok; catálogo editable al instante; `Serializar` lo escribe | `shared/flags/flags_test.go` |
| `TestConfiguracion_GuardarPlazoFiado` | integración | RN-21: con PIN audita y cambia `Vigente` | `shared/configuracion/servicio_test.go` |
| `TestServer_DeudoresPlazoDeFeatures` | `cmd/server` | conexión de `ConPlazoFiado`: con 45 en `features.json` → `plazo_efectivo_dias` 45 | `backend/cmd/server/clientes_test.go` |

Offline (CP-63): el cálculo no usa la red. `cmd/server` corre con el transporte solo-loopback.

## Verificación
- Comandos: `make test` y `make lint`. `make test-e2e` solo como regresión: no toca la caja y el orden de `Alt+W` no cambia.
- Criterio manual: ninguno en modo backend.
- [Persona]: no aplica.

## Decisiones
- ADR: ninguno, porque la columna y el flag están en 7.2 y 10.5. Las decisiones de los huecos 1–9 quedan registradas acá.
- Propuestas al maestro: ninguna. Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, revisor-dinero, revisor-datos, revisor-pruebas (riesgo alto), revisor-seguridad (`shared/flags`, `cmd/server`), revisor-rendimiento (antigüedad en búsqueda y deudores).

## Fuera de alcance
- Pantallas (diferidas), roles (T-PC4-02), informe diario (T-PC4-04), envío automático (S9) y bloquear por vencido.

## Riesgos
- **Riesgo: alto.**
- **Hueco de numeración:** verificado en `shared/db/migrar.go`: el runner exige números contiguos desde 0001 y rechaza 0036 sin 0035 (`ErrMigracionInvalida`).
  - F3 trabaja sobre `main` con la 0035 de T-PC4-02 ya integrada: hay que rebasar antes de correr las pruebas.
  - Si T-PC4-02 no llega a integrar, el orquestador libera 0036 (`reservar.py liberar`) y reserva el número contiguo. Renombrar es seguro porque la migración no está aplicada en ninguna base.
  - Nunca se integra a `main` con hueco.
- **Rendimiento:** la búsqueda de `W` calcula solo para los clientes con saldo > 0 del resultado, con una consulta `IN` por el índice.
- **Límite conocido:** un `AJUSTE` positivo cuenta desde su fecha (RF-86).
- **Descartadas:**
  - leer `imputacion_cc`: está incompleta antes de T-PC3 y sigue otra regla;
  - guardar los tramos: es un dato derivado que envejece;
  - cambiar el orden por defecto de deudores: rompe `Alt+W`;
  - clasificar por tipo: contradice RN-01 con `SALDO_INICIAL` negativo.

## Plan de pantalla (modo frontend, 2026-12-17)
Estado: v2, con los cambios del Dueño delegado (1–3) y del abogado del diablo (a–h). Manda el dibujo Almacén del mismo nombre (`../pos-rediseno/almacen/project/<Nombre>.dc.html`, renders en `almacen/render/`). No se toca backend: todo sale del contrato de arriba. No hay teclas nuevas ni cambios en `H`. El dinero va en centavos enteros y se formatea solo con `formatearPantalla` (`lib/dinero`).

**Hueco del contrato (sin tocar backend):** el `cliente` del ticket (`clienteVentaSalida` en `pos`) no trae `antiguedad`. La banda de la caja la pide con `GET /api/clientes/{id}`, que es local (tanda 2).

**Antigüedad inválida (b):** el mapeador deja `antiguedad: null` en dos casos: si el JSON no la trae o si le falta un campo entero, y si con saldo > 0 los tramos no suman `saldo_centavos` (o el vencido es negativo o mayor que el saldo). Con `null` no se muestra ninguna insignia de vencido, los tramos y «Vencido» muestran «—» y el WhatsApp usa el texto del saldo. Nunca se muestra como «al día» con ceros.

### Tanda 1: zona `pantalla-clientes`, más `ModalAsignarCliente` (fuera de `components/caja/`)
| Archivo | Cambio |
| :--- | :--- |
| `src/lib/clientesApi.ts` | `Cliente` suma `plazoDias: number\|null`, `plazoEfectivoDias: number\|null` y `antiguedad: Antiguedad\|null`, donde `Antiguedad` = `{ tramo0a30Centavos, tramo31a60Centavos, tramoMas60Centavos, vencidoCentavos, diasDeudaMasVieja, deudaMasViejaDesde }`, con la regla (b). `listarDeudores(minDias = 0, orden?: 'saldo'\|'antiguedad')`: sin `orden`, pide la misma ruta que hoy. `crear` y `actualizar` suman `plazoDias?`: ausente no se manda, `null` = general, un número tiene que estar entre 1 y 365; si no, tira `ErrorApi` «El plazo de pago tiene que estar entre 1 y 365 días.» sin pedir. |
| `src/lib/clientesVista.ts` | Funciones puras: `celdaTramo(c)` («—» con 0 o sin antigüedad), `insigniaVencidoFila(a)` («! $3.000» o null), `textoAvisoVencido(a, saldoCentavos?)` («! Tiene $3.000 vencidos»; null con 0, sin antigüedad o si el vencido supera el saldo dado), `textoVacioDeudores(minDias, texto)`, `parsearPlazo(texto)`, `indicacionPlazo(general)` («30 (general)», o «General» sin dato), `plazoGeneral(clientes)`. Se borra `textoDiasDeuda` y su prueba. El grep (f) da solo `ListaClientes.svelte:180` y `clientesVista.test.ts`: ni `ModalCobroCC` ni nada de `Alt+W` lo usa. |
| `src/lib/whatsapp.ts` | `urlWhatsAppRecordatorio(tel, nombre, saldo, vencido\|null)`, texto aprobado por el Dueño delegado tal cual. Con vencido > 0: «Hola Juan Pérez, te recordamos tu saldo actual en cuenta corriente: $6.000. Tu cuenta tiene $3.000 vencidos.» Con 0 o `null`: el texto de `urlWhatsAppSaldo`. Sin teléfono, `null`. |
| `src/components/clientes/ListaClientes.svelte` | **«Con deuda»** según `Deudores`. La tabla es Cliente · Saldo · 0–30 días · 31–60 días · Más de 60 · Vencido · botón (anchos del `.dc.html`). La fila abre la cuenta (`FilaGestion onElegir`). El enlace de WhatsApp hace `stopPropagation` y `blur()` al clic (h), para que no conserve el foco. La segunda fila tiene «Más de 30 días» y «Más de 60 días» (`aria-pressed`, excluyentes, `min_dias` 31 y 61) y los `Chips` «Más vieja primero» (por defecto, `antiguedad`) y «Mayor saldo primero» (`saldo`). Salen «Solo 7 días o más», «Antigüedad», «Último movimiento» y «Ver movimientos». Si falla la lista: `AvisoGestion` rojo «No se pudieron cargar los deudores.» con «Reintentar», en lugar de la tabla, y tarjetas «—». **«Todos»** (~l.204): «Enviar saldo» pasa a usar `urlWhatsAppRecordatorio` con `antiguedad?.vencidoCentavos` (1). **Tarjetas (e):** `resumen-*` sale siempre de `GET /api/clientes` sin filtros (los activos, como hoy) y nunca de la lista de deudores filtrada, por búsqueda o por días. La única excepción es el error de deudores, donde muestran «—». |
| `src/components/clientes/ModalCliente.svelte` | Campo «Plazo de pago (días)» (`cli-plazo`, alineado a la derecha, `inputmode=numeric`): es el quinto al editar y el sexto en el alta. Al editar arranca con `plazoDias` (45 → «45»), y guardar sin tocarlo manda `plazo_dias: 45` (g). Vacío muestra «30 (general)» y manda `null`. El error va bajo el campo: «✕ El plazo de pago tiene que estar entre 1 y 365 días.» (2), con borde `error`, `aria-invalid` y `aria-describedby`. El 400 del backend con ese texto va al mismo lugar. |
| `src/components/clientes/ClienteFicha.svelte` | `urlSaldo` (~l.43) pasa a usar `urlWhatsAppRecordatorio` con `cliente.antiguedad?.vencidoCentavos` (1). Pasa `plazoGeneralDias` al modal. Sigue sin tramos (decisión 7). |
| `src/components/ModalAsignarCliente.svelte` | Insignia ámbar «! Tiene $3.000 vencidos» (`insignia-vencido`) a la izquierda de «Debe $6.000» (`ClienteVencido`). No suena y no cambia la selección ni la asignación. |

Se reutilizan: `CabeceraGestion`, `TarjetaResumen`, `Buscador`, `Chips`, `TablaGestion`, `FilaGestion`, `Insignia` (tono `aviso`), `EstadoVacio` (`check`), `AvisoGestion`, `MarcoModal`, `.boton-fila`, `.campo-chico` y `.etiqueta-campo`. Solo tokens.

`data-testid` nuevos:
- en cada `deudor-fila`: `deudor-saldo`, `deudor-tramo-0-30`, `deudor-tramo-31-60`, `deudor-tramo-mas-60` y `deudor-vencido`;
- filtros y orden: `filtro-mas-30-dias`, `filtro-mas-60-dias` y `orden-deudores` (los `Chips` dan `orden-deudores-antiguedad` y `orden-deudores-saldo`);
- `deudores-error`, `cli-plazo-error` e `insignia-vencido`.

Se conservan `tabla-deudores`, `deudor-fila`, `clientes-vacio`, `resumen-*` y `cliente-opcion`.

**Pruebas que fallan primero (tanda 1):**
- `src/lib/clientesApi.test.ts`:
  - **Forma exacta (c).** Fixture copiado de la salida que afirma `TestHTTP_ClienteAntiguedadYPlazo` (`backend/internal/contabilidad/adaptadores/http/clientes_test.go`, l. 466–498: los valores de CP-62 y la lista de claves `tramo_0_30_centavos`, `tramo_31_60_centavos`, `tramo_mas_60_centavos`, `vencido_centavos`, `dias_deuda_mas_vieja`, `deuda_mas_vieja_desde`, `plazo_dias` y `plazo_efectivo_dias`; structs `antiguedadJSON` y `clienteAntJSON`, l. 422–437). Se escribe en `src/lib/fixtures/clienteAntiguedad.json`, con `saldo_centavos` 600000, `plazo_dias` null y `plazo_efectivo_dias` 30. El fixture cita la prueba Go.
  - Ese fixture se mapea a 300000 / 300000 / 0 / 300000, 40 días y la fecha.
  - **Datos inválidos (b).** Sin `antiguedad`, o con tramos 300000 / 300000 / 1, da `antiguedad: null`.
  - **Rutas (f).** `listarDeudores()` y `listarDeudores(0)` piden exactamente `/api/clientes/deudores`, la URL de hoy y la de `Alt+W`. `listarDeudores(31, 'antiguedad')` pide `/api/clientes/deudores?min_dias=31&orden=antiguedad`.
  - **Plazo en `actualizar`.** Sin `plazoDias` no manda la clave; con `null` manda `"plazo_dias": null`; con 45 manda 45. Con 0 y 366 tira el error sin pedir.
- `src/lib/whatsapp.test.ts` (CP-63): con `'11 4444-2020'`, `'Juan Pérez'`, 600000 y 300000 da `https://wa.me/5491144442020?text=` más el texto exacto. Con vencido 0 o `null` da lo mismo que `urlWhatsAppSaldo`. Sin teléfono da `null`. Con 1.5 tira `RangeError`.
- `src/lib/clientesVista.test.ts` (HU-07 @PC-4, CP-62):
  - la fila de Juan da `$6.000`, `$3.000`, `$3.000`, `—` y `! $3.000`; sin antigüedad, cuatro «—»;
  - `textoAvisoVencido(300000)` da «! Tiene $3.000 vencidos»; con 0, con `null` o con el vencido mayor que el saldo dado, da null;
  - los vacíos dan «Nadie debe nada.», «Nadie debe hace más de 30 días.», «Nadie debe hace más de 60 días.» y, con texto, «Ningún deudor coincide con la búsqueda.»;
  - `parsearPlazo`: «» da null y «45» da 45; «0», «366», «1,5» y «abc» dan error;
  - `indicacionPlazo(30)` da «30 (general)».
- `e2e/clientes-vencido.spec.ts` (nuevo). Usa `page.route` para lo que el backend de e2e no puede armar (deudas de hace 40 a 70 días):
  1. **`Deudores` (1366) y `Deudores1920`.** Están los 6 deudores del dibujo, en ese orden. Juan tiene los valores de CP-62 y Carlos el botón «Sin teléfono» deshabilitado. El `href` de Juan, decodificado, es el texto exacto, con `target=_blank` y `rel` con `noopener`. No sale ningún pedido ni ventana a `wa.me` sin clic, y el pedido de la lista lleva `orden=antiguedad`. Después del clic, el foco no queda en el enlace (h). Se saca captura para el comparador.
  2. **`DeudoresFiltro`.** «Más de 30 días» pide `min_dias=31&orden=antiguedad`; «Mayor saldo primero» pide `orden=saldo`; «Más de 60 días» apaga el de 30 y pide `min_dias=61`. **(e):** las tarjetas no cambian al filtrar ni al buscar, y coinciden con la suma de `GET /api/clientes` (como `resumenAPI` de `gestion-diseno-b`).
  3. **`DeudoresVacia` y `DeudoresVaciaFiltro`.** Con `[]` se ven «Nadie debe nada.» y «Nadie debe hace más de 60 días.», con los encabezados visibles; las tarjetas siguen con los valores sin filtrar.
  4. **`DeudoresError`.** Con un 500 se ven el aviso y las tarjetas «—». Sacando la ruta, «Reintentar» muestra las filas.
  5. **Backend real.** Un cliente con deuda de hoy tiene `0–30 días` = saldo y Vencido «—»; la fila abre `#/clientes/<id>`. **(1):** se parcha `antiguedad` de Juan en `GET /api/clientes` y en `GET /api/clientes/{id}`; en «Todos», «Enviar saldo» y, en la ficha, «Enviar saldo por WhatsApp» tienen el `href` con «Tu cuenta tiene $3.000 vencidos.».
  6. **`ClienteEditarPlazo` y `ClienteEditarPlazoError`** (backend real):
     - Editar muestra «30 (general)».
     - Con 45, `GET /api/clientes/{id}` da `plazo_dias` 45.
     - Al reabrir se ve «45»; guardar sin tocar nada manda `plazo_dias: 45`, verificado con `waitForRequest` sobre el cuerpo del `PUT` (g).
     - Vaciar el campo da `null`.
     - Con 400 se ve «✕ El plazo de pago…» bajo el campo y no sale ningún `PUT`.
     - El alta con 60 da `plazo_dias` 60.
  7. **`ClienteVencido`** (HU-07 «Aviso…», CP-63). Cliente real con límite $20.000 y saldo $6.000, con `antiguedad` parchada en `GET /api/clientes?q=` (`route.fetch` y vencido 300000). Se ven `insignia-vencido` «! Tiene $3.000 vencidos» y «Debe $6.000». Enter asigna, el modal se cierra y `tonosError` da 0.
- **Specs existentes que se ajustan.** En `e2e/gestion-diseno-b.spec.ts` (l. 91–103) y en `e2e/caja-clientes.spec.ts` (l. 359–378, solo la lista de deudores):
  - `filtro-siete-dias` pasa a `filtro-mas-30-dias`, que con deudas de hoy deja 0 filas, como antes;
  - «Ver movimientos» pasa a un clic en la fila;
  - sale la aserción de «Hoy».
- **Fuera de alcance (h):** en la lista de deudores no se agrega nada para el lector. La lista no tiene campo de código y queda como el resto de gestión.

### Tanda 2: zona `caja` (espera a T-PC4-02)
- **`src/views/CajaPC.svelte` y `src/lib/vencidoCaja.ts`** (lógica pura, a):
  - Con `venta.cliente`, pide `clientesApi.obtener(id)` en cuatro momentos: al cambiar el `id`, al cambiar `saldoCentavos`, al abrir el cobro y al retomar una venta en espera (Q).
  - Descarta las respuestas viejas. Si el pedido falla, no muestra la insignia y no bloquea.
  - Pasa `vencidoCentavos` a `CajaTicket` solo si no es `null` y no supera el `saldoCentavos` del ticket (a). Si lo supera, oculta la insignia.
- **`src/components/caja/CajaTicket.svelte`** (banda, ~l. 100), como `CajaClienteVencido`:
  - «Cliente: Juan Pérez» y «Cambiar».
  - La insignia «Debe $6.000» (`aviso-deuda-cliente`) conserva `data-estado-deuda`. Con el límite superado, va la roja de `insigniaCliente`.
  - Debajo va «! Tiene $3.000 vencidos» (`aviso-vencido-cliente`). Queda hasta cobrar, no se cierra y no suena.
- **Vitest: `src/lib/vencidoCaja.test.ts`.**
  - Vuelve a pedir en los cuatro disparadores y no lo hace sin ellos.
  - Con error da null.
  - Una respuesta vieja se descarta.
  - Con un vencido mayor que el saldo del ticket no hay insignia.
- **e2e: `e2e/caja-cliente-vencido.spec.ts`** (HU-07 «Aviso…», CP-63). Parcha solo `GET /api/clientes/{id}` (a): sobre la respuesta real, vencido 300000.
  1. Cliente con límite $20.000 y saldo $6.000. Con `W`, la banda muestra las dos insignias.
  2. Un genérico de importe libre por $2.000, cobrado con «Fiado» (`abrirCobroFiado`), no abre el diálogo de PIN. La venta se confirma y `tonosError` da 0.
  3. **(d), CP-63 con PIN.** Otro ticket, con el mismo cliente y el saldo que da el backend, lleva un genérico de importe libre por $15.000. Se ve la insignia y, al confirmar el fiado, aparece `cobro-pin`, como en `caracterizacion-rafaga.spec.ts` l. 123–140. Se puede con el backend de e2e porque el límite es real y solo se parcha el vencido. Si el genérico no está en el backend de e2e, se crea por API con PIN (`ingresarPin`), y lo backend sigue en `TestCobroFiado_ConVencido_CP63`.
  4. La insignia sigue después de F3 y Q.
  5. Un cliente sin vencido no muestra `aviso-vencido-cliente`.
- **Specs existentes.** Se revisan las aserciones de `aviso-deuda-cliente` en `caja-clientes.spec.ts` (l. 204–308).

### Tanda 3: zona `pantalla-configuracion` (espera a T-PC4-03)
- **`src/components/configuracion/Flags.svelte`.** Campo «Plazo de pago del fiado (días)» (`flag-fiado_plazo_dias`, id `flag-plazo-fiado`), en una tercera fila a la izquierda (`ConfigOpcionesPlazo`).
  - Acepta enteros de 1 a 365. Si no, muestra «✕ El plazo de pago tiene que estar entre 1 y 365 días.» bajo el campo (2).
  - Se manda en `PUT /api/configuracion/flags` con «Guardar · PIN». Sin aviso de reinicio.
- **Vitest: `src/components/configuracion/Flags.test.ts`** (nuevo, `svelte/server`). Con el catálogo editable y el valor 30, se ven la etiqueta exacta y `value="30"`.
- **e2e: `e2e/configuracion.spec.ts`** (un caso más):
  - 45 con PIN: `GET /api/configuracion` da 45, y la ficha de un cliente sin plazo propio muestra «45 (general)».
  - 0 da el error con «✕» y no guarda.
  - Al final se vuelve a 30.

### Diferencias deliberadas contra el dibujo
1. Las insignias del menú lateral, «Sesión» y los números de las tarjetas dependen de la base. No se fuerzan, salvo en las capturas con `page.route`.
2. En un alta sin clientes activos que usen el plazo general, la indicación dice «General» y no «30 (general)». No hay una ruta para el Cajero que dé el plazo general sin PIN.
3. En la caja, la insignia de vencido aparece recién cuando llega `GET /api/clientes/{id}`, porque el ticket no trae la antigüedad.
4. Si la antigüedad es inválida (b), se ven «—» donde el dibujo tiene montos: es un estado que no está dibujado.
5. Lo que encuentre el comparador (`disenador`, trabajo C) se corrige o se lista en `ESTADO.md`, en «Diferencias con el lienzo».

### Verificación por tanda y revisores
- En cada tanda: `make test-frontend` y `make test-e2e SPEC="<specs tocadas>"`. Al cierre: `make test`, `make lint` y `make test-e2e` completo.
- Comparación lado a lado de los 11 dibujos. Los pares quedan en `../pos-rediseno/T-PC4-07/`.
- Revisores: revisor-alcance, revisor-caja (sección 1 de `diseno-mostrador` en todo el diff visible), revisor-pruebas, disenador (trabajo C) y verificador.
