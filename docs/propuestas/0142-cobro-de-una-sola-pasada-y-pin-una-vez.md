# Propuesta 0142 — El cobro con varios medios se carga una sola vez, y el PIN del Dueño también

- Estado: pedida y aprobada por el Dueño (2026-12-26: «si hacelo asi» y «cuando estoy en modo dueño no me pida el pin para nada»); programada; aplicada al maestro (v3.31)
- Tarea: T-NUE-145
- Secciones del documento maestro: sección 5 (fila `Espacio`), RF-06, RF-67, RN-21, HU-03

## Motivo

- En un cobro mixto, cuando entraba el QR la caja volvía al cobro y pedía otra vez el efectivo que ya se había cargado.
- `J` «Justo» no hace falta desde que `Enter` cobra justo (0141).
- El Dueño operando la caja tenía que escribir su PIN muchas veces, aunque lo acabara de poner.

## Texto propuesto

1. **RF-06:** «Los pagos se cargan todos antes de cobrar. Lo digital se pide primero, de a uno; cuando entra el último, la venta se cierra sola con el efectivo o el fiado ya anotados. Si un pago falla, vence o se cancela, la caja vuelve al cobro con todo lo anotado. Si hace falta algo de la persona (PIN, documento, rubro o cliente), no se cierra sola.»
2. **RF-67 y sección 5:** `J` pasa de «justo» a «Agregar»: deja anotado el pago que se ve y sigue con lo que falta. Lo que falta se muestra en el mismo recuadro que el vuelto.
3. **RN-21:** «Operando el Dueño, su PIN se escribe una sola vez: al conectar la caja o la primera vez que haga falta después de prenderla. Vale hasta salir, pasar a un cajero o reiniciar. Se escribe siempre solo para conectar la caja y para cambiar el propio PIN. Con un Cajero operando, el PIN del Dueño autoriza solo esa acción.»

## Impacto

- Dejan de pedir el PIN con el Dueño ya verificado: oferta bajo el margen, prueba del cajón, contraseña de las copias, «ya probé restaurar» y recuperar una copia (que sigue pidiendo la contraseña).
- Todo queda auditado igual, a nombre del Dueño.
- **Riesgo:** quien use la caja mientras dice «Dueño» puede hacer todo. Si queda otra persona, hay que pasar al cajero.
