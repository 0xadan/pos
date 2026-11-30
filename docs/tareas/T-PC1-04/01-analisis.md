# Análisis — T-PC1-04 Secretos, usuario Dueño y PIN

## Tarea (del plan)
> Clave de datos local y cifrado AES-256-GCM (RNF-04). Derivación con Argon2id desde la frase del Dueño (la usa T-PC1-25). `USUARIO` con el Dueño creado en el primer arranque. PIN con Argon2id. Verificación "requiere PIN" reutilizable para RN-21 (RF-26, parte PC-1).
>
> *Acepta:* (1) un secreto cifrado se descifra después de reiniciar sin pedir la frase; (2) un PIN incorrecto se rechaza y queda auditado; (3) una prueba verifica que ningún secreto aparece en los logs.

Marcas: ninguna. No tiene [Persona] ni [Bloquea].

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RNF-04 | Clave de datos aleatoria de 256 bits en `/var/lib/pos/secretos/clave-datos` (dueño `pos`, `0600`, con `systemd-creds` si está disponible). Cifra certificados, tokens y credenciales con AES-256-GCM y deja que el servicio arranque solo después de un corte. La frase del Dueño deriva con Argon2id la clave de los backups y se pide solo para restaurar. PIN con Argon2id. Bloqueo tras 5 PIN fallidos. Token por dispositivo. Solo `127.0.0.1`. Nunca secretos en logs. | **Entra:** generar, leer y validar la clave de datos; `Cifrar`/`Descifrar` con AES-256-GCM; derivar con Argon2id desde la frase (solo la función); hash y verificación del PIN con Argon2id; ningún secreto en logs. **No entra:** el bloqueo tras 5 fallidos (PC-4, T-PC4-02), el token por dispositivo (T-PC1-08 / AND), Tailscale (AND-1), el uso real de la frase (T-PC1-25) y `systemd-creds` (ver hueco 9). |
| RF-26 | **PC-1:** usuario Dueño creado en la instalación, con PIN (Argon2id), que autoriza las acciones sensibles (RN-21). **PC-4:** usuarios Cajero y bloqueo. | Solo PC-1: fila del Dueño, su PIN y la verificación que autoriza. |
| RN-21 | Las acciones sensibles van a `LOG_AUDITORIA` con usuario, autorizante, dispositivo y detalle. Las marcadas piden el PIN del Dueño, en PC-1 también, como confirmación. | Solo el **mecanismo** reutilizable ("esta acción requiere PIN → verificar → autorizante = Dueño") y la auditoría del PIN rechazado. Ninguna acción de la tabla de RN-21 existe todavía: cada tarea suma la suya (T-PC1-19 recorre la tabla). |
| RF-46 | Registro de auditoría de RN-21 desde PC-1; cada tarea registra las suyas. | Suma al catálogo de `shared/auditoria` la acción del PIN rechazado (nombre: hueco 6). |
| 10.1 | `shared/` incluye "Cifrado" y "Usuarios/PIN". Secretos en `/var/lib/pos/secretos/`. Rutas configurables. | Ubicación del código. La ruta sale de `POS_DIR_SECRETOS` (ADR 0003). |
| 13 (paso 4) | Primer arranque: se genera la clave de datos (`0600`), se pide al Dueño su PIN y la frase, y se cargan los datos del comercio. | Entran la generación de la clave y la creación del Dueño con su PIN. Cómo se pide el PIN: hueco 1. La frase: hueco 3. Los datos del comercio quedan fuera (T-PC1-24, pendiente 11). |
| 7.2 `USUARIO` | `id, nombre, rol DUENO|CAJERO, pin_hash Argon2id, intentos_fallidos, bloqueado_hasta, activo`. | La tabla ya existe (`0001_inicial.sql`, solo esquema, `pin_hash` admite NULL). Esta tarea crea la fila del Dueño. |

### Escenarios de la etapa en curso
- `@PC-1` HU-03 "Acción sensible con PIN del Dueño" (`D` / `G` → se pide el PIN y queda en `LOG_AUDITORIA`): **esta tarea no lo cumple entero.** Deja el mecanismo y lo cierra T-PC1-19, cuando existan `D` y `G`. En esta tarea se verifica con una acción de prueba del catálogo de pruebas: PIN correcto → autorizante = Dueño; PIN incorrecto → rechazo y auditoría.
- `@PC-1` HU-04 "Fiado por encima del límite" (pide PIN): lo cumple T-PC1-15/16 usando este mecanismo.
- No hay escenarios Gherkin propios de esta tarea. El criterio *Acepta* manda.

### Casos de prueba del criterio *Acepta*
- **Acepta 1:** un secreto cifrado con la clave de datos, guardado en disco o en la base y releído con una instancia nueva (clave leída de `POS_DIR_SECRETOS`, "reinicio") se descifra igual sin frase ni interacción. Casos borde que conviene cubrir:
  - clave con permisos abiertos o que no es un archivo común → no arranca;
  - texto cifrado alterado → error de autenticación, sin pánico;
  - clave de otra instalación → no descifra.
- **Acepta 2:** `VerificarPIN` con un PIN incorrecto da un error de rechazo y deja **una** fila en `log_auditoria`:
  - `usuario_id` = Dueño y `dispositivo_id` = el de la llamada;
  - `accion` = la del hueco 6;
  - el detalle **no contiene el PIN** ingresado (ni su hash).

  Con el PIN correcto, el resultado lleva el Dueño como autorizante.
- **Acepta 3:** una prueba captura todo el `slog` (texto y JSON) mientras pasan estas operaciones:
  - generar y cargar la clave;
  - cifrar y descifrar, con errores incluidos;
  - crear el Dueño y fijar el PIN;
  - verificar un PIN bueno y uno malo;
  - derivar desde la frase.

  Afirma que no aparecen en la salida la clave (bytes, hex o base64), el PIN, la frase, el texto plano del secreto ni el `pin_hash`. También revisa la columna `detalle_json` de la auditoría.
- CP relacionados (de otras tareas, usan este mecanismo): CP-20 (PC-4), CP-34 (T-PC1-15/16), CP-41 (T-PC1-19) y CP-44 (T-PC1-25, la frase). Ninguno se cierra acá.

### Reglas de CLAUDE.md que aplican
- **Secretos:** nunca en el repositorio ni en logs. AES-256-GCM con la clave de datos (`/var/lib/pos/secretos/clave-datos`, `0600`). La frase **solo** cifra backups. Rutas configurables y carpetas temporales en pruebas.
- **Stack:** `crypto/aes` + `crypto/cipher` (GCM) y `golang.org/x/crypto/argon2`. La versión de `x/crypto` se fija al incorporarla, con aprobación del Dueño. Hoy no está en `go.mod`.
- **Auditoría RN-21:** las tablas de registro son de solo agregado. `log_auditoria.usuario_id` es NOT NULL con FK a `usuario`, así que hasta ahora no se podía auditar nada sin un Dueño.
- **Red:** solo `127.0.0.1`. Queda la deuda de `Host`/`Origin` del ADR 0003 (hueco 8).
- **Offline primero:** todo es local y no depende de internet.
- **Migraciones:** `0001_inicial.sql` ya está aplicada y no se edita. Si hace falta un cambio de esquema, va en `0002_*.sql`.
- **Fechas en UTC** con el puerto `Reloj`. **IDs enteros.** **Nombres de dominio en español** (`Usuario`, `Dueño`/`DUENO`).
- **Mensajes al usuario** en rioplatense, cortos y sin jerga (por ejemplo, el de arranque sin clave).
- No aplican: dinero, idempotencia externa, teclado RN-15 (sin frontend), ARCA.

## Fuera de alcance (y quién lo hace)
- Bloqueo tras 5 PIN fallidos, uso de `intentos_fallidos`/`bloqueado_hasta`, usuarios Cajero y `U` → T-PC4-02 (RF-26 PC-4, RF-32).
- Las acciones concretas de RN-21 (`D`, `G`, devoluciones, anulaciones, fiado sobre el límite, etc.) con su PIN y auditoría → T-PC1-15, 16, 18, 19, 22, 23, 24 (cada una suma la suya al catálogo).
- Cambio de PIN desde la pantalla de Configuración → T-PC1-24.
- Pedir la frase, cifrar el backup, envolver la clave de datos y restaurar → T-PC1-25. Acá va solo la función de derivación.
- Usuario `pos`, permisos de la instalación, `systemd`, `systemd-creds` en producción y el script de primer arranque → T-PC1-26.
- Sesión por dispositivo, token y WebSocket → T-PC1-08. Token por dispositivo para PWA y visor → AND.
- Datos del comercio → T-PC1-24 (pendiente 11).
- Guardar secretos concretos (clave del LLM, certificados de ARCA, tokens de MP) → T-PC1-07, T-PC3-01, T-PC2-xx. Acá va solo el servicio de cifrado.
- Tablero de auditoría → PC-6.
- Rotación de la clave de datos → no la pide el documento.

## Dependencias
- Tareas previas que esta usa:
  - T-PC1-01: `config.DirSecretos` (`POS_DIR_SECRETOS`), el filtro de `slog` y el tipo `registro.Secreto`;
  - T-PC1-03: `shared/db` (`EnTransaccion`, `Fecha`), la tabla `usuario` con `pin_hash` NULL permitido, `dispositivo` con «Caja PC», `shared/auditoria` (`Registrar`/`RegistrarSolo` con catálogo, hoy vacío), `registro.EsSensible`/`RedactarJSON` y `reloj.Falso`.
- Pendientes que dejaron para esta tarea:
  - **ADR 0003:** validar `Host`/`Origin` antes de la primera ruta con efectos ("T-PC1-03/04"). T-PC1-05 ya trae rutas con efectos ("todo por API"). Ver hueco 8.
  - **ADR 0005 y cierre de T-PC1-03:** verificar el dueño del archivo y los permisos de la carpeta de datos ("T-PC1-04 o la instalación"). Ver hueco 10.
  - **ADR 0005:** `sesion` no está entre las claves sensibles (queda para T-PC1-08, no para esta tarea). Al sumar nombres como `pin_hash`, `frase` o `clave_datos`, conviene confirmar que `EsSensible` los cubre. Por los segmentos `pin`, `frase` y `clave` ya deberían caer.
  - **ADR 0005:** el catálogo de auditoría está vacío. Esta tarea suma la primera acción.
- Lo que deja preparado para:
  - T-PC1-05 en adelante: Host/Origin, si entra acá;
  - T-PC1-07, T-PC3-01 y T-PC2: cifrado de secretos;
  - T-PC1-15/16/18/19/22/23/24: la verificación "requiere PIN";
  - T-PC1-24: el cambio de PIN, que reutiliza el hash;
  - T-PC1-25: la derivación con Argon2id;
  - T-PC1-26: el comando o paso de primer arranque;
  - T-PC4-02: el bloqueo.
- Lo que esta tarea no adelanta: el bloqueo, las pantallas y las rutas de cada acción de RN-21.

## Huecos y preguntas

### Bloqueantes (el Dueño las ve o cambian el comportamiento visible)
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | **¿Cómo se ingresa el PIN del Dueño en el primer arranque?** Todavía no hay frontend (T-PC1-08) ni instalador (T-PC1-26), y la sección 13 dice "se pide al Dueño su PIN". | a) El servidor crea la fila del Dueño sin PIN al primer arranque, y un subcomando del binario (por ejemplo `server dueno-pin`) pide el PIN por la terminal, sin eco y dos veces. T-PC1-26 lo llama desde el instalador y T-PC1-24 suma el cambio desde la pantalla. Mientras no haya PIN, toda acción que lo requiere se rechaza con "Falta configurar el PIN del Dueño". b) Ruta HTTP de "primer arranque" que fija el PIN solo si no hay ninguno: cualquier proceso local podría ganar la carrera y obliga a resolver Host/Origin ya. c) Variable de entorno `POS_PIN_INICIAL`: el PIN queda en el entorno, en la unidad de systemd y en `ps`. d) PIN por defecto (`0000`) con cambio obligatorio. | **a** | **sí** |
| 2 | **Formato del PIN:** ¿solo números? ¿Cuántos dígitos? El documento no lo dice, y hasta PC-4 no hay bloqueo por intentos. | a) Exactamente 4 dígitos. b) De 4 a 8 dígitos. c) De 6 a 8 dígitos (más seguro sin bloqueo, algo más lento en la caja). | **b**, con la advertencia de que hasta PC-4 no hay bloqueo (mitigado porque solo se escucha en loopback). | **sí** |
| 3 | **¿Se pide la frase en esta tarea?** La sección 13 la pide en el primer arranque, pero el plan dice que la derivación "se usa en T-PC1-25". | a) No: acá va solo la función de derivación con pruebas de vector conocido, y la frase se pide en T-PC1-25/26. b) Pedirla ya en el subcomando del hueco 1 y guardar lo que T-PC1-25 vaya a necesitar (sal, parámetros), antes de que T-PC1-25 haya definido el diseño del backup. | **a**: no adelantar el diseño de T-PC1-25 (ver Riesgos). | **sí** (el Dueño ve si se le pide la frase ahora) |
| 4 | **Nombre del usuario Dueño** creado al primer arranque. | a) Fijo, "Dueño". b) Se pide junto con el PIN en el subcomando del hueco 1. | **a**: se puede editar después (T-PC1-24). | no (si no hay respuesta, va **a**) |
| 5 | **Si falta la clave de datos pero la base ya tiene un Dueño** (o datos cifrados). Por ejemplo, alguien borró `secretos/` o se copió `pos.db` a otra PC. | a) No arranca, con un mensaje: "Falta la clave de datos. Restaurá un backup con tu frase." b) Genera una clave nueva en silencio: los secretos viejos quedan ilegibles para siempre. | **a**. Solo se genera la clave si es primer arranque de verdad: no hay clave y no hay Dueño. | **sí** (el mensaje y el comportamiento los ve el Dueño) |

### Resolubles con un criterio recomendado (arquitecto / orquestador)
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 6 | Nombre de la acción de auditoría del PIN rechazado y qué guarda el detalle. RN-21 no la lista. | a) `PIN_RECHAZADO`, `entidad` = `usuario`, `entidad_id` = Dueño, y en el detalle la acción que se intentaba autorizar. b) Además, auditar cada verificación correcta como `PIN_ACEPTADO`. | **a**. La verificación correcta ya queda como `autorizado_por` en la fila de la acción que la pidió. Nunca el PIN ni el hash en el detalle. | no |
| 7 | ¿El PIN rechazado incrementa `intentos_fallidos`? | a) No (el bloqueo es de PC-4). b) Sí, sin bloquear. | **a**: no se adelanta media funcionalidad. La auditoría ya cuenta los rechazos. | no |
| 8 | Deuda de `Host`/`Origin` (ADR 0003: "antes de la primera ruta con efectos, T-PC1-03/04"). ¿Entra acá? La descripción de T-PC1-04 no la nombra, pero T-PC1-05 ya trae rutas con efectos. | a) Hacerla acá, en `shared/servidor`: `Host` exacto `127.0.0.1:<puerto>`, y `Origin` ausente o del mismo origen. T-PC1-08 suma el origen de Tauri o del kiosco. b) Moverla a T-PC1-05 como primer paso y actualizar el ADR 0003. | **a**, anotada como pendiente heredado para que revisor-alcance no la marque como extra. **Confirmar con el Dueño en la Parada 1.** | no |
| 9 | `systemd-creds` "si está disponible". | a) Ahora, solo el archivo `clave-datos`. `systemd-creds` (vía `$CREDENTIALS_DIRECTORY`) se decide en T-PC1-26 con un ADR. b) Soportar las dos lecturas ya. | **a** | no |
| 10 | Pendiente de T-PC1-03: verificar dueño y permisos. | a) Acá se verifica lo propio: `clave-datos` es un archivo común (no enlace), con `0600` y dueño = uid del proceso; la carpeta `secretos/` sin acceso para grupo ni otros. Si no, no arranca. La carpeta de datos (dueño y escritura de otros) y el dueño de `pos.db` también se verifican acá, con el mismo criterio. b) Solo `secretos/` y la clave; el resto, para T-PC1-26. | **a**: cierra el pendiente de ADR 0005 en un solo lugar. Si al arquitecto le parece mucho, **b** y queda anotado. | no |
| 11 | ¿Quién crea `secretos/`? ADR 0003: el programa no crea carpetas. | a) La instalación (T-PC1-26) y `make dev` / las pruebas. Si falta, no arranca con un mensaje claro. b) El programa la crea con `0700`. | **a**: coherente con ADR 0003. `make dev` la prepara en su carpeta temporal. | no |
| 12 | ¿Dónde se guardan los secretos cifrados? El modelo 7.2 no tiene tabla de secretos. | a) Solo el servicio `Cifrar`/`Descifrar`. Cada consumidor guarda el texto cifrado en su columna (T-PC1-07, T-PC3-01) y usa datos asociados (AAD) con el propósito, para que no se puedan intercambiar. b) Una tabla genérica `secreto`: es una tabla nueva fuera de 7.2 y necesitaría propuesta. | **a**. La prueba del *Acepta 1* usa un archivo o una tabla de prueba. | no |
| 13 | Parámetros de Argon2id. La RAM de la PC es el pendiente 9 y RNF-02 limita la memoria. | a) PIN con parámetros moderados (por ejemplo, del orden de 19–64 MiB y 2–3 pasadas), en formato PHC dentro de `pin_hash`, para poder cambiarlos sin migrar. b) Frase con parámetros más pesados: se usa poco. | **a + b**. El arquitecto fija los valores; la verificación del PIN no debería tardar más de unos 300 ms en la caja. | no |
| 14 | ¿Ruta HTTP para verificar el PIN? CLAUDE.md pide exponer todo por API. | a) En esta tarea, sin rutas: la verificación se llama desde el servicio de cada acción sensible, que trae su propia ruta. b) `POST /api/pin/verificar` suelto: no autoriza nada por sí mismo y abre una vía para adivinar el PIN. | **a** | no |
| 15 | Versión de `golang.org/x/crypto` (dependencia nueva en `go.mod`). | Fijar la última estable compatible con Go 1.27.4 y anotarla en CLAUDE.md (Stack) y en un ADR. | Llevarla a la Parada 1 para la aprobación del Dueño (CLAUDE.md lo exige). | no (se aprueba con el plan) |

## Riesgos
- **Contradicción para T-PC1-25, no para esta tarea.** RNF-04 dice que la frase "se pide solo para restaurar", pero RN-07 cifra cada backup con la clave derivada de la frase al confirmar el Cierre Z, sin pedirla. Para eso hace falta guardar algo en la PC: la clave derivada envuelta con la clave de datos, o cifrado asimétrico. Si esta tarea fija ahora el formato de la derivación (sal, parámetros), no debería cerrar esa decisión. Se recomienda dejar solo una función pura y probada, y que T-PC1-25 decida qué se guarda, con un ADR.
- **PIN corto sin bloqueo hasta PC-4.** Con 4 dígitos y sin límite de intentos, un proceso local puede probar los 10.000 PIN. Lo mitigan escuchar solo en loopback, Host/Origin (hueco 8) y la auditoría de cada rechazo. Conviene anotarlo en el ADR.
- **Pérdida de la clave de datos** = secretos ilegibles. Sin el comportamiento del hueco 5, un arranque podría pisarla en silencio.
- **Fugas en logs por texto libre:** `RedactarTexto` es una heurística (ADR 0005). Los errores de cifrado y de PIN no tienen que incluir valores: hay que usar errores tipados y el tipo `registro.Secreto` para PIN y frase en memoria.
- **Auditoría sin Dueño:** como `log_auditoria.usuario_id` es NOT NULL, auditar un rechazo antes de que exista el Dueño fallaría. El Dueño tiene que existir antes de cualquier verificación (hueco 1a).
- **Memoria de Argon2id** contra RNF-02 (la RAM de la PC está sin confirmar, pendiente 9).
- **Alcance:** Host/Origin y la verificación de permisos de la carpeta de datos son pendientes heredados, no texto del plan. Si no se dejan aprobados en la Parada 1, revisor-alcance los puede marcar.

---

**Resumen para el orquestador.** La tarea no tiene escenarios Gherkin propios: manda el *Acepta* (tres pruebas). RF-26 entra solo en su parte PC-1. De RN-21 entra el mecanismo y la acción "PIN rechazado". RNF-04 entra sin el bloqueo, sin el token por dispositivo y sin `systemd-creds`. La tabla `usuario` ya existe y no hace falta migración, salvo que el arquitecto quiera una restricción de un solo Dueño (iría en `0002`). Trae dos pendientes heredados: Host/Origin (ADR 0003) y los permisos de la carpeta de datos (ADR 0005). Suma una dependencia nueva para aprobar, `golang.org/x/crypto`.

**Preguntas bloqueantes para el Dueño:**
1. Cómo se ingresa el PIN en el primer arranque (recomiendo un subcomando por terminal; el servidor crea el Dueño sin PIN).
2. Formato del PIN (recomiendo de 4 a 8 dígitos).
3. Si la frase se pide ya o en T-PC1-25 (recomiendo T-PC1-25).
4. Qué pasa si falta la clave de datos con una base ya inicializada (recomiendo no arrancar, con un mensaje que lleve a restaurar).

Para confirmar en la Parada 1: Host/Origin dentro de esta tarea y la versión de `x/crypto`.

Archivos de referencia:
- /home/arod/Projects/pos/docs/decisiones/0003-estructura-backend.md
- /home/arod/Projects/pos/docs/decisiones/0005-base-outbox-auditoria.md
- /home/arod/Projects/pos/backend/migrations/0001_inicial.sql
- /home/arod/Projects/pos/backend/internal/shared/auditoria/auditoria.go
