# Propuestas de cambio al documento maestro

El documento maestro (`docs/analisis-funcional.md`) no se edita sin aprobación del Dueño. Cada propuesta es un archivo `NNNN-tema.md` (plantilla `.agents/plantillas/propuesta-cambio.md`) con estado `propuesta`, `aprobada` o `rechazada`.

Se crean con el comando `proponer-cambio`. Una propuesta aprobada se aplica en un commit aparte:

```bash
POS_DOC_APROBADO=1 git commit -m "Docs: aplica propuesta NNNN"
```

## Índice

| Nº | Tema | Estado | Tarea |
| :--- | :--- | :--- | :--- |
| 0001 | Redondeo de efectivo (prorrateo) | reemplazada por 0002 | T-PC1-02 |
| 0002 | El redondeo es del precio de venta, no del cobro | aprobada (2026-11-29) | T-PC1-02 |
| 0003 | Apertura de caja auditada sin PIN y Más usados al abrir | aprobada (2026-12-02), pendiente de aplicar | T-PC1-09 |
| 0004 | Avisos del lector fuera del cobro y aviso sin turno (RN-15) | aprobada (2026-12-03), pendiente de aplicar | T-PC1-11 |
