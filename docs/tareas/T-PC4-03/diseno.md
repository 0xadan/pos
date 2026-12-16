# Diseño — T-PC4-03 Backup a Google Drive

Bocetos en `../pos-rediseno/bocetos/T-PC4-03/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC4-03/render/<Nombre>.png`. Generador: `gen/gen.py`. Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC4-03 PANTALLAS="…"`. Comparado con `Configuracion` del lienzo (misma grilla, tarjetas e insignias). **Aprobado por el Dueño (2026-12-15) con los cambios de «Decisiones del Dueño».**

| Artboard | Estado (API) | Base | Guía |
| :--- | :--- | :--- | :--- |
| `BackupDesconectada` | `DESCONECTADA`, `tiene_cliente: false`: pide los dos datos de Google | `Configuracion` + `t-dis-06/ConfigComercio` | 2.1, §9 sección, 3.5 |
| `BackupDesconectadaConDatos` | `DESCONECTADA`, `tiene_cliente: true` | `Configuracion` | 3.3, 3.8 |
| `BackupPin` | PIN para conectar | `PIN` | 3.7 |
| `BackupEsperando` | `conexion` en curso: código, URL, vencimiento, «Cancelar» | `Cancelar` (640×460) + `CobroQR` (principal deshabilitada) | 2.3, 3.5 recuadro de dato, §7 |
| `BackupConectada` | `CONECTADA` con Subiendo, Pendiente, Falló + «Reintentar», Subido y Sin backup | `Configuracion` | 3.3, 3.8, §9 grupos |
| `BackupSinBackups` | `CONECTADA`, lista vacía | `Configuracion` + `t-dis-06/PendienteVacia` | 3.10, §9 vacío |
| `BackupErrorConectar` | 503 `sin_internet` al conectar | `Configuracion` + `CajaError` | 3.9 aviso de una línea |
| `BackupDatosRechazados` | 400 `cliente_rechazado` | `Configuracion` | 3.5 campo inválido |
| `BackupReautorizar` | `REAUTORIZAR` | `Configuracion` | 3.8 |
| `BackupNoCarga` | no responde `GET /api/backups/drive`: «No se pudo cargar el backup.» + «Reintentar» | `Configuracion` | 3.10 error del sistema |
| `BackupPinDesconectar` | PIN para desconectar («Desconectar Google Drive») | `PIN` | 3.7 |

## Decisiones
1. **Menú:** «Backup», antes de «Opciones» (no tiene pariente, §9). El `h2` es «Backup» y Google Drive es una tarjeta, igual que una cuenta de cobro. El menú ya incluye «Usuarios» (T-PC4-02): 14 ítems, entran sin desplazar.
2. **Sin descripción bajo el `h2`** ni aviso de sin red: lo dice cada fila («! Pendiente»).
3. **Una primaria:** «Conectar Google Drive · PIN», arriba a la derecha; conectada no hay primaria y «Desconectar · PIN» es chico con contorno rojo.
4. **Datos de Google:** «ID de cliente de Google» y «Secreto de cliente» (nombres de `persona.md`; nunca `client_id`). Guardados, se ocultan y queda «Cambiar datos».
5. **Esperando:** modal; la URL se muestra sin `https://www.`; «Vence 22:10» sale de `vence_en`. La ✕ hace lo mismo que «Cancelar». Si se recarga con conexión en curso, el modal vuelve a abrirse. Vencido: aviso rojo «El código venció. Probá de nuevo.».
6. **Fila de backup:** título = fecha y hora del Z; segunda línea «Turno 214 · 3,2 MB» + un dato solo si lo hay («vuelve a probar 21:52» de `proximo_intento`; motivo en rojo oscuro). Sin subida (Z hecho sin Drive): insignia neutra «Solo en esta PC». `FALLIDO`: «✕ Sin backup» / «No se pudo crear».
7. **Motivos** (`ultimo_error`): Sin internet · Google pide esperar · Google no responde · Drive lleno · Falta el archivo en esta PC · El archivo cambió · Google lo rechazó.
8. **Desconectar:** «Desconectar · PIN» abre directo el modal `PIN` con la línea «Desconectar Google Drive».
9. **Errores al conectar:** textos del contrato tal cual («No hay internet. Probá de nuevo.», «Google no aceptó esos datos. Revisalos.»). PIN incorrecto: como en T-PC4-02 («✕ PIN incorrecto.»).
10. **No se dibujó la cuenta de Gmail:** la API no la devuelve (el permiso `drive.file` no da el correo). Se muestra «Carpeta POS Backups».
11. Combinaciones: recuadro de dato + principal deshabilitada en un modal de 640×460; aviso de una línea de la caja usado en gestión.

## Decisiones del Dueño (2026-12-15)
1. El menú se llama «Backup».
2. No se muestra la cuenta de Google (queda como idea).
3. Desconectar va solo con PIN, sin modal de confirmación.
4. «Solo en esta PC» alcanza; subir a mano queda como idea.
5. La falta de frase la avisa la pantalla de la frase (T-PC6-14), no esta sección.
6. La lista muestra 10.
7. `BackupNoCarga` dice «No se pudo cargar el backup.», no «Sin conexión con el sistema».
