# hardware

La impresora Epson y el cajón de plata, que se abre a través de ella. Leelo si vas a tocar lo que se imprime, si algo
sale repetido o no sale, o si el cajón no se abre. Qué se pide imprimir en cada caso lo deciden otros módulos: el
recorrido del ticket está en [Venta en efectivo](../flujos/venta-efectivo.md), y el de etiquetas y carteles en
[su flujo](../flujos/etiquetas-y-carteles.md). La balanza no está acá: es de
[catalogo](catalogo-etiquetas-y-balanza.md).

## Para qué está

Convierte datos en ESC/POS (el idioma de órdenes que entiende la impresora) y los manda por USB, sin pasar por el
sistema de impresión de Linux (CUPS). Hay dos caminos, y conviene saber en cuál está lo que se toca:

| | Por la cola | A pedido |
| :--- | :--- | :--- |
| Qué | Pulso del cajón, ticket, facturas, retiros, cierres y cobros de cuenta | Etiquetas, carteles, informes, listados, diagnóstico y las pruebas de Configuración |
| Quién lo manda | Un worker, después de guardar la operación | El pedido de la pantalla, en el momento |
| Si la impresora falla | Reintenta solo, durante un rato corto | Devuelve el error y no reintenta |
| Código | `hardware/servicio/manejadores.go` | `hardware/servicio/etiquetas.go`, `listado.go` y `panel.go` |

La cola es el [outbox](../arquitectura/segundo-plano.md): el pedido se guarda junto con la venta y se procesa después.

## Servicios principales

Las rutas cortas (`hardware/…`) cuelgan de `backend/internal/`.

- **`Manejadores`** (`hardware/servicio/manejadores.go`): atiende los tres eventos de la cola.
- **`ImpresoraEtiquetas`** (`hardware/servicio/etiquetas.go` y `listado.go`): todo lo que se imprime a pedido, no solo
  etiquetas. El nombre quedó chico.
- **`Panel`** (`hardware/servicio/panel.go`): estado de la impresora, página de prueba y prueba del cajón.
- **`hardware/dominio/`**: arma los bytes, sin tocar la impresora ni la base. Un archivo por impreso (`ticket.go`,
  `factura.go`, `cierre.go`, `etiqueta.go`…), más `escpos.go` (las órdenes) y `pc858.go` (acentos y ñ).

### La ventana corta

Un ticket o un cajón tarde molesta más de lo que ayuda: el cliente ya se fue. Por eso cada pedido lleva `vence_en`, que
se cuenta **desde que se confirmó la operación** y no desde el primer intento. Son 60 segundos para el cajón y 120 para
los papeles (`VentanaCajon` y `VentanaTicket`, `backend/internal/pos/servicio/eventos.go`; contabilidad tiene las
suyas). Una reimpresión cuenta desde que se pide. Al vencer se descarta y la caja lo avisa; si ya había vencido antes
de pedir la impresión, por ejemplo tras un corte largo, solo queda en el registro del servidor. La venta no se toca
nunca. Un pedido que vence a más de 3 minutos (`ventanaMaxima`) se hizo con la hora de la PC adelantada: también se
descarta y se avisa, para que el cajón no se abra ni salga un ticket horas después.

Mientras no venció, el cajón y los papeles se tratan distinto:

- **El pulso se reintenta solo si es seguro que no llegó nada.** El adaptador distingue dos errores: `ErrNoEnviado`
  (no salió ni un byte: apagada, desenchufada u ocupada) y `ErrIncierto` (salió una parte, o no se supo si terminó).
  Con el segundo, el pulso se descarta: pudo haberse abierto, y repetirlo lo abriría otra vez con nadie mirando.
- **Los papeles se reintentan con cualquier error.** Lo peor que puede pasar es que salga medio ticket y después uno
  entero.

Lo que no se arregla reintentando se descarta de una: un pedido ilegible, sin `vence_en` o de un tipo desconocido, o un
impreso que no se puede armar.

### No repetir

La cola puede entregar dos veces el mismo pedido. `Manejadores` recuerda en memoria los que ya resolvió, hasta que
vencen, y no los manda de nuevo. Un reinicio borra esa memoria: si la luz se corta entre imprimir y anotarlo, puede
salir un papel o un pulso de más. Es un riesgo aceptado (ADR 0018).

### El ticket espera la factura

Una venta con pago digital imprime el ticket y, detrás, una factura por cada pago, cada una con su corte. Si un único
medio digital paga toda la venta, sin vuelto, no hay ticket: sale solo la Factura C con los renglones, los pagos y el
pie (el papel único, RF-55; `factura_detalle.go`). Con mixtos, el ticket y las facturas como antes. ARCA tarda unos
segundos en dar el CAE (el número que autoriza la factura), así que el ticket espera hasta 10 segundos desde la
confirmación, y el papel único espera lo mismo. Mientras tanto suelta la cola, se vuelve a mirar cada 2 segundos y se
despierta apenas termina una emisión. Esperar no gasta intentos. En el papel único, «Imprimir factura» (`Alt+T`) lleva
«REIMPRESIÓN» si esa factura ya figuraba entregada en papel; la factura común no lleva esa marca.

No espera cuando no sirve: si la facturación ya falló, si no hay nada que facturar o si es una reimpresión (desde el
segundo pedido del ticket de la venta; el primero sí espera). Si el CAE
no llegó a tiempo, el ticket sale con «Comprobante en trámite» y la factura se saca después desde `Alt+T`. El
comprobante de un cobro de cuenta (`Alt+W`) espera igual, pero su factura se saca reimprimiendo ese comprobante.

Cuando la factura sale, se marca como entregada en papel **en la misma transacción que cierra el pedido**. Solo si la
entrega estaba vacía: no pisa que se haya mandado por otro medio. El botón «Imprimir factura» sí la pisa.

### Un cerrojo para todos

La impresora es una sola y los dos caminos la usan a la vez. `run` (`backend/cmd/server/main.go`) crea **una** impresora
y se la da a la cola, a `ImpresoraEtiquetas` y al `Panel`. Adentro tiene un cerrojo: un envío empieza cuando el anterior
terminó, y así un cartel no se mezcla con un ticket.

De ahí salen dos cuidados:

- Crear una segunda impresora para algo nuevo rompe la protección. Hay que pedir la que ya existe.
- Un envío largo frena al cajón. Por eso los carteles y las etiquetas van de a uno: entre dos copias puede entrar un
  ticket.

### El cupón del sorteo

El cupón de un sorteo (`hardware/servicio/cupon_sorteo.go`) sale por el outbox, después del ticket, y no vence: con la
impresora apagada queda «Sin imprimir» y reintenta hasta que sale, con una espera que crece hasta 10 minutos. Su
QR y el texto invertido de «REIMPRESIÓN» usan `Linea.QRModulo` e `Linea.Invertido` de `escpos.go`. Quién, cuándo y por
qué está en [ofertas: sorteo](ofertas-sorteos.md).

## Puertos y adaptadores

| Puerto | Para qué | Adaptador real | Falso |
| :--- | :--- | :--- | :--- |
| `Impresora` | Mandar los bytes | `hardware/adaptadores/usblp/` | `hardware/adaptadores/falso/`, con `POS_IMPRESORA=falso`: escribe a `impresora-falsa.bin` |
| `FuenteTicket` | Los datos del ticket | `hardware/adaptadores/pos/` | En las pruebas |
| `FuenteCaja` | Los de movimientos y cierres | `hardware/adaptadores/contabilidad/` | En las pruebas |
| `FuenteCobroCC` | Los del cobro de cuenta | `hardware/adaptadores/cobrocc/` | En las pruebas |
| `FuenteFacturas`, `RegistroEntrega` | Las facturas con CAE y marcarlas entregadas | `hardware/adaptadores/fiscal/` | En las pruebas |
| `Avisador` | Avisar a la caja | `hardware/adaptadores/tiemporeal/` | En las pruebas |
| `DuenoPIN`, `Auditor` | El PIN y la auditoría de la prueba del cajón | Los del resto del sistema | En las pruebas |

El adaptador real nunca traba la caja: abre sin quedarse esperando, corta a los 5 segundos y antes de cerrar espera a que
la impresora termine de recibir.

## Tablas propias

No tiene, y sus pedidos viven en `outbox`. Casi todo se lo dan los otros módulos, con una excepción:
`hardware/adaptadores/fiscal/fuente.go` lee por SQL `comprobante_fiscal`, `pago`, `cobro_recibido`, `venta` y `outbox`. Si
cambia una de esas tablas, hay que mirarlo.

## Rutas

Son cuatro. Tres son solo del Dueño: estado, página de prueba y prueba del cajón. `GET /api/impresora/avisos` la usa
también el Cajero: devuelve los avisos vigentes de su propio dispositivo, para la pantalla que estuvo sin conexión. Viven
en memoria: al reiniciar el servidor se pierden. `grep '| hardware |'
docs/sistema/generado/rutas.md`. Hay dos subcomandos de terminal: `pos-server prueba-impresora [cajon]` y `pos-server
diagnostico`.

## Eventos

Atiende tres, todos en el carril de la caja, y no publica ninguno: `CajonAperturaPedida`, `TicketImpresionPedida` y
`CajaImpresionPedida`. Quién los publica está en [eventos.md](../generado/eventos.md).

Avisa a la pantalla con el mensaje `impresora`: `reintentando` (solo en la primera falla), `ok` (solo si antes había
fallado) y `descartado`. Lo muestra `frontend/src/components/AvisoImpresora.svelte`, con el texto que manda el servidor.

## Quién depende de él

`pos` y `contabilidad` le piden por la cola. `catalogo`, `ofertas`, `pos` y `contabilidad` le piden a pedido, cada uno
con un adaptador propio (`<módulo>/adaptadores/impresora/`) sobre la misma `ImpresoraEtiquetas`.

## Reglas que no se rompen

`.claude/rules/impresion.md` (impresora, ventana corta, factura impresa) y `.claude/rules/instalacion.md` (diagnóstico).
Nunca imprimir dentro de la transacción de una venta.

## Trampas

- **Una impresora que falla frena el carril de la caja** hasta 5 segundos por intento.
- **La prueba del cajón no va por la cola.** Pide el PIN del Dueño, salvo que ya esté verificado, y deja rastro también
  si no se supo si salió. Hay una prueba por vez.
- **Un carácter que la impresora no conoce sale como `?`.** La tabla está en `pc858.go`. También cambia los caracteres de
  control: un nombre raro no puede meter una orden.
- **Un dato vacío no imprime su línea.** Si falta el teléfono en el ticket, falta en `comercio.json`.
- `impresora.json` y `comercio.json` se leen estrictos: con un error, el servidor no arranca. Desde Configuración rigen
  en el momento.
- **Fuera de producción, la factura sale marcada como de prueba.** Depende del modo de ARCA.
- El adaptador real rechaza un archivo común: con `POS_IMPRESORA` mal puesta da error en vez de llenar el disco.

## Pruebas que lo cuidan

Ninguna usa la impresora real: `backend/cmd/server/sin_impresora_real_test.go` lo controla. En `hardware/`:

- `hardware/servicio/manejadores_test.go` (ventana, pulso incierto y repetidos), `manejadores_factura_test.go` (la
  espera del CAE), `manejadores_caja_test.go`, `manejadores_cobro_test.go`, `panel_test.go` y `caliente_test.go`.
- `hardware/dominio/golden_test.go` y `golden_factura_test.go`: comparan los bytes con los archivos de
  `testdata/escpos/`. Si cambia un impreso, cambia su archivo.
- `hardware/adaptadores/usblp/impresora_test.go`.

En la pantalla, `frontend/e2e/caja-impresora.spec.ts` y `equipos-prueba-diagnostico.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Una línea del ticket o de otro papel | La receta [Dato en un impreso](../recetas/dato-en-un-impreso.md) |
| Una línea de la factura | `ImpresoFactura` (`hardware/dominio/factura.go`) y `hardware/adaptadores/fiscal/` |
| Un impreso de caja nuevo | El tipo en `contabilidad` y en `manejadores.go`, su armado en `hardware/dominio/` y su texto de aviso |
| Un informe a pedido | Un método en `ImpresoraEtiquetas` y un adaptador en el módulo que lo pide |
| Cuánto se espera o se reintenta | Las ventanas, en `pos/servicio/eventos.go` **y** en `contabilidad/servicio/eventos.go`; los 10 segundos del CAE están en tres lugares: `EsperaCAE` (`pos/servicio/eventos.go`), `esperaCAECobro` (`contabilidad/servicio/cobro_detalle.go`) y `maxEsperaCAE` (`hardware/servicio/manejadores.go`) |
| Ancho del papel, pin del cajón, encabezado | Configuración › Local y equipos, o `config/impresora.json` y `config/comercio.json` |
| Por qué se decidió así | `docs/decisiones/0018-impresora-escpos-ventana-corta.md`, `0043-factura-impresa-entrega.md`, `0074-carriles-outbox.md` y `0088-pruebas-de-equipos-lista-e-informes.md` |
