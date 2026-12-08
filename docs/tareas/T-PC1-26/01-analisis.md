# Análisis — T-PC1-26 Instalación y actualización

## Tarea (del plan)
> Scripts en `scripts/`: usuario `pos`, `udev`, `systemd`, Tauri según ADR 0001, NTP y zona horaria, verificación de que CUPS no tome la impresora, primer arranque (§13); comando de actualización con backup previo y vuelta atrás que restaura ese backup (RF-74).
> *Acepta:* CP-33, incluida una versión N+1 con migración que falla al arrancar y vuelve a N sin pérdida de datos.

Marcas: ninguna en el plan (instalación real en la PC del local depende de entorno Linux Mint).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-74 | Comando de actualización que conserva N, hace backup previo y permite volver atrás restaurándolo | Total (scripts + subcomandos/verificación) |
| RF-26 | Usuario Dueño creado en instalación con PIN (Argon2id) | Solo integración en primer arranque (`dueno-pin`) |
| RN-21 | Acciones sensibles con PIN del Dueño y `LOG_AUDITORIA` | Exigir PIN y auditar actualización / vuelta atrás |
| RNF-04 | `clave-datos` en `/var/lib/pos/secretos/clave-datos` (`pos`, `0600`), frase solo backups, `127.0.0.1` | Permisos, carpetas, usuario `pos` y aislamiento |
| RNF-05 | TM-T20II por `usblp` (`/dev/usb/lp0`), sin CUPS, `udev` `/dev/epson-pos`, grupos `lp` y `dialout` | Regla `udev`, grupos y chequeo anti-CUPS |
| RNF-11 | Restauración en PC nueva con backup + frase en < 15 min | Script/guía apoyada en `restaurar-backup` |
| RNF-15 | NTP activo y zona horaria `America/Argentina/Buenos_Aires` | Configuración `timedatectl` en instalación |
| RNF-16 | Captura de atajos sin interferencia del escritorio | Bloqueo de atajos Cinnamon y teclado en pantalla |
| §13 (13.1–6, 8–9) | Usuario `pos`, `udev`, `systemd`, primer arranque, Tauri, NTP, `/opt/pos/releases`, rollback 60 s | Total salvo 13.7 (UPS/NUT) |

### Escenarios de la etapa en curso (`@PC-1`)
- No existen escenarios Gherkin dedicados a `RF-74` ni a §13 en el documento maestro (`docs/analisis-funcional.md`); el cumplimiento se verifica con `CP-33` y los criterios de §13.
- Etapas posteriores fuera de alcance: `@PC-4` HU-06 ("Backup del Cierre Z en Drive"), `@AND-1`+ (Tailscale/HTTPS en RNF-04), `balanza_serie` / `/dev/balanza-pos` activo (PC-4).

### Casos de prueba del criterio *Acepta*
- **CP-33** — Versión N instalada → se instala N+1 con migración que falla al arrancar → el rollback (automático a los 60 s o comando de vuelta atrás) restaura binario N y backup previo sin pérdida de datos.
- Relacionados que respaldan §13: **CP-44** (restauración, ya cubierto en T-PC1-25) y **CP-46** (atajos del escritorio en sesión de caja, ADR 0001).

### Reglas de `CLAUDE.md` y ADR aplicables
- **Existente a reutilizar (no duplicar):** `pos-server` ya implementa primer arranque técnico (`inicializar`: `clave-datos` 0600, `Migrar`, `AsegurarDueno`, `GET /salud`), subcomandos `dueno-pin`, `restaurar-backup` y `prueba-impresora`; `config/*.json` ya existen (`comercio.json` ya tiene "El Molino"); `Makefile` tiene `build` y `build-tauri`; `frontend/src-tauri/` arma `.deb`/`AppImage`; `scripts/interfaz/` conserva `kiosco.sh` y `medir-ram.sh`.
- **ADR 0001 / 0010:** Tauri 2 (`pos-caja`) es la interfaz PC; `kiosco.sh` queda como plan B; el backend debe responder `/salud` antes de abrir Tauri; separar usuario `pos` del usuario gráfico protege `secretos/` y `pos_sesion`; Cinnamon bloquea `Alt+F4`, `Alt+Tab`, `Super`, `Ctrl+Alt+…`.
- **ADR 0003 / 0006 / 0025:** `pos-server` no crea `/var/lib/pos/*` ni copia `config/`; lo hace el instalador sin pisar configs existentes al actualizar.
- **ADR 0018 / 0026:** `POS_IMPRESORA=/dev/epson-pos`; `backups.Crear`/`Restaurar` (`POS-BKP1`) manejan backup y restauración cifrados; `ErrBaseMasNueva` en `migrar.go` exige restaurar backup previo al volver a N.
- **Pruebas:** sin impresora real, sin tocar `/var/lib/pos` ni `/opt/pos`; probar con directorios temporales y servicios/paquetes simulados.

## Fuera de alcance (y quién lo hace)
- Subida de backups a Google Drive → T-PC4-03 (PC-4).
- Regla activa / uso de `/dev/balanza-pos` y balanza → T-PC4-01 (PC-4).
- Pantalla web de backups y actualización en `#/configuracion` (§11) → no pedida en T-PC1-26 (solo comandos/scripts según RF-74).
- Acceso por Tailscale / HTTPS → AND-1.
- Configuración automática de UPS/NUT (§13.7) → ver Hueco 3.

## Dependencias
- **Listas de tareas previas:** T-PC1-01/03/04 (`inicializar`, `Migrar`, `clave-datos`, `dueno-pin`), T-PC1-08 (Tauri 2 y `kiosco.sh`), T-PC1-17 (`prueba-impresora` y `POS_IMPRESORA`), T-PC1-24 (`config/*.json`), T-PC1-25 (`backups` y `restaurar-backup`).
- **Prepara para:** T-PC1-28 (Piloto en la PC del local) y despliegue en producción de PC-1 a PC-6.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | ¿Cómo cumple RN-21 (PIN + auditoría) y RNF-04 (frase) el comando `actualizar` y su rollback automático a los 60 s (§13.8)? | a) `actualizar` pide PIN y frase al inicio, audita, crea backup `POS-BKP1` y retiene la frase en memoria 60 s para restaurar si falla el arranque; `volver-atras` pide PIN+frase y audita aparte. b) Backup físico sin frase para rollback 60 s + `POS-BKP1`. | a | **Sí** |
| 2 | Origen del paquete de actualización (§13.8): hoy no hay servidor de releases. | a) Tarball local (`.tar.gz` + `.sha256`) y opcionalmente URL con checksum. b) Solo URL fija. c) Solo archivo local. | a | No |
| 3 | §13.7 menciona NUT/UPS, pero T-PC1-26 no lo lista. | a) Dejar NUT fuera de scripts (checklist manual si hay UPS). b) Script genérico de NUT. | a | No |
| 4 | Usuario gráfico para Tauri + autologin (ADR 0001/0010). | a) Usuario de servicio `pos` separado del usuario de escritorio de caja (`$POS_USUARIO_CAJA`, autologin + dconf Cinnamon). b) Correr Tauri como `pos`. | a | No |
| 5 | Filtro USB de regla `udev` para TM-T20II (RNF-05). | a) `SUBSYSTEM=="usbmisc", KERNEL=="lp*", ATTRS{idVendor}=="04b8"` → `epson-pos` (`lp`, `0660`). b) Fijar `idProduct=="0202"`. | a | No |

## Riesgos
- Sin PIN y frase al inicio de `actualizar`, el rollback de 60 s o violaría RNF-04 (guardar frase en disco) o dejaría el backup sin cifrar.
- `systemctl` y `udevadm` no corren igual en contenedores/CI: el plan de pruebas debe validar la lógica de `actualizar`/`volver-atras` sobre directorios y servicios simulados.
