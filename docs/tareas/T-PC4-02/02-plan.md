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
