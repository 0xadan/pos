# Cierre — T-PC1-26 Instalación y actualización

## Qué se hizo
- **Backend (`shared/db`, `cmd/server`):** `AbrirExistenteSinMigrar` para evitar `ErrBaseMasNueva` en vuelta atrás; subcomandos `version`, `crear-backup`, `actualizar-guardia` (2 FIFOs sin secretos, frase solo en RAM durante 60 s, auditoría `ACTUALIZACION_SISTEMA` / `BACKUP_CREADO`) y `restaurar-backup --volver-atras` con soporte PC nueva (`RNF-11`), limpieza `-wal`/`-shm` y `sincronizarDir`.
- **Scripts Mint y operación (`scripts/`, `scripts/mint/`, `Makefile`):** `instalar.sh` (usuario `pos`, `/opt/pos` `root:root`, carpetas `0700`, `udev` `04b8` `/dev/epson-pos`, anti-CUPS/`usblp`, `systemd` `127.0.0.1:7070`, NTP/BA, LightDM + `dconf` como `$POS_USUARIO_CAJA`), `primer-arranque.sh`, `empaquetar-release.sh` (`.tar.gz`+`.sha256` y `make paquete-release`), `actualizar.sh`, `volver-atras.sh`, `restaurar.sh` y suite `instalacion_test.sh` (stubs + PTY + binarios reales N/N+1).
- **Verificación:** `make test` (55 paq. Go, 44/1454 Vitest, 9/9 `medir-ram`, 4/4 `instalacion_test.sh`), `make lint`, `guardarrailes.py` (0 errores) y `trazabilidad.py` (2/2 `RF-74`, `CP-33`) en verde.
- **Documentación:** entrada en `CHANGELOG.md` ("Sin publicar"), ADR `docs/decisiones/0027-instalacion-actualizacion-rollback.md` e índice en `docs/decisiones/README.md` (`0026` y `0027`). `docs/analisis-funcional.md` y `CLAUDE.md` sin cambios.

## Qué quedó fuera
- Subida/descarga de backups a Google Drive (`T-PC4-03`), balanza serie `/dev/balanza-pos` (`T-PC4-01`), Tailscale/HTTPS (`AND-1`).
- Pantalla web de backups/actualización en `#/configuracion` (§11).
- Configuración automatizada de UPS/NUT (§13.7), dejada como paso manual según hardware.

## Entrada de CHANGELOG
```markdown
- T-PC1-26: ya podés instalar el POS en la PC con Linux Mint, hacer el primer arranque guiado y actualizar a versiones nuevas con vuelta atrás automática.
  - (Detalle completo de instalación, primer arranque, actualización, rollback y recuperación en `CHANGELOG.md`.)
```

## Mensaje de commit propuesto
```text
T-PC1-26: instala el POS en Mint y actualiza con rollback automático
```

## Pasos [Persona]
Diferidos para la validación en el local físico (`T-PC1-28`):
1. Generar paquete (`make build && make paquete-release`) e instalar `.deb` de Tauri y `sudo scripts/instalar.sh` + `sudo scripts/primer-arranque.sh` en la PC Mint real.
2. Verificar `/dev/epson-pos` sin CUPS con `pos-server prueba-impresora`, atajos de Cinnamon bloqueados (`CP-46`) y consumo de RAM de Tauri.
3. Validar en vivo `CP-33` (actualización con fallo en N+1 y retorno automático en 60 s), `scripts/volver-atras.sh`, `scripts/restaurar.sh` (`RNF-11`) y configuración manual de UPS/NUT según el modelo conectado.

## Aprobación
- Dueño aprobó: pendiente
