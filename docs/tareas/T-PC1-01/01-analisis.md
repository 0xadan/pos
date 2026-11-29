# Análisis — T-PC1-01 Repositorio y esqueleto

Acepta: `make test` y `make lint` en verde; `GET /salud` responde 200. Marcas: ninguna.

## En alcance
- **10.1:** árbol de `backend/` (`cmd/server`, `internal/<módulos>`, `migrations/`), `config/`, `scripts/`, `testdata/`, `docs/decisiones/`; rutas de datos, config y secretos configurables.
- **RNF-04 (parte):** escuchar solo en `127.0.0.1`; filtro de secretos en `slog`.
- **RNF-07:** módulos `shared pos catalogo ofertas pagos fiscal hardware contabilidad compras_ia backups`, sin lógica.
- **RNF-15 (parte):** timestamps de log en UTC.
- `CHANGELOG.md`, `Makefile` (`dev test lint build`, incluye `scripts/agentes/Makefile.agentes`), versiones en `CLAUDE.md` + `make agentes`.

Escenarios Gherkin y CP: ninguno. Verificación: criterio *Acepta*, prueba del filtro de logs (RNF-04), prueba de configuración con `t.TempDir()`.

## Fuera de alcance
Base, PRAGMAs, migraciones, outbox, auditoría (T-PC1-03) · dinero (T-PC1-02) · cifrado, PIN (T-PC1-04) · frontend, eslint, e2e (T-PC1-08) · `atajos.json` (T-PC1-11) · instalación, systemd, udev (T-PC1-26) · Tailscale (AND-1).

## Reglas que aplican
Red solo loopback · secretos nunca en logs · rutas configurables · hexagonal · `net/http` estándar con método · commit `T-PC1-01: …`.

## Huecos (sin bloqueantes; defaults a confirmar en la Parada 1)
1. `config/features.json` (10.5): ninguna tarea lo tiene asignado. Recomendado: crearlo y cargarlo tipado con validación.
2. Configuración por variables `POS_*`.
3. `POS_DIR_DATOS` (default `/var/lib/pos`; dev `./.dev-data`), con anulación por ruta.
4. `POS_DIRECCION` con puerto por defecto fijo; se rechaza lo que no sea loopback.
5. `/salud` → 200 `{"estado":"ok","version":"…"}`, solo GET.
6. Secretos: lista de nombres de atributo + tipo `Secreto` (`slog.LogValuer`).
7. `staticcheck` fijado como herramienta en `go.mod`.
8. `make dev` corre el backend; `make build` deja el binario en `dist/`.
9. Logs: texto en dev, JSON en producción, a stderr, UTC.
10. Crear todos los módulos con `doc.go`.
11. Ruta del módulo Go: `pos/backend`.
12. `.gitignore`, CHANGELOG estilo "Keep a Changelog", apagado ordenado.

## Riesgos
Adelantar tareas posteriores · filtro de secretos débil · herramientas sin versión fija · tocar `/var/lib/pos` en dev o pruebas · `AGENTS.md` desactualizado.
