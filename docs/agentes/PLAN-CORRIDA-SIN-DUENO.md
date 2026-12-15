# Plan — corrida autónoma sin el Dueño presente

Estado: **aprobado por el Dueño (2026-12-15)**. **Implementado el 2026-12-15** (puntos 2 a 5 y 7 a 10), con la corrida detenida antes del cierre de PC-4. El punto 6 queda para después del tag `backend-pc-4` (toca código del backend). El punto 1 lo hizo el Dueño (`claude setup-token`).

Objetivo: que `make autonomo` en nivel 4 llegue al límite sin que el Dueño tenga que destrabar nada a mano. Lo único que sigue siendo del Dueño es lo que ningún nivel decide solo (`.agents/ORQUESTADOR.md` §12.1).

## Problemas vistos en la corrida de PC-4 (2026-12-14/15)

| # | Problema | Evidencia |
| :-- | :-- | :-- |
| 1 | La sesión de `claude` vence (aviso «this sign-in ends between 2026-12-16 and 2026-12-19») | Cada log de iteración. **Resuelto por el Dueño con `claude setup-token`.** |
| 2 | Cupo de 5 h agotado: el carril espera 20 min fijos y a los 9 errores (~3 h) termina, aunque el cupo vuelva más tarde | `carril-c1.log`: «You've hit your 5-hour limit · resets 11:10pm» |
| 3 | La cola da una tarea por hecha solo si la línea «Fase actual» de su `ESTADO.md` **en main** dice «cerrada salvo …». Si main se mueve mientras la tarea cierra, el texto queda en «F7 — integrando», la cola la vuelve a ofrecer y la corrida se traba | T-PC4-02: merge `3926633` en main y la cola seguía ofreciéndola; arreglado a mano con `3eea72a` |
| 4 | `/tmp` (tmpfs de 7,3 GB, en RAM) se llena: el revisor de pruebas debe borrar su copia de mutación, pero `Bash(rm -rf:*)` está denegado, así que la copia queda | `/tmp/mut-pc3-11-r2` (4,3 GB) rompió `scripts/mint/instalacion_test.sh`; quedaban `mut-*` y logs del 12/12 |
| 5 | Con 2 iteraciones sin avance el carril termina y espera al Dueño, sin mirar si la tarea ya está integrada | c1, 2026-12-15 00:44 |
| 6 | Pruebas intermitentes: `TestRunCreaYMigraLaBase` y `TestRunApagadoOrdenado` (queda `pos.db-wal` al apagar: **puede ser un error real del apagado**), `TestCien_CortesOutboxCeroDuplicados` (27 s contra 20 s con 3 carriles compilando). Un rojo falso al integrar frena la tarea | `backend/cmd/server/main_test.go:372` y `:535`; nota de c1 |
| 7 | Notas repetidas y viejas en «Para el Dueño» del control: la de `/tmp` salió 3 veces, ya resuelta | `.git/pos-carriles/CONTROL.md` |
| 8 | Reglas `Write(...)` en `.claude/settings.local.json` que Claude Code ignora (solo `Edit(...)` aplica) y ensucian cada log; datos viejos en `ESTADO.md` (Modo «nivel 2», Riesgo sin anotar, revisores incompletos) | Aviso «Permission deny rule … is not matched»; `ESTADO.md` de T-PC4-02 |
| 9 | Nadie avisa cuando la corrida termina o se traba: el Dueño tiene que preguntar | — |
| 10 | Una tarea lista que espera la migración de otra queda `bloqueada` y hay que correr `cola.py desbloquear` a mano cuando la otra integra. **Peor:** si no queda otra cosa, la cola dice «FIN bloqueadas para el Dueño» y `paralelo.sh` marca la corrida TERMINADO | T-PC4-07 (esperaba la 0035) y T-PC4-08 (la 0036): c1 escribió ese FIN a las 01:09 y la destrabó un vigilante a mano a las 01:10 |
| 11 | Los carriles corren los scripts de **su** worktree: uno quieto en un commit viejo de main nunca ve un arreglo | c2 y c3 seguían en `3eea72a` y `72331f8` |

## Cambios

2. **Esperar el cupo de verdad** (`scripts/agentes/autonomo.sh`). Si el log de la iteración dice «hit your … limit · resets <hora>», dormir hasta esa hora (America/Argentina/Buenos_Aires) + 2 min; si no se puede leer la hora, 30 min. Los errores de cupo no cuentan para `MAX_ERRORES`. Respeta `hora_corte` y `PARAR` mientras espera.
3. **La cola mira el merge** (`scripts/agentes/cola.py`). Una tarea cuenta como hecha si está tildada en el plan **o** si main tiene su commit `Merge <ID>…` y su `ESTADO.md` no dice que falte algo más que `[Frontend]`/`[Persona]`. La marca «salvo» se sigue leyendo para saber qué falta, no para decidir si está integrada. Prueba en `cola_test.py` que reproduce T-PC4-02.
4. **Temporales que se limpian solos** (`autonomo.sh`, `paralelo.sh`, rol `revisor-pruebas`). Cada iteración corre con `TMPDIR` y `GOTMPDIR` = `~/.cache/pos-tmp/<carril>/<iteración>` (en disco). **El script** la borra al terminar la iteración (no el agente, así no choca con el deny de `rm -rf`). Al lanzar la corrida se borran las de más de 2 días. El revisor de pruebas hace su copia de mutación dentro de `$TMPDIR`.
5. **Autoarreglo antes de rendirse** (`autonomo.sh`). Con 2 iteraciones sin avance: si la unidad ya está integrada en main, `cola.py terminar` y seguir; si no, recién ahí la nota para el Dueño.
6. **Pruebas intermitentes** (flujo `corregir`, con prueba que falla primero). Averiguar por qué queda `pos.db-wal` al apagar; si es un error del apagado, se arregla el código. `TestCien_…`: plazo que no dependa de la carga de la máquina (o fuera del `make test` en paralelo, sin perder la verificación de cero duplicados).
7. **Notas sin repetir** (`cola.py`). `nota` no agrega una línea igual a otra de la misma sección en las últimas horas; `cola.py nota-hecha <texto>` las saca de «Para el Dueño» a «Bitácora».
8. **Limpieza menor.** Sacar las reglas `Write(...)` de `.claude/settings.local.json`. El cierre de tarea (F7) deja al día Modo, Riesgo y Revisores en `ESTADO.md`.
9. **Aviso al Dueño** (`paralelo.sh`). `notify-send` cuando la corrida termina, cuando un carril se rinde y cuando aparece una pregunta nueva para el Dueño.
10. **Desbloqueo automático por migración** (`cola.py`). Un bloqueo con motivo «espera la migración NNNN» se levanta solo cuando esa migración está en main.

## Cómo quedó (2026-12-15)
- `cola.py`: `integradas()` (merges `Merge <ID>` de main, sin los de diseño) cuenta como hecha en modo backend; `destrabar_migraciones()` corre en cada decisión (también en `global`); `nota` no repite y `nota-hecha` mueve a «Bitácora».
- `autonomo.sh`: `espera_cupo` (log corto con «hit your … limit · resets <hora>»; 30 min si no hay hora), `dormir` que corta con PARAR, `TMPDIR`/`GOTMPDIR` por iteración borrado por el script + `git worktree prune`, cierre solo de una unidad ya integrada, avisos con `notify-send`.
- `carril.sh lanzar`: un carril quieto y limpio pasa a `main` antes de arrancar (punto 11).
- `paralelo.sh`: borra temporales de más de 2 días al lanzar; avisa al terminar o detenerse y cuando cambia «Para el Dueño».
- Flujo `autonomo` y rol `revisor-pruebas`: texto final de «Fase actual» antes de integrar; motivo exacto `espera la migración NNNN de <ID>`; `nota-hecha`; copias en `$TMPDIR`.
- `.claude/settings.local.json` (local, fuera de git): sin las reglas `Write(...)`.

## Verificación
- `python3 -m unittest scripts/agentes/cola_test.py` con casos nuevos para 3, 7 y 10.
- Prueba del script de cupo con un log falso («resets 11:10pm»).
- `make test` y `make lint` en verde; las pruebas del punto 6 pasan 20 veces seguidas (`go test -count=20`).
- Una corrida corta de humo (`make autonomo` con límite de una tarea, nivel 2) para ver que no se rompió nada.
