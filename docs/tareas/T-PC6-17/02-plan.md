# T-PC6-17 — Plan

## Contrato de la API
- Sin API nueva. Contrato del instalador: variable `POS_ARCA` (opcional) en el entorno de `scripts/instalar.sh`; salida en la unidad `pos.service`: `Environment=POS_ARCA=<modo>`.

## Diseño
1. `scripts/mint/comun.sh`:
   - `pos_validar_modo_arca <modo>`: acepta `homologacion|produccion|falso`; si no, `pos_error` y retorno 1.
   - `pos_modo_arca_de_unidad <archivo>`: lee `Environment=POS_ARCA=…` de una unidad instalada (vacío si no hay).
   - `pos_elegir_modo_arca`: orden **(a)** `POS_ARCA` del entorno, **(b)** el de la unidad instalada, **(c)** pregunta si stdin es terminal (Enter = `homologacion`; `produccion` solo escrito completo), **(d)** `homologacion` con aviso. Valida siempre e imprime el modo y, si cambió respecto de la unidad, «antes X, ahora Y».
2. `scripts/instalar.sh`: elige y valida el modo **como primer paso** (antes de CUPS, usuarios y carpetas); un valor inválido sale con 1 sin tocar nada. Pasa `__POS_ARCA__` a la plantilla.
3. `scripts/mint/pos.service`: `Environment=POS_ARCA=__POS_ARCA__`.
4. `scripts/mint/verificar-ups.sh` (nuevo, como `verificar-cups.sh`): lee `$POS_DIR_SISTEMA/nut/nut.conf` y `upsmon.conf`; sale 0 si está configurado y 3 si no, con avisos. `instalar.sh` lo llama al final (paso 10) y ante ≠ 0 solo avisa («La UPS no apaga la PC sola: configurá NUT…»).
5. `scripts/actualizar.sh` no se toca (no regenera la unidad); la prueba lo fija.

## Archivos
- `scripts/mint/comun.sh`, `scripts/mint/pos.service`, `scripts/instalar.sh`, `scripts/mint/verificar-ups.sh` (nuevo).
- `scripts/mint/instalacion_test.sh`: `preparar_entorno` hace `unset POS_ARCA`; prueba nueva `test_instalar_modo_arca_y_ups`; en `test_actualizar_y_rollback_cp33` se compara la línea `POS_ARCA` antes y después de actualizar.
- `docs/runbooks/produccion-arca.md` (paso 2: cómo fijarlo con el instalador), `CHANGELOG.md`, `docs/PLAN_IMPLEMENTACION.md` (tilde).

## Pruebas (tandas) — `scripts/mint/instalacion_test.sh`, dentro de `make test`
1. `test_instalar_modo_arca_y_ups` (RNF-14 RF-09 T-PC6-17):
   - A1: `POS_ARCA=falso` → la unidad tiene exactamente `Environment=POS_ARCA=falso`.
   - A3: sin variable, sin unidad, stdin `/dev/null` → `homologacion` y aviso.
   - A5: reinstalar sin variable con la unidad en `produccion` (instalada con `POS_ARCA=produccion`) → sigue `produccion`.
   - A4: `POS_ARCA=prod` en un sistema limpio → código ≠ 0, mensaje con los tres modos, **no** existe la unidad ni `POS_DIR_DATOS` ni el usuario `pos`.
   - A2: con PTY (`correr_pty`): respuesta vacía → `homologacion`; respuesta `produccion` → `produccion`; respuesta `x` → corta con ≠ 0.
   - A7: sin `nut/` → salida contiene el aviso de UPS y código 0; con `MODE=none` → aviso.
   - A8: `nut.conf` `MODE=standalone` + `upsmon.conf` con `MONITOR` y `SHUTDOWNCMD` → sin aviso, contiene «UPS: NUT configurado»; con `MONITOR` comentado → aviso.
2. A6 en `test_actualizar_y_rollback_cp33`: instalación con `POS_ARCA=falso`; después de `actualizar.sh` (éxito y rollback) la unidad sigue con `POS_ARCA=falso`.
3. `test_instalar_idempotente_sistema`: la unidad contiene una línea `Environment=POS_ARCA=homologacion` (sin variable).

## Cambios de la Parada 1 (ronda 1, Dueño delegado)
1. **Sin colgarse en una terminal:** `instalacion_test.sh` hace `exec </dev/null` antes de `compilar_binarios`; solo A2 usa `correr_pty` para la pregunta.
2. **Nunca el servidor en producción en las pruebas:** los casos con `produccion` (A5, A2) corren en un entorno aparte con `STUB_SYSTEMCTL_REAL_POS=0`, pasan `POS_ARCA=produccion` en línea (sin `export`) y no llaman a `primer-arranque.sh` ni arrancan el servicio.
3. **A6:** la comparación es sobre el texto de la unidad: `sha256sum` de `pos.service` antes y después de `actualizar.sh` (éxito y rollback) igual, y la línea `Environment=POS_ARCA=falso` sigue.
4. **A9 (nuevo):** reinstalar sin variable sobre una unidad con `POS_ARCA=prod` editado a mano → corta con ≠ 0 sin tocar la unidad (mismo `sha256sum`) ni lo demás.
5. **Runbook paso 2:** reinstalar con `sudo POS_ARCA=produccion scripts/instalar.sh` (o elegirlo en la pregunta), después `sudo systemctl restart pos.service` y mirar en el registro la línea `ARCA` con `modo=produccion`.

## Comandos
`bash scripts/mint/instalacion_test.sh`, `make test`, `make lint`. Sin e2e (no toca la caja).

## ADR y documentación
- Sin ADR nuevo (aplica ADR 0037/0066 y el runbook). CHANGELOG y runbook paso 2.

## Revisores F4
- alcance, seguridad (`scripts/`), fiscal (elige el entorno de ARCA). Riesgo: medio (no toca dinero, cobro, fiscal en `internal/`, migraciones ni secretos).

## Fuera de alcance
- Ver `01-analisis.md`.
