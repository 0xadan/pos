# [Persona] — T-NUE-153 Pasar ARCA a producción

**Lo hace el Dueño.** Ningún agente simula este paso ni corre nada con `POS_ARCA=produccion`.

Sale de la sección 5 de `docs/auditoria/INFORME_BACKEND.md` (auditoría del 2026-12-26). El detalle de cada paso, con todos los comandos, está en `docs/runbooks/produccion-arca.md`: esta guía dice el orden, qué mirar y qué anotar. **No pases al paso siguiente si el anterior no salió bien.**

Lo que la auditoría pedía corregir antes (el receptor que se perdía, la Nota de Crédito repetida y la guía de la prueba de caja) ya está corregido.

## Qué necesitás

- La PC del local con el POS instalado y la carpeta del paquete con que lo instalaste.
- Clave fiscal de cada CUIT que cobra, con acceso a ARCA.
- Un pendrive.
- El PIN del Dueño y la contraseña de las copias de seguridad.
- La corrida de homologación de `docs/tareas/T-PC3-10/persona.md` con «Resultado: OK».
- Tiempo estimado: una tarde para los pasos 1 a 8 (media hora más por cada CUIT) y después 5 minutos por día durante una semana.

## Pasos

### 1. Prueba de la caja contra homologación, en una base de prueba

Nunca se hizo y es la única forma de ver en ARCA qué documento sale en cada factura. Se hace con el modo de prueba (homologación), en una base que después se descarta.

1. Antes de practicar, guardá una copia (paso 0 del runbook): Configuración › Copias de seguridad › «Hacer una copia ahora», y pasala a un pendrive:
   ```bash
   sudo sh -c 'cp "$(ls -t /var/lib/pos/backups/*.posbkp | head -1)" "<PENDRIVE>/antes-de-practicar.posbkp"'
   ```
2. Hacé estas ventas, cada una con un pago por transferencia a mano, y mirá cada factura:
   - una a un cliente Responsable Inscripto (condición 1), con su CUIT;
   - una a un Exento (condición 4), con su CUIT;
   - una a un Monotributista (condición 6), con su CUIT;
   - una a una persona con CUIL;
   - una chica, sin cargar ningún documento;
   - una devolución de alguna de las anteriores: tiene que salir la Nota de Crédito.
3. En cada factura mirá que figure el documento y la condición del cliente que cargaste. Una que salió a «Consumidor final» sin documento, habiéndolo cargado, no cuenta como probada.

### 2. Volver a la copia y comprobar que la base está limpia

1. Cerrá la caja. Configuración › Copias de seguridad › «Recuperar» en la copia que anotaste. Si ya no está en la lista, desde la carpeta del paquete:
   ```bash
   sudo scripts/restaurar.sh "<PENDRIVE>/antes-de-practicar.posbkp"
   ```
2. Con el POS detenido, los tres números tienen que dar `0`:
   ```bash
   sudo systemctl stop pos.service
   sqlite3 -readonly /var/lib/pos/pos.db 'SELECT COUNT(*) FROM comprobante_fiscal;'
   sqlite3 -readonly /var/lib/pos/pos.db "SELECT COUNT(*) FROM outbox WHERE evento IN ('VentaConfirmada', 'VentaFacturacionPedida', 'CobroCCFacturacionPedida', 'CobroRecibidoFacturacionPedida', 'ComprobanteEmisionPedida') AND estado <> 'PROCESADO';"
   sqlite3 -readonly /var/lib/pos/pos.db "SELECT (SELECT COUNT(*) FROM cobro_recibido WHERE estado IN ('Recibido', 'ARevisar')) + (SELECT COUNT(*) FROM intento_cobro WHERE estado IN ('Creado', 'EsperandoPago', 'Timeout')) + (SELECT COUNT(*) FROM intento_cobro_cc WHERE estado IN ('Creado', 'EsperandoPago', 'Timeout') OR tardio = 'PENDIENTE');"
   ```
   Si alguno da otro número, **no sigas**: esa base no puede pasar a producción (paso 1 del runbook).

### 3. Pasar a producción con el instalador

Desde la carpeta del paquete:
```bash
sudo POS_ARCA=produccion scripts/instalar.sh
sudo systemctl restart pos.service
sudo journalctl -u pos.service -b | grep -i 'arca'
```
Tiene que mostrar «Modo de ARCA: antes homologacion, ahora produccion» y, en el registro, `modo=produccion` con `wsaa.afip.gov.ar` y `servicios1.afip.gov.ar`. Si dice `homologacion`, `wsaahomo` o `wswhomo`, no sigas.

**Desde acá, hasta terminar el paso 4, vendé solo en efectivo y sin «C».**

### 4. Por cada CUIT que cobra: certificado, delegación y punto de venta

Repetí esto por cada CUIT (pasos 3.1 a 3.5 del runbook):

1. Generá la clave y el pedido en una carpeta privada, fuera de `/tmp` y de `/var/lib/pos`:
   ```bash
   mkdir -m 700 -p <CARPETA_PRIVADA>/<CUIT_EMISOR>
   cd <CARPETA_PRIVADA>/<CUIT_EMISOR>
   umask 077
   openssl genrsa -out prod.key 2048
   chmod 600 prod.key
   openssl req -new -key prod.key -subj "/C=AR/O=<NOMBRE_DEL_COMERCIO>/CN=pos-local/serialNumber=CUIT <CUIT_EMISOR>" -out prod.csr
   ```
2. En ARCA, en **producción**: subí `prod.csr`, bajá el certificado y **delegá el servicio `wsfe`** en ese certificado.
3. En ARCA: dá de alta un **punto de venta nuevo y solo para el POS**, de tipo «Factura Electrónica - Monotributo - Web Services». Anotá el número.
4. En el POS, Configuración › Facturación y tope, en ese negocio: «Cargar el certificado y la clave», el punto de venta y «Probar la conexión». Si avisa «Van a salir N facturas atrasadas», mirá la lista: si alguna es de práctica, «Volver» y no sigas.
5. Guardá `prod.key` y `prod.crt` fuera de la PC (pendrive cifrado o papel) y borrá la carpeta de trabajo.

### 5. Datos del emisor

En la ficha de cada negocio (Configuración › Facturación y tope) completá razón social, domicilio fiscal e inicio de actividades. Un dato que falta no se imprime y el papel no avisa.

### 6. Topes y lo facturado afuera

En Configuración › Facturación y tope cargá el tope de la categoría de cada CUIT (miralo en la página de ARCA) y, en «Facturado afuera», lo que ya facturaste a mano en la web de ARCA en los últimos 12 meses, mes por mes. En ese campo el punto son miles. Sin eso, el aviso del tope llega tarde.

### 7. Rubros de cada CUIT

En la ficha de cada negocio, «Rubros que factura». Si no cargás ninguno, ese CUIT factura todos los rubros.

### 8. Primera factura real, chica, una por CUIT

Es una factura de verdad: cuenta en el tope.

1. Una venta chica con transferencia o QR a una cuenta de cada CUIT.
2. En Facturación pendiente no tiene que quedar nada esperando.
3. Buscá cada comprobante en la página de ARCA: tienen que coincidir monto, fecha y CUIT.
4. Escaneá con el celular el QR del papel: tiene que abrir la página de ARCA con esa factura.

Esta es también la primera vez que el POS habla con el servidor de facturación de producción. Si la factura queda «en trámite» y no sale en 10 minutos, **no la reenvíes a mano**: no se duplica, queda pendiente. Frená acá y avisá.

### 9. «Facturarlos solos», apagado al principio

Dejá apagado «Facturarlos solos» (los cobros de Mercado Pago que entran sin venta). Si más adelante lo prendés: cuando un cliente te pague un fiado, anotalo en su cuenta (`Alt+W`) antes del Cierre Z; si no, esa plata puede salir facturada dos veces.

### 10. Una semana mirando «Facturación pendiente»

Todos los días, 5 minutos: abrí Facturación pendiente y mirá que no haya rechazados, trabados ni en trámite de más de 10 minutos. Anotá la fecha y el resultado. Son 7 días seguidos sin incidentes (la lista está en el paso 6 del runbook). **No factures desde la web de ARCA con el punto de venta del POS.**

## Qué deberías ver

- Si sale bien: las facturas de la prueba llevan el documento y la condición de cada cliente; los tres chequeos dan `0`; el registro dice `modo=produccion`; «Probar la conexión» da bien en cada CUIT; la primera factura de cada CUIT aparece en ARCA y su QR abre.
- Si no:
  - La caja no abre después de cambiar el modo: volvé al modo anterior y reiniciá (solo si esa base todavía no facturó en producción):
    ```bash
    sudo systemctl stop pos.service
    sudo POS_ARCA=homologacion scripts/instalar.sh
    sudo reboot
    ```
    El motivo está en `sudo journalctl -u pos.service -b | grep 'no arranca'`.
  - Un rechazo de ARCA o una factura que no sale: no reenvíes a mano; se resuelve desde Facturación pendiente, con PIN.
  - Para volver atrás del todo: restaurá la copia del paso 1.

## Qué anotar y devolver

- Paso 1: por cada una de las seis pruebas, si la factura salió con el documento y la condición que cargaste (sí o no) y, si no, qué salió.
- Paso 2: los tres números.
- Paso 3: la línea del registro que dice el modo.
- Paso 4: por cada CUIT, el número del punto de venta y si «Probar la conexión» dio bien.
- Paso 8: por cada CUIT, número de comprobante, si apareció en ARCA y si el QR abrió. Si no salió, el texto del error.
- Paso 10: la fecha y el resultado de cada día.
- ⚠️ No pegues tokens, contraseñas, certificados ni claves en el chat ni en el repositorio.

## Resultado (lo completa el agente con lo que informa el Dueño)

- Fecha: …
- Resultado: …
