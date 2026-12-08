# Revisión — T-PC1-26 Instalación y actualización

## Ronda 1
- `revisor-alcance`: **APROBADO** (sin hallazgos; documento maestro intacto, 1:1 con `02-plan.md`, `trazabilidad.py` 2/2).
- `revisor-seguridad`: **CAMBIOS REQUERIDOS**
  - **[BLOQUEANTE]** `scripts/actualizar.sh:63-68,161-162`: `DIR_FIFOS` anidado en `DIR_TRABAJO` (`0700` de `root`) impide acceso de `pos` (`EACCES`). Crear `DIR_FIFOS` con su propio `mktemp -d` + `chmod 0700` + `chown $POS_USUARIO_SERVICIO:$POS_USUARIO_SERVICIO` y limpiarlo en `cleanup`.
  - **[BLOQUEANTE]** `scripts/instalar.sh:137` y `scripts/mint/configurar-escritorio.sh`: `dconf load` corría como `root` y no como `$POS_USUARIO_CAJA`. Correr con `runuser -u "$POS_USUARIO_CAJA"` y también invocarlo desde `iniciar-caja.sh`.
  - **[IMPORTANTE]** `scripts/instalar.sh:90` y `scripts/actualizar.sh:159`: `chown -R pos` sobre `/opt/pos` permite escalada desde `pos` a `root`/`caja`, y no cubre rutas `POS_DIR_*` separadas. Dejar `/opt/pos` en `root:root` (`0755`) y hacer `chown -R` sobre `POS_DIR_DATOS`, `POS_DIR_CONFIG`, `POS_DIR_SECRETOS`, `POS_DIR_BACKUPS`.
  - **[IMPORTANTE]** `scripts/actualizar.sh:119,137-157` y `scripts/empaquetar-release.sh:50`: validar `VERSION`/`NUEVA_VERSION` (`^[A-Za-z0-9._+-]+$`, sin `.`/`..`/`/`) y extraer tarball con `--no-same-owner --no-same-permissions` rechazando entradas con `..` o symlinks.
  - **[MENOR]** `backend/cmd/server/actualizacion.go:76-81`: copia inmutable en `string` de `fraseSec` hasta fin del proceso (aceptado: el proceso sale al confirmar/revertir).
- `revisor-datos`: **CAMBIOS REQUERIDOS**
  - **[IMPORTANTE]** `scripts/actualizar.sh:176,202`, `scripts/volver-atras.sh:57`, `scripts/restaurar.sh:48`: `pos_servicio stop || true` ignora fallo al detener servicio activo antes de tocar `pos.db`. Usar `if pos_servicio is-active --quiet ...; then pos_servicio stop ...; fi` (sin `|| true`).
  - **[MENOR]** `backend/cmd/server/restaurarbackup.go`: sincronizar `cfg.DirDatos` antes de borrar `.rollback`.

## Correcciones aplicadas (Ronda 1 → F3) y Ronda 2
- `scripts/actualizar.sh`: `DIR_FIFOS` aislado en su propio `mktemp -d` (`0700`, `chown pos`).
- `scripts/instalar.sh`, `configurar-escritorio.sh`, `iniciar-caja.sh`: `dconf` ejecutado como `$POS_USUARIO_CAJA` y reforzado al abrir sesión gráfica.
- `scripts/instalar.sh`, `actualizar.sh`, `restaurar.sh`: `/opt/pos` queda `root:root` (`0755`/`0644`); `chown -R pos` solo sobre `POS_DIR_DATOS/CONFIG/SECRETOS/BACKUPS`.
- `scripts/mint/comun.sh`: `pos_validar_version`, `pos_verificar_tarball` (`--no-same-owner --no-same-permissions`) y `pos_detener_servicio_si_activo` (sin `|| true`).
- `backend/cmd/server/restaurarbackup.go`: `sincronizarDir` antes de borrar `.rollback`.
- **Ronda 2:** `revisor-seguridad` **APROBADO**, `revisor-datos` **APROBADO**. Sin bloqueantes ni importantes pendientes.
