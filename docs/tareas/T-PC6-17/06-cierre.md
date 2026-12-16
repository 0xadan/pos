# Cierre — T-PC6-17

Mensaje de commit: `T-PC6-17: instalador con modo de ARCA y revisión de UPS`

Cuerpo sugerido:
```
instalar.sh elige y valida POS_ARCA antes de tocar nada y lo fija en
pos.service; nunca elige produccion solo y lo conserva al reinstalar y
actualizar. verificar-ups.sh revisa NUT y solo avisa (RNF-14, §13 paso 7).
```

## Resumen
- `scripts/instalar.sh`, paso 0: modo de ARCA desde `POS_ARCA`, la unidad instalada, la pregunta (solo con terminal y sin unidad previa; Enter = `homologacion`, `produccion` escrito completo) o `homologacion` con aviso. Inválido (variable, respuesta o unidad editada) corta antes de tocar nada.
- `pos.service`: `Environment=POS_ARCA=<modo>`. `actualizar.sh` no regenera la unidad (probado con `sha256sum`, éxito y rollback).
- Al cambiar de modo sobre una unidad existente, el mensaje final pide reiniciar el servicio.
- `scripts/mint/verificar-ups.sh`: NUT configurado = `MODE` ≠ `none` + `MONITOR` + `SHUTDOWNCMD` activos; si no, avisa y la instalación sigue. Nunca muestra líneas de `upsmon.conf`.
- Runbook `produccion-arca.md` paso 2 y `CLAUDE.md` (línea de `POS_ARCA`) al día. Sin ADR nuevo (aplica 0037 y 0066), sin backend, sin dependencias.

## Entrada de CHANGELOG
- T-PC6-17: **el instalador deja fijo el modo de ARCA y revisa la UPS** (sin pantalla; se ve al instalar). Ver `CHANGELOG.md`.

## Pasos [Persona]
Ninguno propio. Configurar NUT con la UPS real y probar un corte quedan para la instalación en el local.

## Pantalla
Sin pantalla: no va a `docs/tareas/FRONTEND-PENDIENTE.md`.

## Cómo probar a mano el Acepta
`bash scripts/mint/instalacion_test.sh` (sin root ni systemd: todo en carpetas temporales con stubs). `test_instalar_modo_arca_y_ups` cubre A1–A5 y A7–A9; A6 está en `test_actualizar_y_rollback_cp33`.
