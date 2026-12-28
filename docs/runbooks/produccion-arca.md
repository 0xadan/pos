# Runbook — Paso a producción de ARCA (WSAA y WSFEv1)

Lo hace el Dueño, en este orden. Sale de T-PC3-10 (ADR 0049 y ADR 0037–0045). No se pasa al paso siguiente si el anterior no está hecho. Nunca pegues certificados, claves ni tokens en el chat ni en el repositorio.

Por qué este orden: el certificado se carga en una base que ya está limpia (si después se descarta, se pierde), y se carga con `POS_ARCA=produccion` (con `homologacion` el WSAA de homologación rechaza un certificado de producción).

Convención: `<CARPETA_PRIVADA>` es una carpeta de tu PC fuera de `/tmp` y de `/var/lib/pos`, con permisos `0700`. `<CARPETA_DEL_REPO>` es la carpeta del repositorio del POS.

## Antes de empezar
- La corrida de homologación de `docs/tareas/T-PC3-10/persona.md` salió con **Resultado: OK** (informe aprobado).
- **El chequeo de la caja en homologación está hecho y anotado** (paso 6 de esa misma guía): una factura por cada condición frente al IVA (1, 4 y 6) y una con CUIL, mirando en cada comprobante que lleve el documento y la condición del cliente. Una factura que salió a Consumidor Final sin documento no cuenta como probada.
- El CUIT de cada cuenta de cobro del local (cada CUIT emisor), con clave fiscal y acceso a ARCA.
- Un backup vigente de la base del local (`/var/lib/pos/pos.db`), antes de cualquier cambio.
- **La PC del local no se bloquea sola.** Prendela, dejá que la caja se abra y no la toques por **media hora**. La caja tiene que seguir a la vista, sin pantalla negra ni pedido de contraseña, y al tocar una tecla tiene que responder. El usuario de caja no tiene contraseña: si se bloquea, hay que reiniciar la PC. Si pasa, no abras el local así: en una terminal del usuario de caja corré `/opt/pos/scripts/mint/configurar-escritorio.sh`, `xfconf-query -c xfce4-screensaver -lv` y `xfconf-query -c xfce4-power-manager -lv`, y anotá lo que muestran (`/saver/enabled`, `/lock/enabled` y `dpms-enabled` tienen que estar en `false`).
- **El escritorio no se queda con las teclas (CP-46).** Con la caja abierta apretá `Alt+F4`, `Alt+Tab`, la tecla Windows y `Ctrl+Alt+Supr`: no tiene que cerrarse nada ni abrirse ningún menú. Reiniciá la PC y probalo otra vez. Si algo se abre, en una terminal del usuario de caja corré `xfconf-query -c xfce4-keyboard-shortcuts -lv` y anotá lo que muestra (en `/commands/custom` y `/xfwm4/custom` solo tiene que quedar `override`).

## 0. Antes de practicar: guardá una copia
Practicar deja ventas de prueba en la base, y **alcanza con una sola venta por transferencia, QR o tarjeta para que esa base ya no pueda pasar a producción**, aunque no hayas cargado ningún certificado ni punto de venta. No hay forma de llevar los productos y los clientes de una base a otra: lo que se recupera es la copia entera. Por eso, en este orden:

1. Instalá con el modo de prueba (Enter en la pregunta de ARCA).
2. Traé los productos de StarPOS y acomodalos: precios, categorías, pesables. Cargá los clientes con lo que ya debían («Ya debía (saldo inicial)») y la configuración del local. Si cobrás con más de una terminal a mano, cargá **cada terminal como una cuenta de cobro propia**: el sistema distingue los lotes por cuenta, y en una sola se mezclan. Todavía no vendas nada, ni conectes Mercado Pago ni prendas «Ver los cobros que entran sin venta»: un cobro que entra también ata la base.
3. Con la caja cerrada, en Configuración › Copias de seguridad cargá la contraseña de las copias (anotala) y tocá «Hacer una copia ahora». Anotá el día y la hora.
4. Pasá esa copia a un pendrive con otro nombre. La pantalla muestra solo las últimas 10 copias, y cada cierre de turno suma una:
   ```bash
   sudo sh -c 'cp "$(ls -t /var/lib/pos/backups/*.posbkp | head -1)" "<PENDRIVE>/antes-de-practicar.posbkp"'
   ```
5. Recién ahora practicá. Conviene hacerlo **solo en efectivo y sin «C»**: eso no ata la base. **Lo que cambies desde acá se pierde al volver a la copia**: anotá en papel los precios, productos y clientes que corrijas.

**Para empezar en serio, volvé a esa copia**, aunque hayas practicado solo en efectivo (si no, quedan las ventas, el stock y los fiados de práctica):

1. Cerrá la caja. En Configuración › Copias de seguridad tocá «Recuperar» en la copia del día y la hora que anotaste. Si ya no está en la lista, desde la carpeta del paquete: `sudo scripts/restaurar.sh "<PENDRIVE>/antes-de-practicar.posbkp"`.
2. Cargá lo que anotaste en papel.
3. Seguí con el paso 1. No vendas nada hasta terminar el paso 2.

## 1. Base limpia (obligatoria)
La base del local no puede tener **ningún comprobante de homologación**. El tope anual suma por CUIT sin mirar el punto de venta (RF-11, RN-02), así que un CAE de homologación contaría como facturado en producción y podría reimprimirse. **No hay alternativa**: no sirve cambiar el PV ni «limpiar a mano».

**El POS lo frena solo** (T-PC6-16, ADR 0066): la base recuerda con qué `POS_ARCA` se emitió su primer comprobante. Si la base tiene comprobantes o eventos de facturación sin procesar de `homologacion` o `falso` (o de una versión anterior, que no lo recordaba) y arrancás con `POS_ARCA=produccion`, el servicio **no arranca** y el registro dice `no arranca` con el motivo. Al revés también: una base de producción no arranca con `homologacion` ni `falso`. Mientras la base no tenga ningún comprobante ni evento de facturación pendiente, arranca con cualquier modo. Igual hacé los chequeos de abajo antes de cargar el certificado: el freno es la última red, no reemplaza este paso.

Límite del freno: mira comprobantes, eventos de facturación, cobros recibidos pendientes (`Recibido`, `ARevisar`) e intentos de cobro abiertos. Ventas en efectivo o fiados de prueba sin facturar, y cobros recibidos marcados «No es venta», no lo disparan, y en producción se podrían facturar a mano (`C`, `Alt+W`, «Facturar»). Por eso la recomendación es una **instalación nueva** o la copia hecha antes de practicar (paso 0).

Chequeos de solo lectura (con el POS detenido o con una copia de la base). Los tres tienen que dar **`0`**:
```bash
sqlite3 -readonly /var/lib/pos/pos.db 'SELECT COUNT(*) FROM comprobante_fiscal;'
sqlite3 -readonly /var/lib/pos/pos.db "SELECT COUNT(*) FROM outbox WHERE evento IN ('VentaConfirmada', 'VentaFacturacionPedida', 'CobroCCFacturacionPedida', 'CobroRecibidoFacturacionPedida', 'ComprobanteEmisionPedida') AND estado <> 'PROCESADO';"
sqlite3 -readonly /var/lib/pos/pos.db "SELECT (SELECT COUNT(*) FROM cobro_recibido WHERE estado IN ('Recibido', 'ARevisar')) + (SELECT COUNT(*) FROM intento_cobro WHERE estado IN ('Creado', 'EsperandoPago', 'Timeout')) + (SELECT COUNT(*) FROM intento_cobro_cc WHERE estado IN ('Creado', 'EsperandoPago', 'Timeout') OR tardio = 'PENDIENTE');"
```
- El primero cuenta comprobantes fiscales. El segundo cuenta eventos de facturación sin procesar (`PENDIENTE`, `EN_PROCESO` o `ERROR`), incluidos los de cobros recibidos (un cobro pasa a `AFacturar` en la misma transacción que crea su factura, ADR 0047), las ventas confirmadas que todavía no repartieron su facturación (`VentaConfirmada`) y las emisiones pedidas (`ComprobanteEmisionPedida`). El tercero cuenta cobros recibidos sin resolver, cobros abiertos en la caja y cobros de deuda con QR abiertos o con un pago tardío sin anotar (`intento_cobro_cc`). Los tres juntos son la misma cuenta que hace el POS al arrancar.
- Alternativa que hace la misma cuenta: `pos-server revisar-modo-arca` (con `POS_ARCA` del modo que se quiere probar). Dice si el servicio arrancaría y no escribe en la base.
- Si cualquiera da otro número, **no se pasa a producción**: tratá la base como una con comprobantes de homologación (abajo).
- Si hay comprobantes de homologación, dejá la base de lado y elegí una de estas opciones:
  - **Instalación nueva**: una carpeta `/var/lib/pos` vacía, con la configuración del local cargada de nuevo. Se pierde todo lo acomodado: StarPOS se vuelve a importar como la primera vez.
  - **Copia anterior a toda prueba** (la del paso 0; conserva productos, clientes y configuración): restaurala desde Configuración (RF-74) y volvé a correr los chequeos hasta que den `0`.
- El subcomando `pos-server homologacion` **no escribe** en la base del local, pero la caja con `POS_ARCA=homologacion` sí. Por eso el chequeo es obligatorio aunque el subcomando haya corrido en una carpeta aparte.

## 2. Fijar `POS_ARCA=produccion`
- **Importante:** si la variable no está, el backend usa `homologacion` por defecto. En producción tiene que estar **fijada en `produccion`** en el arranque del servicio. La fija el instalador (T-PC6-17) como `Environment=POS_ARCA=<modo>` en `pos.service`:
  - En una instalación nueva (sin `pos.service` todavía), el instalador pregunta el modo: Enter deja `homologacion`; para producción hay que escribir `produccion` completo. Sin terminal queda `homologacion` con un aviso.
  - Con el servicio ya instalado **no pregunta**: conserva el modo que tiene la unidad (también al actualizar). Para cambiarlo, pasalo explícito, desde la carpeta del paquete con que instalaste la versión vigente (la que trae `pos-server` al lado de `scripts/`): `sudo POS_ARCA=produccion scripts/instalar.sh`. Muestra «Modo de ARCA: antes homologacion, ahora produccion». Si la base tiene comprobantes o cobros pendientes de prueba, el instalador se niega, dice por qué y no toca el servicio.
  - Después: `sudo systemctl restart pos.service` (el instalador no reinicia el servicio) y seguí con el control de abajo.
- Un valor distinto de `homologacion`, `produccion` o `falso` corta el arranque (ADR 0037), y el instalador lo frena antes. `falso` no sirve en el local. El modo se cambia solo con el instalador, no editando `pos.service` a mano.
- Después de arrancar, pedí en el registro la línea de ARCA: tiene que decir `modo=produccion` y las URL `wsaa.afip.gov.ar` (WSAA) y `servicios1.afip.gov.ar` (WSFEv1). Si dice `homologacion` o muestra `wsaahomo`/`wswhomo`, no sigas.

## 3. Certificado y punto de venta, por cada CUIT emisor
El POS factura con el CUIT de cada cuenta de cobro (RN-16). **Repetí los pasos 3.1 a 3.5 por cada CUIT emisor activo**: cada CUIT tiene su certificado, su delegación de `wsfe` y su punto de venta exclusivo.

**Hasta cargar el certificado y el punto de venta, practicá solo en efectivo y sin «C».** Con la base ya en producción, una venta de práctica por transferencia, QR o tarjeta queda esperando y sale como factura real apenas se cargan esos datos. No se arregla devolviéndola: la devolución se frena mientras falte el punto de venta o la factura esté en trámite. Si querés practicar con todos los medios, hacé antes una copia de la base y restaurala al terminar (paso 0).

Al guardar el punto de venta o el certificado, el POS avisa «Van a salir N facturas atrasadas por $X» con la lista. Si alguna es de práctica, tocá «Volver» y no sigas. Si son todas ventas reales, confirmá con el PIN.

### 3.1 Clave y pedido de certificado (CSR)
Generá la clave y el CSR en una carpeta privada por CUIT, fuera de `/tmp` y de `/var/lib/pos`:
```bash
mkdir -m 700 -p <CARPETA_PRIVADA>/<CUIT_EMISOR>
cd <CARPETA_PRIVADA>/<CUIT_EMISOR>
umask 077
openssl genrsa -out prod.key 2048
chmod 600 prod.key
openssl req -new -key prod.key -subj "/C=AR/O=<NOMBRE_DEL_COMERCIO>/CN=pos-local/serialNumber=CUIT <CUIT_EMISOR>" -out prod.csr
```
Reemplazá `<CUIT_EMISOR>` por el CUIT de la cuenta, sin guiones.

### 3.2 Certificado y delegación en ARCA (producción)
- En ARCA, en **producción** (no en homologación), subí `prod.csr` en la administración de certificados y descargá el certificado (`prod.crt`). Los nombres de los menús cambian: buscá «certificado» y «WSFE» en la ayuda de ARCA.
- **Delegá el servicio `wsfe`** en el alias de ese certificado, para ese CUIT. Sin esa delegación WSAA devuelve error de autorización.

### 3.3 Cargar certificado y clave en el POS
- Cargá el certificado y la clave en el POS desde la pantalla de configuración de ARCA, en la cuenta de ese CUIT (la misma que se usó en la caja). El POS los guarda cifrados con la clave de datos (RNF-04). No los copies a la carpeta de configuración.

### 3.4 Punto de venta exclusivo del POS
- En ARCA (producción), dá de alta un **punto de venta nuevo** para el POS de ese CUIT, de tipo **«Factura Electrónica - Monotributo - Web Services»** (es el tipo para monotributista que emite Factura C). No es «RECE para aplicación y web services», que es de Responsable Inscripto. No uses el de la web de ARCA ni uno que comparta otro sistema: si la numeración se comparte, ARCA rechaza con `NUMERO_AJENO` o la serie se pisa.
- Anotá el número. Ese PV va en la configuración de ese CUIT en el POS.

### 3.5 Copia segura y limpieza
- Guardá `prod.key` y `prod.crt` de cada CUIT en un lugar seguro y sin conexión (copia en papel o pendrive cifrado). Decidí vos dónde queda la copia de respaldo.
- Borrá las copias de trabajo de `<CARPETA_PRIVADA>` cuando termines.

## 4. Cargar los topes
- En Configuración, en la sección de **tope anual** (ADR 0046), cargá el tope vigente de la categoría de monotributo de cada CUIT. Los valores los confirma el Dueño contra la página de ARCA; el POS no los inventa.
- Revisá que la alerta del 80 % y del 95 % aparezca con el tope cargado en cada CUIT.

## 5. Primera factura de prueba, chica
- Hacé una venta chica con un pago digital (transferencia o QR) a una cuenta del local. Es una **factura real**: se cuenta en el tope y tiene validez fiscal.
- Hacelo **una vez por cada CUIT emisor**: una venta chica con un pago a una cuenta de cada CUIT.
- Verificá en la pantalla de pendientes fiscales que quedó con CAE (`GET /api/fiscal/pendientes`: sin alertas, sin comprobantes pendientes).
- Buscá cada comprobante en la página de ARCA con el número y el CAE. Tienen que coincidir monto, fecha y CUIT.
- Si el ticket salió con «Comprobante en trámite», esperá y mirá después en `Alt+T` que la factura quedó con CAE.

### Si vas a prender «Facturarlos solos»
- **Si un cliente te paga un fiado ya facturado, anotalo en su cuenta (`Alt+W`) antes del Cierre Z.** Si no, esa plata puede salir facturada dos veces.
- El sistema frena solo el cobro que es justo lo que falta de ese fiado, o todo lo que debe el cliente: queda «A revisar» con su nombre. Un pago en partes, redondeado o que junta algunos fiados no lo reconoce.
- Si ya salieron dos facturas, se corrige con una Nota de Crédito.

## 6. Una semana en producción, con 0 incidentes
Un incidente es cualquiera de estos. Si pasa uno, se corrige antes de seguir la cuenta de la semana:
- Un comprobante en **RechazadaARCA** sin resolver, o un **PendienteCAE** que no se resuelve en 10 minutos.
- Una serie **trabada** o un comprobante **omitido** por falta de receptor (aparecen en `GET /api/fiscal/pendientes`).
- Un evento de facturación en error, o un comprobante **vencido** (más de 5 días).
- Una alerta de tope al 95 % sin explicación.
- Un CAE de un pago digital que no aparece en ARCA al consultarlo.

Revisión diaria, 5 minutos: abrí la pantalla de pendientes fiscales y mirá alertas, comprobantes, eventos y omitidos. Anotá la fecha y el resultado. Al cabo de **7 días seguidos con 0 incidentes**, el Dueño lo registra como criterio de PC-3 cumplido.

## 7. Borrar las carpetas de `--conservar`
- Si corriste el subcomando con `--conservar`, la salida dice qué carpeta quedó. Revisala y **borrala** cuando termines (`rm -rf <ruta>`). Las credenciales y el TA de esa base ya se borraron al terminar.
- Borrá también `<CARPETA_PRIVADA>/homologacion-run` y `<CARPETA_PRIVADA>/certs-homo` si ya no las necesitás (son las de `persona.md`).

## Si algo sale mal
- Un rechazo de ARCA o un incierto: no reenvíes a mano. La contingencia (ADR 0045) pide PIN y queda auditada.
- **La caja no abre después de cambiar el modo.** El instalador no deja pasar a un modo que la base no acepta, y la caja muestra una ventana con el motivo. Si igual quedó sin arrancar, volvé al modo anterior desde la carpeta del paquete y reiniciá la PC:
  ```bash
  sudo systemctl stop pos.service
  sudo POS_ARCA=homologacion scripts/instalar.sh
  sudo reboot
  ```
  El motivo completo está en `sudo journalctl -u pos.service -b | grep 'no arranca'`. Este comando es solo para una base que todavía no emitió en producción: una que ya emitió no arranca en `homologacion`.
- Si hay que volver atrás, restaurá el backup previo (RF-74). Las tablas de registro nunca se borran.
