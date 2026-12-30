# F4 — Revisión (revisores según matriz, en paralelo)

Parte de `.agents/ORQUESTADOR.md`; los § son los de su índice. Además: `revisores.md` (§6 y §7) y `delegar.md` (§3) para lanzarlos en paralelo; `pantallas.md` (§11) si cambia algo visible.

1. Armar la lista de revisores con la matriz (sección 6) sobre `git diff --name-only <commit-base>` y el contenido.
2. A cada revisor especialista se le pasa: ID, `02-plan.md`, su checklist y **solo el diff de sus rutas** (`git diff <commit-base> -- <rutas del revisor>`), nunca el diff entero si no toca su dominio. `revisor-alcance` recibe `git diff --stat <commit-base>` y el diff acotado a archivos de código/config. Cada uno devuelve hallazgos con el formato de la sección 7.
   Los revisores **devuelven sus hallazgos en la respuesta**; no escriben archivos. No hay `04-revision-<rol>.md`: el único archivo es `04-revision.md`.
3. El orquestador consolida en `04-revision.md` y decide:
   - `BLOQUEANTE` o `IMPORTANTE` → volver a F3 para corregir; después, **solo el revisor que lo marcó** revisa la corrección.
   - `MENOR` → se corrige si es barato o queda anotado.
4. Máximo **2 rondas**. Si sigue habiendo bloqueantes → parada (motivo D). No hay ronda 3.
   - La ronda 2 no es otra revisión completa: cada revisor que marcó algo recibe **solo el diff de la corrección** (`git diff <commit de la ronda 1>`) y contesta si su hallazgo quedó resuelto y si la corrección rompió algo de su dominio. No se buscan hallazgos nuevos en código que la corrección no tocó.
   - Las correcciones de backend y de frontend de una misma ronda van en paralelo (sección 3).
