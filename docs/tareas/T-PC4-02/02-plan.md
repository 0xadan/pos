# Plan — T-PC4-02 Usuarios Cajero, roles y cambio de operador

Estado: aprobado (2026-12-14)

## Resumen (lo que ve el Dueño)
El Dueño puede dar de alta, dar de baja y cambiarle el PIN a cada Cajero, siempre con su propio PIN y con auditoría. La caja guarda quién está operando en cada dispositivo. Con `POST /api/operador` (la tecla `U`, que llega con la pantalla) se elige un usuario y se ingresa su PIN, y el ticket en espera no se pierde.

Si opera un Cajero:
- no puede entrar a la configuración fiscal, ni a compras, ni a la gestión de costos, márgenes y precios;
- las respuestas le llegan sin campos de costo ni de margen;
- `D`, `G`, la anulación o devolución y el cobro digital confirmado a mano le piden el PIN del Dueño. La auditoría queda con el Cajero como usuario y el Dueño como autorizante.

Si el Dueño entró con su PIN por el cambio de operador, ya no se le vuelve a pedir el PIN. Quedan dos excepciones: emparejar y cambiar su propio PIN.

Cinco PIN incorrectos seguidos bloquean durante 5 minutos, Dueño incluido. Si el que se equivoca con el PIN del Dueño es un Cajero, el bloqueado es ese Cajero (no puede pedir autorizaciones por 5 minutos), así no puede dejar trabado al Dueño.

El Dueño puede «salir» (`POST /api/operador/salir`) para que la caja vuelva a pedirle el PIN.

Todo esto se prueba con pruebas de integración en Go contra la API. La pantalla queda diferida (modo backend).

## Supuestos a confirmar por el Dueño
El maestro no define estos puntos (huecos de `01-analisis.md`). Los eligió el Dueño delegado con el criterio «lo más conservador, sin ampliar el alcance»; el arquitecto ajustó dos (marcados).

1. **Usuarios.** El alta, la baja lógica (`activo=0`) y el cambio de PIN de Cajeros se hacen por API, con PIN del Dueño y auditados. La baja no tiene vuelta atrás: para reincorporar a alguien se crea un Cajero nuevo. Hay un solo Dueño y no se le puede dar de baja. El PIN tiene de 4 a 8 dígitos. El nombre se escribe en 1 a 40 caracteres y no puede repetirse entre usuarios activos (no se distinguen mayúsculas).
2. **Permisos del Cajero.** Las rutas vedadas son las de la tabla de abajo. **Ajuste del arquitecto:** `GET /api/proveedores` queda permitida, porque `Y` (pago a proveedor) la usa para listar proveedores y esa lista no trae costos.
   - **Costos y márgenes en las respuestas:** se aplica un filtro genérico que solo actúa con Cajero. Saca de toda respuesta JSON las claves de costo y margen y rechaza con 403 un cuerpo que las traiga con un valor que no sea `null`.
   - **Efecto del filtro:** `POST /api/productos` y `PUT /api/productos/{id}` exigen `costo_centavos`, así que en la práctica quedan vedadas al Cajero. El alta rápida de la caja (`producto-rapido`, CP-02) sí funciona, siempre que no mande costo.
   - **Mínimo alternativo**, si el Dueño lo prefiere más chico: vedar solo las rutas de la tabla y dejar el filtro para otra tarea. En ese caso no se cumple del todo lo de «sin acceso a costos» de la sección 3.
3. **Bloqueo.**
   - Se activa con 5 fallos seguidos y dura **5 minutos** fijos (constante; el valor no está en el maestro). Un acierto pone el contador en 0, y al vencer el bloqueo también vuelve a 0.
   - Un PIN con formato inválido (por ejemplo, de 3 dígitos) se audita pero no suma intentos.
   - Cada PIN incorrecto se audita (`PIN_RECHAZADO`) y el bloqueo se audita una vez (`USUARIO_BLOQUEADO`).
   - **Ajuste (segunda mirada, 4):** durante el bloqueo se audita como mucho **un** rechazo con motivo `bloqueado` por usuario y dispositivo; los demás responden 429 sin escribir. Así un bucle contra `emparejar` (ruta pública) no llena la auditoría ni ocupa la conexión de escritura de las ventas.
   - Límites: a los 5:00 exactos ya no está bloqueado (`ahora >= bloqueado_hasta`); `Retry-After` se redondea hacia arriba.
4. **El bloqueo vale para todos y también al emparejar.** Esto cierra el riesgo que ADR 0006 y 0010 habían aceptado.
   - **Ajuste del arquitecto:** hoy `pos-server dueno-pin` solo carga el **primer** PIN y si ya hay uno lo rechaza, así que no sirve para destrabar a un Dueño bloqueado. No hace falta: el bloqueo vence solo a los 5 minutos.
   - `FijarPINDueno` igual pone el contador en 0.
5. **No hay ruta de desbloqueo.** El bloqueo vence solo. Cuando el Dueño le cambia el PIN a un Cajero, se limpian su contador y su bloqueo.
6. El cambio de operador **no** cierra el turno.
7. **Quién queda registrado.**
   - La venta conserva el `usuario_id` de quien la abrió; el trigger de `0006_ventas.sql` no se toca.
   - La auditoría, los pagos y las ventas nuevas llevan al **operador del momento**.
   - Cualquier operador ve el ticket en espera (hoy se filtra solo por dispositivo).
8. **Dónde vive el operador.** Se agrega la columna `dispositivo.operador_usuario_id` (`NULL` = Dueño). La marca «Dueño verificado» vive solo en memoria, por dispositivo, y se pierde al reiniciar o al volver a emparejar.
9. **Operador por defecto:** el Dueño **sin verificar**. Sigue pidiendo PIN como en PC-1, así que el comportamiento por defecto no cambia.
10. **Dueño verificado.** Solo pasa a estar verificado con `POST /api/operador` y su PIN; escribir el PIN para `D` no lo verifica. Una vez verificado, ninguna acción de RN-21 le pide PIN, salvo **emparejar** y **cambiar el PIN del Dueño**. No vence por inactividad.
    - **Ajuste (segunda mirada, 1):** se agrega `POST /api/operador/salir`, sin PIN: si el operador es el Dueño verificado, deja de estarlo (vuelve a pedir PIN como en PC-1). Con un Cajero operando no hace nada: de Cajero a Dueño se pasa **siempre** con el PIN del Dueño. Sin esto, en un local sin Cajeros cargados la caja quedaría sin PIN hasta reiniciar.
11. **Contra quién cuentan los intentos** (**ajuste, segunda mirada, 2**; el Dueño delegado había elegido «siempre contra el dueño del PIN»):
    - En el cambio de operador, contra el usuario elegido.
    - Al pedir el PIN del Dueño con un **Cajero** operando, contra **ese Cajero**: al 5.º fallo queda bloqueado 5 minutos (no puede pedir autorizaciones ni volver a entrar con `U`; sigue vendiendo). Así un Cajero no puede bloquear al Dueño a propósito y dejar el local sin devoluciones, `G` ni cobro manual.
    - Con el Dueño operando o sin operador (emparejar), contra el Dueño.
    - En los tres casos el freno a probar PIN es el mismo: 5 intentos cada 5 minutos.
12. **Cambio de operador.** Se hace con `{usuario_id, pin}`. Usuario inexistente, inactivo o sin PIN devuelven el mismo «PIN incorrecto.». El bloqueado recibe su propio mensaje con la espera. El cambio de operador **no se audita**: no figura en RN-21, y los PIN rechazados ya quedan en la auditoría.
13. **Usuarios desde un Cajero.** Con un Cajero operando, el alta, la baja y el cambio de PIN de Cajeros se pueden hacer con el PIN del Dueño (RN-21): auditoría con el Cajero como usuario y el Dueño como autorizante. En una ruta vedada gana el 403 `sin_permiso`, antes de mirar el PIN.
14. **Alta rápida del Cajero (CP-02; segunda mirada, 5).** La pantalla de hoy manda `costo_centavos: 0` en `producto-rapido`. Para el Cajero, en esa ruta, `0` vale igual que `null` (no es 403); cualquier otro valor sí.
15. **Cobro manual (RF-77, RF-53, ADR 0024).** Pide PIN del Dueño solo si el operador es Cajero, tanto en `/api/caja/ticket/cobrar` como en `/api/clientes/{id}/pagos` (`Alt+W`). Si en una misma venta también hace falta autorizar el fiado por encima del límite, se pide **un solo** PIN y los dos registros de auditoría llevan el mismo autorizante.

## Diseño
- **`shared/operador`** (paquete nuevo, sin dependencias): define el `Operador` (`UsuarioID`, `Rol`, `DispositivoID`, `DuenoVerificado`) y las funciones `Con(ctx, op)`, `De(ctx)` e `ID(ctx, defecto)`. Lo usan `usuarios`, `permisos` y los módulos sin crear ciclos (`sesion` ya importa `usuarios`).
- **`shared/usuarios`** (el servicio actual crece):
  - **Verificación genérica de PIN por usuario** (`verificarPIN`), que usan `RequierePIN` (Dueño) y `CambiarOperador` (cualquier usuario). Pasos:
    0. Elige contra quién cuenta (`sujeto`): el Cajero operador del contexto si lo hay y se pide el PIN del Dueño; si no, el dueño del PIN (supuesto 11).
    1. Lee el sujeto en el pool de lectura. Si está bloqueado, devuelve `ErrPINBloqueado{Hasta}` sin calcular Argon2; audita el rechazo solo la primera vez por usuario y dispositivo en ese bloqueo (marca en memoria).
    2. Calcula Argon2 fuera de la transacción.
    3. En una transacción IMMEDIATE sobre la única conexión de escritura, vuelve a leer `intentos_fallidos` y `bloqueado_hasta` del sujeto. Si quedó bloqueado mientras tanto, rechaza aunque el PIN sea correcto. Si el PIN falla, suma un intento, en el 5.º fija `bloqueado_hasta = ahora + 5 min` y en esa misma transacción audita `PIN_RECHAZADO` (y `USUARIO_BLOQUEADO` si corresponde). Si acierta, pone el contador en 0 y `bloqueado_hasta` en `NULL`.
    4. La hora sale del puerto `reloj.Reloj` y se guarda en UTC.
  - **`ErrPINBloqueado`** cumple `errors.Is(err, ErrPINIncorrecto)`: cualquier traducción vieja falla cerrada con «PIN incorrecto.». Las traducciones nuevas lo miran primero.
  - **`RequierePIN`** primero revisa `Exento(ctx)`: el operador del contexto es el Dueño, el mapa de verificados lo confirma **en ese momento** para ese dispositivo y la solicitud no trae `SiemprePIN`. Si está exento, devuelve la autorización del Dueño sin pedir PIN. `Solicitud` suma el campo `SiemprePIN`, que llevan `Emparejar` y `CambiarPINDueno`.
  - **Mapa `verificados`** (`map[dispositivoID]duenoID` con mutex): `CambiarOperador` lo modifica bajo el mismo mutex que la transacción que escribe la columna; `OlvidarVerificacion(disp)` lo llaman `Emparejar` y `SalirDueno` (la ruta `salir`).
  - **Usuarios:** `CrearCajero`, `DarDeBajaCajero` (en la misma transacción pone en `NULL` el `operador_usuario_id` de los dispositivos que lo tenían), `CambiarPINCajero` (limpia contador y bloqueo), `ListarActivos`, `OperadorDe(ctx, dispID)` y `CambiarOperador`.
- **`shared/permisos`** (paquete nuevo, middleware). Se conecta así: `ProtegerOrigen(Exigir(permisos.Aplicar(usuarios, mux)))`.
  1. Solo actúa si hay un dispositivo en el contexto, es decir, en rutas protegidas.
  2. Lee el operador y lo pone en el contexto.
  3. Con un Cajero, toma el patrón con `mux.Handler(r)` (el patrón registrado exacto, así no se cuela una ruta sin limpiar) y si está en `Vedadas` responde 403.
  4. También con un Cajero: si el cuerpo es JSON con una clave de la lista `ClavesCosto` con valor distinto de `null` (o de `0` en `producto-rapido`, supuesto 14), responde 403. Si la respuesta es JSON, saca esas claves en todos los niveles. No toca `/ws` ni las respuestas que no son JSON.
  5. `ClavesCosto` = `costo_centavos`, `costo_real`, `costo_estimado`, `costo_unitario_centavos`, `costo_pack_centavos`, `margen_estimado_pb`, `margen_objetivo_pb`, `margen_pb`, `sumar_iva_al_costo`.
  6. El mapa de qué puede hacer cada rol vive acá, en un solo lugar. Para que no falle abierto (segunda mirada, 6), una prueba recorre **todos** los patrones del mux real y falla si alguno no está clasificado como «Cajero sí» o «Cajero no»: una ruta nueva obliga a decidir.
- **Atribución en los módulos.** Regla única: toda `Entrada` de auditoría, todo pago y toda venta nueva que hoy toma `DuenoConPIN(...)`, `v.UsuarioID` o `DuenoID` dentro de un pedido HTTP pasa a usar `operador.ID(ctx, <valor de hoy>)`. Sin operador en el contexto (workers, seguidor QR, subcomandos, pruebas viejas) queda igual que hoy.
  - Se conservan los chequeos de que el Dueño exista y tenga PIN (`DuenoConPIN`, `actor`).
  - Sitios: `pos/servicio` (cajon, ajustes, devolucion, cobro, cobro_parcial, validacion_fiscal, ticket, reimpresion, auditarQR), `contabilidad/servicio` (turno, cierres, movimientos, clientes), `fiscal/servicio/cuits.go`, `pagos/servicio` (servicio, facturacion_cobros), `catalogo/servicio.actor`, `shared/configuracion`, `backups/servicio/conexion.go` y `compras_ia/servicio`.
- **PIN en los módulos.**
  - Los puertos `VerificadorPIN` de pos, pagos y fiscal suman `DuenoVerificado(ctx) (int64, bool)`.
  - Un helper por módulo, `autorizarDueno(ctx, accion, operadorID, disp, pin, msjRequerido)`: si el Dueño está verificado, no pide PIN; si no, con PIN vacío responde `pin_requerido` con el mensaje de hoy y, con PIN, llama a `VerificarDueno`. Reemplaza los 7 chequeos de PIN vacío.
  - **Contabilidad** suma un puerto `VerificadorPIN` con su adaptador (`contabilidad/adaptadores/usuarios`) y su falso, para `Alt+W` digital.
  - Los adaptadores y manejadores que traducen errores de usuarios suman `pin_bloqueado` (429): pos, pagos, fiscal, catalogo, contabilidad, configuracion, sesion, backups y compras_ia.
- **Datos.**
  - Migración `NNNN_operador_dispositivo.sql`: `ALTER TABLE dispositivo ADD COLUMN operador_usuario_id INTEGER REFERENCES usuario(id)` (`NULL` = Dueño). **Requiere ADR**, porque 7.2 no tiene esa columna.
  - `usuario` ya tiene `intentos_fallidos`, `bloqueado_hasta` y `activo` (0001).
  - Acciones de auditoría nuevas: `USUARIO_CREADO`, `USUARIO_DESACTIVADO`, `USUARIO_PIN_CAMBIADO` y `USUARIO_BLOQUEADO`.
- **Estados (7.4):** no se tocan. **Outbox:** sin eventos nuevos. **Frontend:** diferido.

## Contrato de la API
Errores comunes (formato `{"error":{"codigo","mensaje"}}`):
- 400 `datos_invalidos` «Los datos enviados no son válidos.»
- 400 `pin_formato` «El PIN tiene que tener de 4 a 8 números.»
- 403 `pin_incorrecto` «PIN incorrecto.»
- 429 `pin_bloqueado` «Demasiados intentos. Probá de nuevo en N min.», con encabezado `Retry-After` en segundos (redondeado hacia arriba). Puede ser el bloqueo del Dueño o el del Cajero que pide la autorización
- 409 `pin_requerido` «Ingresá el PIN del Dueño.» (cada acción mantiene su mensaje de hoy)
- 409 `falta_dueno` «Primero configurá el PIN del Dueño.»
- 403 `sin_permiso` «Esto lo puede hacer solo el Dueño.»

Objeto `usuario` = `{"id":2,"nombre":"Ana","rol":"CAJERO","bloqueado_hasta":null|"2026-12-14T15:05:00.000Z"}`. `bloqueado_hasta` vale `null` si el bloqueo ya venció.

| Ruta | Pide | Devuelve | Errores propios | PIN / permiso |
| :--- | :--- | :--- | :--- | :--- |
| `GET /api/operador` | — | `{"operador":{"usuario_id":1,"nombre":"Dueño","rol":"DUENO","dueno_verificado":false}}` | — | cualquier operador |
| `POST /api/operador` | `{"usuario_id":2,"pin":"1234"}` (PIN **del usuario elegido**) | 200, mismo cuerpo que el `GET`, con el operador nuevo | 400 `pin_formato`; 403 `pin_incorrecto` (también si el usuario no existe, está inactivo o no tiene PIN); 429 `pin_bloqueado` | PIN del elegido; no se audita el éxito |
| `POST /api/operador/salir` | — | 200, mismo cuerpo que el `GET`. Dueño verificado → `dueno_verificado:false`; con Cajero operando no cambia nada | — | sin PIN (solo baja privilegios); no se audita |
| `GET /api/usuarios` | — | `{"usuarios":[usuario…]}`: solo activos, el Dueño primero y después por nombre | — | cualquier operador |
| `POST /api/usuarios` | `{"nombre":"Ana","pin_cajero":"4321","pin":"<Dueño>"}` | 201 `{"usuario":{…}}` (rol siempre `CAJERO`) | 400 `nombre_invalido` «Escribí un nombre de 1 a 40 letras.»; 400 `pin_formato` «El PIN del cajero tiene que tener de 4 a 8 números.»; 409 `nombre_repetido` «Ya hay un usuario activo con ese nombre.» | PIN del Dueño (salvo Dueño verificado), también con Cajero operando; `USUARIO_CREADO` |
| `POST /api/usuarios/{id}/baja` | `{"pin":"<Dueño>"}` | 204 | 404 `no_existe` «Ese cajero no existe o ya está dado de baja.»; 409 `es_dueno` «Al Dueño no se lo da de baja.» | ídem; `USUARIO_DESACTIVADO`. Si era operador de algún dispositivo, ese dispositivo vuelve a Dueño sin verificar |
| `POST /api/usuarios/{id}/pin` | `{"pin_nuevo":"5678","pin":"<Dueño>"}` | 204 | 400 `pin_formato`; 404 `no_existe`; 409 `es_dueno` «El PIN del Dueño se cambia en Configuración.» | ídem; `USUARIO_PIN_CAMBIADO`; limpia el bloqueo |

**Rutas existentes que cambian** (obligan a correr `make test-e2e` entera en F5; con el operador por defecto se comportan igual que hoy):
- `POST /api/caja/ticket/cobrar`: si el operador es Cajero y hay un tramo Transferencia, QR o Tarjeta en modo Manual, exige `pin` del Dueño. Error 409 `pin_requerido` «Ingresá el PIN del Dueño para confirmar el cobro a mano.». Audita `COBRO_DIGITAL_MANUAL` con `autorizado_por` = Dueño.
- `POST /api/clientes/{id}/pagos`: suma un campo opcional `"pin"`, con la misma regla para el cobro de cuenta digital.
- **Toda ruta que hoy recibe el `pin` del Dueño:**
  - Cuáles son: cajón, ajustes `D`, devoluciones, seña o envase, fiado sobre límite, configuración, genéricos, cuentas de cobro, CUIT y fiscal, contingencia, NC de cobro, facturación de cobros, Drive y clave IA.
  - Con el Dueño verificado, `pin` puede ir vacío.
  - Suma el error 429 `pin_bloqueado`.
  - Las dos que siempre piden PIN: `POST /api/configuracion/pin-dueno` y `POST /api/sesion/emparejar` (que además suma el 429).
- **Con Cajero:**
  - 403 `sin_permiso` en las rutas vedadas.
  - Respuestas JSON sin las claves de `ClavesCosto`.
  - Cuerpo con alguna de esas claves no nula: 403 `sin_permiso_costos` «Los costos y márgenes los carga solo el Dueño.».

**Rutas vedadas al Cajero** (patrón exacto del mux):

| Grupo | Patrones |
| :--- | :--- |
| CUIT | `GET /api/cuits`, `POST /api/cuits`, `PUT /api/cuits/{cuit}`, `POST /api/cuits/{cuit}/baja`, `POST /api/cuits/{cuit}/reactivar` |
| Fiscal | `GET /api/fiscal/cuits`, `PUT /api/fiscal/cuits/{cuit}`, `GET` y `PUT /api/fiscal/cuits/{cuit}/rubros`, `POST /api/fiscal/cuits/{cuit}/certificado`, `POST /api/fiscal/cuits/{cuit}/wsaa/probar`, `GET` y `POST /api/fiscal/topes`, `PUT /api/fiscal/topes/{id}` |
| Compras | `GET /api/compras`, `GET /api/compras/{id}`, `POST /api/compras` |
| Proveedores | `GET /api/proveedores/{id}`, `POST /api/proveedores`, `PUT /api/proveedores/{id}`, `POST /api/proveedores/{id}/baja`, `POST /api/proveedores/{id}/reactivar` (**no** se veda `GET /api/proveedores`) |
| Precios y costos | `POST /api/catalogo/aumento`, `POST /api/catalogo/aumento/previsualizar`, `POST /api/catalogo/precio-sugerido`, `GET /api/productos/{id}/historial` |
| Importador | `GET /api/catalogo/importar/starpos/config`, `POST /api/catalogo/importar/starpos`, `.../previsualizar`, `.../exportar` |

- **WebSocket:** sin eventos nuevos.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/NNNN_operador_dispositivo.sql` | nuevo | La columna del operador |
| `backend/internal/shared/operador/operador.go` (+`_test`) | nuevo | El operador en el contexto |
| `backend/internal/shared/usuarios/{bloqueo,cajeros,operador}.go` (+`_test`) | nuevo | Bloqueo, alta, baja y PIN de Cajeros, cambio de operador y verificados |
| `backend/internal/shared/usuarios/{servicio,pin,doc}.go` | modif. | `RequierePIN` con bloqueo y exención, `SiemprePIN`, errores nuevos y `Acciones()` |
| `backend/internal/shared/usuarios/http.go` (+`_test`) | nuevo | Rutas `/api/operador` y `/api/usuarios*` |
| `backend/internal/shared/permisos/{permisos,filtro}.go` (+`_test`) | nuevo | Middleware, `Vedadas` y `ClavesCosto` |
| `backend/internal/shared/sesion/{servicio,http}.go` | modif. | `SiemprePIN`, `OlvidarVerificacion` y el 429 |
| `backend/internal/pos/servicio/{pin.go(nuevo),cajon,ajustes,devolucion,cobro,cobro_parcial,ticket,reimpresion,validacion_fiscal,cobro_point,servicio}.go` | modif. | Helper de PIN, atribución y PIN del cobro manual |
| `backend/internal/pos/adaptadores/{usuarios,falso,http}` | modif. | `DuenoVerificado` y `pin_bloqueado` |
| `backend/internal/contabilidad/servicio/*.go`, `adaptadores/{usuarios(nuevo),falso,http}` | modif. | Atribución, PIN de `Alt+W` digital y `pin` en el cuerpo |
| `backend/internal/{pagos,fiscal}/servicio`, `adaptadores/{usuarios,http}` | modif. | Helper de PIN, atribución y 429 |
| `backend/internal/catalogo/{servicio/servicio.go,adaptadores/usuarios,adaptadores/http/rutas.go}` | modif. | `actor` con el operador y 429 |
| `backend/internal/{backups,compras_ia}/…`, `shared/configuracion/{servicio,http}.go` | modif. | Atribución y 429 |
| `backend/cmd/server/main.go` | modif. | Conecta `permisos` y las rutas de usuarios |
| `backend/cmd/server/{operador,permisos}_test.go` | nuevo | Integración por API: HU-03, CP-20 y la tabla de vedadas contra el mux real |
| `docs/decisiones/NNNN-usuarios-cajero-operador.md`, `CHANGELOG.md` | nuevo/modif. | ADR y cambios visibles |

## Tandas de F3
1. **Dominio en `shared`:** `operador`, bloqueo y verificación genérica, Cajeros, operador y exención, junto con la migración. Pruebas de tabla con reloj falso, concurrencia y migración.
2. **Rutas `/api/operador` y `/api/usuarios*`, `permisos` (vedadas y filtro) y `main.go`.** Pruebas de integración HTTP.
3. **Módulos:** atribución, helpers de PIN, PIN del cobro manual (pos y contabilidad) y 429 en todos los manejadores. Pruebas de integración de HU-03 y CP-20, y regresión de PC-1.
4. Si no entra en una sesión, se parte entre tandas (cada una deja `make test` en verde y su commit).

## Pantalla diferida (borrador para `FRONTEND-PENDIENTE.md`)
```
## T-PC4-02 — Usuarios Cajero, roles y cambio de operador
- Pantalla o sección: modal «Cambiar operador» (tecla U) en la caja; indicador del operador activo (nombre, rol y «Dueño verificado»); sección «Usuarios» en Configuración (alta, baja y cambio de PIN de Cajeros).
- Rutas: `GET/POST /api/operador`, `POST /api/operador/salir` (botón «Salir» del Dueño), `GET/POST /api/usuarios`, `POST /api/usuarios/{id}/baja`, `POST /api/usuarios/{id}/pin`; `pin` opcional en `/api/clientes/{id}/pagos`.
- Teclas: habilitar `cambiar_usuario` = `U` en `config/atajos.json` y en la ayuda `H`.
- Falta probar en pantalla: HU-03 @PC-4 «Cambiar operador sin perder el ticket» (U, PIN y después Q) y «Acción sensible bloqueada para Cajero» (modal de PIN en D, G y anulación); CP-20; que con el Dueño verificado no aparezca el modal de PIN; el mensaje de bloqueo con la espera.
- Notas para el diseño: ocultar a los Cajeros los menús vedados (Compras, Fiscal, Importar, Aumento, historial); el formulario de producto del Cajero no manda costo ni margen (los manda solo el alta rápida, sin costo); el alta rápida del Cajero manda costo 0 o no lo manda; estados de error 403, 429 y pin_requerido (el 429 puede ser del Cajero que pide la autorización); el selector de usuario muestra «bloqueado hasta HH:MM».
```

## Plan de pruebas
### Tanda 1 — dominio en `shared` (escrita)
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestBloqueo_QuintoFalloBloquea`, `_VencidoReiniciaContador`, `_FormatoNoSumaIntentos` | tabla | RN-21, RF-26 PC-4 (sup. 3) | `shared/usuarios/bloqueo_test.go` |
| `TestBloqueo_PINCorrectoDuranteBloqueo`, `_LimiteExactoCincoMinutos`, `TestErrPINBloqueado_SegundosRedondeaArriba` | reloj falso | RN-21 (5:00 exacto, `Retry-After`, `Is` incorrecto, sin Argon2) | ídem |
| `TestBloqueo_UnSoloRechazoBloqueadoPorDispositivo`, `_ConcurrenteCuentaExactamenteCinco` | concurrencia | RN-21 (sup. 3 ajuste 4) | ídem |
| `TestBloqueo_CajeroPidiendoPINDuenoSeBloqueaElCajero`, `_DuenoOperandoCuentaContraElDueno` | integración | RN-21, CP-20 (sup. 11) | ídem |
| `TestCrearCajero_*`, `TestDarDeBajaCajero*`, `TestCambiarPINCajero*`, `TestListarActivos`, `TestAcciones_CatalogoUsuarios` | integración | RF-26 PC-4, RN-21 (sup. 1, 5, 13) | `shared/usuarios/cajeros_test.go` |
| `TestOperadorDe_*`, `TestCambiarOperador_*` | integración | RF-32, HU-03 @PC-4 (sup. 7 a 9, 11, 12) | `shared/usuarios/operador_test.go` |
| `TestExento_*`, `TestVerificados_*` | integración | RN-21, CP-20 (sup. 10) | ídem |
| `TestConDe_IdaYVuelta`, `TestID_OperadorODefecto` | tabla | RN-21 (atribución) | `shared/operador/operador_test.go` |
| `TestOperadorDispositivo0035_*` | migración | RF-32 (sup. 8) | `migrations/operador_dispositivo_test.go` |

### Tanda 2 — rutas y permisos (a escribir)
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `/api/operador` (GET, POST, salir) y `/api/usuarios*` con códigos 400/403/409/429 y `Retry-After` | integración HTTP | RF-32, RN-21, HU-03 | `shared/usuarios/http_test.go` |
| Vedadas por patrón, `ClavesCosto` en respuesta y cuerpo, `producto-rapido` con `0` (sup. 14) | integración HTTP | RF-26 PC-4, sec. 3 | `shared/permisos/*_test.go` |
| Todos los patrones del mux real clasificados («Cajero sí/no») | recorrido del mux | RF-26 (sup. 2, segunda mirada 6) | `cmd/server/permisos_test.go` |

### Tanda 3 — módulos (a escribir)
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| HU-03 «Cambiar operador sin perder el ticket» (4 ítems, Cajero, mismo ticket) | integración API | HU-03 @PC-4, RF-32 | `cmd/server/operador_test.go` |
| HU-03 «Acción sensible bloqueada para Cajero» (`D`, `G`, devolución: usuario Cajero, autorizante Dueño) | integración API | HU-03 @PC-4, CP-20, RN-21 | ídem |
| Cobro manual con Cajero exige PIN; con Dueño no; un solo PIN con fiado sobre límite (sup. 15) | integración API | RF-77, RF-53, RN-21 | ídem |
| 429 `pin_bloqueado` en cada manejador y regresión PC-1 con el Dueño sin verificar | integración API | RN-21 | ídem |

Se corre `make test-e2e` entera en F5 (cambian contratos de rutas existentes).

## Verificación
- `make test`, `make lint` y **`make test-e2e` entera**: hay cambios de contrato en rutas que ya existían.
- Criterio manual para el Dueño: no aplica (modo backend).

## Decisiones
- ADR necesario: **sí**. `NNNN-usuarios-cajero-operador.md`: operador por dispositivo (columna nueva), bloqueo de 5 min, exención del Dueño verificado, permisos por rol y filtro de costos. Cierra el riesgo aceptado en ADR 0006 y 0010.
- Propuestas al maestro: ninguna obligatoria. Opcional: sumar `operador_usuario_id` a 7.2 en la próxima versión.
- Dependencias nuevas: ninguna.
- Números a reservar al aprobarse el plan (`reservar.py`): migración `NNNN` y ADR `NNNN`.
- Zona caliente: **`cobro`** (`internal/pos` cobro e `internal/pagos`). `main.go` y el registro de rutas son cableado aditivo.

## Revisores previstos
`revisor-alcance`, `verificador`, `revisor-seguridad`, `revisor-datos`, `revisor-pagos`, `revisor-dinero`, `revisor-fiscal` y `revisor-pruebas`.

**Riesgo: alto** (migración, PIN y cripto, cobros).

## Fuera de alcance
- T-PC4-08 (notas de turno), T-PC5-10 (roles del asistente), RF-46 (tablero de auditoría) y RF-76 (informe de cajón y anulaciones).
- Recuperar un PIN del Dueño olvidado.
- Reactivar Cajeros.
- Que el Cajero cambie su propio PIN.
- Vencimiento por inactividad.

## Riesgos
- **Muchos sitios de atribución.** Una regla única con valor por defecto igual al de hoy, más un `grep` en F4 de `DuenoConPIN|v.UsuarioID|DuenoID` dentro de los manejadores.
- **El filtro genérico** puede sacar una clave con otro sentido. La lista está cerrada y queda afuera `margen_centavos` (tope de monotributo).
- **`Is(ErrPINIncorrecto)` en el error de bloqueo.** El orden de los `case` importa: el 429 tiene que ir antes.
- **Verificado en memoria contra `dueno-pin` en otro proceso.** Riesgo aceptado: lo hace el mismo Dueño.
- **Alternativas descartadas:**
  - Operador solo en memoria: se pierde al reiniciar.
  - PIN sin elegir usuario: obliga a probar el hash de todos.
  - Levantar el trigger de la venta: es una tabla de registro.
  - Desbloqueo manual: más superficie sin necesidad.

## Plan de pantalla (modo frontend, 2026-12-17)
Alcance: la entrada de `FRONTEND-PENDIENTE.md` y nada más. Fuente de rutas, errores y mensajes: «Contrato de la API» (arriba). Se compara contra `../pos-rediseno/almacen/project/<Nombre>.dc.html` (están los 22 artboards de `diseno.md`, también `CajaSinPermiso`, `PinDueno*` y `ConfigCajero`); el boceto de Mostrador no hace falta. No se toca `backend/` ni `config/atajos.json`.

### 1. Qué se ve (artboard ↔ estado, textos del dibujo)
| Artboard | Estado | Textos |
| :--- | :--- | :--- |
| `CajaOperadorCajero`(+`1920`) | Cabecera, a la izquierda junto al modo: indicador táctil | «Ana» · «Cajero» · `kbd U` (solo con teclas a la vista) |
| `CajaOperadorDueno` | Dueño sin verificar | «Dueño» · «pide PIN» · `U` |
| `CajaOperadorDuenoVerificado`(+`1920`) | Dueño verificado | «Dueño» · «✓ Verificado» · `U` · botón «Salir» |
| `CajaSinPermiso` | 403 `sin_permiso` en la caja: aviso rojo de una línea | «Solo el Dueño puede hacer esto.», botón «Cambiar operador» y ✕ |
| `OperadorLista` | Modal «Cambiar operador» 640×460, sin pie; tocar una fila lleva al PIN | Inicial + nombre; «Cajero» en los cajeros; «Operando ahora»; «! Bloqueado hasta 15:05» |
| `OperadorPin` / `OperadorPinMalo` / `OperadorBloqueado` | PIN del elegido / 403 / 429 | «PIN de Lucas», «Elegir otro», «Aceptar»; «✕ PIN incorrecto.» con los puntos vacíos; ámbar «Demasiados intentos.», teclado deshabilitado y botón «Bloqueado hasta 15:05» |
| `PinDuenoCajero` / `PinDuenoCobroManual` | PIN del Dueño con un Cajero operando | Una sola línea: «Descuento al ticket» / «Cobro a mano de $1.250,50» |
| `PinDuenoMalo` / `PinDuenoBloqueado` | 403 / 429 en esa ventana | Iguales a `OperadorPinMalo` / `OperadorBloqueado`, sin «Elegir otro» |
| `Usuarios` | Sección después de «PIN del Dueño», solo con el Dueño verificado | «Usuarios», «+ Nuevo cajero»; fila «Dueño» sin acciones; cada cajero con «Cambiar PIN», «Dar de baja» y, si corresponde, «! Bloqueado hasta HH:MM» |
| `UsuariosVacia` / `UsuariosError` | Sin cajeros / falla `GET` | «Todavía no hay cajeros.» / «No se pudieron cargar los usuarios.» + «Reintentar» |
| `UsuariosAlta` / `UsuariosAltaError` | Modal 760×520 | «Nuevo cajero», «Nombre», «PIN del cajero», «Repetí el PIN», «De 4 a 8 números.», «Crear cajero»; 409: «✕ Ya hay un cajero con ese nombre.» bajo Nombre |
| `UsuariosCambioPin` | Modal 640×460 | «Cambiar el PIN de Marta», «PIN nuevo», «Repetí el PIN nuevo», «De 4 a 8 números.», «Guardar PIN» |
| `UsuariosBaja` | Modal 640×460 | «¿Dar de baja a Lucas?», «Lucas no va a poder entrar más.», «Lo que vendió queda guardado.», botón rojo lleno «Dar de baja» |
| `ConfigCajero` | Configuración con un Cajero | La barra sin «Compras» y con «Sesión: Ana (Cajero)»; sin las secciones «Usuarios», «Facturación» ni «Tope anual» |

Otros errores, con el texto del contrato: 400 `pin_formato`, 400 `nombre_invalido`, 404 `no_existe`, 409 `es_dueno`, 403 `sin_permiso_costos` y sin conexión (`MENSAJE_SIN_CONEXION`). Van en la línea de error del modal que corresponda.

### 2. Estado del operador
- `stores/operador.svelte.ts` (nuevo) guarda `{usuarioId, nombre, rol, duenoVerificado, carga}` y `bloqueoPinHasta: Date|null`. `lib/operadorApi.ts` (nuevo) tiene `obtener`, `cambiar(usuarioId, pin)`, `salir`, `listarUsuarios`, `crear`, `baja` y `cambiarPin`.
- **Cuándo se carga** `GET /api/operador`: al quedar `emparejado` (App.svelte, junto al WS) y en cada reconexión del WS, porque un reinicio del backend borra el «verificado». Además se refresca con la respuesta de `POST /api/operador` y de `/salir`, que devuelven el mismo cuerpo del `GET`, y ante un `409 pin_requerido` que llegó con `duenoVerificado=true`. Dar el PIN para `D` no verifica al Dueño (supuesto 10), así que después de una acción con PIN no se refresca.
- **«Dueño verificado»** = `rol==='DUENO' && duenoVerificado`. Con eso no se muestra la ventana del PIN: `VentanaPin` arranca en modo directo, sin pintarse, y llama `pedido.enviar('')`. Si vuelve `pin_requerido`, refresca el operador y recién entonces se muestra. Así queda resuelto en un solo lugar para la caja (store `ventanaPin`) y para la gestión (`ModalPIN` monta la misma `VentanaPin`). Excepción: «PIN del Dueño» en Configuración (`SiemprePIN`) siempre muestra la ventana.
- **Retry-After:** `lib/api.ts` agrega `reintentarEnSeg` a `ErrorApi` cuando hay un 429 y llama `op.alBloqueoPin?.(seg)`. La instancia de `sesion.svelte.ts` lo conecta con `operador.fijarBloqueo(ahora + seg)`. `lib/operador.ts` (puro) arma `horaBloqueo(Date) → 'HH:MM'` en America/Argentina/Buenos_Aires. Vale para el 429 y para `bloqueado_hasta` de la lista.
- `lib/operador.ts` también define `textoIndicador(op)`, `textoSesion(op)` («Sesión: Dueño» / «Sesión: Ana (Cajero)»), `puedeVer(op, que)` para `compras`, `aumento`, `historial`, `costos`, `usuarios`, `facturacion` y `tope-anual`, y `pinsIguales`.

### 3. Flujo U (RF-32, HU-03, RN-15)
- `U` (modo Escaneo, `cambiar_usuario`) o el indicador de la cabecera abren `components/caja/ModalOperador.svelte`. Paso 1: la lista (`GET /api/usuarios`), con la fila del operador actual marcada «Operando ahora». Paso 2: `VentanaPin` con título «Cambiar operador», línea «PIN de <nombre>» y el botón secundario «Elegir otro», que vuelve a la lista. Una fila bloqueada abre el paso 2 ya bloqueado, con la hora de `bloqueado_hasta`.
- Aceptar llama `POST /api/operador {usuario_id, pin}`. 200: se cierra, se actualiza el store y la cabecera, y el foco vuelve a Código. 403: «✕ PIN incorrecto.» y los puntos se vacían. 429: «Demasiados intentos.» y «Bloqueado hasta HH:MM». 400: el mensaje del contrato.
- El ticket y la espera no se tocan (el backend los conserva). Después, `Q` muestra el ticket en espera.
- Bandera nueva `operador` en `lib/modalesCaja.ts`: `bloqueo:'modal'`, `tipo:'ignorar'`, Esc cierra. El modo de teclado pasa a Modal; una lectura del lector se ignora con sonido de error (RN-15) y el campo PIN conserva la guarda de ráfaga de `VentanaPin`. Ningún control de la cabecera toma el foco (`tabindex=-1` y `mousedown` con `preventDefault`, igual que «Teclas»).
- «Salir» (solo con el Dueño verificado) llama `POST /api/operador/salir` y refresca el store, sin PIN.

### 4. Cajero operando
- **PIN del Dueño:** D, G, devolución o anulación (`ModalDevolucion`) y seña o envase ya abren `ventanaPin`. Cambia la línea: pasa a una sola, como el dibujo («Descuento al ticket», «Abrir el cajón», «Devolver la seña», etc.). Ver la decisión abierta 3.
- **Cobro manual:** `stores/cobroCaja.svelte.ts`, ante un `409 pin_requerido` de `/api/caja/ticket/cobrar`, abre `ventanaPin` con «Cobro a mano de $X» (la suma de los tramos digitales en modo Manual) y reenvía el mismo pedido con `pin` (`PedidoCobrar.pin?`, en `lib/ticket.ts`). Lo mismo hace `ModalCobroCC` con `/api/clientes/{id}/pagos` (`lib/clientesApi.ts` suma `pin?`).
- **403 `sin_permiso`** en la caja: `CajaAvisos` muestra el aviso de `CajaSinPermiso`, con «Cambiar operador» (abre U) y ✕.
- **Menús:** «Gestión» de la caja y `BarraGestion` sin «Compras». En Productos, sin «Aumento masivo». En la ficha, sin Costo, Margen, «Calcular con el margen de la categoría» ni «Historial de precios». En Configuración, sin «Usuarios», «Facturación» ni «Tope anual», y `recargar()` no pide `GET /api/cuits` ni `GET /api/fiscal/cuits` (con un Cajero darían 403 y voltearían la pantalla). Importar no tiene pantalla hoy: no hay nada que ocultar.
- **Alta rápida (CP-02):** `ModalProductoRapido` sin el campo de costo para el Cajero, y manda `costo_centavos: 0`. Un `403 sin_permiso_costos` muestra su mensaje en la línea de error.

### 5. Sección Usuarios (Configuración, solo con el Dueño verificado)
`components/configuracion/Usuarios.svelte` reúne la lista, el estado vacío y el error con «Reintentar». Los modales son `UsuarioAlta.svelte`, `UsuarioCambioPin.svelte` y `UsuarioBaja.svelte`. Las llamadas mandan `pin: ""` (Dueño verificado). Si igual vuelve `pin_requerido`, se pasa por `pedirPin`, que reintenta con la ventana.
- En el alta y en el cambio de PIN, «Repetí el PIN» se valida en pantalla (`pinsIguales`): si no coincide, «Los PIN no coinciden.» sin llamar a la API, y «Crear cajero» o «Guardar PIN» siguen deshabilitados hasta tener de 4 a 8 números.
- La baja va con `POST …/baja`. Con 204 se recarga la lista.

### 6. Teclas
`teclado/acciones.ts` suma `cambiar_usuario`. `teclado/caja.ts` y `despachoCaja.ts` suman la acción `abrir_operador`, solo en Escaneo y sin modal. La ayuda H la muestra habilitada, porque sale del mapa. `config/atajos.json` no cambia (`U` ya está). Se actualizan las pruebas que esperaban «Desde PC-4» (`mapa.test.ts` y `facturaC.test.ts`).

### 7. Archivos por zona (§11)
- **`caja`:** `lib/api.ts`, `stores/sesion.svelte.ts`, `lib/operador.ts`(+test), `lib/operadorApi.ts`(+test), `stores/operador.svelte.ts`(+test), `App.svelte` (carga), `views/CajaPC.svelte`, `components/caja/{CajaCabecera,CajaAvisos,ModalOperador(nuevo),IndicadorOperador(nuevo)}.svelte`, `lib/modalesCaja.ts`, `stores/modalesCaja.svelte.ts`, `stores/ventanaPin.svelte.ts`, `lib/ventanaPin.ts`, `components/marco/VentanaPin.svelte`, `components/{ModalAjuste,ModalDevolucion,ModalSenaEnvase,ModalCobroCC,ModalProductoRapido}.svelte`, `lib/clientesApi.ts`, `teclado/{acciones,caja,despachoCaja}.ts`.
- **`cobro`:** `stores/cobroCaja.svelte.ts` y `lib/ticket.ts` (campo `pin`). `ModalCobro` no cambia.
- **`config-atajos`:** la ayuda H, solo a través de `acciones.ts`.
- **Marco de gestión** (sin zona propia, se comparte): `components/gestion/BarraGestion.svelte`.
- **`pantalla-productos`:** `views/Productos.svelte`, `components/productos/{FormProducto,HistorialPrecio}.svelte`.
- **`pantalla-configuracion`** (la tiene otra tarea, va última): `views/Configuracion.svelte`, `lib/gestion.ts` (sección `usuarios` y secciones según el rol), `components/configuracion/{Usuarios,UsuarioAlta,UsuarioCambioPin,UsuarioBaja}.svelte` (nuevos) y `ModalPIN.svelte` (si hace falta pasarle el título).
- e2e: `e2e/ayudas.ts` (`PIN_PARA_*` a una línea), `e2e/operador.spec.ts`, `e2e/usuarios.spec.ts` y `e2e/operador-diseno.spec.ts` (nuevos). CHANGELOG.

### 8. Tandas de F3 (por tanda: `make test-frontend` y solo las specs tocadas)
1. **Operador y U** (`caja`, `config-atajos`): api, operador (lib, api y store), App, cabecera e indicador, `ModalOperador`, `VentanaPin` (título, «Elegir otro», bloqueo con hora), modales y teclado. Specs: `operador.spec.ts` (bloques U).
2. **Cajero en la caja** (`caja`, `cobro`): `ventanaPin` en directo, la línea única, el cobro manual, `ModalCobroCC`, `sin_permiso`, el alta rápida y el menú Gestión. Specs: `operador.spec.ts`, `ajustes-devoluciones.spec.ts`, `marco-modal.spec.ts` y `modales-diseno-b.spec.ts` (por `PIN_PARA_*`).
3. **Gestión** (marco, `pantalla-productos`): `BarraGestion` y Productos (ficha y Aumento). Specs: `gestion-marco.spec.ts` y las de productos que miren la ficha.
4. **Configuración** (`pantalla-configuracion`, **última y separada**: se toma cuando se suelte): `lib/gestion.ts`, `Configuracion.svelte`, sección y modales de Usuarios, y `ConfigCajero`. Specs: `usuarios.spec.ts`, `configuracion.spec.ts` y `gestion-marco.spec.ts`.
Cierre: `make test`, `make lint` y `make test-e2e` entera, porque toca la caja.

### 9. Plan de pruebas
**Vitest:**
- `lib/operador.test.ts`: `horaBloqueo` (ahora + Retry-After, zona Buenos Aires, redondeo, cambio de día), `textoIndicador` y `textoSesion` por rol y verificado, `puedeVer` por rol (RN-21) y `pinsIguales` con 4 a 8 números.
- `stores/operador.svelte.test.ts`: carga, `cambiar` y `salir` refrescan; `pin_requerido` refresca; `fijarBloqueo`.
- `lib/api.test.ts`: `reintentarEnSeg` en el 429.
- `lib/ventanaPin.test.ts` y `stores/ventanaPin`: modo directo con verificado y paso a la ventana con `pin_requerido`.
- `lib/modalesCaja.test.ts`: bandera `operador` (lector ignorado, RN-15).
- `teclado/{caja,mapa,despachoCaja.cobertura}.test.ts`: U → `abrir_operador` solo en Escaneo, y la fila de la ayuda habilitada.

**Playwright `e2e/operador.spec.ts`** (crea cajeros por API con nombre al azar y los da de baja al final; el backend se comparte, así que **nunca** se le erra el PIN al Dueño: el bloqueo se prueba con un cajero):
- `HU-03 @PC-4 cambiar operador sin perder el ticket (RF-32)`: 4 ítems, F3, U, cajero, PIN, Q y se ve el mismo ticket.
- `HU-03 @PC-4 acción sensible bloqueada para Cajero / CP-20 (RN-21)`: con el cajero, D, G y la devolución abren la ventana del PIN del Dueño y se completan.
- `RN-21 Dueño verificado no ve la ventana del PIN`: U Dueño, después D y G sin ventana; «Salir» y vuelve a pedirla.
- `RN-21 bloqueo con la espera`: 5 PIN malos para un cajero → «Bloqueado hasta HH:MM» (hora calculada) y la fila bloqueada en la lista.
- `RF-77 cobro a mano del Cajero pide PIN del Dueño`.
- `RN-15 lector ignorado en Cambiar operador`.
- `sin_permiso` en la caja con «Cambiar operador».

**`e2e/usuarios.spec.ts`:**
- `RN-21 alta, nombre repetido, cambio de PIN y baja de un cajero` con el Dueño verificado.
- `ConfigCajero`: secciones y barra según el rol.
- `PIN distinto en «Repetí el PIN»`.

### 10. Comparación lado a lado (1366×768; 1920×1080 donde hay dibujo `1920`)
`e2e/operador-diseno.spec.ts` captura cada par. Lista, vacía y error se arman con `page.route` sobre `GET /api/usuarios` (Ana, Lucas, Marta bloqueada) y con `page.clock` en 15:00. Los pares son caja con Cajero (1366 y 1920) ↔ `CajaOperadorCajero`(+`1920`); Dueño ↔ `CajaOperadorDueno`; verificado (1366 y 1920) ↔ `CajaOperadorDuenoVerificado`(+`1920`), y uno por cada artboard de `OperadorLista`, `OperadorPin`, `OperadorPinMalo`, `OperadorBloqueado`, `PinDuenoCajero`, `PinDuenoCobroManual`, `PinDuenoMalo`, `PinDuenoBloqueado`, `CajaSinPermiso`, `Usuarios`, `UsuariosVacia`, `UsuariosError`, `UsuariosAlta`, `UsuariosAltaError`, `UsuariosCambioPin`, `UsuariosBaja` y `ConfigCajero`. En `Usuarios`, «Ofertas», «Conciliación» y «Control» de la barra son de otras tareas: no cuentan. La ficha de producto del Cajero no tiene lienzo: se imita `FormProducto` sin esos campos.

### 11. Decisiones abiertas (opción conservadora recomendada)
1. ¿El Dueño **sin verificar** ve «Usuarios»? **No** (diseño, pregunta 1): entra con U y su PIN.
2. ¿«Facturación pendiente» se oculta al Cajero? **No**: el contrato no la veda y `ConfigCajero` la dibuja.
3. La línea única del PIN («Descuento al ticket») solo en las ventanas de la **caja**, que son las de los dibujos de esta tarea. Las de gestión siguen en dos renglones (diferencia ya listada en T-DIS-07).
4. Ficha de producto con un Cajero: `POST`/`PUT /api/productos` exigen `costo_centavos`, así que el backend no le deja guardar. **Queda de solo lectura**: sin «Guardar», sin «Nuevo producto» y sin los campos de costo. El alta rápida de la caja sigue igual. No tiene lienzo.
5. Textos del dibujo contra los del backend: `sin_permiso` (dibujo «Solo el Dueño puede hacer esto.», backend «Esto lo puede hacer solo el Dueño.») y `nombre_repetido` (dibujo «Ya hay un cajero con ese nombre.», backend «Ya hay un usuario activo con ese nombre.»). **La pantalla usa el texto del dibujo** según el código. Se le avisa al Dueño; el backend no se toca.
