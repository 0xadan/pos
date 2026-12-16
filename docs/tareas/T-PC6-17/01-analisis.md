# T-PC6-17 — Análisis

## En alcance (instalación, sin backend)
- **Maestro §13, paso 7** («UPS: NUT configurado para apagar ordenadamente») y **RNF-14** (durabilidad: `synchronous=FULL` + UPS con apagado ordenado por NUT): el instalador **revisa** que NUT esté configurado; si no, **avisa sin frenar**. No instala ni configura NUT (eso es del técnico/Dueño con su UPS).
- **`POS_ARCA` en el servicio** (ADR 0037, ADR 0066, runbook `docs/runbooks/produccion-arca.md` paso 2: «La fija el instalador (T-PC6-17)»): `scripts/instalar.sh` pide el modo, lo valida (`homologacion`, `produccion` o `falso`) y lo deja fijado en `pos.service` como `Environment=POS_ARCA=<modo>`. Nunca elige `produccion` por su cuenta. Al actualizar (`scripts/actualizar.sh`) y al reinstalar sin pasar el modo, se conserva el que ya está en la unidad.

## Criterio *Acepta* → casos
| # | Caso | Resultado |
| :--- | :--- | :--- |
| A1 | `POS_ARCA=homologacion` (o `produccion`, `falso`) en el entorno del instalador | La unidad queda con `Environment=POS_ARCA=<ese modo>` |
| A2 | Sin `POS_ARCA` y con terminal: pregunta; Enter vacío = `homologacion`; `produccion` solo si se escribe | La unidad queda con lo elegido; nunca `produccion` sin escribirlo |
| A3 | Sin `POS_ARCA`, sin terminal y sin unidad previa | `homologacion` (el mismo valor por defecto del backend), con aviso de cómo cambiarlo |
| A4 | Valor inválido (`POS_ARCA=prod`, o una respuesta inválida) | Corta la instalación con código ≠ 0 **antes de tocar nada** (no crea usuarios, carpetas ni unidad) |
| A5 | Reinstalar sin `POS_ARCA` con una unidad que ya dice `produccion` | La unidad sigue en `produccion` (no vuelve a `homologacion`) |
| A6 | `scripts/actualizar.sh` | La línea `POS_ARCA` de la unidad no cambia |
| A7 | Sin NUT (`<sistema>/nut/nut.conf` ausente o `MODE=none`, o `upsmon.conf` sin `MONITOR`/`SHUTDOWNCMD`) | Aviso claro en rioplatense y la instalación termina igual con código 0 |
| A9 | Reinstalar sin variable sobre una unidad con un modo inválido editado a mano (`POS_ARCA=prod`) | Corta sin tocar la unidad ni lo demás (sumado en la Parada 1) |
| A8 | NUT configurado (`MODE=standalone`/`netserver`/`netclient`, `MONITOR` y `SHUTDOWNCMD` activos) | Sin aviso de UPS; mensaje «UPS: NUT configurado» |

## Escenarios Gherkin / CP
- No hay escenario `@PC-6` ni CP para el instalador de ARCA/UPS. Las pruebas citan `RNF-14`, `RF-09` y `T-PC6-17` (las existentes de instalación citan CP-46, RF-26).

## Pantalla diferida
- Ninguna: son scripts de instalación. No va entrada en `FRONTEND-PENDIENTE.md`.

## Reglas de CLAUDE.md que aplican
- Rutas configurables (`POS_DIR_SISTEMA`); pruebas sin root, sin systemd real, sin tocar `/etc`.
- Pruebas automáticas nunca contra ARCA real: el instalador solo escribe el texto del modo; las pruebas usan stubs.
- Mensajes al usuario en rioplatense, cortos.
- Secretos: nada nuevo (`POS_ARCA` no es secreto).

## Huecos y decisión (Dueño delegado, la más conservadora)
1. **Sin terminal y sin valor:** `homologacion` con aviso (igual al valor por defecto del backend; nunca `produccion`). Cortar habría roto instalaciones desatendidas sin ganar seguridad.
2. **Reinstalar con un `POS_ARCA` distinto al de la unidad:** se acepta (es cómo se pasa a producción según el runbook, paso 2) y se informa el cambio («antes X, ahora Y»). El freno de la base (ADR 0066) sigue siendo la red.
3. **Elegir `produccion` en la pregunta:** pide escribir la palabra completa `produccion`; no hay atajo ni valor por defecto que lleve ahí.
4. **NUT:** solo se leen `nut.conf` y `upsmon.conf` (sin `systemctl`, sin `upsc`): «configurado» = `MODE` distinto de `none` + una línea `MONITOR` + `SHUTDOWNCMD` sin comentar. No se instala el paquete `nut` (no es del alcance ni del maestro).

## Fuera de alcance
- Instalar o configurar NUT; elegir el driver de la UPS; probar un corte real ([Persona] de la instalación en el local, T-PC6-08/instalación).
- Cambiar el backend: `POS_ARCA` ya se valida al arrancar (ADR 0037) y se compara con la base (ADR 0066).
- Pasar `POS_ARCA` a los subcomandos (`dueno-pin`, `crear-backup`, `restaurar-backup`, `actualizar-guardia`): no lo leen.
