# Receta: agregar un evento del outbox

Para que algo pase después de guardar, sin frenar al que guardó: imprimir, facturar, exportar un archivo. El
**outbox** es una cola que está en la misma base: el pedido se guarda junto con el dato y una tarea de fondo lo
cumple. No sirve para avisar a la pantalla (eso es un aviso por WebSocket) ni para algo que tiene que haber pasado
antes de contestar.

## Antes de empezar

- [Trabajo en segundo plano](../arquitectura/segundo-plano.md): carriles, reintentos y qué pasa al confirmar una
  venta.
- [Entre módulos](../arquitectura/entre-modulos.md): capaz alcanza con una llamada directa.
- La skill `.agents/skills/outbox-idempotente/SKILL.md`.
- Contestá estas cuatro preguntas. De ahí sale casi todo el diseño:

| Pregunta | Qué define |
| :--- | :--- |
| ¿Qué pasa si se cumple dos veces? | Cómo se reconoce que ya estaba hecho. Se entrega **al menos una vez** |
| ¿Sirve si se cumple una hora tarde? | Si vence, y cuándo |
| ¿Sale a la red? | El carril: `CarrilFiscal` si puede tardar, `CarrilCaja` si no |
| ¿Hay que insistir siempre? | El tope de intentos, o `SinTope` |

## Pasos

1. **La constante**, en el servicio que lo publica. Se llama `Evento…` y su valor es el mismo nombre sin `Evento`.
2. **Los datos**, en una estructura con nombre propio del mismo paquete. Identificadores y poco más: el que lo cumple
   vuelve a leer la base.
3. **Publicarlo** con `Publicar`, **adentro de la transacción del dato**. Si alcanza con cumplir uno aunque se haya
   pedido varias veces, `PublicarSiNoHayPendiente`.
4. **`Despertar`, después de cerrar la transacción**, si tiene que ser ya. Sin eso se cumple igual, en la próxima
   vuelta de la cola (una por segundo).
5. **El manejador**, en el servicio que lo cumple: un tipo con `Manejar`. Lo que escribe en la base va en `Aplicar`,
   del `Resultado`: se guarda junto con «cumplido». Si falta algo que hace el otro carril, `SeguirEn`.
6. **La constante repetida** del lado que lo cumple, si es otro módulo: uno no importa al otro.
7. **Registrarlo** con `Registrar`, su carril y su tope, en `run` o en una función que `run` llame antes de arrancar
   la cola.
8. **El contrato**, en las pruebas de abajo.
9. **Regenerar las listas.**

## Ejemplo para imitar

- **El más chico:** la exportación para la balanza, `PLUBalanzaExportacionPedida`, commit `1c8e6bcd`. Todo está en
  `backend/internal/catalogo/servicio/balanza.go` y se registra en `conectarBalanza`
  (`backend/cmd/server/balanza.go`). Cumplirlo dos veces escribe el mismo archivo.
- **Entre dos módulos, con plata:** `CobroRecibidoFacturacionPedida`. Lo publica
  `backend/internal/pagos/servicio/facturacion_cobros.go` y lo cumple
  `backend/internal/fiscal/servicio/facturacion.go`. Antes de emitir vuelve a controlar que haga falta.
- **Con vencimiento:** `CajonAperturaPedida`, que lleva `vence_en`. Lo cumple
  `backend/internal/hardware/servicio/manejadores.go`.

## Lo que piden las pruebas

Se publicó un evento de prueba sin nada más:

- `TestContrato_LosEmisoresPublicanEsasEstructuras` (`backend/cmd/server/contratos_campos_test.go`) falló: «no está en
  el contrato de campos».
- `generar.py` cortó con un error: nadie lo cumplía.
- **El programa compiló y nadie más se quejó.** Un evento sin manejador queda pendiente para siempre; lo único que hay
  es un aviso en el registro, al arrancar.

En ese archivo se suma en tres listas:

| Lista | Qué dice |
| :--- | :--- |
| `emisoresDeEvento` | Con qué estructura se publica |
| `lecturas` | Qué campos usa cada uno que lo lee |
| `camposEnSQL` | Qué consultas leen esos datos directo de la cola, si hay alguna |

El par de nombres va en `TestContrato_EventosDelOutbox` (`contratos_test.go`). `PublicarSiNoHayPendiente` no pasa por
el contrato de campos.

## Qué se olvida siempre

- **Publicar afuera de la transacción.** Si se corta la luz en el medio, queda el dato sin su efecto, o al revés.
- **Que se repita.** El programa puede apagarse justo después de cumplir y antes de anotarlo. Para lo que sale afuera,
  primero se consulta y después se pide.
- **La hora de vencimiento sale del hecho, no de la publicación.** Se guarda en los datos del evento. Lo impreso y el
  cajón vencen porque un cajón que se abre solo diez minutos después es un problema.
- **Un evento lento traba a los de su carril.** En `CarrilCaja` eso es el cajón y el ticket; en `CarrilFiscal`, las
  facturas.
- **Los eventos viejos siguen en la base.** Una versión nueva tiene que entender los que dejó pendientes la anterior:
  un campo nuevo puede no venir. Tampoco se borran: la tabla `outbox` es un registro.
- **Recuperar una copia trae sus pendientes.** Se cumplen al arrancar, a veces días después. Hay dos excepciones
  hechas a mano: emitir una factura que no tiene número queda detenido hasta que alguien lo destraba, y lo impreso y
  el cajón se descartan por vencidos. Decidí qué corresponde para el tuyo.
- **Nada sensible en los datos.** `Publicar` rechaza los nombres que parecen una clave, pero no adivina.
- **Si lo que tiene que pasar viene de una venta**, casi siempre va en el `Repartidor`
  (`backend/internal/pos/servicio/repartidor.go`), para que valga por las dos puertas del cobro.

## Cómo comprobarlo

Desde `backend/`:

```bash
go test ./cmd/server -run 'TestContrato'
go test ./internal/shared/outbox
```

La prueba propia del manejador, al menos: cumplirlo dos veces deja lo mismo que una, y una falla a mitad de camino no
deja nada a medias. Al final, `python3 scripts/documentacion/generar.py`.
