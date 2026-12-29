# 0133 — El PIN del Dueño se pone una vez, y el cobro mixto sigue solo

- Estado: aceptada (2026-12-26)
- Tarea: T-NUE-145
- Requisitos: RN-21, RF-06, RF-67; propuesta 0142
- Cambia: ADR 0052 §2, ADR 0088 (cajón de prueba), ADR 0063 y 0087 (frase y restauración)

## Decisión

1. `RequierePIN` deja al Dueño verificado en el dispositivo cuando el PIN es bueno y quien opera es el Dueño. Con un Cajero no. Emparejar también lo deja verificado.
2. `SiemprePIN` queda solo para emparejar y para cambiar el PIN del Dueño.
3. La marca sigue solo en memoria: se pierde al reiniciar, al salir o al pasar a un Cajero.
4. La pantalla relee el operador después de un pedido con PIN aceptado (`alPinAceptado`) y oculta el campo con `pinDirecto`.
5. Lo anotado en el cobro vive en memoria (`lib/planCobro.ts`) mientras se espera el pago. Se retoma una sola vez y solo sigue si lo que falta bajó exactamente por el monto pedido. Con cualquier otro importe, decide el cajero. La API no cambia.
6. El id del atajo sigue siendo `justo`, porque ya está en los `atajos.json` instalados.

## Riesgo aceptado

Una pantalla abierta como Dueño autoriza todo lo de RN-21. El Dueño lo pidió así; para dejar la caja a otro se pasa al Cajero.

## Enmienda (2026-12-27, auditoría B-105)

Un solo criterio en todos los módulos cuando hoy se rechaza: PIN vacío = `pin_requerido` (409), sin auditar un rechazo; mal formado = `pin_formato` (400) y auditado, también en Ofertas. El aviso de formato dice «de 4 a 8». Vive en `shared/usuarios`. Con el Dueño verificado el PIN vacío se sigue aceptando, y emparejar y cambiar su PIN (`SiemprePIN`) no cambian. Aprobado por el Dueño.

## Enmienda del 2026-12-29: en el celular el Dueño vence; SiemprePIN suma el código (ADR 0143)
Origen: T-AND1-01. La marca «Dueño verificado» de este ADR vale en la caja tal como está. En un celular (`PWA`) el Dueño vive en memoria con una llave que vence a los 15 minutos sin pedidos (no cuentan `/ws` ni la consulta de sesión), y se borra al cerrar la app. Cambia el punto 2: `SiemprePIN` también se pide para pedir el código de vinculación, porque da un acceso permanente. La baja no lo pide si el Dueño ya lo puso.
