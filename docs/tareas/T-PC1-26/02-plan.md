# Plan — T-PC1-26 Instalación y actualización

Estado: **aprobado** | listo para F3

## Resumen (lo que ve el Dueño)
Scripts operativos en Linux Mint para instalar el POS en `/opt/pos` y `/var/lib/pos` (usuario `pos`, `udev` `/dev/epson-pos` sin CUPS, `systemd`, Tauri en kiosco sin atajos de Cinnamon, NTP y primer arranque con PIN, datos de comercio y backup inicial) y comandos `actualizar`, `volver-atras` y `restaurar` con paquete `.tar.gz` + `.sha256`, PIN del Dueño, auditoría RN-21 y rollback automático a los 60 s ante fallo de N+1 sin pérdida de datos (RF-74, CP-33, RNF-11).

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/shared/db/base.go` | modif. | `AbrirExistenteSinMigrar`: abre base existente verificando permisos/PRAGMAs sin correr `Migrar` |
| `backend/cmd/server/main.go` | modif. | Despacho CLI de `version`, `crear-backup`, `actualizar-guardia` y flag `--volver-atras` |
| `backend/cmd/server/inicio.go` | modif. | Registrar acciones RN-21 `ACTUALIZACION_SISTEMA`, `VOLVER_ATRAS`, `BACKUP_CREADO` |
| `backend/cmd/server/restaurarbackup.go` | modif. | Validar PIN sin `ErrBaseMasNueva`, soportar PC nueva (`RNF-11`), limpiar `-wal`/`-shm`, `--volver-atras` |
| `backend/cmd/server/crearbackup.go` | nuevo | `pos-server crear-backup`: PIN + frase x2 sin eco, crea `POS-BKP1` y audita |
| `backend/cmd/server/actualizacion.go` | nuevo | `pos-server actualizar-guardia`: FIFOs sin secretos, retiene frase en RAM y revierte en 60 s |
| `backend/cmd/server/actualizacion_test.go` | nuevo | Pruebas Go de `CP-33`, `RF-74`, `RNF-11`, `RN-21`, `-wal`/`-shm`, logs sin secretos |
| `scripts/instalar.sh` | nuevo | Instalación idempotente: usuarios, carpetas `0700`, `config/`, `udev`, CUPS, `systemd`, NTP, Tauri/dconf |
| `scripts/primer-arranque.sh` | nuevo | §13.4: `dueno-pin`, carga/confirmación de `comercio.json`, `crear-backup` inicial y arranque |
| `scripts/actualizar.sh` | nuevo | Descarga/verifica `.tar.gz`+`.sha256`, extrae en `releases/`, orquesta guardia 60 s y rollback |
| `scripts/volver-atras.sh` | nuevo | Vuelta atrás manual con PIN + frase, auditoría `VOLVER_ATRAS` y retorno de `current` a N |
| `scripts/restaurar.sh` | nuevo | Envoltorio operativo de `restaurar-backup` para recuperación en PC nueva (`RNF-11`) |
| `scripts/empaquetar-release.sh` | nuevo | Genera `dist/pos-<version>.tar.gz` y `.sha256` con binario, `VERSION`, `config/` y `scripts/` |
| `scripts/mint/comun.sh` | nuevo | Helpers compartidos: rutas `POS_*`, SHA-256, `runuser`, control de servicio y espera `/salud` |
| `scripts/mint/pos.service` | nuevo | Unidad `systemd` (`User=pos`, `lp`, `dialout`, `127.0.0.1:7070`, `Restart=always`) |
| `scripts/mint/99-epson-pos.rules` | nuevo | Regla `udev` `SUBSYSTEM=="usbmisc", KERNEL=="lp*", ATTRS{idVendor}=="04b8"` → `epson-pos` (`lp`, `0660`) |
| `scripts/mint/50-pos-autologin.conf` | nuevo | Plantilla LightDM autologin para `$POS_USUARIO_CAJA` (separado de `pos`) |
| `scripts/mint/pos-caja.desktop` | nuevo | Autostart gráfico que lanza `scripts/mint/iniciar-caja.sh` |
| `scripts/mint/iniciar-caja.sh` | nuevo | Espera `GET /salud` (hasta 30 s) y abre `pos-caja` (o `kiosco.sh` si `POS_INTERFAZ=kiosco`) |
| `scripts/mint/configurar-escritorio.sh` | nuevo | Bloquea atajos Cinnamon (`Alt+F4`, `Alt+Tab`, `Super`, `Ctrl+Alt+*`, `F1..F12`) y teclado táctil vía `dconf` |
| `scripts/mint/verificar-cups.sh` | nuevo | Verifica ausencia de colas CUPS sobre USB/Epson, `usblp` activo y sin `blacklist usblp` |
| `scripts/mint/instalacion_test.sh` | nuevo | Pruebas bash sin root ni systemd: stubs + PTY real (`CP-33`, `RF-74`, `RNF-11`, `RNF-05`, `RNF-15`, `RNF-16`) |
| `Makefile` | modif. | Agregar `paquete-release` y sumar `bash scripts/mint/instalacion_test.sh` a `make test` |

## Diseño
- **Módulos:** `cmd/server` (subcomandos CLI, reutiliza `shared/usuarios`, `shared/auditoria`, `shared/cifrado`, `backups`) + `shared/db` (`AbrirExistenteSinMigrar`) + `scripts/` y `scripts/mint/`.
- **Puertos/adaptadores:** Sin puertos nuevos en dominio; en terminal reutiliza `LectorPIN` (`lectorFalso` en Go, `x/term` en real). En scripts, comandos del SO (`systemctl`, `udevadm`, `timedatectl`, `lpstat`, `dconf`, `runuser`) son sustituibles por `PATH` / variables `POS_*`.
- **Subcomandos CLI nuevos:** `version`; `crear-backup`; `restaurar-backup [--volver-atras] <archivo>`; `actualizar-guardia --estado <fifo> --orden <fifo> --nueva-version <ver>`.
- **Datos / Estados / Outbox / API / Frontend:** Migraciones: **ninguna**. Estados (7.4): no aplica. Outbox: no aplica. API HTTP/WS y Frontend: sin cambios (operación de host PC; pantalla web `#/configuracion` fuera de alcance).
- **Flujo `actualizar` y rollback 60 s (`RF-74`, `CP-33`, Hueco 1):**
  1. `actualizar.sh` valida `.tar.gz` + `.sha256` (local o URL) y extrae a `$POS_DIR_RELEASES/<ver>` conservando `N`.
  2. Lanza controlador de servicio en segundo plano y `pos-server actualizar-guardia` en primer plano sobre TTY (como `pos`): pide PIN + frase, valida PIN (`PIN_RECHAZADO` si falla) y avisa `AUTORIZADO`.
  3. Controlador detiene `pos.service` → envía `RESPALDAR` → `actualizar-guardia` audita `ACTUALIZACION_SISTEMA`, crea `POS-BKP1`, cierra DB, envía `LISTO <backup>` y retiene `frase` solo en RAM Go.
  4. Controlador guarda metadata no sensible (`.ultima-actualizacion`), apunta `current → N+1`, arranca `pos.service` y sondea `GET /salud` (`estado == "ok"` y `version == <ver>`) hasta `POS_ROLLBACK_TIMEOUT_SEG` (60 s).
  5. Si OK → `CONFIRMAR` (limpia frase en RAM y sale 0). Si falla → detiene servicio, vuelve `current → N`, envía `REVERTIR` → `actualizar-guardia` (binario N) restaura `POS-BKP1`, limpia `-wal`/`-shm`, reabre con `inicializar`, audita `VOLVER_ATRAS` (`modo: "automatico"`) y limpia frase → controlador arranca `N`, verifica `/salud` y falla explicando rollback sin pérdida de datos.
- **Pruebas sin root ni rutas reales:** Toda ruta (`POS_DIR_DATOS`, `POS_DIR_CONFIG`, `POS_DIR_SECRETOS`, `POS_DIR_BACKUPS`, `POS_DIR_OPT`, `POS_DIR_RELEASES`, `POS_LINK_ACTUAL`, `POS_DIR_SISTEMA`, `POS_DIRECCION`) es parametrizable; `instalacion_test.sh` usa `mktemp -d`, stubs en `PATH` (con `systemctl` falso que levanta/para el binario real `pos-server`) y `python3` PTY.

## Tandas sugeridas (para `qa-pruebas`)
1. **Tanda 1 (Go — `shared/db` + `cmd/server`):** `AbrirExistenteSinMigrar`, `crear-backup`, `restaurar-backup` (`ErrBaseMasNueva`, PC nueva `RNF-11`, limpieza `-wal`/`-shm`, `--volver-atras`), `actualizar-guardia` (éxito, `CP-33` con migración fallida en N+1 y vuelta a N sin pérdida de ventas, rechazo sin TTY, PIN/frase ausentes de logs y auditoría).
2. **Tanda 2 (Scripts — `scripts/` + `scripts/mint/`):** `instalacion_test.sh` con binarios reales `N`/`N+1` en `$TMP`, stubs y PTY: `instalar.sh` (permisos `0700`, `config/` no pisada, `udev` `04b8`, anti-CUPS/`usblp`, `systemd`, NTP/TZ, autologin y `dconf`), `primer-arranque.sh`, `empaquetar-release.sh` (checksum OK/roto), `actualizar.sh` (OK y rollback automático), `volver-atras.sh` manual y `restaurar.sh`.

## Plan de pruebas

### Tanda 1 — Go
| Prueba | Archivo | IDs | Tipo | Qué comprueba |
| :--- | :--- | :--- | :--- | :--- |
| `TestAbrirExistenteSinMigrar` | `backend/internal/shared/db/base_test.go` | `RF-74`, `CP-33`, `RNF-04` | Integración Go | Abre DB con versión superior (`ErrBaseMasNueva`), valida permisos `0600` y falla si falta archivo. |
| `TestCrearBackupCLI` | `backend/cmd/server/actualizacion_test.go` | `RF-74`, `RN-21`, `RNF-04` | Integración Go | `crear-backup`: PIN + frase x2, rechaza PIN erróneo (`PIN_RECHAZADO`), crea `POS-BKP1` y audita `BACKUP_CREADO`. |
| `TestRestaurarBackup_VolverAtrasYPCNueva` | `backend/cmd/server/actualizacion_test.go` | `RF-74`, `CP-33`, `RNF-11`, `RN-21`, `RNF-04` | Integración Go | Restaura en PC nueva (`RNF-11`) y con `--volver-atras` sobre DB con `ErrBaseMasNueva` limpiando `-wal`/`-shm` y auditando `VOLVER_ATRAS`. |
| `TestActualizarGuardia_ExitoYRechazos` | `backend/cmd/server/actualizacion_test.go` | `RF-74`, `RN-21`, `RNF-04` | Integración Go | Protocolo FIFO `AUTORIZADO→RESPALDAR→LISTO→CONFIRMAR` audita `ACTUALIZACION_SISTEMA`; rechaza sin TTY/PIN/frase; logs sin secretos. |
| `TestActualizarGuardia_RollbackMigracionFallida_CP33` | `backend/cmd/server/actualizacion_test.go` | `RF-74`, `CP-33`, `RN-21`, `RNF-04` | Integración Go | Ventas en N; N+1 falla al migrar SQL (y variante `ErrBaseMasNueva`), `REVERTIR` restaura `POS-BKP1`, limpia `-wal`/`-shm`, audita `VOLVER_ATRAS` (`automatico`) y conserva ventas. |

### Tanda 2 — Scripts
| Prueba / caso | Archivo | IDs | Tipo | Qué comprueba |
| :--- | :--- | :--- | :--- | :--- |
| `test_instalar_idempotente_sistema` | `scripts/mint/instalacion_test.sh` | `RNF-04`, `RNF-05`, `RNF-15`, `RNF-16`, `CP-46` | Bash + stubs (`PATH`) | En `$TMP`: usuarios, `0700`, `config/` preservada, `udev` `04b8`, anti-CUPS/`usblp`, `systemd` `127.0.0.1:7070`, `timedatectl` NTP+BA, LightDM y `dconf`. |
| `test_primer_arranque_y_empaquetado` | `scripts/mint/instalacion_test.sh` | `RF-26`, `RNF-04`, `RF-74` | Bash + stubs + PTY | `primer-arranque.sh` fija PIN, confirma `comercio.json`, crea `POS-BKP1` y verifica `/salud`; `empaquetar-release.sh` arma `.tar.gz`+`.sha256` y rechaza checksum alterado. |
| `test_actualizar_y_rollback_cp33` | `scripts/mint/instalacion_test.sh` | `RF-74`, `CP-33`, `RN-21`, `RNF-04` | Bash + binario real + PTY | `pos-server` N en `$TMP` con ventas: caso OK a N+1 y caso `CP-33` con binario N+1 cuya migración SQL falla → timeout (`POS_ROLLBACK_TIMEOUT_SEG=1`) revierte `current→N`, restaura `POS-BKP1` y conserva ventas. |
| `test_volver_atras_y_restaurar_pc_nueva` | `scripts/mint/instalacion_test.sh` | `RF-74`, `RNF-11`, `RN-21` | Bash + binario real + PTY | `volver-atras.sh` manual regresa `current→N` con PIN+frase; `restaurar.sh` en directorio vacío recupera DB, secretos y `config/` desde `POS-BKP1`. |

- **Aislamiento y cobertura:** todo en `t.TempDir()` / `mktemp -d` con rutas `POS_*` parametrizables (sin `root`, impresora ni `/var/lib/pos`), sin espera real de 60 s (`POS_ROLLBACK_TIMEOUT_SEG=1`), y citas `RF-74` y `CP-33` en `*_test.go` para `trazabilidad.py --tarea T-PC1-26 --estricto`.

## Verificación
- Comandos: `make test` (incluye `go test ./...` y `scripts/mint/instalacion_test.sh`), `make lint`, `python3 scripts/agentes/guardarrailes.py --base <commit-base>`, `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-26 --estricto`.
- `[Persona]` (diferido para el local físico / T-PC1-28): instalar en PC Mint real, probar `pos-server prueba-impresora` en `/dev/epson-pos` sin CUPS, medir Tauri (`CP-46`/RAM), y verificar UPS/NUT (§13.7) según modelo físico.

## Decisiones
- **ADR nuevo:** `docs/decisiones/0027-instalacion-actualizacion-rollback.md` (separación `pos`/`$POS_USUARIO_CAJA`, protocolo FIFO sin secretos para frase en RAM 60 s, `AbrirExistenteSinMigrar` + limpieza `-wal`/`-shm`, paquete `.tar.gz`+`.sha256`, `udev` `04b8` y exclusión automática de NUT).
- **Propuestas al documento maestro:** ninguna obligatoria (opcional: aclarar en §13.7 que la config de NUT/UPS es manual por hardware).
- **Dependencias nuevas:** ninguna.

## Revisores previstos
revisor-alcance, verificador, revisor-seguridad, revisor-datos

## Fuera de alcance
- Subida/descarga de backups a Google Drive (T-PC4-03).
- Regla/uso de balanza serie `/dev/balanza-pos` (T-PC4-01) y Tailscale/HTTPS (AND-1).
- Pantalla web de backups/actualización en `#/configuracion` (§11).
- Configuración automatizada de UPS/NUT (§13.7, Hueco 3).

## Riesgos
- **Cierre abrupto durante actualización (`SIGKILL`):** si muere `actualizar.sh` o `actualizar-guardia` en ventana 60 s, `.ultima-actualizacion` y el backup `POS-BKP1` ya quedaron creados para ejecutar `volver-atras.sh` manualmente.
- **Tauri en Mint sin Rust en runtime:** `instalar.sh` instala `.deb` provisto (o deja plan B `POS_INTERFAZ=kiosco`) sin exigir compilador Rust en la PC del local.
- **Pruebas sin systemd/Cinnamon reales:** los scripts cubren lógica, permisos y archivos generados vía stubs; la validación física final en Mint queda marcada `[Persona]`.
