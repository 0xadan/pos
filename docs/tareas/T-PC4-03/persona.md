# [Persona] — T-PC4-03 Conectar el backup del Cierre Z con Google Drive

**Lo hace el Dueño.** Ningún agente simula este paso.

## Qué necesitás
- Una cuenta de Google tuya (la que va a guardar los backups).
- Una PC con navegador y el celular a mano (para autorizar el código en `google.com/device`).
- La PC del local con el POS corriendo y tu PIN del Dueño.
- Tiempo estimado: 30 a 40 minutos (la parte de Google, unos 15).
- Los pasos 5 a 7 van cuando esté lista la pantalla de Configuración (parte b de T-PC4-03). Los pasos 1 a 4 se pueden hacer antes.

## Pasos
1. **Proyecto en Google Cloud.** Entrá a `https://console.cloud.google.com/` con tu cuenta y creá un proyecto llamado `Personal`. Dejá seleccionado ese proyecto arriba a la izquierda.
2. **Pantalla de consentimiento.** Menú «APIs y servicios» → «Pantalla de consentimiento de OAuth». Tipo de usuario: **Externo**. Completá el nombre de la app (por ejemplo, `POS Almacén`), tu correo de contacto y guardá.
   - Publicá la app: en «Público» (o «Estado de publicación») elegí **«Publicar la aplicación»** y pasala a **«In production»**. Si está en «Testing», Google vence el token a los 7 días y los backups dejan de subir.
   - Si Google te pide una verificación de la app, **no sigas**: avisame antes.
3. **Habilitar la API de Drive.** «APIs y servicios» → «Biblioteca» → buscá **Google Drive API** → **Habilitar**.
4. **Crear el cliente OAuth.** «APIs y servicios» → «Credenciales» → «Crear credenciales» → **ID de cliente de OAuth** → tipo **«TVs and Limited Input devices»** (en español, «TV y dispositivos de entrada limitada»). Ponele un nombre y creá.
   - Google muestra el **ID de cliente** y el **secreto de cliente**. Guardalos en tu gestor de contraseñas. **No los pegues en ningún chat ni en el repositorio.** La pantalla de Configuración los pide cuando llegue el paso 5.
5. **Conectar desde el POS.** Configuración → «Backup en Google Drive» → pegá el ID de cliente y el secreto → ingresá tu PIN del Dueño → **Conectar**.
   - Aparece un **código** y el enlace `google.com/device`.
   - En el celular abrí `google.com/device`, ingresá el código, elegí tu cuenta de Google y aceptá. **Tenés unos 30 minutos**: si vence, volvé a tocar «Conectar».
   - La pantalla tiene que pasar a **«Conectada»**.
6. **Cierre Z con internet.** Con la conexión a Drive en «Conectada», hacé un Cierre Z (`Z`) con internet.
   - En la pantalla de backups el último aparece como «Subido» (en un minuto o dos).
   - En Google Drive aparece la carpeta **POS Backups** con un archivo `pos-backup-AAAAMMDD-turno<N>.posbkp`.
7. **Cierre Z sin internet.** Cortá la red de la PC (desenchufá el cable o apagá el WiFi), hacé un Cierre Z y mirá la pantalla de backups: el backup aparece como **«Pendiente»**. Volvé a conectar la red y esperá unos 2 minutos: pasa a «Subido» y aparece en la carpeta de Drive.
   - ⚠️ Si desconectás Drive antes de hacer el Z, ese backup **no se sube solo al reconectar**. Si pasa, avisame: está anotado como decisión a revisar.
8. **Bajar el archivo y restaurar (prueba).** Descargá un `.posbkp` de la carpeta POS Backups a `~/Descargas/` (en la PC o en el celular, pasalo a la PC). Restaurarlo en una **carpeta de prueba** para no tocar la base del local:
   ```bash
   POS_DIR_DATOS=/home/<usuario>/pos-prueba-restauracion pos-server restaurar-backup ~/Descargas/pos-backup-AAAAMMDD-turno<N>.posbkp
   ```
   - Te pide la **frase del Dueño** (no se ve al escribir). Es la misma que usás para los backups locales.
   - Nunca uses la carpeta de la base del local (`/var/lib/pos`) para esta prueba.

## Qué deberías ver
- Si sale bien: el estado queda «Conectada»; el Z con internet sube al Drive; el Z sin internet queda «Pendiente» y sube al volver la red; el archivo baja y se restaura con la frase en la carpeta de prueba.
- Si no: el código no se acepta o vence (repetí el paso 5); si la pantalla pide volver a conectar, hacelo desde Configuración con tu PIN; si un Z dice que el backup falló, avisame con la hora y el número de turno (no reinicies la PC).

## Qué anotar y devolver
- La **fecha** de cada paso y el resultado (Conectada, Subido, Pendiente, Restaurada, o el error que muestra la pantalla).
- El número de turno del Z de prueba y el nombre del archivo en Drive.
- ⚠️ No pegues el ID de cliente, el secreto, el código de Google, el token, la frase del Dueño ni el archivo `.posbkp` en el chat ni en el repositorio.

## Resultado (lo completa el agente con lo que informa el Dueño)
- Fecha: …
- Resultado: …
