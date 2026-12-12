# Runbook — Paso a producción de ARCA (WSAA y WSFEv1)

Lo hace el Dueño, en este orden. Sale de T-PC3-10 (ADR 0049 y ADR 0037–0045). No se pasa al paso siguiente si el anterior no está hecho. Nunca pegues certificados, claves ni tokens en el chat ni en el repositorio.

## Antes de empezar
- La corrida de homologación de `docs/tareas/T-PC3-10/persona.md` salió con **Resultado: OK** (informe aprobado).
- El CUIT del local, con clave fiscal y acceso a ARCA.
- Un backup vigente de la base del local (`/var/lib/pos/pos.db`), antes de cualquier cambio.

## 1. Certificado de producción
1. Generá una clave y un pedido de certificado (CSR) en una carpeta privada `0700`, fuera de `/tmp` y de `/var/lib/pos`. Es el mismo procedimiento que en homologación, con el CUIT del local:
   ```bash
   mkdir -m 700 -p /home/arod/pos-certs-prod
   cd /home/arod/pos-certs-prod
   umask 077
   openssl genrsa -out prod.key 2048
   openssl req -new -key prod.key -subj "/C=AR/O=<NOMBRE_DEL_COMERCIO>/CN=pos-local/serialNumber=CUIT <CUIT_DEL_LOCAL>" -out prod.csr
   ```
2. En ARCA, en **producción** (no en homologación), subí `prod.csr` en la administración de certificados y descargá el certificado (`prod.crt`). Los nombres de los menús cambian: buscá «certificado» y «WSFE» en la ayuda de ARCA.
3. **Delegá el servicio `wsfe`** en el alias de ese certificado, para el CUIT del local. Sin esa delegación WSAA devuelve error de autorización.
4. Cargá el certificado y la clave en el POS desde la pantalla de configuración de ARCA (la misma que se usó en la caja). El POS los guarda cifrados con la clave de datos (RNF-04). No los copies a la carpeta de configuración.
5. Guardá `prod.key` y `prod.crt` en un lugar seguro y sin conexión (copia en papel o pendrive cifrado), y borrá las copias de trabajo de `/home/arod/pos-certs-prod`. Decidí vos dónde queda la copia de respaldo.

## 2. Punto de venta exclusivo del POS
- En ARCA (producción), dá de alta un **punto de venta nuevo** para el POS, de tipo «RECE para aplicación y web services». No uses el de la web de ARCA ni uno que comparta otro sistema: si la numeración se comparte, ARCA rechaza con `NUMERO_AJENO` o la serie se pisa.
- Anotá el número. Ese PV va en la configuración del CUIT del POS.

## 3. Base limpia (obligatoria)
La base del local no puede tener **ningún comprobante de homologación**. El tope anual suma por CUIT sin mirar el punto de venta (RF-11, RN-02), así que un CAE de homologación contaría como facturado en producción y podría reimprimirse. **No hay alternativa**: no sirve cambiar el PV ni «limpiar a mano».

Chequeo de solo lectura (con el POS detenido o con una copia de la base):
```bash
sqlite3 -readonly /var/lib/pos/pos.db 'SELECT COUNT(*) FROM comprobante_fiscal;'
```
- Tiene que dar **`0`**. Si da otro número, **no se pasa a producción**.
- Si hay comprobantes de homologación, dejá la base de lado y elegí una de estas opciones:
  - **Instalación nueva**: una carpeta `/var/lib/pos` vacía, con la configuración del local cargada de nuevo.
  - **Backup previo a toda prueba fiscal**: restauralo desde Configuración (RF-74) y volvé a correr el chequeo hasta que dé `0`.
- El subcomando `pos-server homologacion` **no escribe** en la base del local, pero la caja con `POS_ARCA=homologacion` sí. Por eso el chequeo es obligatorio aunque el subcomando haya corrido en una carpeta aparte.

## 4. Cargar los topes
- En Configuración, en la sección de **tope anual** (ADR 0046), cargá el tope vigente de la categoría de monotributo de cada CUIT. Los valores los confirma el Dueño contra la página de ARCA; el POS no los inventa.
- Revisá que la alerta del 80 % y del 95 % aparezca con el tope cargado.

## 5. Fijar `POS_ARCA=produccion`
- **Importante:** si la variable no está, el backend usa `homologacion` por defecto. En producción tiene que estar **fijada en `produccion`** en el arranque del servicio. La fija el instalador (PC-6).
- Cualquier otro valor distinto de `produccion` o `homologacion` corta el arranque (ADR 0037). `falso` no sirve en el local.
- Después de arrancar, confirmá en el registro que WSAA y WSFEv1 apuntan a `wsaa.afip.gov.ar` y `servicios1.afip.gov.ar`.

## 6. Primera factura de prueba, chica
- Hacé una venta chica con un pago digital (transferencia o QR) a una cuenta del local. Es una **factura real**: se cuenta en el tope y tiene validez fiscal.
- Verificá en la pantalla de pendientes fiscales que quedó con CAE (`GET /api/fiscal/pendientes`: sin alertas, sin comprobantes pendientes).
- Buscá el comprobante en la página de ARCA con el número y el CAE. Tienen que coincidir monto, fecha y CUIT.
- Si el ticket salió con «Comprobante en trámite», esperá y mirá después en `Alt+T` que la factura quedó con CAE.

## 7. Una semana en producción, con 0 incidentes
Un incidente es cualquiera de estos. Si pasa uno, se corrige antes de seguir la cuenta de la semana:
- Un comprobante en **RechazadaARCA** sin resolver, o un **PendienteCAE** que no se resuelve en 10 minutos.
- Una serie **trabada** o un comprobante **omitido** por falta de receptor (aparecen en `GET /api/fiscal/pendientes`).
- Un evento de facturación en error, o un comprobante **vencido** (más de 5 días).
- Una alerta de tope al 95 % sin explicación.
- Un CAE de un pago digital que no aparece en ARCA al consultarlo.

Revisión diaria, 5 minutos: abrí la pantalla de pendientes fiscales y mirá alertas, comprobantes, eventos y omitidos. Anotá la fecha y el resultado. Al cabo de **7 días seguidos con 0 incidentes**, el Dueño lo registra como criterio de PC-3 cumplido.

## 8. Borrar las carpetas de `--conservar`
- Si corriste el subcomando con `--conservar`, la salida dice qué carpeta quedó. Revisala y **borrala** cuando termines (`rm -rf <ruta>`). Las credenciales y el TA de esa base ya se borraron al terminar.
- Borrá también `/home/arod/pos-homologacion-run` y `/home/arod/pos-certs-homo` si ya no las necesitás.

## Si algo sale mal
- Un rechazo de ARCA o un incierto: no reenvíes a mano. La contingencia (ADR 0045) pide PIN y queda auditada.
- Si hay que volver atrás, restaurá el backup previo (RF-74). Las tablas de registro nunca se borran.
