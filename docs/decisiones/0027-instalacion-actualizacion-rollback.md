# 0027 — Instalación, actualización con guardia y rollback

- Estado: aceptada (2026-12-08)
- Tarea: T-PC1-26
- Requisitos: RF-74, RF-26, RN-21, RNF-04, RNF-05, RNF-11, RNF-15, RNF-16, CP-33, CP-46, §13

## Contexto
La PC del local (Linux Mint) necesita instalación idempotente, aislamiento entre el servicio backend y la sesión de caja, impresora USB sin interferencia de CUPS, y un mecanismo de actualización (`RF-74`, §13.8) que haga un backup cifrado previo y revierta automáticamente a los 60 s si la versión N+1 falla al arrancar (`CP-33`). Al mismo tiempo, `RNF-04` prohíbe guardar la frase del Dueño en disco y `RN-21` exige PIN del Dueño y auditoría.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| **A. Usuario `pos` separado de `$POS_USUARIO_CAJA` + `/opt/pos` en `root:root`** | Protege `secretos/`, `pos.db` y `pos_sesion` frente a la sesión gráfica; evita escalada desde `pos` a `root`/caja | Requiere LightDM autologin y `dconf` ejecutado como `$POS_USUARIO_CAJA` |
| B. Correr Tauri y escritorio como usuario `pos` | Un solo usuario | Expone `clave-datos` y `pos.db` al proceso gráfico |
| **A. Protocolo de 2 FIFOs sin secretos (`actualizar-guardia`) con frase solo en RAM** | Cumple `RN-21` y `RNF-04` sin escribir PIN/frase en disco ni argumentos; permite rollback automático a los 60 s | Requiere TTY interactiva y un `DIR_FIFOS` temporal `0700` accesible por `pos` |
| B. Backup físico sin cifrar para rollback de 60 s | Sin retener frase | Deja una copia sin cifrar en disco durante la ventana (viola `RNF-04`) |
| **A. `AbrirExistenteSinMigrar` + limpieza `-wal`/`-shm` + `sincronizarDir`** | Permite verificar el PIN antes de restaurar incluso ante `ErrBaseMasNueva` y garantiza arranque limpio en rollback y PC nueva (`RNF-11`) | Agrega un modo de apertura dedicado en `shared/db` |
| B. Usar `Abrir` normal en `restaurar-backup` | Reutiliza el mismo camino | Falla con `ErrBaseMasNueva` al volver desde N+1 a N |
| **A. Paquete `.tar.gz` + `.sha256` (local o URL) + `udev` `idVendor=="04b8"` + NUT manual** | Funciona offline y online validando integridad, versión y tar; soporta variantes de TM-T20 por fabricante sin hardcodear `idProduct` | La configuración de UPS/NUT (§13.7) queda como verificación manual por modelo físico |
| B. URL fija de servidor de releases y script genérico de NUT | Automatiza más partes | Hoy no hay servidor de releases y NUT depende del cable/modelo del UPS |

## Decisión
1. **Separación de usuarios y permisos:** el servicio `systemd` corre como `pos` (grupos `lp` y `dialout`), dueño exclusivo de `$POS_DIR_DATOS`, `$POS_DIR_CONFIG`, `$POS_DIR_SECRETOS` (`0700`) y `$POS_DIR_BACKUPS`. `/opt/pos` y cada release quedan en `root:root` (`0755`/`0644`). La interfaz Tauri (o plan B `kiosco.sh`) corre bajo el usuario gráfico `$POS_USUARIO_CAJA` con LightDM autologin y `dconf` de Cinnamon aplicado como ese usuario (`Alt+F4`, `Alt+Tab`, `Super`, `Ctrl+Alt+*`, `F1..F12` bloqueados). Como ese usuario no tiene contraseña, `configurar-escritorio.sh` también apaga en cada inicio de sesión el bloqueo por inactividad, el apagado de pantalla y la suspensión con corriente, en Xfce (`xfconf-query`) y en Cinnamon (`dconf`) (auditoría 2026-12-25, S2). La PC del local usa Mint Xfce, que no lee `dconf`: ahí el mismo guion vacía `/commands/custom` y `/xfwm4/custom` del canal `xfce4-keyboard-shortcuts` con `override` en `true`. El autologin no fija la sesión (la pone cada edición de Mint) e `iniciar-caja.sh` vuelve a abrir `pos-caja` si se cierra; corta tras 5 cierres seguidos a menos de 5 s de abrir (M171). Si el servidor no responde en 30 s, muestra una ventana (`zenity`, o `xmessage`) con el motivo y «Probar de nuevo». El motivo lo deja `pos-server` en `/run/pos/no-arranca` (`RuntimeDirectory`, legible por todos, sin el detalle técnico) y lo borra al arrancar bien; así el usuario de caja no necesita leer el registro de todo el sistema (M173). El arranque automático de `/etc/xdg/autostart` corre para cualquiera que entre al escritorio: `iniciar-caja.sh` sale sin tocar nada si no es `$POS_USUARIO_CAJA`. `instalar.sh` reemplaza el binario con `mv`, así se puede reinstalar o cambiar el modo de ARCA con el servicio prendido.
2. **Protocolo de actualización con 2 FIFOs sin secretos (`pos-server actualizar-guardia`):** `scripts/actualizar.sh` crea un `DIR_FIFOS` aislado (`0700`, dueño `pos`) y coordina por texto plano (`AUTORIZADO`, `RESPALDAR`, `LISTO <archivo>`, `CONFIRMAR`, `REVERTIR`) con `actualizar-guardia` en TTY. Al inicio pide PIN del Dueño y frase una sola vez, audita `ACTUALIZACION_SISTEMA`, genera el backup `POS-BKP1`, cierra la base y retiene la frase únicamente en memoria durante `POS_ROLLBACK_TIMEOUT_SEG` (60 s). Si N+1 no responde `GET /salud` con la nueva versión dentro de esa ventana, detiene el servicio, regresa el enlace `current` a N y ordena `REVERTIR` para restaurar el backup y auditar `VOLVER_ATRAS` (`modo: "automatico"`). `scripts/volver-atras.sh` (`restaurar-backup --volver-atras`) vuelve a pedir PIN y frase y audita aparte. Confirmada la versión nueva, `actualizar.sh` copia sus guiones a `/opt/pos/scripts` (cada uno a un temporal y después `mv`, porque puede estar corriendo desde ahí); con rollback no los toca y `volver-atras.sh` deja los nuevos. No regenera `pos.service`: si su plantilla no es la que usó `instalar.sh`, avisa en cada actualización que hay que correr `instalar.sh` desde el paquete, con el servicio detenido (auditoría 2026-12-25, M180).
3. **Apertura sin migrar y limpieza WAL (`RNF-11`, `CP-33`):** `db.AbrirExistenteSinMigrar` abre `pos.db` verificando permisos y PRAGMAs sin ejecutar `Migrar`, evitando `ErrBaseMasNueva` al autorizar `--volver-atras`. Al instalar el backup restaurado (tanto en rollback como en una PC nueva sin `pos.db` previa), se limpian `-wal` y `-shm` residuales y se llama `sincronizarDir` sobre los directorios destino antes de borrar los `.rollback`. `restaurar-backup` toma el puerto de `POS_DIRECCION` antes de tocar nada y lo suelta al terminar: si está ocupado, el servidor sigue prendido y corta con «Primero apagá el sistema» (auditoría 2026-12-25, I38). Toda falla se dice en la terminal, la frase se puede escribir hasta 3 veces y, si no se pudo restaurar, `restaurar.sh` vuelve a prender el servicio que estaba prendido (I35).
4. **Empaquetado, `udev` y alcance de UPS/NUT:** `scripts/empaquetar-release.sh` genera `.tar.gz` + `.sha256` (aceptado por `actualizar.sh` desde ruta local o URL); se valida la versión (`^[A-Za-z0-9._+-]+$`) y el tarball (`--no-same-owner --no-same-permissions`, rechazando `..` y symlinks). La regla `udev` (`99-epson-pos.rules`) enlaza `SUBSYSTEM=="usbmisc", KERNEL=="lp*", ATTRS{idVendor}=="04b8"` a `/dev/epson-pos` (`lp`, `0660`) junto al chequeo anti-CUPS/pro-`usblp`. La configuración de UPS/NUT (§13.7) queda fuera de los scripts automáticos como verificación manual según el equipo instalado.

## Consecuencias
- No requiere migraciones SQL ni dependencias externas nuevas.
- Los scripts permiten parametrizar todas las rutas (`POS_*`) y tiempos (`POS_ROLLBACK_TIMEOUT_SEG`), habilitando pruebas automatizadas sin `root` ni `systemd`.
- Si el proceso muere abruptamente (`SIGKILL`) durante la ventana de 60 s, el backup previo y `.ultima-actualizacion` quedan en disco para completar el retorno con `scripts/volver-atras.sh`.
- Cambios en `CLAUDE.md`: ninguno.

## Cómo se revierte
1. Detener `pos.service`, apuntar el enlace `current` al binario anterior N y restaurar el backup previo con `pos-server restaurar-backup --volver-atras <archivo.posbkp>` (o `scripts/volver-atras.sh`).
2. Si se requiere revertir la configuración de sistema en Mint, deshabilitar `pos.service`, quitar `/etc/udev/rules.d/99-epson-pos.rules` y `/etc/lightdm/lightdm.conf.d/50-pos-autologin.conf`, y recargar `udev`/`systemd`.

## Enmienda del 2026-12-27: la frase se compara con la cargada antes de actualizar
Auditoría del 2026-12-26, B-009. Completa el punto 2 (la frase se sigue pidiendo una sola vez cuando es la correcta).

- Si ya hay una frase cargada (la de las copias de los Cierres Z, ADR 0063), `actualizar-guardia` compara la tipeada con esa antes de abrir los FIFO, parar el servicio o hacer la copia previa. Si no coincide dice «Esa no es la contraseña de las copias.» y la pide de nuevo; a la tercera corta con «No se actualizó nada.». Así la copia previa nunca queda cifrada con una frase que después no la abre.
- Sin frase cargada sigue como antes: se acepta lo tipeado. Si la guardada no se puede leer, además avisa que no pudo comprobarla.
- Cada frase rechazada queda en la auditoría como `PIN_RECHAZADO` con motivo `frase_incorrecta` y la acción `ACTUALIZACION_SISTEMA`, igual que en `dueno-pin restablecer` (ADR 0121; auditoría 2026-12-26, N-40). No suma intentos de PIN: antes se pide el PIN del Dueño, que sí tiene bloqueo.
- Queda sin decidir si, sin frase cargada, se pide dos veces (pregunta al Dueño).


## Enmienda del 2026-12-27: el paquete no es de confianza antes del PIN
Auditoría del 2026-12-26, B-021 y N-06 (decisión del Dueño D8, opción a). Cambia el punto 4: ya no vale «`.sha256` desde ruta local o URL».

- **Solo `https://`.** Una dirección `http://` (o de cualquier otro tipo) se rechaza sin bajar nada.
- **La suma de un paquete bajado se escribe a mano:** `--sha256 <los 64 caracteres>` (o un archivo `.sha256` de esta PC). Nunca se baja: quien puede cambiar el paquete en su lugar de descarga puede cambiar también la suma. Sin la suma no se baja el paquete.
- **Con un archivo local** (el pendrive) sigue alcanzando el `.sha256` que está al lado: ahí la suma solo dice que el archivo no se dañó. Quien toca el pendrive puede tocar los dos; por eso la línea siguiente.
- **Antes del PIN se muestra qué se va a instalar:** la versión y la suma del paquete. `empaquetar-release.sh` muestra la misma suma al armarlo, para poder compararlas.
- **No se ejecuta nada del paquete antes del PIN.** La versión se lee solo del archivo `VERSION`; un paquete sin ese archivo no se instala (antes se corría `pos-server version` del paquete, como root).
- **No se toca ninguna versión instalada antes del PIN.** El paquete se descomprime en una carpeta temporal y se copia a `releases/<versión>` recién con el PIN aceptado (antes se borraba y se reemplazaba la carpeta del mismo nombre antes de pedirlo).
- **Tampoco por una redirección:** la descarga no sigue una redirección que salga de `https://`. Una suma mal escrita (que no sea de 64 caracteres ni un archivo) corta antes de bajar.
- **El paquete se lee una sola vez:** un archivo local se copia a la carpeta temporal y la suma, la revisión y la instalación salen de esa copia (un pendrive puede entregar otra cosa en la segunda lectura).
- **Los guiones no ejecutan programas de la carpeta en la que se corren:** sus llamadas a Python van con `-I` (un `json.py` al lado del paquete se ejecutaba como root).
- **Se usa el `actualizar.sh` instalado** (`/opt/pos/scripts/`), nunca el que viene dentro de un paquete sin comprobar: ese guion es el que hace las comprobaciones.
- Sigue sin haber firma: la suma comparada a mano protege solo si el Dueño la compara. El esquema de firma está propuesto en el ADR 0138 y espera su decisión.

## Enmienda 2026-12-27: sin frase cargada se pide dos veces (B-009, decisión del Dueño)

Cambia el punto 2. Si no hay una frase cargada contra la cual comparar (o la guardada no se puede leer), `actualizar-guardia` la pide **dos veces** y las dos tienen que coincidir, hasta 3 intentos; si no coinciden no se actualiza nada ni se para la caja. Con una sola lectura, una letra de más dejaba la copia previa cifrada con una frase que después no abre. Con frase cargada no cambia: se escribe una vez y se compara con la cargada.

## Enmienda del 2026-12-27: la firma existe (ADR 0138)
Corrige la enmienda «El paquete no es de confianza antes del PIN», que decía «Sigue sin haber firma». Desde el ADR 0138 (aceptado el mismo día, opción A) hay firma Ed25519: `pos-server firma-clave nueva`, `firmar-paquete` y `verificar-paquete`. `actualizar.sh` e `instalar.sh --paquete` verifican la firma antes de descomprimir nada. La suma sigue comprobándose.
La pregunta «Queda sin decidir si, sin frase cargada, se pide dos veces» queda resuelta por la enmienda B-009 de abajo.
