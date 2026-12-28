# [Persona] — T-PC3-10 Corrida real en homologación de ARCA

**Lo hace el Dueño.** Ningún agente simula este paso ni toca credenciales reales. La tarea queda `cerrada salvo [Persona]`: PC-3 no se cierra hasta que el Dueño corra esto y lo apruebe. Nunca pegues certificados, claves, tokens ni el TA en el chat ni en el repositorio.

Convención: `<CARPETA_PRIVADA>` es una carpeta de tu PC fuera de `/tmp` y de `/var/lib/pos`, con permisos `0700`. `<CARPETA_DEL_REPO>` es la carpeta del repositorio del POS.

## Qué necesitás
- Tu clave fiscal y acceso al servicio de **certificados de homologación de ARCA** (WSASS).
- Un **CUIT de homologación** y un **punto de venta (PV) exclusivo** para esta corrida, que la caja no use (ver paso 3).
- Un **certificado de homologación exclusivo del subcomando**, distinto del que use la caja de pruebas. Si comparten certificado, ARCA responde `alreadyAuthenticated` (ADR 0038).
- Una carpeta propia `<CARPETA_PRIVADA>`, **fuera de `/tmp` y de `/var/lib/pos`**, con permisos `0700`.
- El binario `dist/pos-server` (lo deja `make build`).
- Para la parte de la caja (paso 6): una base de pruebas y la impresora de prueba, nunca la base del local.
- Tiempo estimado: 30–45 min la corrida; 1 h con el chequeo de la caja.

## Pasos
1. **Generar la clave y el pedido de certificado (CSR).** La clave queda en una carpeta privada, distinta de la de `--dir`.
   ```bash
   mkdir -m 700 -p <CARPETA_PRIVADA>/certs-homo
   cd <CARPETA_PRIVADA>/certs-homo
   umask 077
   openssl genrsa -out homo.key 2048
   chmod 600 homo.key
   openssl req -new -key homo.key -subj "/C=AR/O=POS homologacion/CN=pos-homo/serialNumber=CUIT <TU_CUIT_HOMOLOGACION>" -out homo.csr
   ```
   - Reemplazá `<TU_CUIT_HOMOLOGACION>` por el CUIT de homologación, sin guiones.
   - La clave privada tiene que quedar en **0600** (`-rw-------`). El subcomando la rechaza si no está así.
2. **Obtener el certificado de homologación.** En el WSASS de ARCA (homologación), subí `homo.csr` y descargá el certificado. Guardalo como `<CARPETA_PRIVADA>/certs-homo/homo.crt`. Delegá el servicio **wsfe** en el alias de ese certificado, en el mismo entorno. Los nombres exactos de los menús de ARCA cambian: si no coinciden, buscá «WSASS» y «wsfe» en la ayuda de ARCA.
3. **Punto de venta exclusivo.** En homologación, dá de alta un PV nuevo para esta corrida, de tipo **«Factura Electrónica - Monotributo - Web Services»** (es el tipo para monotributista que emite Factura C; «RECE para aplicación y web services» es de Responsable Inscripto). Anotá el número. **No** uses el PV de la caja de pruebas: si comparten PV, la serie se pisa y el informe lo marca en rojo.
4. **Carpeta de corrida.** Creala vacía, `0700`, fuera de `/tmp` y de `/var/lib/pos`. El subcomando crea adentro su propia carpeta `homologacion-*`.
   ```bash
   mkdir -m 700 -p <CARPETA_PRIVADA>/homologacion-run
   ls -ld <CARPETA_PRIVADA>/homologacion-run    # debe mostrar drwx------
   ```
5. **Correr todo en una sola invocación.** Incluye `--condicion-invalida`, que prueba el código 10245. No la partas en varias corridas: el TA vive en la carpeta que el subcomando borra al terminar.
   ```bash
   cd <CARPETA_DEL_REPO>
   POS_ARCA=homologacion ./dist/pos-server homologacion \
     --dir <CARPETA_PRIVADA>/homologacion-run \
     --cert <CARPETA_PRIVADA>/certs-homo/homo.crt \
     --clave <CARPETA_PRIVADA>/certs-homo/homo.key \
     --cuit <TU_CUIT_HOMOLOGACION> \
     --pv <PV_EXCLUSIVO> \
     --cantidad 100 --nc 10 --semilla 20261212 \
     --condicion-invalida \
     | tee <CARPETA_PRIVADA>/homologacion-informe.txt
   ```
   - Antes de correrlo, confirmá que los flags existen en tu binario: `POS_ARCA=homologacion ./dist/pos-server homologacion -h`. Si `--cantidad`, `--nc` o `--semilla` no están, avisá; no los reemplaces por otros.
   - `POS_ARCA=homologacion` es obligatorio: el subcomando se niega con cualquier otro valor, y también si falta.
   - El subcomando no abre la base del local ni pide PIN.
   - Si querés revisar la carpeta después, agregá `--conservar`. Con `--conservar` la base queda aunque la corrida tenga fallas, para que la revises. Al final la salida dice «Borrá la carpeta <ruta> cuando termines de revisarla». Las credenciales y el TA se borran igual, con o sin `--conservar`.
   - Si la corrida se corta (Ctrl+C), la carpeta se borra sola. Si no te deja correr de nuevo, volvé al paso 4 con una carpeta nueva.
6. **Chequeo de la caja en homologación (arrastres).** Usá una base de pruebas (`POS_DIR_DATOS` propio, nunca la del local), con su propio certificado de homologación y su propio PV, distintos de la corrida del paso 5. Arrancala con `POS_ARCA=homologacion`. Hacé:
   - **Condiciones 1, 4 y 6, y CUIL (tipo 86):** una venta con pago digital a cliente identificado para cada condición, y una más con CUIL y Consumidor Final. Sirve una venta de cualquier monto (ADR 0137): en el cobro tocá «Identificar cliente», elegí CUIT o CUIL, cargá el número y la condición, y fijate que diga «Cliente: CUIT …» antes de confirmar. Las condiciones 1, 4 y 6 exigen CUIT.
   - **Mirá cada comprobante, no solo si salió.** En Consultar ventas (`Alt+T`) abrí la factura y fijate que lleve el documento y la condición que cargaste. Si dice Consumidor Final sin documento, esa prueba **no vale**: anotala como «no probado». Anotá por cada una si ARCA la aceptó o qué código devolvió.
   - **Liberar un número con conflicto (T-PC3-08):** si no podés provocar un conflicto a mano, anotalo como «no probado». No lo fuerces contra ARCA.
   - **NC real (orden de `CbtesAsoc`):** devolvé una venta facturada. Anotá si ARCA acepta la NC.
   - **QR impreso (ADR 0043):** con la TM-T20II real, imprimí una factura y escaneala con el celular. Tiene que llevar a la página de ARCA. Si el símbolo no entra, la impresora lo omite sin error.
7. **Revisar el informe.** Mirá el archivo `<CARPETA_PRIVADA>/homologacion-informe.txt` (punto de la sección siguiente).

## Qué deberías ver
Estos son los chequeos del informe. Si algún ítem sale distinto, no sigas: anotalo y devolvé el informe.
- **Resultado: OK.** Todas las secciones en verde.
- **Cero duplicados:** la serie de cada CUIT y PV tiene números consecutivos, sin huecos ni repetidos, con un CAE por comprobante.
- **WSAA:** `LoginCms` acepta la firma CMS sin `signingTime`. Si lo rechaza, no hay que tocar nada: reabrí el ADR 0037 y avisá.
- **Condición IVA:** `FEParamGetCondicionIvaReceptor` lista los ids **5 y 6**.
- **Consulta de último + 1:** `FECompConsultar` del número siguiente al último autorizado devuelve «no existe» o un error de ARCA. Anotá cuál.
- **10245 (condición IVA inválida):** el informe dice «no probado» si no hubo un id libre para probar, o que ARCA rechazó el id y el número quedó liberado. Un CAE con el id inválido es **hallazgo** (ADR 0038): avisá antes de seguir.
- **Un TA por certificado:** si repetís la corrida (con otra carpeta) dentro de la vigencia del TA, el subcomando corta con «ARCA ya entregó un permiso a este certificado». Eso es lo esperado y es la forma de confirmar `alreadyAuthenticated`.
- **Si no sale bien:** un error de WSAA sin firma, un CAE duplicado o un número con hueco son fallas reales. No reintentes a ciegas: anotá el mensaje y el paso.

## Qué anotar y devolver
- El contenido del informe (`homologacion-informe.txt`). Antes de pegarlo, revisá que no tenga ningún dato sensible: el subcomando no imprime claves, tokens ni el sign, pero revisalo igual.
- Para cada chequeo del paso 6: la fecha, el resultado (acepta, rechaza, no probado) y el código de ARCA si lo hubo.
- Si la corrida terminó con `--conservar`: la ruta de la carpeta, para que la borres cuando termines.
- ⚠️ No pegues tokens, contraseñas, la clave ni el certificado en el chat ni en el repositorio.

## Después
- Cuando el informe salga OK, el Dueño lo aprueba y PC-3 queda pendiente solo de la semana en producción (`docs/runbooks/produccion-arca.md`).
- Borrá las carpetas de la corrida (`<CARPETA_PRIVADA>/homologacion-run` y, si la usaste, la de `--conservar`) y la carpeta `<CARPETA_PRIVADA>/certs-homo` cuando ya no las necesites.

## Resultado (lo completa el agente con lo que informa el Dueño)
- Fecha: 2026-12-12 (corrida del paso 5, PV 10 exclusivo, `--cantidad 100 --nc 10 --semilla 20261212 --condicion-invalida`).
- Resultado: **OK**. 110 comprobantes en 2 series (Factura C tipo 11 y NC C tipo 13), los 110 emitidos con CAE; 170 intentos, 53 inciertos y 46 series ocupadas por los cortes simulados, 7 rechazos simulados (10015, «Rechazo simulado» del adaptador de cortes) reabiertos y emitidos. Sin observaciones de ARCA.
- WSAA: permiso obtenido; la firma CMS sin `signingTime` fue aceptada.
- Condiciones IVA que lista ARCA: 1, 4, 5, 6, 7, 8, 9, 10, 13, 15, 16 (incluye 5 y 6).
- Último + 1: `FECompConsultar` del 1 en ambas series devolvió «no existe».
- Condición inválida: ARCA rechazó la condición IVA 2 con el código **10242** (valor inválido), no 10245; el número quedó liberado. Es lo esperado (ver `T-PC3-02/investigacion-wsfev1.md`).
- Paso 6 (chequeo de la caja en homologación): no hecho; el Dueño lo deja para la validación final (2026-12-12). Las carpetas de la corrida se borran.
