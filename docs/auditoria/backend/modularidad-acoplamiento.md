# Backend — modularidad y acoplamiento (2026-12-26)

- Base: rama `frontend/desde-cero`, árbol con cambios sin commitear.
- Método: `go list` sobre los 131 paquetes; cruce por script del SQL de los `.go` (sin pruebas) contra las tablas y triggers de `backend/migrations/`; lectura de `main.go`, eventos, puertos y adaptadores. Pruebas puntuales de límites y contratos (pasan) y una copia temporal del backend para comprobar MOD-05 y MOD-06.
- Las cantidades de SQL son **apariciones de una tabla en un `FROM`/`JOIN`/`UPDATE`/`INSERT`**, no consultas. Es una medida aproximada: no ve SQL armado por partes.

## 1. Respuesta corta

**¿Se puede agregar, cambiar o quitar algo sin romper nada?**

- **Un proveedor externo** (Mercado Pago, ARCA, Drive, Gemini, códigos, impresora): **sí**. Fuera de sus pruebas, a cada cliente real lo importa un solo archivo de `cmd/server`.
- **Una función nueva dentro de un módulo**: **sí, con costo**. Hay que tocar `main.go`, el `Repositorio` del módulo y la tabla central de permisos.
- **`compras_ia`**: se puede sacar entero. Nadie lo importa y una prueba lo vigila.
- **`backups` y `hardware`**: se separan con trabajo acotado.
- **`ofertas`**: la lógica es optativa; sus tablas no.
- **`pos`, `pagos`, `contabilidad` y `fiscal`**: **no**. En el código están separados, pero en la base son casi un solo módulo: cada uno lee las tablas de los otros.

El problema principal no son los imports, que están bien cuidados. Es la **base compartida**, que ninguna prueba de límites mira.

| Gravedad | Cantidad |
| :-- | --: |
| Crítico / Alto / Medio | 0 |
| Bajo | 9 |

Ninguno da hoy un resultado incorrecto en caja. Son costo y riesgo al cambiar; por eso van como Bajo, y el orden de la sección 8 es por beneficio, no por gravedad.

## 2. Grafo de imports

Entre módulos (`shared` lo usan todos y no figura). Todos los cruces están en `adaptadores/`, salvo el marcado con `*`.

```text
pos          -> catalogo, contabilidad, fiscal, hardware(dominio), ofertas, pagos
catalogo     -> hardware(dominio), ofertas
ofertas      -> catalogo, pos
contabilidad -> hardware(dominio), pagos
hardware     -> contabilidad, fiscal, pos
compras_ia   -> catalogo*, contabilidad, ofertas, pagos, pos
pagos        -> (nadie)
fiscal       -> (nadie)
backups      -> (nadie)
shared       -> (nadie)
* compras_ia/dominio y compras_ia/servicio importan catalogo/dominio
```

- **Ciclo entre módulos:** `pos`, `catalogo`, `ofertas`, `contabilidad` y `hardware` se alcanzan entre sí. No es un ciclo de paquetes (Go no compilaría): los cruces salen de adaptadores.
- **Dentro de cada módulo:** `adaptadores -> servicio -> dominio`. Ningún `servicio` importa adaptadores y ningún `dominio` importa `servicio`.
- **Dominio:** sin `net/http`, `database/sql` ni `os`. `backups/dominio` y `fiscal/dominio` importan `log/slog` (biblioteca estándar, no es infraestructura prohibida).
- Ningún módulo importa el `sqlite` de otro. Los adaptadores sí importan el `servicio` ajeno: es el diseño elegido (puerto del lado que usa, adaptador que traduce).
- `shared` no importa negocio, pero sí **conoce** sus tablas y rutas (MOD-04).

## 3. Acoplamiento por la base

Quién lee tablas de quién (apariciones). `pago` se cuenta como de `contabilidad`, que es quien hace todos los `INSERT` (`contabilidad/adaptadores/sqlite/clientes.go:475`).

| Lee \ Dueño | pos | catalogo | ofertas | pagos | contabilidad | fiscal |
| :-- | --: | --: | --: | --: | --: | --: |
| **pos** | – | 11 | 4 | 9 | 17 | 4 |
| **catalogo** | 11 | – | 0 | 1 | 1 | 1 |
| **ofertas** | 1 | 2 | – | 0 | 0 | 0 |
| **pagos** | 13 | 1 | 0 | – | 38 | 8 |
| **contabilidad** | 16 | 9 | 0 | 12 | – | 6 |
| **fiscal** | 16 | 4 | 0 | 54 | 51 | – |
| **hardware** | 1 | 0 | 0 | 2 | 1 | 4 |
| **backups** | 0 | 0 | 0 | 0 | 2 | 0 |
| **shared** | 2 | 3 | 0 | 1 | 1 | 1 |

`fiscal` y `pagos` no importan a nadie en Go, pero `fiscal` es el que más tablas ajenas lee.

**Tablas que escribe más de un módulo** (sin contar subcomandos ni semillas):

| Tabla | Escriben | Lugar |
| :-- | :-- | :-- |
| `pago` | contabilidad (alta y unión), pagos (`id_externo`) | `contabilidad/.../clientes.go:475`, `cobro_integrado.go:192`; `pagos/.../intentos.go:177`, `cobros_recibidos.go:506` |
| `cobro_recibido` | pagos, fiscal (pasa el estado) | `fiscal/servicio/facturacion_cobro.go:186` |
| `cuit_monotributo` | pagos (alta y baja), fiscal (sus columnas) | `fiscal/.../repositorio.go:147` y `:177`, `ta.go:84`, `facturado_externo.go:74` |
| `outbox` | shared/outbox, fiscal | `fiscal/.../contingencia.go:121` |
| `secreto` | backups, compras_ia (claves distintas) | `backups/.../secretos.go:39`, `compras_ia/.../clave.go:60` |
| `ajuste_sistema` | shared/configuracion, contabilidad (claves distintas) | `limite_defecto.go:36`, `primeruso.go:61` |
| `usuario`, `dispositivo` | shared/usuarios, shared/sesion | dentro de `shared` |

**Triggers que cruzan módulos:**

- `producto_sale_oferta_grupo` y `producto_entra_oferta_grupo` (0128): cambiar el grupo de un producto **modifica** `oferta_item`. Decidido en ADR 0134.
- `intento_cc_cuenta_ocupada` e `intento_cobro_cuenta_ocupada_cc` (0123): un solo cobro abierto por cuenta entre ventas y deudas (ADR 0128).
- `item_venta_oferta_existe` (0039), `venta_cliente_*` (0007), `pago_cuenta_cobro_*` (0013), `pago_intento_de_su_venta` (0015), `cuit_rubro_rubro_activo` (0021), `pago_sin_reemplazo` y `anulacion_cobro_cc_alta` (0119), `intento_cc_pago_propio` (0126): validan contra la tabla del otro.

Las vistas de 0119 y 0125 (`imputacion_cc_vigente`, `cargo_cc_facturacion`, `cobro_cc_facturable`, `venta_refacturable`) son el **mejor ejemplo a repetir**: una regla difícil escrita una vez, que contabilidad, pagos y fiscal leen igual.

**Qué se rompe al cambiar una tabla:** `pago` toca 5 módulos (pos, contabilidad, pagos, fiscal, hardware) y la restauración; `venta`, 7 con `shared`; `comprobante_fiscal`, 6; `cobro_recibido`, 5; `producto`, 4. El compilador no avisa en ninguno: solo las pruebas que ejecuten esa consulta.

## 4. Eventos del outbox

| Evento | Emite | Maneja | Carril |
| :-- | :-- | :-- | :-- |
| `VentaConfirmada` | pos | pos (repartidor) | caja |
| `VentaFacturacionPedida` | pos (repartidor) | fiscal | caja |
| `CobroCCFacturacionPedida` | contabilidad | fiscal | caja |
| `CobroRecibidoFacturacionPedida` | pagos | fiscal | fiscal |
| `ComprobanteEmisionPedida` | fiscal | fiscal | fiscal |
| `CajonAperturaPedida` | pos, contabilidad | hardware | caja |
| `TicketImpresionPedida` | pos | hardware | caja |
| `CajaImpresionPedida` | contabilidad | hardware | caja |
| `PLUBalanzaExportacionPedida` | catalogo | catalogo | caja |

- Los **nombres** están repetidos en cada punta, pero `cmd/server/contratos_test.go` y `hardware/hardware_test.go:228` comprueban que coincidan.
- La **forma** no tiene contrato: ver MOD-03.
- Un evento sin manejador queda pendiente y avisa en el registro al arrancar (`shared/outbox/outbox.go:534`): sacar un manejador no pierde eventos.

## 5. Por módulo

| Módulo | Depende de | Lo usan | Costo de quitarlo |
| :-- | :-- | :-- | :-- |
| `shared` | nadie (conoce tablas y rutas) | todos | No se quita |
| `pos` | catalogo, contabilidad, fiscal, hardware, ofertas, pagos | ofertas, hardware, compras_ia | No se quita: es la caja |
| `catalogo` | hardware, ofertas | pos, ofertas, compras_ia; contabilidad por SQL | No se quita |
| `contabilidad` | pagos, hardware | pos, hardware, compras_ia; pagos, fiscal y backups por SQL | Muy alto: es dueña de `pago`, del turno y del fiado |
| `pagos` | nadie en Go; SQL de contabilidad, pos y fiscal | pos, contabilidad, compras_ia; fiscal por SQL | Muy alto. Apagar lo integrado, en cambio, es una llave |
| `fiscal` | nadie en Go; SQL de pagos, contabilidad y pos | pos, hardware; pagos y contabilidad por SQL | Alto. Sin certificado ni punto de venta no emite |
| `ofertas` | catalogo, pos | pos, catalogo, compras_ia | Medio: `pos` acepta el puerto en `nil` (`pos/servicio/ofertas.go:44`), pero lee `oferta` en cada renglón (`pos/.../repositorio.go:87-91`) y hay triggers |
| `hardware` | pos, contabilidad, fiscal | pos, catalogo, ofertas y contabilidad (solo `dominio`) | Medio: 4 adaptadores de impresora, `main.go`, configuración y diagnóstico |
| `backups` | nadie; lee `caja_turno` | solo `cmd/server` | Medio: el Cierre Z, salud, restaurar y actualizar viven en `cmd/server` |
| `compras_ia` | catalogo, contabilidad, ofertas, pagos, pos | nadie | Bajo: `main.go`, `llmclave.go`, permisos y 4 líneas de armado |

## 6. «Si lo apago o lo saco»

| Integración | ¿Cómo se apaga? | ¿Apaga de verdad? | ¿El resto sigue? | Para reemplazarla |
| :-- | :-- | :-- | :-- | :-- |
| Mercado Pago (cobrar) | `mp_integracion_enabled`, al instante | Sí para cobros nuevos; los abiertos se terminan de seguir, a propósito (ADR 0030) | Sí, medios a mano | `pagos/adaptadores/mercadopago` y 4 funciones de `main.go` |
| Mercado Pago (cobros recibidos) | Cuenta por cuenta (`ver_cobros`) | La llave general **no** lo frena: MOD-07 | Sí | Igual |
| Point | `mp_point` en `terminales` | Sí para cobros nuevos | Sí, tarjeta a mano | `pointDe` |
| ARCA | No hay llave; sin certificado ni punto de venta no emite | Los comprobantes quedan esperando | Sí: va por el outbox, en otro carril | `fiscal/adaptadores/wsaa`, `wsfe`, `cmd/server/arca.go` |
| Drive | Desconectar la cuenta | Sí | Sí, backup local | `backups/adaptadores/google`, `cmd/server/drive.go` |
| IA | `ia_module_enabled` y `asistente_enabled`, al instante | Sí: boletas, listas, fondo, categorías y textos la revisan | Sí | `compras_ia/adaptadores/gemini`, `llmclave.go` |
| Fuentes de códigos | `fuentes_codigos` por fuente, o `POS_EAN=apagado` | Sí | Sí, alta a mano | Un `ConsultorEAN` y dos funciones de `main.go` |
| Balanza | Sin llave: exporta el PLU a un archivo | No sale a la red | Sí | `catalogo/adaptadores/balanza`, `cmd/server/balanza.go` |
| Impresora | Desenchufada: la caja avisa | La venta no se toca (ADR 0018) | Sí | `hardware/adaptadores/usblp`, `impresoraDe` |

## 7. Hallazgos

### MOD-01 — Los límites entre módulos se cuidan en los imports, pero no en la base
- Gravedad: Bajo (riesgo al cambiar)
- Módulo y archivos: sección 3; ejemplos `fiscal/servicio/facturacion_cobro.go:53-62`, `fiscal/servicio/facturacion.go:40-49`, `pagos/adaptadores/sqlite/cobros_recibidos.go:25`, `contabilidad/adaptadores/sqlite/clientes.go:732`
- Regla que rompe: CLAUDE.md, módulos hexagonales. La prueba `internal/modulos_test.go` anota el SQL en `fiscal/servicio` como deuda conocida (B12).
- Qué pasa: renombrar una columna de `pago` compila bien y rompe consultas en cinco módulos y en la restauración. Además, la pregunta «¿esta plata ya se facturó?» está escrita en SQL por separado en fiscal, pagos, contabilidad y hardware.
- Cómo se comprobó: cruce de SQL contra tablas y lectura de los lugares citados.
- Por qué podría no importar: una sola base y transacciones comunes son una decisión buena para este sistema. Lo que falta es saber quién lee qué.
- Arreglo sugerido: (a) una prueba con la lista de cruces permitidos hoy, que falle si aparece uno nuevo; (b) llevar «ya facturado» a vistas, como las de 0119. No separar bases ni prohibir los cruces existentes.
- Esfuerzo: (a) S, (b) M

### MOD-02 — `pago` y `cobro_recibido` no tienen un único dueño que los escriba
- Gravedad: Bajo
- Módulo y archivos: `contabilidad/adaptadores/sqlite/cobro_integrado.go:192`, `pagos/adaptadores/sqlite/intentos.go:177` y `cobros_recibidos.go:506`, `fiscal/servicio/facturacion_cobro.go:186`
- Regla que rompe: hexagonal; máquina de estados del cobro recibido (7.4)
- Qué pasa: hay tres `UPDATE` distintos que ponen el ID externo de un pago, con condiciones diferentes. El estado `AFacturar` lo escribe `fiscal` con textos sueltos (`"ARevisar"`, `"AFacturar"`), sin pasar por la máquina de estados de `pagos/dominio/cobro_recibido.go`. Un cambio de estados en `pagos` no le avisa a `fiscal`.
- Cómo se comprobó: lectura. No hay plata en riesgo hoy: las cuatro escrituras son condicionales y exigen o devuelven la fila afectada.
- Arreglo sugerido: que `fiscal` pida el cambio por un puerto que reciba la misma transacción, ya existe `RevisorCobros` del mismo tipo; y una sola función para unir un pago con su ID externo.
- Esfuerzo: M

### MOD-03 — La forma de los eventos está escrita dos o más veces y ningún contrato la compara
- Gravedad: Bajo
- Módulo y archivos: emisores `pos/servicio/eventos.go:26-60`, `contabilidad/servicio/eventos.go:26-44`, `cobro_detalle.go:16`, `clientes.go:661` (estructura anónima), `pagos/servicio/facturacion_cobros.go:34`; lectores `fiscal/servicio/facturacion.go:111` y `:127`, `facturacion_cobro.go:91`, `hardware/servicio/manejadores.go:166-182`
- Regla que rompe: outbox (CLAUDE.md); buena práctica de contratos
- Qué pasa: si alguien renombra `venta_id` o `pago_id` en el emisor, fiscal lee 0 y **cierra el evento sin facturar y sin error** (`facturacion.go:118` y `:131`). Además otras consultas leen el JSON con `json_extract` y el nombre del evento escrito a mano (`contabilidad/.../clientes.go:516`, `anulacion_cobro.go:80`, `pagos/.../cobros_recibidos.go:469`, `hardware/adaptadores/fiscal/fuente.go:111`).
- Cómo se comprobó: lectura. `contratos_test.go` compara nombres, no campos. Las pruebas de flujo completo atraparían parte de los cambios; no medí cuáles.
- Arreglo sugerido: un paquete `shared/eventos` solo con nombres y estructuras, usado por las dos puntas. Paso mínimo: sumar los campos a `contratos_test.go`, y registrar un aviso cuando un evento de facturación se cierra por ilegible.
- Esfuerzo: S el paso mínimo, M el paquete

### MOD-04 — `shared` conoce tablas y rutas de los módulos
- Gravedad: Bajo
- Módulo y archivos: `shared/auditoria/resumen.go:20-24`, `shared/configuracion/primeruso.go:27`, `primeruso_datos.go:104-108`, `shared/permisos/rutas.go` (449 líneas)
- Regla que rompe: hexagonal, `shared` como base sin negocio
- Qué pasa: auditoría lee `cliente`, `proveedor` y `producto`; primer uso lee `venta`, `cuenta_cobro` y `producto`. Cada ruta nueva se anota en su módulo y también en `permisos`. Una ruta sin anotar quedaría **abierta** para el Cajero (`permisos.go`, solo se frena lo que está en `Vedadas`).
- Cómo se comprobó: lectura. La tabla de rutas está bien protegida: `cmd/server/permisos_test.go:69` falla si queda una sin clasificar o sobra una.
- Arreglo sugerido: dejar la tabla central, que da una vista única, pero rechazar en ejecución lo no clasificado. Que auditoría y primer uso reciban funciones para leer esos nombres.
- Esfuerzo: S

### MOD-05 — Ocho llaves de `features.json` no hacen nada
- Gravedad: Bajo
- Módulo y archivos: `shared/flags/flags.go:78-104`, `config/features.json`
- Regla que rompe: RNF-10 (configurable); documento maestro 10.5
- Qué pasa: `pin_intentos_max`, `monotributo_alerta_pct`, `pendiente_cae_alerta_horas` y `cert_arca_alerta_dias` se pueden cambiar en el archivo y no cambia nada. Los valores reales están fijos en `shared/usuarios/bloqueo.go:17`, `fiscal/dominio/tope.go:75` y `:81`, `fiscal/dominio/contingencia.go:9` y `contabilidad/dominio/salud.go` (`diasAlertaCertificado`). `listas_precios_enabled`, `reparto_enabled`, `multi_cuit_enabled` y `balanza_serie_enabled` tampoco las lee nadie; las de listas, reparto y balanza por serie son funciones futuras o diferidas.
- Cómo se comprobó: en una copia temporal saqué los ocho campos de la estructura y `go build ./...` compiló sin errores. Ninguna es editable desde la pantalla (`shared/flags/catalogo.go`).
- Arreglo sugerido: conectar las cuatro primeras o sacarlas del archivo. Como 10.5 las nombra, sacarlas pide una propuesta aprobada.
- Esfuerzo: S

### MOD-06 — El aviso de PIN mal escrito dice «entre 4 y 6 números», y son de 4 a 8
- Gravedad: Bajo
- Módulo y archivos: `pagos/adaptadores/usuarios/adaptador.go:39`, `fiscal/dominio/errores.go:72`
- Regla que rompe: formato del PIN (`shared/usuarios/pin.go:29` y `:66`)
- Qué pasa: un PIN con formato inválido en Cuentas de cobro o en Fiscal responde un mensaje equivocado; catálogo, ofertas y pos dicen bien «de 4 a 8».
- Cómo se comprobó: cadena `shared/usuarios/bloqueo.go:125` → `ErrFormatoPIN` → adaptador → mensaje, y una prueba mínima en la copia temporal que compara el texto de `pagos` con la regla. Las pantallas que revisé validan antes, así que puede verse poco.
- Causa: hay cinco copias casi iguales del adaptador de PIN (catalogo, fiscal, ofertas, pagos, pos) y siete interfaces para lo mismo. Ya existe la pieza común, `shared/usuarios/error_pin.go`.
- Arreglo sugerido: corregir los dos textos y usar el de `shared`; después, unificar los adaptadores.
- Esfuerzo: S

### MOD-07 — No hay una sola llave que corte todo Mercado Pago
- Gravedad: Bajo
- Módulo y archivos: `cmd/server/main.go:832`, `pagos/servicio/cobros_recibidos.go:652-688`, `shared/config/config.go:114`
- Regla que rompe: ninguna. ADR 0033 lo decide por cuenta; es una sorpresa posible.
- Qué pasa: con `mp_integracion_enabled` apagada, el seguimiento de cobros recibidos sigue consultando a Mercado Pago las cuentas con `ver_cobros`. `POS_MP` admite solo `mercadopago` y `falso`; a diferencia de `POS_EAN`, no tiene `apagado`.
- Cómo se comprobó: lectura; `SeguirCobrosRecibidos` mira las cuentas, el intervalo y el 429, nunca la llave.
- Arreglo sugerido: aclararlo en el texto de la llave. Si el Dueño quiere un corte total, es un requisito nuevo.
- Esfuerzo: S

### MOD-08 — `run()` arma todo en una sola función de 678 líneas y el orden importa sin que nada lo controle
- Gravedad: Bajo
- Módulo y archivos: `cmd/server/main.go:204-880`
- Regla que rompe: ninguna; mantenimiento
- Qué pasa: hay 76 llamadas `Con…`/`Fijar…` y 88 imports del proyecto. Los servicios se necesitan entre sí, así que nacen incompletos y se completan después. Si alguien olvida una, compila: algunas funciones la tratan como apagada (`pos/servicio/ofertas.go:44`), otras devuelven error (`contabilidad/servicio/pin.go:36`). También hay reglas chicas ahí adentro: el motivo de la merma (`:622-629`), la conversión del receptor (`:583-601`) y los límites de la ventana de transferencia (`configQR`, `:983`).
- Cómo se comprobó: lectura y conteo. Ya produjo una falla real: dos seguidores agregados al arranque no se sumaron al apagado (FALLA-01 de `datos-backups-arranque.md`).
- Arreglo sugerido: partirlo en funciones por módulo (`armarPagos`, `armarFiscal`…), como ya se hizo con `armarIA` y `armarConfiguracion`; una lista única de tareas de fondo que el apagado recorra; y un control al final que nombre lo que quedó sin conectar.
- Esfuerzo: M

### MOD-09 — Puertos demasiado grandes
- Gravedad: Bajo
- Módulo y archivos: `catalogo/servicio/servicio.go:139` (159 métodos), `contabilidad/servicio/servicio.go:82` (97), `pagos/servicio/servicio.go:47` (75), `pos/servicio/servicio.go:317` (50), `pos/servicio/cobro_qr.go:82` (`PagosQR`, 32)
- Regla que rompe: ninguna; interfaces chicas del lado que las usa
- Qué pasa: una función nueva agranda el `Repositorio` de su módulo, y un falso de prueba tiene que cumplirlo entero. En `catalogo`, 109 de los 159 métodos los usa un solo archivo: hay puertos más chicos adentro esperando que los separen. `PagosQR` mezcla QR, transferencia, Point, devoluciones y cobros recibidos. Tres métodos sobran en el puerto: `ContarModelosSubidosActivos` no lo llama nadie, `InicioCobroVenta` solo una prueba y `ListarMovimientosTurno` solo el propio repositorio.
- Cómo se comprobó: conteo por script. De 154 interfaces, 70 tienen un solo método, lo que está bien.
- Arreglo sugerido: separar por tema solo cuando se toque ese tema (`fiscal` ya lo hace con `RepoNC` y `RepoContingencia`). `PagosQR` en QR, transferencia y Point sí conviene antes de sumar otra terminal.
- Esfuerzo: M por módulo

## 8. Propuestas, por beneficio y riesgo

| # | Propuesta | Beneficio | Riesgo | Esfuerzo |
| --: | :-- | :-- | :-- | :-- |
| 1 | Prueba con la lista de cruces de tablas permitidos (MOD-01 a) | Alto | Nulo, es una prueba | S |
| 2 | Campos de los eventos en `contratos_test.go` y aviso al cerrar uno ilegible (MOD-03) | Alto | Bajo | S |
| 3 | Corregir el texto del PIN (MOD-06) | Medio | Nulo | S |
| 4 | Lista única de tareas de fondo para el apagado (MOD-08, FALLA-01) | Alto | Bajo | S |
| 5 | Rechazar en ejecución las rutas sin clasificar (MOD-04) | Medio | Bajo | S |
| 6 | Resolver las ocho llaves muertas (MOD-05) | Medio | Bajo; necesita propuesta | S |
| 7 | Partir `run()` por módulo (MOD-08) | Alto | Medio: el orden importa | M |
| 8 | Adaptador de PIN, `clave_solicitud` y `DuenoConPIN` en `shared` (sección 9) | Medio | Bajo | M |
| 9 | Vistas para «ya facturado» (MOD-01 b) | Alto | **Alto**: decide facturas | M |
| 10 | Un solo dueño para escribir `pago.id_externo` y el estado del cobro recibido (MOD-02) | Medio | Alto: toca plata | M |
| 11 | Partir `PagosQR` y los `Repositorio` al tocarlos (MOD-09) | Medio | Medio | M cada uno |

Conviene hacer 1 a 5 primero: son chicas y protegen a las demás. Las 9 y 10, solo con pruebas previas y después de instalar. **No recomiendo** separar bases, pasar a microservicios ni agregar una librería de inyección: suman costo sin resolver nada de esto.

## 9. Piezas repetidas que ya deberían ser comunes

| Pieza | Hoy | Destino |
| :-- | :-- | :-- |
| PIN del Dueño | 5 adaptadores y 7 interfaces | `shared/usuarios` |
| `clave_solicitud` | 3 validadores iguales: `contabilidad/dominio/clientes.go:513`, `pos/dominio/clave_solicitud.go:7`, `fiscal/servicio/nota_credito_venta.go:52` | `shared` |
| `DuenoConPIN` (SQL sobre `usuario`) | 4 repositorios: contabilidad, fiscal, pagos, pos | `shared/usuarios` |
| Publicar en el outbox | 4 interfaces | Puede quedar: son de 1 o 2 métodos |
| Error de dominio con código y mensaje, y `DatosInvalidos` | Un tipo por módulo en pos, catalogo, contabilidad, pagos, fiscal y ofertas | Tipo común en `shared`; lo detalla el otro agente |
| Valores nulos para SQLite (`texto`, `entero`, `nulo`…) | Copias en 6 módulos | `shared/db` |
| CUIT, reloj, JSON y errores HTTP, auditoría | **Ya son comunes** (`shared/cuit`, `reloj`, `servidor`, `auditoria`) | Nada |

## 10. Fase Android

**Listo:** las funciones de caja y gestión salen por HTTP y `/ws`; la sesión es por dispositivo, hay emparejamiento y cada dispositivo tiene su venta en curso; los permisos se aplican en el servidor. En el frontend no encontré llamadas a funciones propias de Tauri.

**Falta (es trabajo previsto para AND-1, no un error):**
- `shared/config/config.go:167` obliga a escuchar en `127.0.0.1`.
- `shared/servidor/origen.go:24` acepta un solo origen, `http://` más la dirección exacta: con HTTPS rechazaría todo.
- La cookie va sin `Secure` (`shared/sesion/http.go:100`).
- Parte del estado vive en `localStorage` de cada pantalla (cobro de cuenta pendiente, avisos descartados): no pasa de un dispositivo a otro.

**Solo por terminal:** restablecer el PIN con la frase (ADR 0121, a propósito), homologación, actualización e instalación.

## 11. Revisado y bien

1. **Imports:** sin ciclos de paquetes, dominio limpio y sin acceso al `sqlite` ajeno. `internal/modulos_test.go` lo vigila y pasa.
2. **Base:** las vistas de 0119 y 0125; los triggers de exclusión entre cobros están en la base, donde no se pueden saltear.
3. **Eventos:** nombres con prueba de contrato; un evento sin manejador no se pierde; la impresora y ARCA quedan fuera de la transacción.
4. **Armado:** sin variables globales mutables a la vista en `run()`; los adaptadores se eligen en un solo lugar; `POS_*` inválido corta el arranque.
5. **Apagar integraciones:** IA, fuentes de códigos, Point, cobro integrado y Drive se apagan sin frenar la caja.
6. **Puertos:** definidos del lado que los usa.
7. **Piezas comunes:** CUIT, dinero, reloj, auditoría, outbox y respuestas HTTP.
8. **API:** toda ruta está clasificada para el Cajero, con prueba en las dos direcciones.

## 12. Sospechas sin comprobar

- Puede haber más columnas ajenas leídas en SQL armado por partes, que el script no ve.
- La exportación de PLU corre en el carril de la caja (`catalogo/servicio/balanza.go:188`, sin carril explícito) y su carpeta puede ser de red. Si esa carpeta se cuelga en vez de fallar, podría demorar el cajón y el ticket. No lo probé ni miré si el outbox corta por tiempo.
- No medí si las pruebas de flujo completo detectan **cada** campo renombrado en un evento (MOD-03).

## 13. Para otros

- Arranque: confirmo por lectura FALLA-01 (`main.go:828-831` contra `:869-875`).
- Consistencia: `responderFallo` y sus variantes, y `DatosInvalidos`, repetidos por módulo.
- Documentación: CLAUDE.md repite la frase «o una espera de transferencia en un cobro de cuenta (ADR 0102)».

## 14. No revisado

- Las suites completas, por instrucción.
- Las pruebas como fuente de acoplamiento, salvo las de límites y contratos.
- El detalle de `scripts/` y de los subcomandos de restauración, más allá de sus tablas.
- La operación simultánea de varias cajas: `caja_turno` admite un solo turno abierto, y no evalué si alcanza para AND-1.
