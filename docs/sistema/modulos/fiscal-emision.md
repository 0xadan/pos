# fiscal: emisión

Cómo se le pide a ARCA que autorice un comprobante que ya está creado: el permiso, el número, el envío y qué se hace si
no hay respuesta. Leelo antes de tocar `emision.go`, `wsfe.go` o `ta.go`. Qué se factura está en
[Qué se factura](fiscal-politica.md), y lo que resuelve una persona, en [Contingencia](fiscal-contingencia.md). El
índice es [fiscal](fiscal.md).

## Para qué está

ARCA exige que los números de cada serie sean seguidos y no perdona repetidos. El problema difícil es uno: **se mandó
el pedido y no llegó la respuesta**. No se sabe si ARCA lo autorizó. Si se manda otro con el número siguiente, puede
haber dos facturas por la misma plata.

La solución: guardar el número **antes** de enviar. Al volver a intentar, lo primero es preguntarle a ARCA qué tiene en
ese número.

## Servicios principales

En `backend/internal/fiscal/servicio/`: `manejador.go` recibe el evento, `emision.go` decide los pasos, `wsfe.go` habla
con ARCA y `ta.go` consigue el permiso. Las decisiones están en `fiscal/dominio/emision.go`.

## El permiso de ARCA

ARCA tiene dos servicios. **WSAA** da un permiso temporal, el **TA** (Ticket de Acceso). **WSFEv1** es el que factura,
y exige ese permiso en cada llamada. El TA se pide firmando un texto con el certificado del CUIT
(`fiscal/adaptadores/wsaa/cms.go`).

`ProveedorTA` lo guarda cifrado en la base, uno por CUIT, y lo reusa. Lo que hay que saber:

- Se renueva 10 minutos antes de vencer (`MargenTA`). Si en ese momento no hay red, sigue con el que tiene hasta que
  venza de verdad.
- No usa un permiso de otro entorno ni uno pedido con un certificado que ya se cambió.
- El pedido sigue aunque quien lo esperaba se haya ido, para no perder un permiso que ARCA ya dio: mientras vale uno,
  ARCA no entrega otro. Al apagar el programa se lo espera.
- Si ARCA rechaza el permiso en una **lectura** (error 600), se pide otro y se repite una vez. En el **pedido de CAE**
  no se repite nunca: se pide un permiso nuevo para la próxima vuelta y, si no lo dan, queda el que había.

## La cola por serie

Dentro de una serie los comprobantes van **de a uno**, porque el número siguiente depende del anterior. Hay tres
defensas, de la más barata a la más firme:

1. El carril fiscal de la cola procesa un evento por vez.
2. Un candado en memoria por serie (`Emisor.candado`), que comparte con «Destrabar».
3. Un índice único en la base: no puede haber dos comprobantes con número y sin respuesta en la misma serie. **Esta es
   la garantía**; las otras evitan trabajo de más.

Un comprobante con número y sin respuesta está **en vuelo**. Si otro de su serie encuentra uno en vuelo, espera 30
segundos (`EsperaSerieOcupada`) y vuelve a mirar, sin contar un intento. Las otras series siguen.

## Paso a paso de `Emitir`

1. Lee el comprobante. Si ya no está en `PendienteCAE`, no hace nada: por eso se puede llamar dos veces.
2. Toma el candado de la serie y **vuelve a leer**, porque pudo cambiar mientras esperaba.
3. Compara el punto de venta del comprobante con el que tiene hoy el CUIT. Si cambió, frena (`PV_CAMBIADO`).
4. **Sin número** (`reservar`): se fija que no haya otro en vuelo, le pregunta a ARCA cuál fue el último y guarda el
   siguiente con la fecha del día. Recién después envía.
5. **Con número**: no envía. Primero consulta qué tiene ARCA en ese número.

Todas las llamadas de una vuelta comparten 9 segundos (`PlazoEmision`), incluido el permiso. Es a propósito menos que
los 10 que espera el ticket impreso. Las escrituras en la base no usan ese plazo: aunque ARCA tarde, el resultado se
guarda.

### Después de consultar un número guardado

| Qué dice ARCA | Qué se hace |
| :--- | :--- |
| Lo tiene, con los mismos datos | Se guarda ese CAE. No se envía nada |
| Lo tiene, con otros datos | Conflicto: queda trabado hasta que alguien lo mire |
| No lo tiene, y el último es el anterior a este | Se reenvía **con el mismo número**, si no pasaron más de 5 días |
| No lo tiene, pero el último no es el anterior | No se sabe: no se reenvía ni se libera |
| Lo tiene sin CAE, o no contesta | No se sabe: se vuelve a consultar más tarde |

«Los mismos datos» son tipo, monto, documento del receptor y fecha, y en una nota de crédito también la factura que
corrige, si ARCA la informa (`MismoContenido`). La condición frente al IVA no se compara.

**Si el número se guardó con la hora de la PC adelantada**, ARCA rechazaría esa fecha. Cuando ya se consultó, ARCA no lo
tiene y pasaron 10 minutos del último intento, se reenvía el mismo número con la fecha de hoy (`enviarConFechaDeHoy`,
`fiscal/servicio/emision.go`). Si el último intento también quedó en el futuro, los 10 minutos se cuentan desde ahora.
La fecha nueva nunca es anterior a la del último comprobante con CAE de la serie, y si con eso no baja, sale con la que
tenía. La base deja mover esa fecha solo hacia atrás, sin CAE y con el mismo número (migración 0133).

Límite: si es el primer comprobante de la serie y el reloj está **atrasado** al reenviar, sale con la fecha del reloj.

### Después de enviar

- **Con CAE**: pasa a `FacturadaCAE`. Si es una nota de crédito, en la misma transacción cambia el estado de su
  factura.
- **Rechazo, y era el primer envío**: pasa a `RechazadaARCA` y se borran el número y la fecha. Ese número lo usa el
  siguiente.
- **Rechazo, pero hubo un envío anterior**: antes de liberar se consulta, porque el envío anterior pudo haber entrado.
- **Cualquier otra cosa**: es **incierto**. Se guarda lo que haya, se suma un intento y el número se conserva.

## Cuándo es incierto

La regla está en `fiscal/adaptadores/wsfe/cliente.go`: **todo es incierto salvo que se pruebe lo contrario**. Aprobado
es solo con un CAE de 14 dígitos y el punto de venta, tipo y número pedidos. Rechazado, solo en dos casos:

- ARCA contesta `R` para ese comprobante. Es rechazo **siempre**, con cualquier código.
- ARCA contesta con errores generales, sin nada sobre el comprobante, y **todos** están en la lista cerrada
  `rechazosSeguros` (`fiscal/dominio/wsfe_errores.go`). Con uno solo que no esté, es incierto.

Incierto no quiere decir que se mandó. También queda así si falló el permiso o la red después de guardar el número: el
código no intenta distinguirlo, y la consulta de la vuelta siguiente lo resuelve igual.

## Reintentos y cierres

`ManejadorEmision` traduce el resultado para la cola:

| Resultado | Qué hace la cola |
| :--- | :--- |
| Con CAE, o ya estaba resuelto | Termina |
| Sin red, incierto, sin certificado, sin punto de venta, CUIT dado de baja | Reintenta, sin tope. La espera crece hasta 10 minutos |
| Serie ocupada | Vuelve en 30 segundos |
| Rechazo | Termina con el código `rechazo_arca`. Sigue una persona |
| `CONFLICTO_CAE`, `PV_CAMBIADO`, `VENCIDO` | Termina, y el comprobante sigue en `PendienteCAE`: queda trabado |

El último renglón es la **serie trabada**: el comprobante espera a ARCA pero ningún evento lo va a mover. Si además
tiene número, ninguno de su serie sale hasta que alguien lo destraba.

## Puertos y adaptadores

`WSAA` y `WSFE`, los dos sobre HTTP sin biblioteca de ARCA y sin seguir redirecciones. El pedido de CAE se corta a los
8 segundos y el del permiso a los 15. El XML guardado lleva tachadas las credenciales.

## Tablas propias

Escribe `comprobante_fiscal` y el permiso en `cuit_monotributo`. Ver [Datos: facturación](../datos/facturacion.md).

## Rutas

Ninguna: la emisión no se pide por HTTP. «Probar la conexión» de un CUIT (`ProbarConexion`) consigue un permiso y nada
más: no prueba que se pueda facturar. Si hay uno guardado que vale, ni siquiera sale a la red.

## Eventos

Consume `ComprobanteEmisionPedida`, que lleva solo el número interno del comprobante.

## Quién depende de él

La contingencia usa el mismo `Emisor` para consultar y para tomar el candado. El ticket impreso espera a que un evento
fiscal termine ([factura](../flujos/factura.md)).

## Reglas que no se rompen

`.claude/rules/arca.md`. Los motivos: `docs/decisiones/0037-arca-wsaa-certificados.md`, `0038-arca-wsfev1-cliente.md`,
`0039-cola-cuit-pv-idempotencia.md` y `0043-factura-impresa-entrega.md`.

## Trampas

- **`Intentos` en 0 no prueba que no se envió.** El programa pudo morir durante el envío. Por eso `enviar` recibe
  aparte `numeroPrevio`: si el número ya estaba guardado al entrar, se supone que hubo un envío.
- **Nunca llamar a ARCA dentro de una transacción.** Hay una sola conexión de escritura: se frenaría la caja.
- **La fecha se guarda con el número y no cambia al volver a enviar solo.** (La acción «Reenviar» de una rechazada es
  otra cosa: toma número y fecha nuevos.) Se calcula en hora de Buenos Aires, no en UTC.
- **No renumerar «para salir del paso».** Un número guardado se resuelve consultando o con «Destrabar».
- **Agregar un código a `rechazosSeguros` libera números.** Hay que estar seguro de que con ese error general ARCA
  nunca autoriza.

## Pruebas que lo cuidan

En `backend/internal/fiscal/servicio/`: `emision_test.go` (casi todas las filas de las tablas de arriba),
`emision_adoptar_test.go`, `emision_plazo_test.go`, `fallas_corte_test.go`, `manejador_test.go`, `ta_test.go` y
`wsfe_test.go`. En `backend/internal/fiscal/adaptadores/wsfe/`: `cliente_test.go` y `cliente_plazo_cae_test.go`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Un dato nuevo que ARCA pide en la factura | `Solicitud` y `MismoContenido` (`dominio/`), el XML en `adaptadores/wsfe/`, y el falso |
| Qué hacer después de consultar o de un rechazo | `fiscal/dominio/emision.go`, con su caso en `emision_test.go` |
| Un error de ARCA que se trata mal | `fiscal/dominio/wsfe_errores.go` |
| Los plazos | `PlazoSolicitarCAE` y `PlazoEmision`. Tienen que seguir por debajo de `EsperaCAE` (`pos/servicio/eventos.go`) |
