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
1. **Separación de usuarios y permisos:** el servicio `systemd` corre como `pos` (grupos `lp` y `dialout`), dueño exclusivo de `$POS_DIR_DATOS`, `$POS_DIR_CONFIG`, `$POS_DIR_SECRETOS` (`0700`) y `$POS_DIR_BACKUPS`. `/opt/pos` y cada release quedan en `root:root` (`0755`/`0644`). La interfaz Tauri (o plan B `kiosco.sh`) corre bajo el usuario gráfico `$POS_USUARIO_CAJA` con LightDM autologin y `dconf` de Cinnamon aplicado como ese usuario (`Alt+F4`, `Alt+Tab`, `Super`, `Ctrl+Alt+*`, `F1..F12` bloqueados). Como ese usuario no tiene contraseña, `configurar-escritorio.sh` también apaga en cada inicio de sesión el bloqueo por inactividad, el apagado de pantalla y la suspensión con corriente, en Xfce (`xfconf-query`) y en Cinnamon (`dconf`) (auditoría 2026-12-25, S2). La PC del local usa Mint Xfce, que no lee `dconf`: ahí el mismo guion vacía `/commands/custom` y `/xfwm4/custom` del canal `xfce4-keyboard-shortcuts` con `override` en `true`. El autologin no fija la sesión (la pone cada edición de Mint) e `iniciar-caja.sh` vuelve a abrir `pos-caja` si se cierra; corta tras 5 cierres seguidos a menos de 5 s de abrir (M171). Si el servidor no responde en 30 s, muestra una ventana (`zenity`, o `xmessage`) con el último «no arranca» del registro y «Probar de nuevo»; para leerlo, el usuario de caja está en el grupo `systemd-journal`, que solo da lectura del registro, donde nunca hay secretos (M173).
2. **Protocolo de actualización con 2 FIFOs sin secretos (`pos-server actualizar-guardia`):** `scripts/actualizar.sh` crea un `DIR_FIFOS` aislado (`0700`, dueño `pos`) y coordina por texto plano (`AUTORIZADO`, `RESPALDAR`, `LISTO <archivo>`, `CONFIRMAR`, `REVERTIR`) con `actualizar-guardia` en TTY. Al inicio pide PIN del Dueño y frase una sola vez, audita `ACTUALIZACION_SISTEMA`, genera el backup `POS-BKP1`, cierra la base y retiene la frase únicamente en memoria durante `POS_ROLLBACK_TIMEOUT_SEG` (60 s). Si N+1 no responde `GET /salud` con la nueva versión dentro de esa ventana, detiene el servicio, regresa el enlace `current` a N y ordena `REVERTIR` para restaurar el backup y auditar `VOLVER_ATRAS` (`modo: "automatico"`). `scripts/volver-atras.sh` (`restaurar-backup --volver-atras`) vuelve a pedir PIN y frase y audita aparte.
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
