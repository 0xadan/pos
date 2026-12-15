# 0052 — Usuarios Cajero, operador por dispositivo, bloqueo de PIN y permisos por rol

- Estado: aceptada (2026-12-15); backend en T-PC4-02, pantalla pendiente (`docs/tareas/FRONTEND-PENDIENTE.md`)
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
