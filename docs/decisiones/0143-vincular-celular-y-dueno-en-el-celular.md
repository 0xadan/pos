# 0143 — Vincular un celular, quién opera en el celular y el QR

- Estado: aceptada (2026-12-29, Dueño)
- Tarea: T-AND1-01
- Requisitos: RF-23, RF-26, RN-21, RNF-04; propuesta 0171 (RF-23 y RF-26, los 15 minutos; 7.2, `operador_usuario_id` NULL)
- Cambia: ADR 0010 (un dispositivo por celular), 0063 y 0087 (restaurar desvincula), 0133 (en el celular el Dueño vence y `SiemprePIN` suma pedir el código), 0052 (NULL en el celular es «sin operador»; los PIN malos de un celular se cuentan aparte)

## Contexto

Vincular un celular es dar acceso permanente a la caja desde afuera. Hace falta decidir cómo se da el código, quién
opera el celular y cuánto dura el Dueño en él, y qué pasa con el celular al restaurar una copia.

## Opciones

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| **A. Código de 6 números en memoria, 10 minutos, QR y PIN del Dueño en cada pedido de código** | Sin archivo secreto; el QR lo lee la cámara; el Dueño no deja un acceso sin PIN | Reiniciar el servidor anula el código |
| B. Código guardado en la base | Sobrevive a reiniciar | Un secreto más en la base y una tabla más |
| C. Llave del Dueño guardada en el celular (cookie o `localStorage`) | El Dueño no vuelve a poner el PIN | Un celular perdido queda abierto; `localStorage` es legible desde JS |
| **D. Llave del Dueño en memoria del celular, 15 minutos sin pedidos** | Cerrar la app la pierde; vence solo | Hay que poner el PIN otra vez tras cada cierre |
| E. QR generado con un paquete externo del frontend | Sin backend | Suma dependencias al frontend, que la caja también carga |

Para el QR, el repo solo tenía el QR nativo de la impresora (`GS ( k`), que no sirve en pantalla. Se eligió
`rsc.io/qr` v0.2.0 (sin dependencias transitivas; aprobada por el Dueño). Descartado: un generador propio, porque
corregir errores y máscaras a mano deja la falla para verla en un celular real.

## Decisión

1. **Código.** 6 números de `crypto/rand`, en memoria, vale 10 minutos (a los 10:00 exactos ya no), uno solo vigente.
   Pedir otro reemplaza al anterior. Cinco errores lo anulan; con cuatro el correcto todavía entra. Se gasta solo si
   el alta se guardó: un nombre repetido no lo quema. El código se controla antes que el nombre, para no revelar qué
   nombres existen. Cerrar la ventana del código lo anula (`POST /api/dispositivos/codigo/anular`). Reiniciar el
   servidor lo anula.
2. **Pedir el código siempre con PIN.** Con el Dueño ya verificado en la caja también se pide el PIN (`SiemprePIN`).
   El PIN de la baja sigue la regla de la PC (ADR 0133): si el Dueño ya lo puso, no vuelve a pedirlo.
3. **QR.** El backend devuelve la matriz (`qr: ["0110…"]`) y la pantalla la dibuja en SVG, con margen de 4 cuadros. El
   enlace es `<origen>/#vincular=123456`: la app lee el fragmento, lo borra con `history.replaceState` y lo manda por
   POST. Sin QR, quedan los 6 números.
4. **Operador en el celular.** `operador_usuario_id` NULL en un celular **no es el Dueño**: es «sin operador», y todo
   da 403 `sin_operador` hasta elegir a alguien.
   - **Cajero:** queda guardado en el celular hasta que alguien sale o cambia.
   - **Dueño:** vive en memoria. Su PIN devuelve una llave al azar que la app guarda solo en una variable y manda en el
     encabezado `X-Pos-Llave`. Cerrar la app la pierde. No se depende de un aviso de cierre (Android no lo garantiza).
   - **Vence a los 15 minutos sin pedidos.** No cuentan `/ws` ni `GET /api/celular/sesion`. La app también se bloquea sola
     a los 15 minutos sin tocarla. `GET /api/celular/sesion` sin la llave borra la verificación.
   - **La llave vale solo con el PIN con el que se abrió.** Si el PIN del Dueño cambia, desde la PC o por terminal, sale de
     todos los celulares en el momento (como mucho, un segundo). Cambiar el PIN de un Cajero también lo saca.
   - En la PC no cambia nada de ADR 0133.
5. **Cortes del WebSocket.** Se cortan al cambiar de operador, salir, dar de baja al celular o a esa persona, cambiarle
   el PIN y al vencer los 15 minutos. El rol se mira en cada aviso, no al conectar. `/ws` pide `Vinculado`; sin operador recibe solo
   `hola` (ADR 0142).
6. **Baja.** Como el resto de la PC: `activo=0`, `deleted_at`, `token_hash` y `operador_usuario_id` NULL. La fila queda
   para la auditoría. «Caja PC» no se da de baja y ese nombre no se acepta para un celular.
7. **Restaurar desvincula.** Restaurar una copia (terminal, pantalla y `--volver-atras`) desvincula todos los
   celulares dentro de la misma transacción de la instalación; la cantidad va en el detalle auditado. La vuelta
   automática de una actualización fallida no lo hace: su copia es de minutos antes.
8. **Auditoría.** `DISPOSITIVO_VINCULADO` y `DISPOSITIVO_REVOCADO`, con el nombre. Nunca el código, el token ni la llave.
9. **Sin migración.** `dispositivo` ya tiene las columnas. El nombre repetido se controla dentro de la transacción, con
   la única conexión de escritura.

10. **Los PIN malos de un celular se cuentan aparte** (revisión de seguridad, 2026-12-29; el plan aceptaba que
    bloquearan también la caja). Con la cuenta compartida, un celular perdido podía bloquear al Dueño una y otra vez e
    impedir su propia baja.
    - Son 5 por persona, sumando todos los celulares, y bloquean solo los celulares: 5, 15 y 60 minutos, con su propia
      escala de 24 horas. Un bloqueo de la caja sí vale en el celular.
    - La cuenta y el bloqueo viven en memoria: reiniciar los borra. La escala sale de la auditoría y no se pierde.
    - Los borran entrar bien, un PIN nuevo y «Desbloquear» en la PC (que aparece solo si también está bloqueado en la caja).
    - Se atiende un solo PIN de celular a la vez, así muchos juntos no hacen esperar al de la caja.

## Consecuencias

- Un celular = un dispositivo `PWA` con su cookie. Se reemplaza la regla de ADR 0010 de un solo dispositivo para la caja.
- Un Cajero elige su nombre y pone su propio PIN; no necesita el del Dueño. El Dueño pone el suyo al elegirse y de
  nuevo tras 15 minutos sin pedidos o al cerrar la app.
- Un celular perdido puede impedir que alguien entre desde los otros celulares, pero no desde la caja, y ahí se da de
  baja. Se acepta.
- A un Cajero bloqueado solo en el celular, la PC no lo muestra bloqueado: espera, o el Dueño le pone un PIN nuevo.
- Cambios en `CLAUDE.md`: ninguno de esta decisión (lo de `127.0.0.1` está en ADR 0142).
- `rsc.io/qr` v0.2.0 queda fijada en `.claude/rules/dependencias.md`.
- Sin comprobar con un celular real: escanear el QR con la cámara; que la app instalada conserve la sesión.

## Cómo se revierte

Quitar la ruta `POST /api/dispositivos/codigo` y el resto de `celular_http.go` deja la caja igual. Para volver a un
código guardado en la base, cambiar `Codigos` (`sesion/codigo.go`) por una tabla con su migración hacia adelante. El QR
se saca quitando `rsc.io/qr` de `go.mod` y el dibujo de la pantalla de Dispositivos.
