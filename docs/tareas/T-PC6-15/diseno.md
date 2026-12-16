# Diseño — T-PC6-15 Cobro de cuenta corriente sin pagos dobles

Bocetos en `../pos-rediseno/bocetos/T-PC6-15/project/<Nombre>.dc.html`; PNG en `render/<Nombre>.png` (1366×768); generador `gen/gen.py`. **Para aprobar: solo el Dueño (pantalla de cobro).**

## Artboards (8)
| Artboard | Estado |
| :--- | :--- |
| `CobroCuentaCobrando` | Tocó «Cobrar»: todo apagado, «Cobrando $12.500…»; un segundo toque no hace nada |
| `CobroCuentaIncierto` | Corte, sin respuesta o 5xx: «No sabemos si se registró» y «Reintentar» |
| `CobroCuentaInciertoPin` | Lo mismo con medio digital y operador Cajero: «Reintentar · PIN» |
| `CobroCuentaRevisando` | Al reabrir con un cobro sin resolver: se reenvía solo antes de dejar cobrar |
| `CobroCuentaRegistrado` | 201, éxito normal |
| `CobroCuentaYaRegistrado` | 200, ya estaba hecho; «Debe ahora» sale de la ficha vigente |
| `CobroCuentaOtrosDatos` | 409 `clave_repetida`: aviso y «Ver cuenta», sin «Reintentar» |
| `CobroCuentaPinReintento` | PIN incorrecto en un reintento; al cerrarlo se vuelve a `CobroCuentaInciertoPin` |

## Base y patrones
- Base: `CobroCuenta` (marco 900×620, formulario), `CobroSinRed` / `CobroQR` (panel de problema «!» y de espera «…»), `CobroFiado` (recuadros de dato), `PinDuenoMalo`. T-PC4-07 no tiene boceto de este modal.
- Guía: §2.3 modal, §3.1 deshabilitado con el motivo y « · PIN», §3.7 PIN, §3.10 esperando y problema, §4. Combinación nueva: el panel de `CobroQR` con una tarjeta blanca de dato («Cliente · monto · medio») y círculo verde «✓» para el hecho (el lienzo no dibuja el resultado del cobro de cuenta).

## Decisiones
1. El formulario no cambia. Los estados nuevos reemplazan el cuerpo por un panel: sin campo de monto, chips ni teclado, no hay forma de cambiar monto ni medio.
2. En incierto no se muestra «Debe $…»: el saldo conocido puede ser viejo y haría creer que no se cobró.
3. Incierto y «Revisando» dejan cerrar con ✕ (el cobro queda guardado); «Cobrando» no. No hay botón para descartar el cobro sin resolver.
4. Al abrir `Alt+W` (o «Cobrar» en la ficha) con un cobro sin resolver, el modal arranca en «Revisando» con ese cliente; si vuelve a fallar, pasa a incierto.
5. 5xx y corte se ven igual: un solo aviso, sin chip «Sin internet» (el sistema es local).
6. Hecho: recuadros «Debía / Pagó / Debe ahora» en el 201; en el 200 solo «Pagó» y «Debe ahora» (ficha vigente), porque la resta puede no cerrar. «Vuelto» suma un recuadro solo si hay vuelto.
7. Pie del hecho: «Enviar comprobante por WhatsApp» pasa a secundario (hoy es verde, dentro del cuerpo) y «Cerrar» a primario. Otro cobro: se abre de nuevo el modal, ya con clave nueva.
8. Error de PIN en un reintento: el modal de PIN de siempre; cerrarlo vuelve a incierto, nunca al formulario. Bloqueo (429): `PinDuenoBloqueado` sin cambios.

## Textos del contrato (tal cual)
- «Ese cobro ya se registró con otros datos. Revisá la cuenta del cliente.» (409; primera frase de título, segunda de detalle). «PIN incorrecto.» (backend y lienzo).

## Preguntas para el Dueño
1. ¿«Ver cuenta» abre la ficha del cliente en Gestión y deja el ticket abierto en la caja? Sugerencia: sí.
2. Tras un 409, ¿cuándo se puede volver a cobrarle? Sugerencia: recién después de tocar «Ver cuenta»; si cierra con ✕, al reabrir ve el mismo aviso.
3. ¿Hace falta «Descartar» en incierto (por ejemplo, si devolvió la plata)? Sugerencia: no; reintentar es la única salida segura.
4. Línea del PIN: «Reintentar cobro de $12.500». ¿O «Cobro de cuenta de $12.500», igual que la primera vez?
5. «No se cobró dos veces.» en el 200: ¿se queda o alcanza con el título?
6. El contrato no trae el vuelto ni el «recibido» en el aviso de incierto: no los puse. ¿Los querés ver ahí?
