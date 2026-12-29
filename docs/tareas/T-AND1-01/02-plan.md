# Plan — T-AND1-01 PWA instalable por Tailscale

Estado: **aprobado por el Dueño (2026-12-29)**

## Resumen (lo que ve el Dueño)
En Configuración › Dispositivos pedís un código con tu PIN; el celular lo escanea o lo escribe, le ponés nombre y queda vinculado sin tocar la caja. Cada uno entra con su PIN. Sin elegir quién sos no se ve nada, y el Dueño vuelve a poner el PIN al cerrar la app o tras 15 minutos sin uso. Un celular perdido se da de baja en la PC. La app abre aunque la PC esté apagada y lo dice. Las secciones todavía están vacías: se llenan en T-AND1-02.

## Archivos (T = tanda)
| Archivo | N/M | T | Para qué |
| :--- | :--- | :--- | :--- |
| `backend/internal/shared/config/config.go` | M | 1 | `POS_ORIGEN_REMOTO`, `POS_DIRECCION_REMOTA`; un valor malo no corta el arranque |
| `backend/internal/shared/servidor/origen.go` | M | 1 | `ProtegerOrigenDe(host, origen)`, origen en el contexto, rechazo de Funnel. `ProtegerOrigen` no cambia de firma |
| `backend/internal/shared/sesion/{entrada,codigo,celulares}.go` | N | 1 | Entrada local o celular; código en memoria; vincular, listar, baja, desvincular todos |
| `backend/internal/shared/sesion/{http,servicio,contexto}.go` | M | 1 | La entrada local rechaza tokens `PWA`; la remota acepta solo `PWA` |
| `backend/internal/shared/usuarios/celular.go` | N | 1 | `EntrarCelular`, `OperadorCelular`, `SalirCelular`, vencimiento |
| `backend/internal/shared/usuarios/{operador,servicio}.go` | M | 1 | `verificados` pasa a guardar un registro; `OperadorDe` nunca devuelve Dueño por defecto en `PWA` |
| `backend/internal/shared/permisos/celular.go` | N | 1 | Lista `Celular` y `AplicarCelular` |
| `backend/internal/shared/permisos/{permisos,rutas}.go` | M | 1 | Parte común extraída; `/api/dispositivos*` en `Vedadas`; `/api/celular/*`, `/sw.js` y `/celular/{archivo}` en `Permitidas` |
| `backend/internal/shared/tiemporeal/avisos.go` | N | 1 | Qué aviso recibe quién |
| `backend/internal/shared/tiemporeal/{difusor,ws}.go` | M | 1 | `RegistrarConexion{dispositivo, tipo, rol}`; filtro al publicar; origen y cookie según la entrada |
| `backend/internal/shared/sesion/{dispositivos_http,celular_http}.go` | N | 2 | Rutas de la PC y del celular |
| `backend/internal/shared/web/{celular.go,sw.js.tmpl}` | N | 2 | `celular.html` en `/`, `sw.js`, manifest e íconos |
| `backend/internal/shared/web/web.go` | M | 2 | Registro común de `/` y `/assets/`; CSP según la entrada |
| `backend/cmd/server/celulares.go` | N | 2 | Segundo listener y su cadena |
| `backend/cmd/server/{main,inicio}.go` | M | 2 | Conexión y catálogo de auditoría |
| `backend/cmd/server/{restaurarbackup,restaurarpendiente}.go` | M | 2 | Restaurar desvincula los celulares |
| `backend/internal/shared/auditoria/resumen.go`, `frontend/src/lib/auditoriaVista.ts` | M | 2 | Texto de las dos acciones nuevas |
| `backend/internal/shared/diagnostico/{chequeos,informe,pantalla,puertos}.go` | M | 2 | Renglón 14, «Celulares» |
| `backend/go.{mod,sum}` | M | 2 | `rsc.io/qr v0.2.0` |
| `backend/cmd/server/testdata/rutas-sin-celular.txt` | N | 2 | Rutas que se decidió no abrir |
| `scripts/mint/configurar-celulares.sh`, `docs/runbooks/celulares-tailscale.md` | N | 3 | Preparar o quitar el acceso, con sudo |
| `scripts/mint/instalacion_test.sh`, `scripts/documentacion/generar{,_test}.py` | M | 3 | `tailscale` simulado; columna «Celular» y destino de cada aviso |
| `frontend/src/components/configuracion/Dispositivos.svelte`, `frontend/src/lib/dispositivosApi.ts` | N | 3 | Lista, código con QR y baja |
| `frontend/src/lib/gestion.ts`, `frontend/src/views/Configuracion.svelte`, `frontend/src/stores/conexion.svelte.ts` | M | 3 | Sección nueva y aviso `dispositivos_cambio` |
| `frontend/celular.html`, `frontend/public/celular/{manifest.webmanifest,icono-192.png,icono-512.png,icono-maskable-512.png}` | N | 4 | Entrada, manifest e íconos |
| `frontend/src/celular/{main.ts,AppCelular.svelte,celular.css,iconos.ts}` | N | 4 | Raíz; estilos de `docs/diseno/android/sistema.css` |
| `frontend/src/celular/lib/{apiCelular,enlace,estado,inactividad,actualizacion}.ts` | N | 4 | Lógica pura, probada con Vitest |
| `frontend/src/celular/stores/celular.svelte.ts` | N | 4 | Estado de la app |
| `frontend/src/celular/vistas/{Vincular,QuienSos,SinConexion,NoVinculado,Instalar,Seccion,Mas}.svelte`, `componentes/{Barra,Franja}.svelte` | N | 4 | Pantallas |
| `frontend/vite.config.ts`, `frontend/src/lib/proxyOrigen.ts`, `frontend/e2e/{servidor.sh,ayudas.ts}`, `Makefile` | M | 4 | Dos entradas, manifest de Vite, `make dev-celular`, puerto remoto en e2e |

## Diseño
**Entrada remota.** Segundo listener en `127.0.0.1:7071` detrás de `tailscale serve`, con su propio mux y tratado siempre como remoto.
- Es mejor que mirar encabezados en un solo puerto, que cualquier programa local falsifica. También que `tailscale cert` (renovación a nuestro cargo) y que `tsnet` (cientos de dependencias). Quien se cuele por ese puerto tiene menos permisos, no más.
- Cadena: Funnel → origen → sesión de celular → lista de rutas → mux. No pasa por `AvisarVisor`: un celular no pisa el visor (H6).
- `Tailscale-Funnel-Request` presente = 403. `Host` y `Origin` exactos contra `POS_ORIGEN_REMOTO`; `Sec-Fetch-Site` como hoy. Los encabezados `Tailscale-User-*` no se usan para autorizar.
- CSP igual a la de hoy, con `connect-src 'self' wss://<host>`. El manejador de `/ws` compara `Origin` con el origen del contexto, no con `"http://" + Host`.
- Cookie `__Host-pos_celular`: `Secure`, `HttpOnly`, `Strict`, 400 días, renovada en `GET /api/celular/sesion`. Con origen `http://127.0.0.1:<puerto>` (solo desarrollo y e2e) va sin prefijo ni `Secure`.
- `POS_DIRECCION_REMOTA` tiene que ser `127.0.0.1` y `POS_ORIGEN_REMOTO`, `https://` (o `http://127.0.0.1:<puerto>`). Con otro valor, el acceso queda apagado.
- **La caja no depende de esto:** sin `POS_ORIGEN_REMOTO` no se abre el segundo puerto. Si el valor es malo, el puerto está ocupado o el listener se cae, queda en el log y en Dispositivos, y la caja sigue.

**Rutas (H2, H3).** `permisos.Celular` es un mapa de patrón a acceso: `Publica`, `Vinculado`, `ConOperador`, `SoloDueno`. Lo que no está da 403 en ejecución.
- Abiertas en esta tarea: `/`, `/assets/`, `/sw.js`, `/celular/{archivo}`, `/api/celular/*` y `/ws`. Emparejar, primer PIN, `/salud` y todo lo demás, cerrados.
- Con un Cajero se aplican además `Vedadas` y el filtro de costos.
- `AplicarCelular` recibe el mapa por parámetro: así se prueban `ConOperador` y `SoloDueno`, que todavía no tienen rutas reales.
- La prueba recorre los patrones registrados y falla si uno no está ni en `Celular` ni en `rutas-sin-celular.txt`, o si está en los dos.

**Datos: sin migración** (la próxima libre es 0134). `dispositivo` ya tiene todo. El nombre repetido se controla dentro de la transacción, con la única conexión de escritura, como en los cajeros.
- Baja: `activo=0`, `deleted_at`, `token_hash=NULL`, `operador_usuario_id=NULL`. La fila queda para la auditoría.
- Las consultas de «Caja PC» filtran nombre y tipo `CAJA`: un celular no las confunde. Igual se rechaza ese nombre, para que la auditoría sea clara.
- **Restaurar** (terminal, pantalla y `--volver-atras`) desvincula todos los celulares dentro de `instalarRestauracion`, y la cantidad va en el detalle auditado. La vuelta automática de una actualización fallida no: la copia es de minutos antes.

**Código.** 6 números de `crypto/rand`, en memoria, 10 minutos, uno solo vigente. 5 errores lo anulan; pedir otro reemplaza al anterior. Se gasta solo si el alta se guardó: un nombre repetido no lo quema. El código se controla antes que el nombre, para no revelar qué nombres existen. A los 10:00 exactos ya no vale; la llave del Dueño, a los 15:00 tampoco. Reiniciar el servidor lo anula. El QR es `<origen>/#vincular=123456`; la app lee el fragmento, lo borra con `history.replaceState` y lo manda por POST.

**QR.** En el repo solo hay QR nativo de la impresora (`GS ( k`), que no sirve en pantalla.
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| **`rsc.io/qr` v0.2.0 en Go (recomendada)** | Sin dependencias transitivas; no suma nada al frontend | Sin cambios desde 2018; pide aprobación |
| Generador propio | Sin dependencia | Corrección de errores y máscaras a mano; una falla se ve recién en un celular real |

El backend devuelve la matriz y la pantalla la dibuja en SVG. Si no se aprueba, quedan los 6 números.

**Operador y Dueño (H1, H4).** En `PWA`, `operador_usuario_id` NULL no es el Dueño: es «sin operador», y todo da 403 `sin_operador`.
- El Cajero queda guardado en el celular hasta que alguien sale o cambia.
- El Dueño vive en memoria: su PIN devuelve una **llave** al azar que la app guarda solo en una variable y manda en `X-Pos-Llave`. Cerrar la app la pierde. Android no avisa de forma confiable que una app se cerró, por eso no se depende de ese aviso.
- Vence a los 15 minutos sin pedidos. No cuentan `/ws` ni `GET /api/celular/sesion`. La app también se bloquea sola a los 15 minutos sin tocarla.
- `GET /api/celular/sesion` sin la llave borra la verificación. La app lo llama al abrir, antes del WebSocket, que no puede mandar encabezados.
- En la PC no cambia nada de ADR 0133.

**WebSocket (H5).** Cada conexión lleva tipo y rol. `CAJA` recibe todo, como hoy, también el visor. `PWA` recibe solo lo listado para celulares: en esta tarea, solo `hola`. Un aviso sin decidir sale solo a la caja y `make lint` falla. `/ws` pide `Vinculado`; sin operador recibe solo `hola`. El rol se mira en cada aviso, no al conectar. Cortan la conexión: cambiar de operador, salir, dar de baja al celular o a esa persona, y el vencimiento de los 15 minutos.

**Frontend.** Mismo build, dos entradas: `index.html` (puerto local) y `celular.html` (puerto remoto). La PC no carga código del celular.
- `sw.js` lo arma Go: lee el manifest de Vite, junta solo lo que usa `celular.html` y nombra la caché con un hash del contenido.
- Se registra con `isSecureContext`, solo desde `celular.html`: la caja nunca lo carga y las e2e lo pueden probar en `127.0.0.1`.
- Archivos: primero la caché, así abre al instante con la PC apagada. Nunca toca `/api`, `/ws` ni lo que no sea GET.
- `apiCelular` corta a los 8 s y toma 502, 503 y 504 de `serve` como «Sin conexión con el local.» Solo un 401 con código `celular_no_vinculado` borra lo local.
- Versión nueva: si está esperando al abrir, se aplica sola; en uso, aviso «Actualizar». `hola` con otra versión dispara la búsqueda.
- Láminas que existen: Vincular-este-celular, Quien-sos, Mas, Cargando y Pantalla-ancha. Faltan las de `ESTADO.md` más secciones vacías; Dispositivos en la PC se parece a «Usuarios y PIN».

**Instalador.** `configurar-celulares.sh` no lo llama `instalar.sh`: se corre a mano y se puede repetir.
- Comprueba Tailscale conectado, avisa que el nombre de la PC queda público y pide confirmar. Configura `serve --bg` al 7071, comprueba que Funnel esté apagado y reinicia el servicio.
- Escribe las variables en `/etc/systemd/system/pos.service.d/celulares.conf`: sobrevive a reinstalar y actualizar, y no viaja en la copia a otra PC. `--quitar` lo deshace.
- Diagnóstico: conectado, mismo nombre, `serve` al puerto correcto, Funnel apagado, vencimiento de la clave. Siempre OK o AVISO, nunca FALLA.

Estados (7.4) y outbox: no se tocan.

## Contrato de la API
Errores de PIN iguales a los de hoy (`pin_requerido`, `pin_formato`, `pin_incorrecto`, `pin_bloqueado`).
| Ruta | Pide | Devuelve | Errores propios | Permiso |
| :--- | :--- | :--- | :--- | :--- |
| `GET /api/dispositivos` | — | `{acceso:{estado:"listo\|sin_configurar\|con_problema",direccion}, codigo_vence_en, dispositivos:[{id,nombre,vinculado_en,ultimo_uso}]}` | — | PC, Dueño |
| `POST /api/dispositivos/codigo` | `{pin}` | 201 `{codigo,enlace,vence_en,qr:["0110…"]}`, `no-store` | 409 `acceso_sin_configurar` «Falta preparar en esta PC el acceso desde el celular.»; 409 `acceso_con_problema` «El acceso desde celulares no está andando. Miralo en Diagnóstico.» | PC, Dueño, PIN siempre |
| `POST /api/dispositivos/codigo/anular` | — | 204, haya o no código | — | PC, Dueño |
| `POST /api/dispositivos/{id}/baja` | `{pin}` | 204 | 404 `no_existe` «Ese celular ya no está en la lista.» (también «Caja PC») | PC, Dueño, PIN |
| `POST /api/celular/vincular` | `{codigo,nombre}` | 201 `{nombre}` y cookie | 400 `nombre_invalido` «Escribí un nombre de hasta 40 letras.»; 403 `codigo_invalido` «Ese código no sirve o ya venció. Pedí otro en la PC.»; 409 `nombre_repetido` «Ya hay un celular con ese nombre. Poné otro.»; 409 `ya_vinculado` «Este celular ya está vinculado.» | Pública |
| `GET /api/celular/sesion` | — | `{nombre,operador:{usuario_id,nombre,rol}\|null}` | — | Vinculado |
| `GET /api/celular/personas` | — | `{personas:[{id,nombre,rol}]}` | — | Vinculado |
| `POST /api/celular/operador` | `{usuario_id,pin}` | `{operador,llave?}` (llave solo al Dueño) | — | Vinculado, PIN propio |
| `POST /api/celular/operador/salir` | — | 204 | — | Vinculado |
- Comunes del celular: 401 `celular_no_vinculado` «Este celular no está vinculado. Pedile un código al Dueño.»; 403 `sin_operador` «Elegí quién sos y poné tu PIN.»; 403 `no_desde_celular` «Eso se hace en la PC del local.»
- **Agregado en F3, porque lo piden las láminas aprobadas:** `intentos_restantes` junto a `pin_incorrecto` en pedir código, baja y operador del celular; en `GET /api/dispositivos`, `caja:{vinculado_en}` y `codigo_anulado_por_errores`.
- Pantallas: en «Caja PC», «Último uso» dice «Ahora» fijo. La baja muestra el PIN como el resto de la PC: no lo pide si el Dueño ya lo puso (ADR 0133). Vincular sin conexión: «No se pudo conectar con el local. Probá de nuevo.»
- WebSocket: `dispositivos_cambio` `{}`, solo a la caja (alta, baja o código anulado).
- Auditoría: `DISPOSITIVO_VINCULADO` y `DISPOSITIVO_REVOCADO`, con el nombre. Nunca el código, el token ni la llave.

## Plan de pruebas
`reloj.Falso` (Vitest: temporizadores falsos), SQLite en `t.TempDir()`, listeners en puerto 0, `tailscale` simulado; origen `https://pc.prueba.ts.net`. Sin `Sleep`. Rutas Go desde `backend/`; `sh/` = `internal/shared/`, `cmd/` = `cmd/server/`, `fc/` = `frontend/src/celular/lib/`.

| ID | Archivo | Tipo | Comprueba |
| :--- | :--- | :--- | :--- |
| **Tanda 1** | | | |
| RF-23, CP-103, P6 | `sh/sesion/codigo_test.go` | tabla | 6 dígitos; vale a 9:59.999, no a 10:00 ni 10:01; segundo uso rechazado; 4 errores y el correcto entra, 5 lo anulan; pedir otro anula el anterior; proceso nuevo no lo acepta |
| CP-103 | `sh/sesion/celulares_test.go` | integración, `-race` | 2 altas simultáneas con un código: 1 alta, 1 `codigo_invalido`, 1 fila, 1 `DISPOSITIVO_VINCULADO`; nombre repetido (también 2 códigos a la vez) o «Caja PC» no quema el código; 40 letras sí, 41 y vacío no; con código malo da `codigo_invalido` y no revela nombres |
| CP-104, P9, P10 | `sh/sesion/celulares_test.go` | integración | Baja: `activo=0`, `deleted_at`, `token_hash` y operador NULL, `DISPOSITIVO_REVOCADO`; llama a `CerrarDispositivo(id)`; «Caja PC» = `no_existe`; nombre reusable; desvincular todos cuenta solo `PWA` activos; auditoría sin código ni token |
| RNF-04 | `sh/sesion/entrada_test.go` | tabla | Entrada local: `CAJA` sí, `PWA` no (tampoco en `GET /api/sesion`); remota: `PWA` sí, `CAJA` y `VISOR` no, ni bajo el otro nombre de cookie |
| H1 | `sh/usuarios/celular_test.go` | integración | `PWA` recién vinculado o con cajero dado de baja: rol distinto de Dueño, `DuenoVerificado` y `Exento` falsos; caja con NULL sigue siendo Dueño |
| H4, P1, P4 | `sh/usuarios/celular_test.go` | tabla | Dueño: llave correcta vale a 14:59.999, no a 15:00 ni 15:01; cada pedido válido reinicia; sin llave o con otra no vale ni reinicia; `/ws` y sesión no reinician; sesión sin llave la borra; vencido, no vuelve el cajero anterior; el cajero sigue tras reiniciar |
| RF-26, P5 | `sh/usuarios/celular_test.go` | integración | 5 PIN malos desde el celular: `pin_bloqueado` solo en los celulares, la caja sigue (cambió en F4, hallazgo 3); PIN malo deja `PIN_RECHAZADO` y ningún operador |
| H1, H3 | `sh/permisos/celular_test.go` | tabla con rutas de prueba | Sin operador: `ConOperador` y `SoloDueno` 403 `sin_operador`, el manejador no corre (GET y POST); Cajero: `SoloDueno` y `Vedadas` 403, costos filtrados en respuesta y rechazados en cuerpo; sin listar 403 `no_desde_celular` |
| H5 | `sh/tiemporeal/avisos_test.go` | tabla | Cada tipo que hoy se publica, más uno inventado: `CAJA` (operada por Dueño o Cajero) y visor reciben los mismos bytes y orden que hoy; `PWA` (sin operador, Cajero, Dueño) solo `hola` |
| Origen, Funnel | `sh/servidor/origen_celular_test.go` | tabla | Pasa solo Host y Origin exactos; `http://`, sufijo (`.ts.net.malo`), Origin doble, `cross-site` = 403; `Tailscale-Funnel-Request` (cualquier valor, también en `/`) = 403; `Tailscale-User-Login` no autentica; `ProtegerOrigen` local sin cambios |
| Arranque | `sh/config/config_test.go` | tabla | Sin origen: remoto apagado; origen con ruta, sin esquema o `http` no loopback, y dirección `0.0.0.0`, de LAN o igual a la local: apagado con motivo y sin error de carga |
| **Tanda 2** | | | |
| H2, H3, sin token | `cmd/celulares_rutas_test.go` | recorre patrones | Cada patrón en `Celular` o en `rutas-sin-celular.txt`, nunca ambos ni sobrantes; lista exacta de abiertas; sin cookie, 401 `celular_no_vinculado` en todo `/api/*` y `/ws` salvo vincular; con cookie, cada no abierta 403; `//api/x` y `/assets/../api/x` no pasan; emparejar y `dueno/pin` no cambian la base |
| CP-103, `@AND-1` HU-09, H6, H7 | `cmd/celulares_test.go` | integración, 2 listeners | Caja con ticket y WS: pedir código y vincular; misma cookie, ticket, turno y WS abiertos; llega `dispositivos_cambio`; el visor no recibe nada del celular; cookie `__Host-`, `Secure`, `HttpOnly`, `Strict`, 34560000 s, renovada en sesión |
| CP-104 | `cmd/celulares_test.go` | integración | Baja con WS abierto: se cierra sin más avisos; siguiente pedido 401; baja durante el alta del WS = 1008; con esa cookie vieja se puede vincular de nuevo |
| RN-21, contrato | `sh/sesion/dispositivos_http_test.go` | integración | Cajero 403; código sin PIN con Dueño ya verificado = `pin_requerido`; 201 `no-store`, `enlace` con `/#vincular=` y QR cuadrado; `acceso_sin_configurar`; errores del contrato con sus textos; `GET` sin token ni código |
| H1, H4 | `cmd/celulares_test.go` | integración | Sin operador, solo sesión, personas (nada más que id, nombre, rol), operador y salir; llave solo al Dueño, `X-Pos-Llave` ajena a otro celular; cambiar y salir cortan el WS; secretos ausentes de logs y auditoría |
| RN-21 | `sh/auditoria/resumen_internal_test.go`, `frontend/src/lib/auditoriaVista.test.ts` | tabla | Las dos acciones con texto y nombre del celular |
| Restauración | `cmd/celulares_restaurar_test.go` | integración | Copia con 2 celulares (uno Cajero) por terminal, pantalla y `--volver-atras`: cookies viejas 401, filas de baja, «Caja PC» intacta, detalle con 2; la vuelta automática de actualización los conserva |
| Arranque | `cmd/celulares_arranque_test.go` | proceso | Puerto remoto ocupado, origen malo o listener cerrado en marcha: la caja responde `/salud` y vende; `acceso.estado=con_problema` y log; sin origen: `sin_configurar` y nada escucha |
| PWA, CSP | `sh/web/celular_test.go` | tabla y golden | Remoto `/` = `celular.html`, sin `index.html`; `sw.js` `no-cache`, caché cambia con un byte, lista sin archivos de la caja, no toca `/api`, `/ws` ni no GET; manifest con 192, 512 y maskable; CSP remota con `wss://pc.prueba.ts.net`, local igual |
| Diagnóstico | `sh/diagnostico/chequeos_test.go` | tabla | Renglón 14: conectado, nombre, puerto, Funnel, vencimiento; cada falla AVISO, nunca FALLA; sin Tailscale no falla |
| **Tanda 3** | | | |
| Instalador | `scripts/mint/instalacion_test.sh`, `scripts/documentacion/generar_test.py` | guion simulado | Sin confirmar no toca nada; 2 corridas dejan igual; `serve --bg` al 7071; Funnel prendido corta; `--quitar` deshace; aviso sin destino hace fallar lint |
| RF-23 | `frontend/src/lib/dispositivosApi.test.ts`, `frontend/e2e/dispositivos.spec.ts` | Vitest, Playwright | Código con PIN, QR, cuenta a 10:00 y vencido; `dispositivos_cambio` recarga; baja con PIN; mouse y teclado |
| **Tanda 4** | | | |
| App con 502 y apagada | `fc/apiCelular.test.ts`, `fc/estado.test.ts` | Vitest | 502, 503, 504, red caída y 8 s (no a 7,999) = «Sin conexión con el local.»; nada borra lo local salvo 401 `celular_no_vinculado`; llave solo en memoria |
| RF-23, P1 | `fc/{enlace,inactividad,actualizacion}.test.ts` | Vitest | `#vincular=123456` se lee y se borra antes del POST; bloqueo a 15:00, no a 14:59; `/ws` no cuenta como uso; actualiza al abrir, en uso solo avisa |
| **Tanda 5** | | | |
| CP-103, CP-104, P7 | `frontend/e2e/celular.spec.ts` | Playwright | Vincular por enlace, elegir, PIN, cinco secciones vacías; baja desde la PC; recarga sin red muestra «Sin conexión»; 502 simulado igual |

**Del Dueño, en un celular real:** escanear el QR con la cámara; instalar (ícono, sin barra de Chrome) y que conserve la sesión; WebSocket por `serve`; abrir con la PC apagada, con el servicio detenido (502 real) y con el router sin internet; reabrir tras cerrar la app pide el PIN del Dueño; certificado válido y Funnel apagado.

## Verificación
- Por tanda: `go test` de los paquetes tocados o `make test-frontend`. Al cierre: `make test`, `make lint` y las e2e de `specs_afectadas.py`.
- Peso: medir el JS que carga la caja antes y después; no tiene que crecer de forma visible.
- [Persona]: cuenta de Tailscale, nombre neutro de la PC, HTTPS activado, vencimiento de clave desactivado y `configurar-celulares.sh`. En un celular real: vincular con el QR, instalar, WebSocket, que la app instalada conserve la sesión, y abrir con la PC apagada y con el router sin internet.

## Tandas de F3
1. **Dominio:** código, entradas, operador, lista de rutas, filtro de avisos y configuración.
2. **Integración:** rutas, listener, `sw.js`, restauración, auditoría y diagnóstico.
3. **PC e instalación:** Dispositivos, guion y generador. Necesita la lámina aprobada.
4. **App del celular:** necesita sus láminas aprobadas; puede ir a la vez que la 3 si no se pisan archivos.
5. **Cierre:** e2e, ADR, reglas y `docs/sistema/`.

Si no entra en una sesión, se corta después de la 3: queda cerrado y probado, con el acceso apagado.

## Decisiones
- **ADR 0142**, entrada remota y app instalable: cambia 0010 (cookie, CSP, `Origin`) y 0070 (14 renglones).
- **ADR 0143**, vincular, operador y Dueño en el celular, y QR: cambia 0010 (un dispositivo por celular), 0063 y 0087 (restaurar desvincula) y 0133 (vence en el celular; `SiemprePIN` suma pedir el código, porque da un acceso permanente).
- **Propuesta 0171:** RNF-04, «también en la interfaz de Tailscale» → «sigue solo en `127.0.0.1`; los celulares entran por Tailscale, que reenvía a una segunda dirección local con menos permisos»; sección 13.3, lo mismo; sección 13.9, restaurar desvincula; RN-21, `DISPOSITIVO_VINCULADO` y `DISPOSITIVO_REVOCADO`; RF-23 y RF-26, los 15 minutos; 7.2, qué significa `operador_usuario_id` NULL en caja y en celular.
- **Textos que cambian:** `CLAUDE.md` (renglón del `127.0.0.1`), `consultas-externas.md` (Tailscale y su certificado; el backend no sale), `seguridad.md`, `instalacion.md`, `dependencias.md`, `pantalla.md`, `pruebas.md` (nunca Tailscale real). También las skills `seguridad-secretos` y `backend-go` y los roles `dev-backend` y `revisor-seguridad`, con sus copias regeneradas.
- **`docs/sistema/`:** `flujos/vincular-celular.md` y `frontend/celular.md` nuevos; se actualizan `pedido-http.md`, `shared-seguridad.md`, `permisos-y-pin.md`, `backup-y-restauracion.md` y `generado/`.
- **Dependencia nueva:** `rsc.io/qr` v0.2.0, si el Dueño la aprueba.

## Revisores previstos
revisor-alcance, verificador, revisor-seguridad, revisor-datos (restauración y baja), revisor-pruebas (riesgo alto), revisor-caja y disenador.

## Fuera de alcance
Contenido de las secciones y escáner (T-AND1-02), copia de datos (T-AND2-01), avisos al celular, renombrar celulares, iPhone. Para T-AND1-02: cobrar desde el celular publica `venta_visor` y `cobro_visor` desde el servicio; hay que evitar que lleguen al visor de la caja.

## Riesgos
- Una ruta abierta de más expone plata: lista cerrada en ejecución más prueba.
- **Cambió en F4 (hallazgo 3):** 5 PIN malos en un celular bloquean a esa persona solo en los celulares, no en la caja (ADR 0143, punto 10).
- Sin confirmar hasta el celular real: WebSocket por `serve`, instalación con `ts.net` y uso sin internet.
- Un celular reiniciado sin internet probablemente no llegue a la PC: es un límite de Tailscale, va en el runbook.
- Separar en dos entradas cambia cómo Vite reparte el código de la caja: se mide el peso.
