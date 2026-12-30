# Revisión — T-AND2-01

Revisores: alcance, datos, dinero, seguridad, caja, pruebas, disenador (comparación)

Una ronda, sin bloqueantes. Pruebas hizo 50 mutaciones: 22 sobrevivieron y se sumaron casos para las que importaban.

| Hallazgo | Severidad | Resolución |
| :--- | :--- | :--- |
| El pedido automático le estiraba los 15 minutos al Dueño en la PC | IMPORTANTE | Corregido: `OperadorCelularSinUso`, con prueba de reloj |
| El control no ve un nombre o un costo viejo si el reloj de la PC se atrasó | IMPORTANTE | Corregido: una vez por día se baja todo, con prueba |
| Oferta distinta con y sin conexión: empate por cantidad y primer código de pack | IMPORTANTE | Corregido, con prueba |
| PC lenta: lista guardada con la franja en «Al día» | IMPORTANTE | Corregido: «La PC no contestó. Precios de…» y «Probar de nuevo» |
| «Actualizar ahora» terminaba sin decir nada si se cortaba | IMPORTANTE | Corregido, con prueba |
| Vista simple sin conexión: no dejaba ver precios ni los datos | IMPORTANTE | Corregido |
| «¿Quién sos?» sin conexión: faltaba la franja y sobraba «Entrar» | IMPORTANTE | Corregido |
| Faltaban pruebas de cambio de persona con una bajada en curso, copia entera, costo sin cargar, margen del cursor | IMPORTANTE | Agregadas |
| Respuestas de la copia sin `no-store`; copia sin dueño si la baja se corta; copia de otra versión de la app | MENOR | Corregido |
| Escáner: modo Etiqueta sin conexión, botón angosto; ficha en línea que queda al cortarse | MENOR | Corregido |
| Franja de 48 px con flecha donde se toca; la lámina la dibujaba de 28 | MENOR | Queda en 48 px (mínimo para tocar); anotado en la lámina |
| App instalada y pestaña de Chrome abiertas a la vez comparten la copia | MENOR | Aceptado: se corrige sola con la copia entera del día |
| Atrás del teléfono desde «Consultar precios» sale de la app; ir a los datos y volver borra lo buscado | MENOR | Aceptado: no se pierde nada cargado |
| La etiqueta de balanza no se lee sin conexión | MENOR | Aceptado: dice que no está en los datos del celular |

No hubo segunda ronda: las correcciones las cubren sus pruebas y las suites completas de `05-verificacion.md`.
