# Arquitectura

Las piezas del POS, cómo se hablan y dónde se conecta todo. Es un índice: cada tema tiene su archivo
en `arquitectura/`. Leelo la primera vez que tocás el backend, o cuando un cambio cruza módulos.
Para cambiar algo dentro de un solo módulo alcanza con el documento de ese módulo.
Las reglas que no se rompen están en `.claude/rules/`; acá se cuenta cómo está armado y por qué.

## Las piezas

```mermaid
flowchart LR
  P[Pantalla Svelte] -- HTTP JSON --> API[Rutas HTTP]
  WS[WebSocket] -- avisos --> P
  API --> S[Servicios de los módulos]
  S --> DB[(SQLite)]
  DB -- eventos guardados --> O[Worker del outbox]
  O --> IMP[Impresora y cajón]
  O --> ARCA[ARCA]
  SEG[Pollers y seguidores] <--> MP[Mercado Pago]
  SEG --> DB
  S --> WS
  SEG --> WS
```

- **Un solo programa.** `pos-server` (`backend/cmd/server`) sirve la API, el WebSocket y la interfaz ya
  compilada, y corre los procesos de fondo. No hay otro servicio que levantar. Los celulares entran por un
  segundo puerto local, solo si está configurado: la caja no depende de él ([entrada de celulares](arquitectura/pedido-http.md#la-entrada-de-celulares)).
- **La pantalla** pide y manda datos por HTTP. En la PC del local se abre dentro de una ventana de Tauri
  (un marco de escritorio, en `frontend/src-tauri/`), pero habla con el servidor igual que un navegador.
- **El WebSocket** es una conexión abierta por la que el servidor avisa sin que le pregunten. Va en un
  solo sentido: los cambios siempre entran por HTTP.
- **Los servicios** tienen los casos de uso de cada módulo. Son los que abren las transacciones.
- **SQLite** guarda todo en un archivo. Hay una conexión para escribir y varias para leer.
- **El outbox** es una cola guardada en la misma base. Lo que tiene que pasar después de una venta
  (abrir el cajón, facturar, imprimir) se anota junto con la venta y se hace aparte.
- **Los pollers** son tareas que preguntan cada tanto a Mercado Pago si llegó un pago.

La consecuencia de este diseño es que confirmar una venta en efectivo no depende de la red, de ARCA ni
de la impresora: solo escribe en la base. Lo demás se reintenta después.

Palabras que se repiten: **ARCA** es el organismo que autoriza las facturas, y **homologación** es su entorno
de prueba. **Worker** es una tarea que corre de fondo mientras el programa está prendido. **Point** es la
terminal de tarjetas de Mercado Pago. **Cierre Z** es el cierre del turno de caja.

## Temas

| Quiero entender | Documento |
| :--- | :--- |
| Qué pasa al prender y al apagar, en qué orden, y por qué no arranca | [Arranque y apagado](arquitectura/arranque-y-apagado.md) |
| Por dónde pasa un pedido antes de llegar al módulo; el WebSocket | [Un pedido HTTP](arquitectura/pedido-http.md) |
| Outbox, carriles, reintentos, pollers | [Trabajo en segundo plano](arquitectura/segundo-plano.md) |
| Cómo se usan los módulos entre sí y qué está prohibido | [Entre módulos](arquitectura/entre-modulos.md) |
| Los comandos de `pos-server` por terminal | [Subcomandos](arquitectura/subcomandos.md) |

## Los módulos

Cada uno es una carpeta de `backend/internal/`. Son diez y no se agregan más sin cambiar el documento
maestro: `TestModulosRNF07` (`backend/internal/modulos_test.go`) falla si aparece otra carpeta.

| Módulo | De qué se ocupa | Documento |
| :--- | :--- | :--- |
| `pos` | El ticket, la venta, el cobro y las devoluciones | [pos](modulos/pos.md) |
| `pagos` | Cuentas de cobro, Mercado Pago, cobros recibidos sin venta | [pagos](modulos/pagos.md) |
| `contabilidad` | Turnos, cierres, clientes, fiado, movimientos de caja, avisos de salud | [contabilidad](modulos/contabilidad.md) |
| `fiscal` | Facturas y notas de crédito, conexión con ARCA | [fiscal](modulos/fiscal.md) |
| `catalogo` | Productos, precios, stock, compras, etiquetas, búsqueda | [catalogo](modulos/catalogo.md) |
| `ofertas` | Ofertas, combos sugeridos y carteles | [ofertas](modulos/ofertas.md) |
| `hardware` | Impresora, cajón y lo que se imprime | [hardware](modulos/hardware.md) |
| `compras_ia` | Lectura de boletas y listas con IA, asistente | [compras_ia](modulos/compras_ia.md) |
| `shared` | Lo común: dinero, base, outbox, sesión, permisos, auditoría | [shared](modulos/shared.md) |
| `backups` | Copias, restauración y subida a Drive | [backups](modulos/backups.md) |

### Por dentro

Casi todos tienen las mismas tres capas. `dominio/` son las reglas, sin base ni red. `servicio/` son los
casos de uso, y declara como interfaz lo que necesita de afuera: a eso se le dice **puerto**.
`adaptadores/` son las implementaciones de los puertos: `sqlite`, `http`, los clientes de sistemas
externos, los falsos para desarrollo y las conexiones con otros módulos. `shared` es la excepción: es un
conjunto de paquetes sueltos.

## Sistemas externos

Cada sistema externo tiene un adaptador real y uno falso, y se elige con una variable de entorno al
arrancar: `POS_IMPRESORA`, `POS_MP`, `POS_ARCA`, `POS_EAN`, `POS_LLM` (la IA), `POS_DRIVE` y
`POS_TERMINAL`. Los valores posibles y el de fábrica están en
[`generado/configuracion.md`](generado/configuracion.md). Casi todas las funciones que eligen terminan en `De`
(`impresoraDe`, `cuentasMPDe`, `driveDe`); ARCA se elige en `puertosARCA` y la IA en `armarIA` y
`armarAsistente`. Están en `backend/cmd/server/`.

Qué dato sale a cada sistema y en qué momento es una regla, no una descripción: está en
`.claude/rules/consultas-externas.md`.

## Dónde se conecta todo

La función `run` de `backend/cmd/server/main.go` arma cada servicio, le pasa sus adaptadores y conecta
los módulos. No hay ninguna librería que lo haga sola: si algo no se conecta ahí, no existe. Los
archivos vecinos tienen partes de ese armado:

- `inicio.go`: carpetas, base, clave de datos y usuario Dueño.
- `arca.go`, `drive.go`, `balanza.go`, `llmclave.go` (la IA): el armado de esos sistemas.
- `configuracion.go`: qué se puede cambiar desde la pantalla de Configuración y cómo empieza a regir.
- `tareas.go`: el registro de las tareas de fondo, para poder pararlas.
- `salud.go`, `avisos_*.go`, `primeruso.go`: avisos que juntan datos de varios módulos.
- `restaurarpantalla.go`, `restaurarpendiente.go`: recuperar una copia desde la pantalla.

## Configuración: qué rige al instante y qué no

Las llaves de `config/features.json` se leen al arrancar. En `run` conviven dos formas de usarlas, y la
diferencia no se ve en la pantalla:

- `vigentes.Actual().X` lee el valor de ese momento. Lo guardado en Configuración rige enseguida.
- `features.X` es la foto del arranque. Un cambio recién rige al reiniciar.

Al conectar una llave nueva que se edita desde la pantalla, usá la primera forma.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Una ruta nueva | `adaptadores/http` del módulo y su permiso en `backend/internal/shared/permisos/rutas.go` |
| Un sistema externo nuevo | Puerto en `servicio/`, adaptador real y falso, una función `…De` y su variable |
| Algo que pasa después de guardar | Un evento del outbox, ver [Trabajo en segundo plano](arquitectura/segundo-plano.md) |
| Una tarea de fondo | Arrancarla en `run` y anotarla con `tareas.anotar` |
| Un dato de otro módulo | Ver [Entre módulos](arquitectura/entre-modulos.md) antes de escribir SQL |
