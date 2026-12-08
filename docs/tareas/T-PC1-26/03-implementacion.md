# Implementación — T-PC1-26 Instalación y actualización

## Tanda 1 — Go (`shared/db` + `cmd/server`)
- **Rojo (`qa-pruebas`):** `TestAbrirExistenteSinMigrar` (`base_test.go`) y `actualizacion_test.go` (4 tests: `RF-74`, `CP-33`, `RN-21`, `RNF-04`, `RNF-11`).
- **Verde (`dev-backend`):** `AbrirExistenteSinMigrar`, subcomandos `version`, `crear-backup`, `actualizar-guardia` (FIFOs sin secretos + frase solo en RAM), `restaurar-backup` (`--volver-atras`, PC nueva `RNF-11`, limpieza `-wal`/`-shm`) y acciones RN-21 en `inicio.go`. Ajuste menor de 2 fixtures en `actualizacion_test.go`. `go test ./...`, `go vet ./...`, `staticcheck ./...` en verde.

## Tanda 2 — Scripts (`scripts/` + `scripts/mint/` + `Makefile`)
- **Rojo (`qa-pruebas`):** `scripts/mint/instalacion_test.sh` (4 bloques: `test_instalar_idempotente_sistema`, `test_primer_arranque_y_empaquetado`, `test_actualizar_y_rollback_cp33`, `test_volver_atras_y_restaurar_pc_nueva`). Compila binarios reales `0.1.0` y `0.2.0`, y falla en los 4 bloques por `falta script: scripts/instalar.sh` (exit 1).
- **Verde (`dev-backend`):** creados `scripts/mint/{comun.sh,pos.service,99-epson-pos.rules,50-pos-autologin.conf,pos-caja.desktop,iniciar-caja.sh,configurar-escritorio.sh,verificar-cups.sh}` y `scripts/{instalar.sh,primer-arranque.sh,empaquetar-release.sh,actualizar.sh,volver-atras.sh,restaurar.sh}`, más targets `paquete-release` y `instalacion_test.sh` en `Makefile`.
- **Desvío menor:** agregado helper `pos_servicio` en `scripts/mint/comun.sh` (ejecuta `systemctl start|restart` con `trap '' HUP`) para que, bajo el PTY de pruebas sin daemon `systemd` real, el proceso en segundo plano `pos-server` no reciba `SIGHUP` al cerrarse el PTY del script llamador.
- **Verificación tanda 2:** `bash -n scripts/*.sh scripts/mint/*.sh`, `bash scripts/mint/instalacion_test.sh` (4/4 bloques ok), `make test` y `make lint` en verde.

## Ronda 1 (F4 — corrección de hallazgos de `04-revision.md`)
- `scripts/actualizar.sh`: `DIR_FIFOS` con `mktemp -d` separado (`0700`, dueño `$POS_USUARIO_SERVICIO`) y limpieza en `cleanup`; validación de tarball (`pos_verificar_tarball`) previa y extracción con `--no-same-owner --no-same-permissions`; validación de `NUEVA_VERSION` con `pos_validar_version`; `$RELEASE_NUEVA` con dueño `root:root` y permisos `0755`/`0644`.
- `scripts/instalar.sh`, `scripts/mint/configurar-escritorio.sh`, `scripts/mint/iniciar-caja.sh`: `configurar-escritorio.sh` corrido como `$POS_USUARIO_CAJA` vía `runuser -u "$POS_USUARIO_CAJA"` (con limpieza de `DBUS_SESSION_BUS_ADDRESS`/`XDG_RUNTIME_DIR` y fallback claro) y también invocado desde `iniciar-caja.sh` tolerando ausencia de `dconf`; `$POS_DIR_OPT` con dueño `root:root` (`0755`/`0644`) y `chown -R` de `$POS_USUARIO_SERVICIO` acotado a `$POS_DIR_DATOS`, `$POS_DIR_CONFIG`, `$POS_DIR_SECRETOS` y `$POS_DIR_BACKUPS`.
- `scripts/empaquetar-release.sh` y `scripts/mint/comun.sh`: `pos_validar_version` (`^[A-Za-z0-9._+-]+$`, sin `.`/`..`/`/`); `pos_servicio` pasa todos los argumentos a `systemctl` (corrige `is-active --quiet "$POS_SERVICIO"`); agregado `pos_detener_servicio_si_activo` sin `|| true` y aplicado en `actualizar.sh`, `volver-atras.sh` y `restaurar.sh`.
- `backend/cmd/server/restaurarbackup.go`: `sincronizarDir` (`os.Open` + `Sync`) sobre `cfg.DirDatos` (y padres distintos de `DirConfig`/`DirSecretos`) antes de borrar `.rollback`.
