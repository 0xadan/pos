---
paths:
  - "scripts/*.sh"
  - "scripts/{mint,interfaz,persona}/**"
  - "backend/internal/backups/**"
  - "backend/internal/shared/{firma,diagnostico,config,configuracion,flags}/**"
  - "config/features.json"
  - "backend/cmd/server/**"
  - "frontend/src-tauri/**"
  - "docs/runbooks/**"
---
# Instalación, copias y actualizaciones

Se carga sola al leer o editar un archivo de este tema: guiones de instalación, copias, actualizaciones y diagnóstico. Índice de reglas: `docs/sistema/README.md`.

## Actualizaciones y copias

- **Actualizaciones firmadas** (ADR 0138): Ed25519 con `pos-server firma-clave nueva`, `firmar-paquete` y `verificar-paquete`. La clave privada va cifrada fuera del repo (`~/.config/pos/firma-actualizaciones.clave` o `POS_FIRMA_CLAVE`); la pública, en `/etc/pos/firma-actualizaciones.pub`. Con clave pública instalada, `actualizar.sh` e `instalar.sh --paquete` no instalan un paquete sin firma válida ni uno armado antes que la versión de hoy (fecha `ARMADO`). Runbook: `docs/runbooks/actualizaciones-firmadas.md`.
- **Copias locales** (D13): comprimen con `gzip.BestSpeed` y se conservan las últimas 30 (`CopiasLocalesAConservar`). Nunca se borran la previa a una actualización ni las que no subieron a Drive.

## Google Drive

- Backup a Google Drive (RF-25, RN-07, ADR 0051): `net/http` sin SDK; device flow con scope `drive.file` y cliente OAuth tipo «TVs and Limited Input devices», contra `https://oauth2.googleapis.com` (`/device/code`, `/token`, `/revoke`) y `https://www.googleapis.com` (API v3 y subida resumable en trozos de 8 MiB). Secretos (`client_id`, `client_secret`, `refresh_token`) cifrados con AES-256-GCM y AAD `drive.client_id`, `drive.client_secret` y `drive.refresh_token`. Variable `POS_DRIVE`: `google` (por defecto) o `falso`; cualquier otro valor corta el arranque.

## Configuración

- Configuración: valores por defecto en `config/` del repositorio; en producción, la vigente está en `/var/lib/pos/config/`.

## Diagnóstico de la PC

- Diagnóstico de la PC (ADR 0070): `sudo -u pos pos-server diagnostico [imprimir]` revisa impresora, udev, grupos, CUPS, carpetas, reloj, disco, RAM, búsqueda, último backup, UPS y modo de ARCA con 14 renglones (el 14 es «Celulares», ADR 0142) ✅ OK / ❌ FALLA / ⚠ AVISO; mide con una carga sintética temporal en `POS_DIR_DATOS/.diagnostico-*` (se borra); no toca nada existente ni abre la base del local; sale 0 sin ❌, 1 con ❌ y 2 si el uso o la configuración son inválidos. La pantalla (Configuración › Diagnóstico) muestra e imprime los chequeos de solo lectura y el estado que el servidor ya conoce, sin salidas de red nuevas ni pulso de cajón (ADR 0092).
- Celulares (ADR 0142): `scripts/mint/configurar-celulares.sh` se corre a mano con sudo (no lo llama `instalar.sh`), pide confirmar antes de tocar nada y escribe las variables en `/etc/systemd/system/pos.service.d/celulares.conf`. Runbook: `docs/runbooks/celulares-tailscale.md`.

## Entorno de ARCA

El instalador nunca elige `produccion` solo y el arranque compara `POS_ARCA` con la base: el detalle está en `arca.md`, «Conexión con ARCA».

## Llaves de `features.json`

Cada llave la gobierna la regla de su tema: `controlar_lotes` en `cobros.md`; `balanza_ean` en `impresion.md`; `lector_umbral_ms` en `pantalla.md`; `fuentes_codigos`, `ia_module_enabled` y `asistente_enabled` en `consultas-externas.md`.
