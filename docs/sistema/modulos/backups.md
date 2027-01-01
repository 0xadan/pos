# backups

Las copias de seguridad: armarlas, cifrarlas, anotarlas, borrar las viejas y subirlas a Google Drive. Leelo si vas a
tocar qué lleva una copia, cuándo se hace o cómo sube. El recorrido completo, con la recuperación, está en [Copia y
restauración](../flujos/backup-y-restauracion.md). Recuperar **no** es de este módulo: acá se abre el paquete, y el
reemplazo de la base vive en `backend/cmd/server/`.

## Para qué está

Que un disco roto o una PC robada no signifiquen perder el negocio. De ahí salen tres decisiones:

- **La copia va cifrada con una contraseña que solo tiene el Dueño.** Puede estar en Drive o en un pendrive sin riesgo, y
  también es inútil si se olvida la contraseña.
- **Lleva adentro la clave que abre los secretos.** Con el archivo y la contraseña alcanza para levantar otra PC.
- **Nunca frena la caja.** Se hace después de guardar el Cierre Z, y subirla es trabajo de fondo.

## Servicios principales

Las rutas cortas (`backups/…`) cuelgan de `backend/internal/`.

### El paquete (`backups/paquete.go`)

Un archivo `pos-backup-….posbkp`. `CrearConClave` lo arma con la clave ya cargada y `Crear`, con la contraseña escrita en
el momento.

1. Saca una foto de la base con `VACUUM INTO`, una orden de SQLite que copia todo sin frenar la caja. Queda en un archivo
   temporal, **sin cifrar**.
2. Comprime esa foto, la carpeta de configuración y la clave de datos, lo junta en memoria y lo cifra de una vez. Pasado
   el tope de 4 GiB, falla.
3. Escribe el archivo y lo asegura en el disco. Si falla, lo borra. Si se corta la luz justo ahí puede quedar uno
   incompleto con nombre de copia: no está anotado y no se puede abrir.

`Restaurar` hace el camino inverso en una carpeta vacía. Antes de escribir ahí controla la huella del archivo, la
contraseña, los nombres que trae adentro y que la base esté sana. No instala nada.

Lo que queda afuera (fotos, boletas, listas) está en
[Copias, outbox y ajustes](../datos/copias-y-ajustes.md#qué-lleva-una-copia).

### El servicio (`backups/servicio/`)

| Función | Qué hace |
| :--- | :--- |
| `BackupCierreZ` (`frase.go`) | La copia del Cierre Z. Usa la contraseña cargada; sin ninguna, deja anotado `SIN_FRASE` |
| `CopiarAhora` (`copia.go`) | «Hacer una copia ahora», con PIN. Si sale mal, borra el archivo y no anota nada |
| `RegistrarBackup` (`servicio.go`) | Anota la copia y, si hay una cuenta de Drive, la pone en la cola. No habla con Drive |
| `CargarFrase` (`frase.go`) | Guarda la clave que sale de la contraseña de las copias |
| `CopiaLocal` (`copia.go`) | Encuentra el archivo de una copia y controla que sea el mismo que se anotó |
| `recortarCopias` (`retencion.go`) | Deja las últimas 30 en el disco |
| `Conectar`, `Desconectar` (`conexion.go`) | La cuenta de Google |
| El subidor (`subidor.go`) | Sube de a una, en segundo plano |

### Borrar las viejas

Quedan las últimas 30 (`CopiasLocalesAConservar`, `backups/dominio/retencion.go`). Hay tres que no se borran aunque sean
viejas: la previa a una actualización, la que todavía no terminó de subir a Drive y cualquier archivo que la base no
conozca. Se cuentan por el orden en que se anotaron, no por la fecha: un reloj atrasado no hace borrar la copia nueva.

Se borra únicamente después de anotar una copia que salió bien, la del Cierre Z o la pedida a mano; nunca al arrancar. Si
no puede borrar una vieja, lo anota en el registro del programa y la copia nueva vale igual. Hoy el número es fijo. Si
pasara a ser una opción, bajarlo no borraría nada hasta la próxima copia, y `BackupDrive` tendría que recibir las llaves
y cómo guardarlas ([Gestión](../frontend/gestion-configuracion.md#sumar-una-llave)).

### Subir a Drive

```mermaid
stateDiagram-v2
  [*] --> PENDIENTE: se anotó y hay cuenta
  PENDIENTE --> SUBIENDO: le toca
  SUBIENDO --> SUBIDO: Drive confirma la misma huella
  SUBIENDO --> PENDIENTE: sin red, límite o falla de Google
  SUBIENDO --> ERROR: Drive lleno, rechazo o archivo cambiado
  ERROR --> PENDIENTE: alguien toca Reintentar
```

- **Primero la más nueva**: si hay varias en cola, la que más sirve es la última.
- **El identificador en Drive se reserva antes de subir.** Si se corta la luz, el reintento usa el mismo y no queda
  duplicada.
- **`SUBIDO` quiere decir que Drive informó la misma huella** que tiene el archivo local.
- La espera entre intentos arranca en 30 segundos y se duplica hasta 30 minutos. Un próximo intento a más de una hora
  (`EsperaSubidaMaxima`) viene de una hora mal puesta en la PC: se toma como vencido y sale solo.
- Si Google rechaza el permiso, no se gastan intentos: la cuenta pasa a `REAUTORIZAR`, sale el aviso en «Hoy» y la cola
  espera a que la conecten de nuevo.

El POS pide el permiso más chico de Google: solo ve los archivos que él mismo creó.

## Puertos y adaptadores

| Puerto | Para qué | Real | Falso |
| :--- | :--- | :--- | :--- |
| `Repositorio` | Copias, cola y conexión | `backups/adaptadores/sqlite/repositorio.go` | Base temporal |
| `AlmacenSecretos` | Los permisos de Drive, cifrados | `backups/adaptadores/sqlite/secretos.go` | Base temporal |
| `AlmacenFrase` | La clave de las copias, cifrada | `backups/adaptadores/sqlite/frase.go` | Base temporal |
| `AutorizacionDrive` | Conectar la cuenta con un código | `backups/adaptadores/google/oauth.go` | `backups/adaptadores/falso/` |
| `ArchivosDrive` | Crear la carpeta, subir y consultar | `backups/adaptadores/google/drive.go` | `backups/adaptadores/falso/` |

`Autorizador` no es de Google: es el PIN del Dueño. Con `POS_DRIVE=falso` los archivos van a una carpeta `drive-falso/`
de los datos de desarrollo. Se arma en `backend/cmd/server/drive.go`.

## Tablas propias

`backup`, `backup_subida` y `drive_conexion`: [Copias, outbox y ajustes](../datos/copias-y-ajustes.md). Los permisos de
Google y la clave de las copias van en `secreto`, que es de `shared`.

La fecha de la última prueba de recuperación no está en la base sino en un archivo, `restauracion-prueba.json`: si
estuviera en la base, recuperar una copia vieja la borraría.

## Rutas

`grep '| backups |' docs/sistema/generado/rutas.md`. Las tres de recuperar una copia figuran como `cmd`, porque están en
`backend/cmd/server/restaurarpantalla.go`. Con un Cajero operando no se puede cargar la contraseña ni recuperar. Hacer
una copia o conectar Drive sí, con el PIN del Dueño. Ver la lista y reintentar una subida no piden PIN.

## Eventos

Ninguno del outbox: la subida tiene su propia cola
([por qué](../arquitectura/segundo-plano.md#la-subida-a-drive)).

## Quién depende de él

`contabilidad` llama a `BackupCierreZ` por una función que se conecta al arrancar (`ConBackup`), sin importar este
módulo. Los avisos de «Hoy» leen el estado de las copias. Los comandos `crear-backup`, `restaurar-backup` y
`actualizar-guardia` usan el paquete directamente.

## Reglas que no se rompen

`.claude/rules/seguridad.md` (contraseña de las copias) y `.claude/rules/consultas-externas.md` (cuándo se habla con
Google). Los motivos: ADR 0051 (Drive), 0063 (la clave guardada), 0083 (qué se frena al recuperar), 0087 (copiar y
recuperar desde la pantalla) y 0133 (cuándo se pide el PIN), en `docs/decisiones/`.

## Trampas

- **Si el Dueño olvida la contraseña, las copias siguen saliendo y nadie las puede abrir.** El sistema no puede saberlo.
  Por eso recuerda una vez por mes que hay que probar una recuperación.
- **Cambiar la contraseña no cambia las copias ya hechas**: cada una se abre con la que regía ese día.
- **La copia de `pos-server crear-backup` no queda anotada.** No sube a Drive, no aparece en la pantalla para recuperar,
  no entra en las 30 y no borra copias viejas: el archivo queda hasta que alguien lo saque a mano. Es a propósito
  (ADR 0087, enmienda del 2027-01-01).
- **Los temporales tienen la base sin cifrar.** Los borra quien los crea; si se cortó la luz, `LimpiarTemporales`
  (`backups/temporales.go`) los borra al arrancar o dos horas después, si tienen más de una hora.
- **`fraseIgnorada`**: si el Cierre Z manda una contraseña escrita y ya hay una cargada, se usa la cargada.
- **Desconectar Drive borra los permisos guardados en la PC aunque no haya internet.** En ese caso no llega a anularlos
  en Google y no lo reintenta. Lo que faltaba subir queda en la cola.
- **Una copia hecha sin cuenta de Drive no sube nunca**, tampoco al conectar una después, y se puede borrar al pasar de
  30. Está anotado en `docs/ideas.md`.
- **Que una copia figure en la lista no quiere decir que el archivo esté**: la fila no se borra nunca. Lo dice
  `en_disco` en `GET /api/backups` (`EnDisco`, `servicio.go`), y la pantalla marca «Ya no está en la PC», sin «Recuperar»
  ni «Reintentar». Si llegó a Drive, se baja de ahí y se recupera por terminal. Casi siempre es un archivo borrado a
  mano: la pantalla muestra 10 y el recorte deja 30. `en_disco` no controla que el archivo esté sano; eso se ve al recuperar.
- **Después de recuperar una copia vieja, las más nuevas siguen en el disco pero salen de la lista** y del recorte. Se
  recuperan por terminal.

## Pruebas que lo cuidan

En `backend/internal/`:

- `backups/paquete_test.go`, `backups/disco_lleno_test.go`, `backups/tamano_test.go` y `backups/memoria_test.go`: el
  paquete, con disco lleno y con una base grande.
- `backups/servicio/frase_test.go`, `retencion_test.go`, `subidor_test.go`, `conexion_test.go`, `restauracion_test.go` y
  `arranque_test.go`.
- `backups/adaptadores/google/drive_test.go`, `oauth_test.go` y `red_test.go`: contra un servidor de mentira, nunca
  Google.
- `backups/adaptadores/http/cajero_test.go`: que un Cajero no vea el código para conectar Drive ni lo cancele sin PIN.

En `backend/cmd/server/`, `fallas_backup_z_test.go` y `drive_test.go`. En la pantalla,
`frontend/e2e/configuracion-backup-drive.spec.ts` y `configuracion-frase-backup.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Qué lleva una copia | `backups/paquete.go`, al crear **y** al abrir; las copias viejas se tienen que seguir pudiendo abrir. Además, `instalarBackupCompleto` y `destinosRestauracion`, en `backend/cmd/server/`: sin eso, lo nuevo se guarda pero **se pierde en silencio al recuperar** |
| Cuántas quedan en el disco | `CopiasLocalesAConservar` (`backups/dominio/retencion.go`); lo eligió el Dueño |
| Cada cuánto se reintenta | `backups/dominio/subida.go` |
| Cada cuánto recuerda probar | `AvisoRestauracionPrueba` (`backups/paquete.go`) |
| Otro lugar donde guardar copias | Un adaptador de `AutorizacionDrive` y `ArchivosDrive` |
| La pantalla | En `frontend/src/components/configuracion/`: `BackupDrive.svelte`, que lleva adentro la tarjeta de la contraseña (`FraseBackup.svelte`); la ventana para cargarla o cambiarla (`FraseModal.svelte`) y `RecuperarCopia.svelte` |
