# Auditoría de seguridad transversal (backend, frontend, scripts) — 2026-12-26

- Base: rama `frontend/desde-cero`, commit `ecad1889`, con los cambios sin commitear.
- Método: skill `security-audit`, adaptado. Fue una sola pasada de lectura, hecha por un solo agente: el brief prohíbe subagentes, así que **no** se corrieron la revisión por unidades, el segundo chequeo independiente ni el chequeo de dependencias contra OSV (ese paso manda datos afuera). No se ejecutó código del proyecto, ni suites, ni nada contra servicios reales. No se leyó ningún secreto.
- Cada hallazgo exige una frontera cruzada y un resultado concreto. Lo que es solo «buena práctica» va en Observaciones.
- No repite lo de `backend/seguridad-hardware.md` (SEG-01 a SEG-03) ni lo de `frontend/seguridad-rendimiento-pruebas.md` (FSEG-001).
- Rutas relativas a la raíz del repo.

## Modelo de amenaza que usé (no hay archivo de modelo de amenaza en el repo)

| Quién | Desde dónde | Qué tiene |
| :-- | :-- | :-- |
| Cajero | La caja (Tauri) o el plan B (Chromium en kiosco, que sí tiene consola) | Sesión del dispositivo, su PIN, no el del Dueño |
| Cualquiera frente a la PC recién prendida | La caja | Opera como «Dueño sin verificar» (ADR 0133) |
| Otra página web abierta en la misma PC | Navegador | Nada: ni cookie ni PIN |
| Otro programa o usuario de la PC | `127.0.0.1:7070` | Llega al puerto; no tiene la cookie |
| Quien controla la red o el lugar de donde se baja una actualización | Internet | El paquete y su `.sha256` |
| Servicio externo que responde raro (OFF, Precios Claros, Carrefour, Jumbo, MP, ARCA, Drive, Gemini) | Respuesta HTTP | El cuerpo de la respuesta |

## Veredicto

No encontré nada crítico ni alto. El backend está bien defendido: Host y Origin exactos, cookie `SameSite=Strict`, PIN y rol controlados en el servidor, SQL con parámetros, subidas con tope y tipo real, salidas a internet con lista cerrada de hosts. Hay **dos medios** (la actualización no prueba quién hizo el paquete; el bloqueo del PIN no crece) y tres bajos. Lo más importante para decidir no es un error: es que **casi todo lo que protege hoy depende de «solo 127.0.0.1»**, y eso se cae entero en la fase Android (sección 11).

| Gravedad | Cantidad |
| :-- | :-- |
| Crítico | 0 |
| Alto | 0 |
| Medio | 2 |
| Bajo | 3 |

## Hallazgos

### SEC-01 — La actualización comprueba que el paquete no esté roto, no que sea el tuyo
- Gravedad: Medio
- Módulo y archivos: `scripts/actualizar.sh:132-148` y `:177`; `scripts/mint/comun.sh` (`pos_verificar_sha256`); `scripts/actualizar.sh` (`instalar_scripts_nuevos`).
- Regla que rompe: RNF-04 (integridad de lo que se instala); ADR 0027 habla de `.sha256` pero no de firma.
- Qué pasa: con una URL, el script baja el paquete y baja la suma de **la misma dirección** (`$ORIGEN.sha256`). Acepta `http://` además de `https://` (`^https?://`). Quien pueda cambiar el paquete puede cambiar la suma. No hay firma ni suma fijada por otro camino.
- Escenario: alguien que controla el lugar de descarga (o la red, si se usó `http://`) sirve un paquete armado con su `.sha256`. `actualizar.sh` corre con `sudo`. Resultado: (1) si el paquete no trae `VERSION`, se ejecuta `pos-server version` del paquete **como root** antes de pedir el PIN (`:177`); (2) el binario queda como servicio con acceso a la clave de datos, los tokens de Mercado Pago y los certificados de ARCA; (3) los `scripts/*.sh` del paquete se copian a `/opt/pos/scripts` y son los que después se corren con `sudo`.
- Cómo se comprobó: lectura de la cadena completa. `pos_verificar_tarball` solo frena rutas con `..`, enlaces y archivos especiales. Busqué `gpg`, `minisign`, `openssl dgst -verify`, `cosign`: no hay nada. El PIN del Dueño (`actualizar-guardia`, `:273`) se pide después de descomprimir y no dice nada sobre el paquete.
- Por qué podría no importar: si las actualizaciones siempre se llevan en un pendrive desde la PC donde se compiló, el riesgo baja a «alguien toca el pendrive».
- Arreglo sugerido: firmar el paquete al empaquetar (clave privada fuera de la PC del local) y verificar con una clave pública que queda instalada; o exigir la suma escrita a mano (`--sha256 <64 hex>`). Rechazar `http://`. No ejecutar nada del paquete antes de verificar; leer la versión solo del archivo `VERSION`.
- Esfuerzo: M

### SEC-02 — El bloqueo del PIN es siempre de 5 minutos y un cajero tiene dos contadores
- Gravedad: Medio
- Módulo y archivos: `backend/internal/shared/usuarios/bloqueo.go:17-18` y `:168-170`; `pin.go:43-44` (4 a 8 dígitos); `servicio.go:364-367`; `operador.go` (`CambiarOperador`).
- Regla que rompe: RF-26 y RN-21 (el PIN del Dueño es la única barrera de las acciones sensibles).
- Qué pasa: 5 errores bloquean 5 minutos y, vencido el bloqueo, el contador vuelve a cero (`:168`). No crece nunca. Son 1.440 intentos por día por contador. Un cajero tiene dos: el suyo (cualquier acción con PIN, `servicio.go:365`) y el del Dueño (`POST /api/operador` eligiendo al Dueño, o `POST /api/sesion/emparejar`). Con un PIN de 4 dígitos (10.000 combinaciones) y un pedido automático, cae en 3,5 días como mucho. A mano, tipeando en la caja 5 PIN cada 5 minutos durante el turno, en unas 3 semanas; mucho antes si es una fecha o `1234`.
- Escenario: un cajero quiere anular ventas o abrir el cajón sin que figure como él. En el plan B (Chromium en kiosco) abre la consola y deja corriendo un bucle; en Tauri lo hace a mano. Cuando acierta, autoriza devoluciones, descuentos, cambios de configuración y se pasa a Dueño.
- Cómo se comprobó: lectura de `verificarPIN` completo y de los tres caminos que llegan a él. Busqué otra verificación del PIN fuera de `verificarPIN`: solo `pin_unico.go:67`, que exige antes el PIN del Dueño y tiene tope de 5 por hora. No hay aviso en «Hoy» por bloqueos repetidos (busqué `USUARIO_BLOQUEADO` y `PIN_RECHAZADO` en los avisos de salud: nada).
- Por qué podría no importar: cada error queda en la auditoría (`PIN_RECHAZADO`, `USUARIO_BLOQUEADO`). Pero nadie la mira si no hay aviso.
- Relación con SEG-03: aquel dice a quién se le cuentan los intentos. Este es otra cosa: el ritmo no baja nunca.
- Arreglo sugerido: bloqueo que crece (5 min, 15, 1 h, y a la tercera vez hasta que el Dueño lo destrabe con su PIN bueno); un solo contador para el PIN del Dueño, lo pruebe quien lo pruebe; aviso en «Hoy» cuando hubo bloqueos; pedir 6 dígitos al Dueño.
- Esfuerzo: S/M

### SEC-03 — El pedido de acceso a ARCA (WSAA) es el único cliente que sigue redirecciones
- Gravedad: Bajo
- Módulo y archivos: `backend/internal/fiscal/adaptadores/wsaa/cliente.go:84` (`&http.Client{Timeout: c.timeout}`).
- Regla que rompe: criterio propio del proyecto: WSFEv1, Mercado Pago, Drive, Gemini y las fuentes de códigos cortan las redirecciones (`CheckRedirect` → `ErrUseLastResponse`).
- Qué pasa: el cuerpo lleva el pedido de acceso firmado con el certificado del CUIT. Ante una respuesta 307 o 308, Go reenvía ese cuerpo a la dirección nueva. Con ese pedido, quien lo reciba puede sacar un ticket de acceso de ese CUIT mientras dure (minutos).
- Escenario: solo si el servidor de ARCA (o algo que rompa su TLS) responde con una redirección. No es alcanzable por un atacante común; por eso es Bajo.
- Cómo se comprobó: lectura; comparación con los otros 8 clientes HTTP.
- Arreglo sugerido: el mismo `CheckRedirect` que `wsfe/cliente.go:50`.
- Esfuerzo: S

### SEC-04 — La cookie de sesión y el «mismo sitio» no distinguen el puerto
- Gravedad: Bajo
- Módulo y archivos: `backend/internal/shared/sesion/http.go:100-111`; `backend/internal/shared/servidor/origen.go:24-26`.
- Qué pasa: la cookie `pos_sesion` es del host `127.0.0.1`, no del puerto. El navegador se la manda a **cualquier** servicio web que escuche en `127.0.0.1` (otro puerto) si alguna vez se abre ahí. Además, para `SameSite`, otro puerto de `127.0.0.1` es el mismo sitio, y los pedidos sin `Origin` pasan el filtro (`!conOrigen`). Una página servida desde otro puerto local puede entonces hacer pedidos `GET` con la cookie (con `<img>` o navegando), aunque no leer la respuesta.
- Escenario: en el plan B (Chromium), alguien abre en la misma ventana la página de otro programa local (por ejemplo la de CUPS en `127.0.0.1:631`): ese programa recibe el token de sesión. Hace falta otro servicio local y poder navegar hasta él; en Tauri no se puede navegar. No hay ruta `GET` que cambie plata (revisé las que disparan salidas a internet: `GET /api/catalogo/ean/{codigo}` y la foto sugerida, que solo mandan el código).
- Cómo se comprobó: lectura del armado de la cookie y del filtro. El comportamiento del navegador es el estándar de cookies (no lo probé en un navegador).
- Arreglo sugerido: prefijo `__Host-` no sirve sin HTTPS; alcanza con exigir `Origin` o `Sec-Fetch-Site: same-origin`/`none` en todo pedido a `/api` que lleve cookie, y no depender de «sin Origin = confiable».
- Esfuerzo: S

### SEC-05 — Nadie revisa las dependencias contra fallas conocidas
- Gravedad: Bajo
- Módulo y archivos: `.github/workflows/ci.yml` (sin `govulncheck`, `pnpm audit` ni `cargo audit`; acciones fijadas por etiqueta `@v4`/`@v5`, no por hash).
- Qué pasa: las versiones están fijas (bien), pero ningún paso avisa cuando a una versión fija le aparece una falla. La ventana Tauri arrastra 406 paquetes de Rust (`frontend/src-tauri/Cargo.lock`), entre ellos WebKitGTK del sistema.
- Cómo se comprobó: búsqueda en `.github/`. Las versiones del proyecto son posteriores a lo que yo conozco: **no puedo afirmar que estén limpias ni que tengan fallas**. No consulté servicios externos.
- Arreglo sugerido: un trabajo semanal de CI con `govulncheck ./...`, `pnpm audit --prod` y `cargo audit`.
- Esfuerzo: S

## Punto por punto

### 1. RN-21 contra las rutas
- **`POST /api/catalogo/aumento`: no pide PIN y está bien que no lo pida.** RN-21 dice «Cambio de precio o costo: PIN No, auditoría Sí». La ruta está vedada al Cajero (`shared/permisos/rutas.go:106`) y cada producto pasa por `cambiarPreciosContandoTx` (`catalogo/servicio/aumento.go:92`), que deja `PRECIO_CAMBIADO` con el lote. Lo que sí hay que saber: quien esté frente a la PC como «Dueño sin verificar» puede subir o bajar todos los precios sin PIN (ver Observaciones).
- Armé la lista de las 268 rutas que escriben y la crucé con la lista vedada y la permitida. De las que puede llamar un Cajero, leí el manejador de las que tocan plata, facturación, usuarios, configuración y copias: todas las filas «PIN Sí» pasan por `RequierePIN`. Coincide con el otro informe.
- Filas «sin PIN, con auditoría»: encontré el código de auditoría de cada una (`TICKET_CANCELADO`, `ITEM_BORRADO`, `ITEM_RESTAURADO`, `TICKET_RECUPERADO`, `RETIRO_CAJA`, `INGRESO_CAJA`, `PAGO_PROVEEDOR`, `CIERRE_X`, `CIERRE_Z`, `TURNO_ABIERTO`, `ARQUEO_DECLARADO`, `LOTE_CONTROLADO`, `COMPRA_CARGADA`, `COMPRA_ANULADA`, `COMPRA_PEDIDO_CAMBIADO`, `PRODUCTO_DADO_DE_BAJA`, `AJUSTE_STOCK`, `PAGO_PENDIENTE_REABIERTO`, `RUBRO_BORRADO`, `COBRO_NO_ES_VENTA`, `RUBRO_CONFIRMADO`, `RECARGO_MANUAL`, `CUOTAS_DISTINTAS`, `COBRO_CC_*`, `PARTE_COBRO_DEVUELTA_A_MANO`, `TICKET_REIMPRESO`, `CIERRE_REIMPRESO`, `BACKUP_SUBIDO`, `PIN_DUENO_CONFIGURADO`). El único hueco sigue siendo SEG-01 (reimpresión del cobro de cuenta).
- `POST /api/transferencias-a-elegir/{pago}` (lo dejó anotado el otro informe): la puede llamar un Cajero sin PIN y decide si un pago anotado a mano se factura. Queda auditado (`TRANSFERENCIA_ELEGIDA`, `pagos/servicio/transferencia_a_elegir.go:57`). RN-21 no la lista: no es hallazgo, pero conviene que el Dueño decida si la quiere solo para él.
- No tracé la cadena completa de cada fila sin PIN hasta el `Registrar` (ver «No revisado»).

### 2. Autorización por rol
- El rol se resuelve en el servidor en cada pedido (`permisos.Aplicar` → `OperadorDe`); la pantalla no lo manda. Lista vedada más lista permitida, con prueba que obliga a clasificar cada ruta.
- Asistente, informes con costos, rentabilidad, auditoría, compras, exportaciones fiscales, restaurar: vedadas en el servidor, no solo ocultas.
- Costos: el filtro saca las claves de costo de toda respuesta JSON al Cajero y rechaza los pedidos que las traen. Probé las vueltas típicas leyendo el código: mayúsculas (usa `EqualFold`), clave repetida (los manejadores con costo usan `leerCompleto` o punteros, así que gana el mismo valor que mira el filtro), cuerpo de más de 64 KiB (lo rechaza `LeerJSON`). Las planillas CSV con costos están vedadas; `ventas.csv` no trae costos.
- `POST /api/operador/salir` con un Cajero no hace nada: no hay forma de pasar de Cajero a Dueño sin el PIN.
- Límite de fiado por cliente: un Cajero que lo cambia necesita el PIN (`contabilidad/servicio/clientes.go:762`). No se puede subir el límite para después fiar sin PIN.

### 3. Sesión y dispositivo
- Cookie: `HttpOnly`, `SameSite=Strict`, `Path=/`, 400 días. Sin `Secure` (correcto mientras sea HTTP local). Token de 256 bits al azar; en la base solo su SHA-256. Emparejar siempre genera un token nuevo (no hay fijación) y corta el WebSocket anterior.
- Sin vencimiento del lado del servidor (ya anotado en el otro informe). Hay un solo dispositivo («Caja PC»).
- CSRF: toda escritura pasa por `ProtegerOrigen` (Host exacto y, si viene, Origin exacto). Una página de internet no puede: el navegador manda `Origin` en todo `POST` entre sitios, y además no manda la cookie.
- DNS rebinding: `r.Host == addr` exacto lo corta.
- WebSocket: mismo filtro, más un control propio de `Origin` (`tiemporeal/ws.go:92`) y tope de lectura de 1 KiB.
- Rutas sin sesión: `GET /salud`, `GET /api/sesion`, `POST /api/sesion/emparejar`, `POST /api/dueno/pin` (solo crea el primer PIN) y los archivos de la interfaz. Hay un solo listener.
- Ver SEC-04 por el tema del puerto.

### 4. Entrada no confiable
- Fotos: tope, firma real JPG/PNG, dimensiones; el nombre del archivo lo arma el servidor (`p<id>-<hash>.<ext>`), sin texto del usuario. Se sirven con `nosniff`.
- Boletas y listas: tope con `MaxBytesReader`; nombre por token propio.
- Backups: el paquete va cifrado y autenticado con la clave de la frase, así que un backup armado por otro no pasa. Al descomprimir: `rutaSegura`, tope por archivo, `O_EXCL`, `integrity_check` antes de instalar.
- SVG de modelos: nunca entra al DOM (se dibuja como imagen); ya revisado en el otro informe.
- CSV de StarPOS: tope de archivo; las planillas que salen usan `csvseguro` (sin fórmulas) en los 7 lugares que escriben CSV.
- Fotos sugeridas (SSRF): solo `https`, host en lista cerrada, sin usuario, sin consulta, extensión de imagen, sin redirecciones, 2 MiB, tipo `image/jpeg|png`. El enlace de atribución lo valida el adaptador.
- Respuestas externas: todas con tope (1 a 2 MiB). Redirecciones cortadas salvo WSAA (SEC-03).
- XML de ARCA: `encoding/xml` no resuelve entidades externas; lo que se manda se escapa con `xml.EscapeText`.
- Interfaz: sin `{@html}` ni `innerHTML`.

### 5. Inyección
- SQL: revisé todas las consultas que se arman pegando texto (unas 60). Lo pegado son constantes del código (columnas, condiciones, nombres de permiso de un mapa cerrado); los valores van con `?`.
- Comandos: el backend solo ejecuta programas en el diagnóstico, con argumentos fijos. Tauri llama a `xdg-open` con la URL como un solo argumento y lista cerrada de hosts. En `scripts/` las variables van entre comillas y la versión se valida (`pos_validar_version`).

### 6. Cripto
- Coincide con el otro informe (nonce al azar, AAD por secreto, Argon2id con topes, comparación en tiempo constante). Sumo: `math/rand` se usa solo para repartir reintentos, nunca para claves ni tokens; no hay `InsecureSkipVerify` ni configuración TLS propia.

### 7. Fuerza bruta del PIN
- Ver SEC-02. No hay ruta que verifique el PIN por fuera del contador.

### 8. Instalación y actualización
- Servicio con usuario propio `pos` (sin shell, sin home); datos, config, secretos y copias en `0700`; `/opt/pos` de `root`. El usuario de la pantalla (`caja`) es otro: no lee la base. Si lo crea el instalador (`scripts/instalar.sh:58`), nace sin grupo `lp` ni `sudo` y tampoco escribe en la impresora; si ya existía en la PC, sus grupos no se tocan y hay que mirarlos a mano.
- `actualizar.sh` descomprime con `--no-same-owner --no-same-permissions` y rechaza enlaces y rutas con `..`.
- Ver SEC-01. `pos.service` sin endurecimiento: ya anotado en el otro informe.

### 9. Dependencias
- Go: 4 directas (`coder/websocket`, `x/crypto`, `x/term`, `modernc.org/sqlite`). Frontend: ninguna en producción (todo es de compilación). Rust: `tauri` 2.13.0 exacto.
- No recuerdo fallas de esas versiones porque son posteriores a lo que conozco. Ver SEC-05.

### 10. Tauri
- Capacidades: `permissions: []`. No hay comandos propios ni IPC. Ventanas nuevas: siempre negadas; los enlaces salen por `xdg-open` con lista cerrada. Descargas: solo del propio origen. Sin `devtools` en el build.
- El CSP lo manda el backend (`default-src 'self'`, `frame-ancestors 'none'`); `csp: null` en `tauri.conf.json` no molesta porque la página no es local.
- Falta un `on_navigation` que impida que la ventana navegue a otra dirección. Hoy no encontré ningún enlace que lo provoque (todos los externos usan `target="_blank"`). Va como observación.

### 11. Lo que cambia con Android por Tailscale

Hoy estas defensas valen **porque** el backend escucha solo en `127.0.0.1`. Al abrirlo a la red de Tailscale dejan de alcanzar:

| Supuesto de hoy | Qué pasa al abrirlo | Qué hay que hacer antes |
| :-- | :-- | :-- |
| `ValidarDireccion` exige `127.0.0.1` y `ProtegerOrigen` compara con una sola dirección | El teléfono entra por otra dirección (IP de Tailscale o nombre MagicDNS) y es rechazado; la tentación va a ser aflojar el filtro | Lista cerrada de Host y Origin permitidos; nunca «cualquiera» |
| HTTP sin cifrar y cookie sin `Secure` | Tailscale cifra el transporte, pero una PWA instalable y la cámara piden HTTPS | `tailscale serve` o certificado propio; cookie con `Secure` y prefijo `__Host-` |
| «Emparejar» es público y solo pide el PIN | Cualquier equipo de la red de Tailscale puede probar PIN (ver SEC-02) y, si acierta, queda como **Dueño verificado** | Emparejar con un código de un solo uso que muestre la caja, además del PIN |
| `POST /api/dueno/pin` es público mientras no haya PIN | En una instalación nueva, el primero que llegue por la red fija el PIN | Dejarlo solo para `127.0.0.1` |
| Un solo dispositivo y un solo token; emparejar pisa el anterior | Emparejar el teléfono desconectaría la caja | Varios dispositivos, con lista, último uso y botón «desvincular» |
| Token sin vencimiento | Un teléfono perdido sigue entrando | Vencimiento por falta de uso y baja desde la caja |
| «Dueño verificado» se recuerda por dispositivo hasta reiniciar | En un teléfono que queda en un bolsillo, es acceso total sin PIN | Vencimiento corto de la verificación en dispositivos móviles |
| Un dispositivo nuevo arranca como «Dueño sin verificar» | El teléfono de un empleado vería costos e informes | Elegir el operador al emparejar; por defecto, el rol más bajo |
| El WebSocket manda todo a quien esté conectado | Con varios dispositivos, hay que filtrar por rol lo que se difunde (hoy `/ws` no pasa por el filtro de costos) | Revisar cada mensaje de `/ws` antes de sumar un segundo dispositivo |
| CSP con `connect-src ws://127.0.0.1:7070` | No conecta desde el teléfono | Armarlo con la dirección por la que se entró |
| Sin tope de pedidos por dispositivo | Un equipo de la red puede cansar a la PC (Argon2 va de a uno, pero hay rutas pesadas) | Tope simple por dispositivo |

## Revisado y bien
1. RN-21 y `aumento`: conforme (detalle arriba).
2. Rol en el servidor, no en la pantalla.
3. Cookie, CSRF, Origin, Host, WebSocket.
4. Subidas, backups, SSRF, topes de respuesta, XML.
5. SQL y comandos.
6. Cripto.
7. Un solo camino para verificar el PIN.
8. Usuarios y permisos de instalación.
10. Tauri sin IPC.
- El subcomando `e2e-semilla` (fija un PIN sin terminal) solo existe con la etiqueta de compilación `e2e` y se niega fuera de la carpeta temporal.

## Observaciones (no rompen ninguna regla)
- **«Dueño sin verificar».** Es lo que más pesa en el día a día. Después de prender la PC, o si nadie pasó a un cajero, quien esté en la caja puede, sin PIN: aumento masivo (también bajar precios), importar una lista que pisa precios, cargar y anular compras, ver costos, rentabilidad y la auditoría, y bajar las exportaciones fiscales. Todo queda auditado a nombre del Dueño. Así lo decide ADR 0133. Sugerencia: que la caja arranque pidiendo quién opera, o que la verificación del Dueño venza a los N minutos sin uso.
- Las respuestas de `/api` no llevan `Cache-Control: no-store` ni `nosniff` (solo la interfaz y las fotos). Son JSON, no vi cómo explotarlo.
- Si el servicio está caído, otro programa de la PC puede ocupar `127.0.0.1:7070` y mostrar una pantalla falsa que pida el PIN. Hace falta poder correr programas en la PC.
- Tauri: sumar `on_navigation` que solo acepte el propio origen.
- En el plan B (Chromium en kiosco) la consola del navegador está disponible. No da más permisos que la pantalla (el servidor controla todo), pero facilita SEC-02.

## Sospechas sin comprobar
- **Mensajes de `/ws` con un Cajero operando.** `permisos.Aplicar` deja pasar `/ws` sin el filtro de costos. No leí el contenido de cada mensaje que se difunde; si alguno lleva costos o el nombre de quien pagó, el Cajero lo recibe.
- **Asistente de IA y texto que viene de afuera.** Los nombres de productos de Open Food Facts o el texto de una boleta pueden llegar al modelo como resultado de una función. El asistente solo lee y arma borradores, así que el daño posible es un borrador raro. No lo probé.
- **SEC-04 en un navegador real**: no lo probé.

## Para otros
- Fiscal: decidir si `POST /api/transferencias-a-elegir/{pago}` tiene que ser solo del Dueño.
- Frontend: FSEG-001 sigue (hosts de Carrefour y Jumbo fuera de la lista de Tauri).
- Datos: `backups/servicio/subidor.go:90` usa `b.Archivo` de la base sin `filepath.Base` (en `copia.go:169` sí). El dato lo escribe el propio sistema; es prolijidad.

## No revisado
- La revisión por unidades con segundo chequeo independiente que pide el skill (necesita subagentes).
- Dependencias contra una base de fallas (necesita salir a internet).
- La cadena completa, hasta el `Registrar`, de cada fila «sin PIN» de RN-21: confirmé que el código de auditoría existe y se usa, no cada camino.
- El catálogo de 16 funciones del asistente una por una, y qué datos personales devuelven.
- Qué ponen en los errores y en los registros los clientes de Mercado Pago, ARCA, Drive y Gemini.
- `scripts/restaurar.sh`, `volver-atras.sh`, `primer-arranque.sh` e `iniciar-caja.sh` línea por línea (leí `instalar.sh`, `actualizar.sh`, `comun.sh`, `kiosco.sh`, `configurar-escritorio.sh`, la unidad y la regla udev).
- `scripts/agentes/` (herramientas de desarrollo, no van a la PC del local).
- Nada se ejecutó: ni la caja, ni un navegador, ni los scripts.
