# Definición de terminado (documento maestro §12 + CLAUDE.md)

Cada punto con evidencia (archivo, prueba o salida de comando). "N/A" con motivo si no aplica.

## Requisitos
- [ ] Cumple la descripción de la tarea y su criterio *Acepta*.
- [ ] Escenarios Gherkin de la etapa en curso cumplidos (y solo esos).
- [ ] Cada RF/CP de la tarea tiene al menos una prueba que cita su ID (`trazabilidad.py --tarea`).

## Pruebas
- [ ] Pruebas del dominio (de tabla).
- [ ] Si toca un sistema externo: pruebas con su adaptador falso (ARCA, MP, terminal, balanza, impresora, LLM, Drive).
- [ ] En tareas de riesgo alto: `revisor-pruebas` sin mutaciones sobrevivientes en dinero, idempotencia o fiscal.
- [ ] `make test` en verde.
- [ ] `make lint` en verde.
- [ ] `make test-e2e` en verde si toca la caja (desde T-PC1-08); en una tarea de pantalla, las specs de `scripts/agentes/specs_afectadas.py` (o la suite entera si dice `TODAS`).
- [ ] Ninguna prueba usa ARCA producción, credenciales reales de MP ni la impresora real.

## Reglas
- [ ] Importes en centavos `int64`; redondeo solo en `shared/dinero`; precios calculados al múltiplo más cercano, la mitad exacta sube (RF-40, ADR 0110); los cobros no se redondean.
- [ ] Operaciones externas idempotentes y "consultar antes de reintentar".
- [ ] Efectos posteriores por outbox; manejadores idempotentes.
- [ ] Funciona sin internet si el requisito no depende de la red.
- [ ] Acciones de RN-21 en `LOG_AUDITORIA`; PIN donde la tabla lo indica.
- [ ] Ningún secreto en repositorio, logs, API ni registro de la tarea.
- [ ] Tablas de registro de solo agregado.
- [ ] Backend en `127.0.0.1`.
- [ ] `guardarrailes.py` sin errores.

## Documentación
- [ ] Atajos y ayuda `H` actualizados si hay teclas nuevas (las de etapas posteriores, deshabilitadas).
- [ ] `CHANGELOG.md` con la entrada de la tarea.
- [ ] `docs/sistema/` al día en el mismo commit, también si se eliminó algo: el módulo, el flujo y la receta que tocó la tarea, y las listas regeneradas (`python3 -B scripts/documentacion/generar.py`). El control (`--check`, dentro de `make lint`) en verde.
- [ ] Ningún documento pasa su tamaño máximo (`CLAUDE.md` 200 líneas y 12 KB; `docs/sistema/README.md` 100; los demás 200).
- [ ] ADR si hubo decisión técnica; `CLAUDE.md` actualizado si la decisión lo cambia (y adaptadores regenerados).
- [ ] Ninguna skill ni rol de `.agents/` contradice el ADR o la propuesta de esta tarea.
- [ ] Documento maestro sin cambios (o cambio aprobado por el Dueño, en commit aparte).
- [ ] Registro `docs/tareas/<ID>/` completo.
