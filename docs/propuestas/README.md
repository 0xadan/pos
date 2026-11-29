# Propuestas de cambio al documento maestro

El documento maestro (`docs/analisis-funcional.md`) no se edita sin aprobación del Dueño. Cada propuesta es un archivo `NNNN-tema.md` (plantilla `.agents/plantillas/propuesta-cambio.md`) con estado `propuesta`, `aprobada` o `rechazada`.

Se crean con el comando `proponer-cambio`. Una propuesta aprobada se aplica en un commit aparte:

```bash
POS_DOC_APROBADO=1 git commit -m "Docs: aplica propuesta NNNN"
```
