# 0003 — Estructura del backend, variables `POS_*` y módulo `pos/backend`

- Estado: aceptada (2026-11-29)
- Tarea: T-PC1-01
- Requisitos: RNF-04 (solo loopback, secretos fuera de los logs), RNF-07 (módulos), RNF-10 (feature flags), RNF-15 (hora en UTC), documento maestro sección 10.1 (rutas configurables) y 10.5 (`features.json`)

## Contexto
El backend es un solo binario Go (CLAUDE.md, Stack) con arquitectura hexagonal (CLAUDE.md, Arquitectura). Hay que fijar, antes de escribir el resto, cómo se organiza el código, cómo se configura y cómo se registran los logs, porque todas las tareas siguientes dependen de eso. El documento maestro pide diez módulos (RNF-07) y rutas de datos, config y secretos configurables (10.1), pero no dice nombres de variables ni de paquetes.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Paquetes planos en `backend/` (sin `internal/`) | menos carpetas | cualquiera puede importar el dominio desde afuera; no separa módulos de infraestructura |
| B. `backend/cmd/server` + `backend/internal/<módulo>` (los diez de RNF-07) + `internal/shared/` para config, logs, servidor y flags | el compilador impide importar `internal` desde fuera; un módulo por carpeta; lo común va en `shared` | un nivel más de carpetas |
| C. Framework web y configuración por archivo YAML | más "listo para usar" | CLAUDE.md prohíbe framework HTTP; un archivo más que validar |

## Decisión
Opción B.

- Árbol: `backend/cmd/server/` (punto de entrada), `backend/internal/shared/{config,registro,servidor,flags}/` y `backend/internal/{pos,catalogo,ofertas,pagos,fiscal,hardware,contabilidad,compras_ia,backups}/`. Cada módulo de dominio tiene por ahora solo `doc.go`, sin lógica.
- Módulo Go: `pos/backend`, Go 1.27.4. `staticcheck` (honnef.co/go/tools v0.8.2) se registra como `tool` en `go.mod`, sin otra dependencia en esta tarea.
- Configuración solo por variables de entorno `POS_*`, cargadas y validadas una vez al arrancar:
  - `POS_DIR_DATOS`: carpeta de datos. Por defecto `/var/lib/pos` (absoluta). Se valida que exista; no se crea.
  - `POS_DIR_CONFIG` y `POS_DIR_SECRETOS`: derivadas de `POS_DIR_DATOS`, anulables por separado. Las rutas relativas se rechazan.
  - `POS_DIRECCION`: por defecto `127.0.0.1:7070`. Solo se acepta el host exacto `127.0.0.1`; cualquier otra cosa (`0.0.0.0`, `localhost`, `::1`, sin puerto) no arranca.
  - `POS_LOG_FORMATO` (`texto` o `json`) y `POS_LOG_NIVEL`.
  - Una variable vacía equivale a no definida.
- Logs con `log/slog` a stderr, con hora en UTC (RFC 3339 con `Z`). El filtro redacta el valor (no la clave) cuando la clave tiene un segmento sensible (token, clave, secreto, password, pin, frase, cert, apikey y similares) o cuando está bajo un grupo sensible. El texto del mensaje no se limpia. El tipo `Secreto` no revela su valor con ningún verbo de `fmt` ni al serializarse a JSON.
- Servidor con `net/http` de la biblioteca estándar: `GET /salud` responde `{"estado":"ok","version":"…"}`; timeouts de lectura de encabezados (5 s), de lectura (15 s) e inactividad (60 s); apagado ordenado con tope de 10 s.
- `config/features.json` se carga de `POS_DIR_CONFIG` de forma estricta (campos desconocidos, faltantes o nulos son error). Sin ese archivo, el programa no arranca.

## Consecuencias
- Cambios en `CLAUDE.md`: sí, versiones de Go 1.27.4 y staticcheck 2026.2.2 (v0.8.2) en la sección Stack. Se regeneraron los adaptadores con `python3 scripts/agentes/generar.py`.
- `backend/migrations/` no existe todavía: llega en T-PC1-03, con el runner de migraciones.
- **Deuda abierta (no resuelta):** el servidor todavía no valida `Host` ni `Origin`. Escuchar solo en `127.0.0.1` no alcanza contra DNS rebinding: una página web puede hacer que el navegador del Dueño llame a `127.0.0.1` con otro nombre de host. Hay que validar ambos encabezados **antes de la primera ruta con efectos** (T-PC1-03/04). Hasta entonces, la única ruta es `GET /salud`, sin datos.
- Las demás librerías se fijan al incorporarlas (con aprobación del Dueño), no en esta decisión.

## Cómo se revierte
Cambiar la estructura implica mover carpetas y actualizar imports en `backend/`, `make test` y `make lint`. Renombrar una variable `POS_*` exige cambiar `Makefile` (`dev`) y `config.Cargar`. Para `POS_DIRECCION` no se revierte la restricción a loopback sin un ADR que la reemplace (RNF-04).

Actualización (T-PC1-04, parte a, 2026-11-30): la deuda de Host y Origin queda cerrada. `ProtegerOrigen` envuelve todo el mux (incluido `/salud`) antes de cualquier ruta con efectos: Host exacto `127.0.0.1:<puerto>` y Origin exacto si viene. `make dev` crea `.dev-data/secretos` con 0700. El arranque sigue sin crear carpetas: si falta `secretos/`, no arranca. Ver ADR 0006.
