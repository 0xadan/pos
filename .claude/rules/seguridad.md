---
paths:
  - "backend/internal/shared/{cifrado,usuarios,permisos,sesion,auditoria,registro,operador,servidor,web,tiemporeal}/**"
  - "backend/internal/**/*pin*.go"
  - "backend/internal/**/*{token,secretos,clave,frase}*.go"
  - "backend/internal/pos/servicio/devolucion.go"
  - "backend/internal/**/adaptadores/http/**"
  - "backend/cmd/server/*{pin,clave,frase,crearbackup,actualizacion}*.go"
  - "scripts/restablecer-pin.sh"
  - "frontend/src/**/*{Pin,PIN,pin}*"
---
# PIN, permisos, secretos y auditoría

Se carga sola al leer o editar un archivo de este tema: claves, PIN, permisos, sesión, auditoría y registros. Índice de reglas: `docs/sistema/README.md`.

## Secretos

- **Secretos** (certificados, tokens, claves) nunca en el repositorio ni en logs. Se cifran (AES-256-GCM) con la **clave de datos** local (`/var/lib/pos/secretos/clave-datos`, `0600`); la **frase del Dueño** cifra backups y permite poner un PIN nuevo si lo olvidó (solo por terminal, con `scripts/restablecer-pin.sh`, 3 intentos auditados y sin ruta en la API; ADR 0121) (RNF-04): se carga una vez con PIN y se guarda únicamente su clave derivada, cifrada con AAD `backup.clave_frase`; el Cierre Z no la pide y restaurar sí (ADR 0063), por terminal o desde la pantalla: dos pasos con PIN y se instala al reiniciar (ADR 0087). Las rutas son configurables: en pruebas se usan carpetas temporales. Al actualizar sin contraseña de las copias cargada, se pide dos veces (ADR 0027, enmienda B-009).

## Auditoría y PIN

- **Auditoría**: las acciones de RN-21 quedan en `LOG_AUDITORIA` y las que lo indican piden PIN del Dueño. Operando el Dueño, el primer PIN bueno lo deja verificado hasta salir, pasar a un Cajero o reiniciar; `SiemprePIN` queda solo para emparejar y cambiar el PIN del Dueño (ADR 0133); también vale para el código de vinculación del celular, que pide el PIN del Dueño aunque esté verificado (ADR 0147). Cada cajero puede tener permiso para descuentos, cajón o devoluciones sin ese PIN (apagado por defecto; ADR 0087): devoluciones solo hasta la mitad de la venta; anular y devolver seña o envase sin ticket lo piden siempre. Las tablas de registro (ventas, pagos, comprobantes, movimientos, historial, outbox, auditoría) son de solo agregado: nunca se borran.
- **Celulares** (ADR 0142 y 0143): el código de vinculación (6 números, 10 minutos) vive solo en memoria; la llave del Dueño en el celular también, en una variable, y vence a los 15 minutos sin pedidos o al cambiar su PIN; ninguna de las dos se guarda ni se loguea. La cookie `__Host-pos_celular` va con `Secure` y `HttpOnly`. `Tailscale-User-*` no autoriza nada; solo cuentan el origen exacto y la sesión. Los PIN malos de un celular se cuentan aparte y nunca bloquean la caja; un bloqueo de la caja sí vale en el celular. Vincular y dar de baja son acciones de RN-21 (`DISPOSITIVO_VINCULADO` y `DISPOSITIVO_REVOCADO`); restaurar anota cuántos celulares desvinculó.
- **PIN del Dueño desde un celular** (ADR 0144): autorizar cuenta sus fallos en una cuenta propia, separada de la de entrar al celular (`claveCuenta` con `autoriza`), y el error trae `intentos_restantes`. Entrar con el PIN propio no borra los fallos de autorizar.
- **Lo que no va a un celular** (ADR 0144): documento y teléfono de los clientes, el receptor de la previa de cobro, la tarjeta (`tarjeta_en_la_caja`), los costos (al Cajero se le sacan las claves de `ClavesCosto`) y el PIN, que no se guarda en el almacenamiento local. Una ruta nueva del celular sale cerrada hasta que se la abra en su lista (`permisos.Celular`).
- **Lo anotado sin conexión** (RN-29, ADR 0151): `POST /api/celular/anotaciones` controla el rol en cada anotación. El costo visto, solo el Dueño verificado; la nota, nunca un Encargado, y no queda como del Dueño si la sube otro. Las que esperan sobreviven a la baja y al cambio de persona: la pantalla no muestra importes, y el texto de una nota solo a quien ve las notas del turno.
- **Lo que queda guardado en un celular** (ADR 0148): la copia para consultar sin conexión. Los costos, solo con el Dueño, y se borran al salir o entrar otra persona, aunque no haya conexión; el bloqueo de los 15 minutos no cuenta como salir (RF-95). La baja y una vinculación nueva la borran entera. Sus rutas (`/api/celular/copia/`) no reinician los 15 minutos y van con `no-store`.
- **Publicar desde el celular** (RF-57, T-AND3-02): armar la pieza, pedir el texto a la IA y anotarla publicada son solo del Dueño verificado. Los diseños guardados quedan en la PC.
- **Control de góndola** (RF-96, T-AND3-04): lo hacen el Dueño, el Cajero y el Encargado, sin PIN ni auditoría; quién y cuándo quedan en `control_gondola`, de solo agregado. La lista no lleva costos.
- **Conteo de stock** (RF-97, T-AND3-05): cuentan el Dueño y el Cajero, solo desde el celular; el Encargado no, porque ve el stock. Aplicar pide el PIN del Dueño (él, ya verificado, no lo repite) y audita `CONTEO_STOCK_APLICADO` más un ajuste por producto. Descartar no pide PIN: queda quién en `conteo_stock`.
- **Recibir un pedido** (RF-98, T-AND3-06): solo el Dueño verificado, desde el celular y sin PIN; quién y cuándo quedan en `pedido_recepcion`. La respuesta no lleva costos. La foto del remito se ve solo en la PC y no va a la IA.
- **Tablero en el celular** (RF-79, T-AND3-03): las ventas y la ganancia del día son solo del Dueño verificado, y la app las tiene solo en memoria. Nunca lleva el efectivo esperado ni el fondo (arqueo ciego). El Cajero ve desde el celular lo que vence (`revisar=por_vencer`), sin costos; los demás filtros de «Para revisar» le siguen cerrados.
- **Foto rápida** (RF-56, T-AND3-01): desde el celular, subir una foto, quitarle el fondo y volver a la anterior son solo del Dueño verificado; verla, cualquiera con PIN. Va a Google solo al tocar «Quitar fondo». Subir una foto de la cola no reinicia los 15 minutos del Dueño.
- **Compra encargada** (RF-94, RN-27, ADR 0152): el permiso y que la compra sea la suya se miran en el servicio en cada pedido, también en las respuestas que llegan por la cola. Con «sin costos» el último costo no sale hacia ese celular; el precio de venta no sale nunca. La foto de la boleta no va a la IA hasta que el Dueño lo pide en la PC. Las respuestas no mueven caja, stock, costos ni precios.
- **Encargado** (ADR 0147): usa solo el celular, con su lista cerrada (`permisos.Encargado`); lo que no está ahí da 403 `sin_permiso`, aunque el rol sea de encargado. No ve ni puede: ventas, cobros, la caja (`/ws` de caja tampoco), clientes, deudas, notas del turno, ganancias ni margen; ninguna clave con `margen`, `ganancia`, `rentabilidad`, `vendid`, `ventas_` o `facturad` sale a un encargado, a ningún nivel. No recibe modelos de cartel, avisos de salud ni la lista de encargados de `GET /api/usuarios` (solo el Dueño con `incluir_bajas`). No le dan ni le quitan permisos de cajero (409 `solo_cajero`). Su PIN no entra a la caja: `CambiarOperador` lo rechaza antes de verificar, sin intento ni auditoría. Ofertas y pedidos en borrador se ven y se tocan solo si los armó él; lo ajeno da 404, salvo un pedido ya enviado (409 `pedido_no_editable`).
- **CSP** (ADR 0142 y 0145): la caja usa `default-src 'self'`. La entrada de celulares agrega `'wasm-unsafe-eval'` a `script-src`, solo para el lector de códigos (WebAssembly); no habilita `unsafe-eval` para JavaScript.

## Piezas

- Logs: `log/slog` con un filtro que nunca escribe secretos.
- Cripto: `crypto/aes` + `crypto/cipher` (GCM) y `golang.org/x/crypto` v0.59.0 (`argon2`, Argon2id; ver `docs/decisiones/0006-secretos-pin-primer-arranque.md`).
- Terminal: `golang.org/x/term` v0.48.0 (lectura del PIN y la frase sin eco en `pos-server dueno-pin [restablecer]`; ver `docs/decisiones/0006-secretos-pin-primer-arranque.md` y `0121-pin-nuevo-con-la-frase.md`).
