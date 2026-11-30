# 0006 — Secretos, PIN del Dueño y primer arranque

- Estado: aceptada (2026-11-30), en sus dos partes de T-PC1-04: (a) cifrado y arranque, y (b) Dueño y PIN. Las decisiones marcadas «(b)» quedan cerradas con la parte (b).
- Tarea: T-PC1-04 (parte a: cifrado y arranque; parte b: Dueño y PIN)
- Requisitos: RNF-04 (secretos cifrados, fuera de logs y del repositorio), RNF-02 (memoria del backend), RF-26 (Dueño con PIN, Argon2id), RN-21 (acciones sensibles con PIN), documento maestro 10.1 (rutas), `CLAUDE.md` (Secretos, Stack). Cierra el pendiente de dueño y permisos del ADR 0005 y la deuda de Host/Origin del ADR 0003.

## Contexto
El POS guarda secretos que no pueden ir en claro: certificados y tokens que vienen después (ARCA, Mercado Pago, LLM, Google Drive). Hay que decidir de dónde sale la clave para cifrarlos, cómo se verifica el arranque sin intervención del Dueño (el programa tiene que arrancar solo en la caja), qué pasa cuando falta la clave, y cómo se protegen la base y las carpetas. El documento maestro fija el esquema de claves (RNF-04): clave de datos local para operar y frase del Dueño solo para backups y restauración. No fija formatos, subclaves, ni el orden del primer arranque.

El PIN del Dueño (RF-26, RN-21) se decidió en la misma tarea y se parte en dos: (a) cifrado y arranque; (b) Dueño, PIN y subcomando `dueno-pin`. Ver «Dueño y PIN (b)» en la decisión.

## Opciones

**Origen de la clave de datos**

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Archivo de 32 bytes en `secretos/`, 0600, generado en el primer arranque | Arranca sin intervención; sin dependencias; la misma interfaz sirve después para envolverla | Quien lea el archivo lee los secretos; depende de los permisos |
| B. Frase del Dueño en cada arranque | Nadie sin la frase opera la base | La caja no arranca sola; la frase se pide cada vez |
| C. `systemd-creds` desde el inicio | Clave envuelta por el sistema | Depende del servicio y del usuario `pos` (T-PC1-26) |

**Derivación desde la frase**

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Argon2id (`x/crypto/argon2`) 64 MiB, t=3, p=1 | Estándar; los parámetros viajan con el backup | Memoria alta frente a RNF-02 (ver riesgos) |
| B. PBKDF2 o scrypt | Biblioteca estándar (PBKDF2) | Menos resistente a GPU o más difícil de parametrizar |

**Cifrado de secretos**

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. AES-256-GCM con nonce aleatorio (`cipher.NewGCMWithRandomNonce`) | Biblioteca estándar, autenticado, nonce sin reutilizar por error | Hay que cuidar el tope de 2^32 cifrados por clave (no se alcanza en el uso del POS) |
| B. XChaCha20-Poly1305 | Nonce largo | Dependencia nueva fuera de la biblioteca estándar |

## Decisión

**Clave de datos (a).** Opción A. Son 32 bytes crudos de `crypto/rand`, sin cabecera, en `secretos/clave-datos` con modo 0600. Ningún otro tamaño es válido. La clave nunca se usa directa: se derivan subclaves con HKDF-SHA256 (`crypto/hkdf`), `info = "pos/" + uso`:
- `pos/secretos/aes-256-gcm/v1` para los secretos;
- `pos/pin/pepper/v1` para el pepper del PIN (b).

**Formato del secreto cifrado (a).** Texto en columnas `TEXT`: `v1:` + `base64.RawURLEncoding(nonce[12] ‖ cifrado ‖ tag[16])`, con base64 estricto. El nonce es nuevo en cada `Cifrar`. AAD = `"pos-secreto/v1\x00" + propósito`, donde el propósito es ASCII imprimible de 1 a 128 bytes (por ejemplo, `llm.clave_api`). Tope de texto plano: 1 MiB. Un prefijo distinto o base64 inválido da `ErrFormatoCifrado`; un tag inválido, una clave de otra instalación o un propósito distinto dan `ErrSecretoDanado`. Los errores no llevan datos.

**Sin puerto ni adaptador falso para el cifrado (a).** Es un desvío de la tabla de la skill hexagonal. No es un sistema externo: es local, puro y sin red. Un falso escondería errores de AAD. Los consumidores (T-PC1-07 y siguientes) definen en su dominio el puerto que necesitan (por ejemplo `GuardarClaveLLM`), y su adaptador SQLite usa `*cifrado.Cifrador`. Las pruebas usan la implementación real con `cifrado.ClaveAleatoria()`.

**Publicación de la clave con `link(2)` (a, desvío del plan).** El plan decía `O_CREATE|O_EXCL|O_NOFOLLOW` directo sobre el destino. Se cambió: `GenerarClave` escribe los 32 bytes en un temporal `.clave-datos-*.tmp` de la misma carpeta (0600, fsync), lo enlaza a `clave-datos` con `link(2)` y borra el temporal; después hace fsync de la carpeta. Motivo: con `O_EXCL` directo, el proceso que pierde la carrera en el primer arranque podía leer una clave a medio escribir y fallar con `ErrClaveInvalida`. Con `link` la clave aparece completa o no aparece. El contrato no cambia: nunca pisa nada (con `EEXIST`, sea archivo o enlace, colgante o no), no crea la carpeta, y un enlace colgante en el lugar de la clave falla.

**Carga de la clave (a).** `CargarClave` abre con `O_NOFOLLOW|O_NONBLOCK|O_CLOEXEC`. Chequea en orden: tipo (archivo común), dueño y permisos (`perm & 0o077 == 0`, dueño = el proceso), tamaño (32). Un enlace da `ErrClaveInvalida`, no `ErrClaveInexistente`: si no, el primer arranque generaría otra clave encima.

**Frase del Dueño (a).** Solo queda la función `DerivarClaveFrase`: Argon2id puro, salida 32 bytes, con parámetros `ParametrosFrase = 64 MiB / t=3 / p=1`. La sal debe tener 16 bytes o más y la frase no puede estar vacía. Se agregan topes (m ≤ 262144 KiB, t ≤ 10, p ≤ 4) y `Pasadas` o `Hilos` en cero dan error, porque `argon2.IDKey` entra en pánico (desvío aceptado). La frase **no se pide ahora**: se pide en T-PC1-25 (backup y restauración). Las pruebas usan parámetros livianos, salvo la que verifica los valores por defecto. El vector de referencia de `phc-winner-argon2` (sin secret ni ad) se suma para comprobar la biblioteca fijada.

**Primer arranque y arranque sin clave (a).** Lo hace `inicializar`, igual para el servidor y para `dueno-pin` (b):
1. Verifica la carpeta de datos (dueño = el proceso, sin escritura de otros, modo 0755 o más cerrado) y `secretos/` (dueño = el proceso, modo 0700). Si falta `secretos/`, no arranca: el programa no crea carpetas (ADR 0003). Estas verificaciones van antes de abrir la base.
2. Abre `pos.db`. Verifica el dueño y los permisos de `pos.db`, `-wal` y `-shm` (revisa `-wal` y `-shm` antes de crear `pos.db`).
3. Clave:
   - `CargarClave` responde bien → sigue.
   - Falta la clave y **no hay ningún Dueño** → `GenerarClave`. Si otro proceso gana la carrera (`fs.ErrExist`), vuelve a `CargarClave`.
   - Falta la clave y **ya hay un Dueño** → no arranca: «Falta la clave de datos. Restaurá un backup con tu frase.». No genera otra.
   - Cualquier otro error (permisos, tamaño, enlace) → no arranca, sin tocar el archivo.

**Criterio de «ya hay Dueño» (a, desvío).** `hayDueno` cuenta cualquier fila `rol = 'DUENO'`, también las dadas de baja. Criterio conservador: si alguna vez hubo un Dueño, la base tuvo datos cifrados con la clave que se perdió, así que no se genera otra. El contrato queda en el comentario de `hayDueno` y con prueba (Dueño activo y dado de baja).

**Orden de la base y la clave (a, aceptado).** `pos.db` se crea antes de validar la clave (orden del plan). Si la clave falla, queda una base sin secretos, que no es peligrosa: el arranque siguiente valida la clave igual.

**Permisos y archivos temporales (a, aceptado).** Si se corta la luz entre crear el temporal y borrarlo, puede quedar un `.clave-datos-*.tmp` en `secretos/`. Es 0600 y no sirve para nada; se acepta.

**Host y Origin (a, cierra la deuda del ADR 0003).** `ProtegerOrigen(addr, h, logger)` envuelve todo el mux desde `main.go`, que conoce la dirección real del listener:
- `Host` tiene que ser exactamente `127.0.0.1:<puerto>`;
- `Origin`, si viene, tiene que ser exactamente `http://127.0.0.1:<puerto>` (un solo valor);
- si no, 403 con `{"error":{"codigo":"origen_no_permitido","mensaje":"Pedido rechazado."}}`, sin ejecutar el manejador interno, con un Debug que lleva método, ruta, Host y Origin recortados a 100 caracteres, y sin cookies ni autorización.

**Desarrollo (a).** `make dev` crea `.dev-data` y `.dev-data/secretos` con 0700 y, si ya existen, les aplica `chmod 0700`.

**Dueño y PIN (b).** Decidido en la parte (b), con los detalles que siguen:
- PIN de 4 a 8 dígitos, solo números. El primer arranque crea el Dueño sin PIN; `pos-server dueno-pin` lo pide dos veces por terminal, sin eco, y solo si stdin es una terminal. Sin PIN, las acciones sensibles se rechazan y el servidor arranca igual con aviso.
- `pin_hash` en formato PHC: `$argon2id$v=19$m=19456,t=2,p=1$<sal>$<hash>`. La contraseña de Argon2 es `HMAC-SHA256(pepper, pin)`, con pepper derivado de la clave de datos. Parámetros de PIN: 19 MiB, t=2, p=1 (ya fijados en `ParametrosPIN`). Al verificar se usan los parámetros del hash guardado. La comparación es en tiempo constante. Un solo cálculo de Argon2 a la vez.
- `dueno-pin` solo fija el PIN si todavía no hay uno (`WHERE pin_hash IS NULL`). Un PIN olvidado no tiene recuperación hasta T-PC1-24/26.
- Auditoría: `PIN_DUENO_CONFIGURADO` y `PIN_RECHAZADO` (RN-21). La fila de `PIN_RECHAZADO` lleva el motivo (`incorrecto` o `formato`); ninguna fila lleva el PIN ni el hash. `PIN_DUENO_CONFIGURADO` se escribe en la misma transacción que el `pin_hash`: si la auditoría falla, el PIN no queda guardado.
- Dueño inactivo (`activo = 0`): `RequierePIN` y `FijarPINDueno` dan `ErrSinDueno`, sin autorizar, sin auditar y sin calcular Argon2. `AsegurarDueno` devuelve ese mismo Dueño y no crea otro.
- `pos-server` acepta solo `dueno-pin` o ningún argumento. Cualquier otro argumento da «Uso: pos-server [dueno-pin]» y código 1, para que un error de tipeo no levante el servidor.
- `dueno-pin` lee por terminal (`x/term`): sin eco, y se niega si stdin es un pipe. Pide el PIN y la repetición; si no coinciden o el formato es inválido, da hasta 3 intentos y después corta sin guardar. Ctrl+C restaura la terminal y no guarda nada.
- El mensaje «El PIN ya está configurado. Para cambiarlo, usá Configuración.» apunta a una pantalla que todavía no existe. Cambiar el PIN queda para esa pantalla; hasta entonces el mensaje no lleva a ningún lado.

**Dependencias (aprobadas por el Dueño).**
- `golang.org/x/crypto` **v0.59.0**, por `argon2`. Sube `golang.org/x/sys` de v0.49.0 a v0.50.0 (indirecta). No cambia otras indirectas.
- `golang.org/x/term` v0.48.0 para leer el PIN sin eco (`IsTerminal`, `ReadPassword`), aprobada para la parte (b). No cambia otras indirectas.

## Consecuencias
- Cambios en `CLAUDE.md`: sí, versiones de `golang.org/x/crypto` v0.59.0 y `golang.org/x/term` v0.48.0 en el Stack. Se regeneraron los adaptadores con `python3 scripts/agentes/generar.py`.
- Si se pierde la clave de datos y ya hay Dueño, los secretos cifrados no se pueden recuperar sin un backup y la frase (T-PC1-25). El programa lo dice y no genera otra clave.
- Una `pos.db` copiada de otra instalación arranca, pero sus secretos dan «dañado» y el PIN no valida: el pepper sale de la clave de datos, así que el hash no coincide (b). No hay valor testigo guardado: sería una columna fuera del documento maestro 7.2.
- Go no garantiza borrar la clave de la memoria. Se acepta: el modelo de amenaza es local.
- Errores y logs sin datos: el cifrado no recibe logger. Las pruebas de logs (a7, a19, a28 y b37, que es el *Acepta 3* completo) cubren las salidas.
- **Riesgos abiertos:**
  - PIN corto sin bloqueo hasta PC-4 (T-PC4-02). Lo mitigan escuchar solo en loopback, Host/Origin, un Argon2 a la vez y la auditoría de cada rechazo.
  - Memoria de Argon2 frente a RNF-02 (≤ 100 MB de RSS). Un semáforo acota el uso; los parámetros viajan en el hash y se pueden ajustar. La medición en la PC real queda pendiente (pendiente 9 del plan).
  - Dueño inactivo sin PIN (hallazgo de la revisión b, ronda 1, aceptado). Solo se llega editando la base a mano: en PC-1 no hay pantalla para dar de baja al Dueño. Con `activo = 0` y sin PIN, `dueno-pin` pide el PIN dos veces y recién al guardarlo falla con «No se pudo guardar el PIN.» (`ErrSinDueno`), sin escribir nada. No se agregó un chequeo previo porque no estaba pedido; si se quiere, va junto al de «ya configurado».
  - El semáforo de Argon2 no mira el contexto: un pedido cancelado espera su turno. Se acepta hasta que haya API (AND-1).
  - `OperadorID` inexistente: `RequierePIN` devuelve el error sin fila de auditoría. Se acepta.
  - Ctrl+C durante la lectura del PIN: la goroutine de lectura queda bloqueada hasta que el proceso termina (enseguida). Se acepta.
  - Mensajes y código de salida de `dueno-pin` (texto de «Los dos PIN no coinciden», «Se canceló…», «Demasiados intentos…», código 1 ante argumentos desconocidos) no estaban en el plan. Quedan para que el Dueño los confirme en el cierre de (b).
- Deudas cerradas: Host/Origin (ADR 0003) y dueño y permisos de `pos.db`, `-wal`, `-shm` y `secretos/` (ADR 0005).
- Migración: ninguna en (a) ni en (b). `usuario.pin_hash` ya estaba en `0001_inicial.sql`. No hay índice de «un solo Dueño»: lo controla `AsegurarDueno`, que no arranca si hay más de uno activo.

## Cómo se revierte
- Código: revertir el commit de la parte (a) deja de usar `secretos/`, pero no borra nada. Si ya hay un `clave-datos` y secretos cifrados, esos secretos quedan sin uso, no se pierden: se restaura el backup previo (RF-74, T-PC1-26), no se revierte la clave.
- Dependencia: quitar `cifrado/argon2.go` y las pruebas que lo usan, y después volver `go.mod` y `go.sum` al commit `62aa1dc`. Quitar también la línea de CLAUDE.md y regenerar los adaptadores.
- En desarrollo: borrar `.dev-data/secretos/clave-datos` solo si no hay secretos guardados (en pruebas no los hay todavía).
- En producción, no se borra la clave de datos con secretos guardados.
- Parte (b): revertir su commit quita `usuarios`, `dueno-pin` y `golang.org/x/term`. El `pin_hash` ya guardado queda en la base (la columna es anterior a T-PC1-04) y no se borra; sin el código, el PIN simplemente no se usa. Quitar la línea de x/term de CLAUDE.md y regenerar los adaptadores.
