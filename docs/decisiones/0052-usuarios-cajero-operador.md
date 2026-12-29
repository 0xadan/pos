# 0052 — Usuarios Cajero, operador por dispositivo, bloqueo de PIN y permisos por rol

- Estado: aceptada (2026-12-15); backend en T-PC4-02 y pantalla programada (cierre de PC-4, 2026-12-18)
- Tarea: T-PC4-02
- Requisitos: RF-26, RF-32, RN-21, RF-77, CP-20, HU-03 `@PC-4`

## Contexto
Hasta PC-3 todo corría con el Dueño y su PIN. RF-26 y RF-32 piden Cajeros con permisos acotados y cambio de operador sin perder el ticket. ADR 0006 y 0010 habían aceptado el riesgo de probar PIN sin límite.

## Decisión
1. **Operador por dispositivo:** columna `dispositivo.operador_usuario_id` (migración 0035; `NULL` = Dueño). La marca «Dueño verificado» vive solo en memoria y se pierde al reiniciar o emparejar.
2. **Dueño verificado:** solo con `POST /api/operador` y su PIN; después ninguna acción de RN-21 le pide PIN, salvo emparejar y cambiar el PIN del Dueño (`SiemprePIN`). `POST /api/operador/salir` lo quita.
3. **Bloqueo:** 5 fallos seguidos bloquean 5 minutos (constante), persistido en la base y reevaluado dentro de la transacción. Los rechazos se auditan (`PIN_RECHAZADO`, `USUARIO_BLOQUEADO`), con un solo rechazo `bloqueado` por usuario y dispositivo. Respuesta 429 con `Retry-After`.
4. **Cajeros:** alta, baja lógica y cambio de PIN por API con PIN del Dueño y auditoría. Un solo Dueño; PIN de 4 a 8 dígitos.
5. **Permisos:** `shared/permisos` veda por patrón del mux las rutas de fiscal, compras, importación, aumento e historial; una prueba obliga a clasificar cada ruta nueva. El filtro de costos saca de las respuestas y rechaza (403) en los pedidos las claves de costo y margen, sin distinguir mayúsculas (`encoding/json` no las distingue); en `producto-rapido`, costo 0 vale como null.
6. **Atribución:** `operador.ID(ctx, defecto)` en auditoría, pagos y movimientos; sin operador (workers, subcomandos) cae al Dueño.
7. **Cobro manual:** con Cajero operando, `/api/caja/ticket/cobrar` y `/api/clientes/{id}/pagos` piden el PIN del Dueño (un solo PIN si también hay fiado sobre el límite); el `pago` guarda `autorizado_por`.

## Riesgo aceptado
Los intentos cuentan contra el sujeto (el Cajero que opera, o el Dueño). Por eso un Cajero no puede bloquear al Dueño al pedir autorizaciones, pero desde `U` (con el `usuario_id` del Dueño) o desde el emparejamiento se puede bloquear al Dueño 5 minutos, y cada Cajero activo suma 5 intentos por ventana contra el PIN del Dueño. El backend escucha solo en 127.0.0.1 y exige dispositivo emparejado. Mejora posible: contador global por PIN del Dueño.

## Consecuencias
- `operador_usuario_id` no figura en 7.2 del maestro; se puede sumar en la próxima versión (propuesta opcional).
- Sin dependencias nuevas.

## Enmienda del 2026-12-27: el bloqueo crece y «Hoy» lo avisa
Auditoría del 2026-12-26, B-022 (decisión del Dueño D14). Cambia el punto 3; el resto queda igual.

- **El bloqueo crece si se repite.** El primero de cada 24 horas dura 5 minutos; el segundo, 15; del tercero en adelante, una hora (`usuarios.DuracionDelBloqueo`). Se cuentan los `USUARIO_BLOQUEADO` de ese usuario en las últimas 24 horas (`VentanaBloqueos`), leídos de la auditoría dentro de la misma transacción.
- **Un PIN bien puesto no achica el siguiente bloqueo.** Borra el contador de fallos, como antes, pero no la cuenta de bloqueos del día: si no, quien prueba el PIN del Dueño espera a que el Dueño lo use y vuelve a empezar de 5 minutos.
- **Cada uno sigue con su cuenta** (el sujeto). No hay contador único para el PIN del Dueño: es lo que este ADR evita a propósito, para que un Cajero no pueda dejar al Dueño sin PIN.
- **Aviso en «Hoy»** (`PIN_BLOQUEADO`, advertencia, solo en «Hoy»): «Hubo N bloqueos de PIN en las últimas 24 horas: …», con los nombres y un botón a Informes › Auditoría. Se va solo a las 24 horas del último.
- **Riesgo que crece con esto:** desde `U` o desde el emparejamiento se puede bloquear al Dueño; antes eran 5 minutos y ahora, insistiendo, llega a una hora. Sale con `scripts/restablecer-pin.sh` (la frase del Dueño, por terminal), que pone un PIN nuevo y borra el bloqueo.
- El PIN del Dueño sigue siendo de 4 a 8 dígitos: pedir 6 queda a decisión del Dueño.
- La lámina H-Emparejar dice «Al quinto hay que esperar 5 minutos.»: sigue siendo cierto para el primer bloqueo del día y no se tocó.

## Enmienda del 2026-12-29: en un celular, NULL no es el Dueño (ADR 0143)
El punto 1 vale para la caja: `operador_usuario_id` NULL = Dueño. En un celular vinculado (`tipo` `PWA`), NULL es «sin operador»: todo da 403 `sin_operador` hasta elegir a alguien. El Dueño de un celular vive en memoria, con una llave que vence a los 15 minutos sin pedidos.

Los PIN malos puestos en un celular no suman en esta cuenta ni bloquean la caja: tienen la suya, con el mismo tope y la misma escala. Un bloqueo de la caja sí vale en el celular.
