# shared: seguridad

Los paquetes que cuidan quién hace qué y dónde se guarda lo secreto: `usuarios`, `sesion`, `operador`, `permisos`,
`auditoria`, `cifrado`, `registro` y `firma`. Leelo si vas a pedir un PIN, sumar un permiso, guardar una credencial o
dejar rastro de una acción. El recorrido con la pantalla está en [Permisos y PIN](../flujos/permisos-y-pin.md) y las
tablas, en [Usuarios y auditoría](../datos/usuarios-y-auditoria.md). El resto de `shared` está en
[su índice](shared.md).

## Para qué está

Responde cuatro preguntas, siempre en este orden:

1. **¿Desde qué aparato?** `sesion`, por la cookie.
2. **¿Quién lo está usando?** `usuarios` lo busca y `operador` lo lleva en el contexto del pedido.
3. **¿Puede usar esta ruta?** `permisos`.
4. **¿Hace falta el PIN del Dueño?** Lo decide cada servicio, llamando a `usuarios`.

Las tres primeras pasan solas en cada pedido ([Un pedido HTTP](../arquitectura/pedido-http.md)). La cuarta no: si un
servicio se olvida de pedir el PIN, nadie lo frena.

## Servicios principales

Las rutas cortas (`shared/…`) cuelgan de `backend/internal/`.

### `usuarios`: PIN y permisos

- **`RequierePIN`** (`shared/usuarios/servicio.go`) es la única puerta para autorizar algo con el PIN del Dueño.
  Devuelve quién autorizó, y ese dato va en la auditoría de la acción. Se llama **antes** de abrir la transacción:
  calcular la huella del PIN es lento a propósito y frenaría la única conexión de escritura.
- **`Exento`** (`shared/usuarios/operador.go`) dice si el Dueño ya está verificado en ese aparato. Mira la memoria del
  servidor, no lo que diga el pedido.
- **`CajeroPuede`** (`shared/usuarios/permisos.go`) dice si el Cajero tiene uno de los tres permisos. Lee la base cada
  vez: sacar un permiso rige en la acción siguiente.
- **`CambiarOperador`** (`shared/usuarios/operador.go`) pasa la caja a otra persona, con el PIN **de esa persona**.
- Altas, bajas y cambio de PIN de los cajeros están en `shared/usuarios/cajeros.go`; el PIN nuevo con la frase, en
  `shared/usuarios/restablecer.go`.

El PIN se guarda como huella Argon2id, un cálculo lento que encarece probar todos los números. Antes se mezcla con un
valor que sale de la clave de datos, así la base sola, sin esa clave, no alcanza para adivinarlo. Se calcula uno por
vez, para no llenar la memoria de la PC.

### `sesion` y `operador`

`sesion` da a la pantalla un token al azar en una cookie que el JavaScript no puede leer, y guarda solo su huella.
`sesion.CajaPC` encuentra el único aparato que hay hoy, y también lo usan los comandos de terminal para auditar.

Los celulares tienen su propia cookie (`__Host-pos_celular`, en `shared/sesion/entrada.go`), sus rutas (`permisos.Celular`) y
la llave del Dueño, que vive en memoria (`shared/usuarios/celular.go`). Los PIN malos de un celular se cuentan
aparte y no bloquean la caja (`shared/usuarios/pin_celular.go`). Autorizar con el PIN del Dueño desde un celular tiene
su propia cuenta (`claveCuenta` con `autoriza`) y el error trae `intentos_restantes` (ADR 0144). Detalle en
[Vincular un celular](../flujos/vincular-celular.md).

`operador` no hace nada por su cuenta: es el dato que viaja en el contexto, para que un servicio sepa quién opera sin
recibirlo como parámetro. `operador.ID(ctx, defecto)` es la forma habitual.

### `permisos`

`shared/permisos/rutas.go` tiene dos listas: `Vedadas`, que un Cajero no puede usar, y `Permitidas`. **Toda ruta tiene
que estar en una**. `shared/permisos/filtro.go` saca los costos de las respuestas para el Cajero, por el nombre del
campo (`ClavesCosto`). Con la misma lista, un pedido del Cajero que mande un costo se rechaza (`sin_permiso_costos`,
`shared/permisos/permisos.go`). Para el celular, `shared/permisos/celular.go` tiene otra lista, `permisos.Celular`, cerrada por
defecto: un patrón que no está da 403, también al Dueño.

### `auditoria`

`Registrar` escribe en la transacción de quien llama, así no hay acción sin rastro ni rastro sin acción. `RegistrarSolo`
abre la suya. Las acciones válidas se juntan al arrancar, en `accionesAuditoria` (`backend/cmd/server/inicio.go`). Las de los celulares son `DISPOSITIVO_VINCULADO` y `DISPOSITIVO_REVOCADO`, con el nombre del celular; nunca el código, el token ni la llave. Desde T-AND1-02 se suman `PRECIO_BAJO_RECHAZADO` (precio del Cajero por debajo del costo, sin guardar) y `PAGO_QR_NO_COINCIDE` (pago «sin venta» con «Cancelar igual»). `TICKET_CANCELADO` ya existía para `F11`; la PC la usa también para cancelar una venta de un celular, sin PIN. Ver [venta desde el celular](../flujos/venta-desde-celular.md).

La consulta de la pantalla está en `shared/auditoria/consulta.go`, y la frase corta de cada renglón, en
`shared/auditoria/resumen.go`. `ReservarConfiguracion` esconde el valor de una llave a quien no sea el Dueño verificado.

### `cifrado`: tres claves que no se mezclan

| Clave | Qué abre | Dónde está |
| :--- | :--- | :--- |
| **Clave de datos** | Los secretos guardados en la base | Un archivo aparte, `clave-datos`. La crea el primer arranque |
| **Contraseña de las copias** (la frase del Dueño) | Las copias de seguridad, y permite poner un PIN nuevo | En la cabeza o en un papel del Dueño. El sistema guarda solo la clave que sale de ella, cifrada |
| **Clave de firma** | No abre nada: prueba quién armó una actualización | En la PC donde se arma el paquete, nunca en el local. Es de `firma`, no de `cifrado` |

- **`Cifrador`** (`shared/cifrado/aesgcm.go`) cifra con un **propósito**: un texto que dice para qué es, por ejemplo el
  número de cuenta. Para descifrar hay que dar el mismo. Así un token copiado a otra fila no sirve.
- **`Subclave`** (`shared/cifrado/clave.go`) saca de la clave de datos una distinta para cada uso.
- **`ClaveFrase`** (`shared/cifrado/clave_frase.go`) es lo que sale de la contraseña de las copias. `Coincide` dice si
  la que se escribió es la cargada.
- `CargarClave` no acepta un archivo que puedan leer otros usuarios, de otro dueño o que sea un enlace. Con eso, el
  servidor no arranca.

### `registro`

Arma el registro del servidor con un filtro. Tacha cualquier dato cuyo **nombre** parezca secreto (token, pin, clave,
frase, cookie…) y revisa el texto de los errores. El tipo `registro.Secreto` va un paso más: se imprime siempre como
`[REDACTADO]`, también con `%v` o en JSON. En una ruta nueva, todo PIN, token o contraseña se recibe con ese tipo.
Varias de las que hay lo reciben como texto común y lo convierten al llamar al servicio.

### `firma`

Firma y comprueba paquetes con Ed25519: una clave privada que firma y una pública que solo comprueba. Se usa desde los
comandos de `backend/cmd/server/firma.go`. El recorrido está en [Actualización](../flujos/actualizacion.md).

## Puertos y adaptadores

No hay adaptadores acá. `pos`, `pagos`, `fiscal`, `ofertas` y `catalogo` piden el PIN por un puerto propio, que cumple
un adaptador (por ejemplo `backend/internal/pos/adaptadores/usuarios/`). `contabilidad`, `backups`, `hardware` y
`compras_ia` usan `usuarios` directo desde su servicio. En los dos casos el que decide es `RequierePIN`, salvo en las
tres acciones que puede hacer un Cajero con permiso (`autorizarConPermiso`, `backend/internal/pos/servicio/pin.go`).

## Tablas propias

`usuario`, `dispositivo`, `log_auditoria` y `secreto`. Qué guarda cada una y cómo se corrige:
[Usuarios y auditoría](../datos/usuarios-y-auditoria.md).

## Rutas

Las de sesión, operador, usuarios, auditoría y primer PIN: `grep '| shared |' docs/sistema/generado/rutas.md`. Todas las
de usuarios figuran como permitidas para el Cajero. Es a propósito: las que cambian algo piden el PIN del Dueño, que
puede ponerlo ahí mismo sin cambiar de operador.

## Eventos

Ninguno propio. Emparejar corta los WebSockets que tenía ese aparato. Dar de baja un celular, cambiarle la
persona, cambiarle el PIN a quien lo usa o vencer al Dueño en él también corta su conexión (ADR 0143).

## Quién depende de él

Todos los módulos con una acción delicada, y los comandos de terminal que piden PIN.

## Reglas que no se rompen

`.claude/rules/seguridad.md`. Los motivos: ADR 0006 (secretos y PIN), 0052 (bloqueos), 0063 (contraseña de las copias),
0087 (permisos por cajero), 0107 (PIN sin repetir), 0121 (PIN olvidado) y 0133 (el PIN una sola vez), en
`docs/decisiones/`.

## Trampas

- **`ErrPINBloqueado` también cumple `errors.Is(err, ErrPINIncorrecto)`.** Hay que mirar primero el bloqueo, o la
  pantalla dice «PIN incorrecto» a alguien que lo escribió bien. `ResponderErrorPIN` ya lo hace en orden.
  `TraducirErrorPIN` no traduce un bloqueo: antes hay que llamar a `ResponderBloqueado`.
- **`pin_intentos_max` de `features.json` no cambia nada.** El tope de 5 está fijo en `shared/usuarios/bloqueo.go`. Está
  anotado como B-053 en `docs/auditoria/INFORME_BACKEND.md`.
- **El filtro del registro no mira el texto del mensaje**, solo los datos con nombre y los errores. Un token pegado en la
  frase del mensaje queda escrito.
- **Tampoco adivina.** Un secreto en un campo llamado `valor` pasa entero. Para eso está `registro.Secreto`.
- **`RegistrarSolo` adentro de otra transacción se traba**: hay una sola conexión de escritura.
- **Con `clave-datos` perdida no se puede leer ningún secreto**: ni certificados de ARCA, ni tokens de Mercado Pago, ni
  los PIN. Se recupera restaurando una copia, que la lleva adentro.
- **El primer PIN se crea sin sesión** (`POST /api/dueno/pin`). Solo funciona mientras no haya uno.
- **`SiemprePIN` se usa en tres lugares y no más**: emparejar, cambiar el PIN del Dueño y pedir el código de vinculación de un celular (ADR 0143).

## Pruebas que lo cuidan

En `backend/internal/`:

- `shared/usuarios/bloqueo_test.go`, `bloqueo_crece_test.go` y `bloqueo_paralelo_test.go`: el tope, cuánto dura y que dos
  pedidos a la vez no lo salteen.
- `shared/usuarios/celular_pin_test.go`: que los PIN malos de un celular no bloqueen la caja y que la llave muera con el PIN.
- `shared/usuarios/operador_test.go`: cuándo vale la verificación del Dueño y cuándo se olvida.
- `shared/usuarios/restablecer_test.go` y `pin_unico_test.go`.
- `shared/sesion/servicio_test.go`, `shared/permisos/permisos_test.go`, `shared/auditoria/auditoria_test.go`,
  `shared/cifrado/aesgcm_test.go`, `shared/cifrado/clave_test.go`, `shared/registro/registro_test.go` y
  `shared/firma/firma_test.go`.

En `backend/cmd/server/`: `permisos_test.go` obliga a clasificar cada ruta y `pin_modulos_test.go` controla que los
cinco módulos con adaptador digan lo mismo ante un PIN vacío o mal formado.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Pedir el PIN en una acción nueva | `RequierePIN`, como lo haga ya ese módulo; la acción en el catálogo de auditoría y la pantalla: [Permisos y PIN](../flujos/permisos-y-pin.md) |
| Una acción auditada nueva | La constante en el módulo y en su función `Acciones()`, que junta `accionesAuditoria` (`backend/cmd/server/inicio.go`); si el módulo no tiene esa función, como `backups`, va directo ahí; su nombre para la pantalla, en `frontend/src/lib/auditoriaVista.ts`, y su frase, en `shared/auditoria/resumen.go` |
| Un permiso por cajero nuevo | La receta [Permiso por cajero](../recetas/permiso-por-cajero.md) |
| Guardar una credencial nueva | `Cifrador` con un propósito propio; que la API diga solo si está cargada |
| Un nombre más que el registro tiene que tachar | `segmentosSensibles`, en `shared/registro/registro.go` |
| Un costo con nombre nuevo | `ClavesCosto`, en `shared/permisos/filtro.go` |
| Tope o duración de los bloqueos | `shared/usuarios/bloqueo.go` (cambia el ADR 0052); los del celular, `pin_celular.go` (ADR 0143) |

## Permisos del Encargado (T-AND1-04, ADR 0147)

- `backend/internal/shared/permisos/encargado.go`: mapa `Encargado` (lista exacta de patrones). `permisos.Celular` suma el nivel `DuenoOEncargado`, y `Vedadas` cierra las rutas que son solo del Dueño (la vista simple y las de carteles de modelos).
- `permisos.Aplicar` (caja): Dueño y Cajero pasan; otro rol recibe 403 también en `/ws`.
- `shared/operador`: `RolEncargado = "ENCARGADO"`. `usuarios.OperadorDe` en la caja acepta solo cajeros guardados; en el celular, cajeros y encargados.
- `usuarios.CrearUsuario` reemplaza a `CrearCajero`; `FijarVistaSimple` y `PersonaDe` (nombre y vista simple) sirven a `sesion.OperadoresCelular`.
- `GET /api/usuarios` sin `?incluir_bajas=1` no trae encargados; con él, solo los ve el Dueño.
