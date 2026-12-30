# Protocolo del Orquestador — POS a medida

Este es el protocolo que sigue **cualquier agente** (Claude Code u otro) cuando trabaja en una tarea de `docs/PLAN_IMPLEMENTACION.md`. Es independiente de la herramienta: los adaptadores de cada una (comandos, subagentes, skills) solo lo invocan.

Las reglas del proyecto están en `CLAUDE.md`. Este protocolo no las reemplaza: las aplica en un orden fijo.

---

## 1. Principios

1. **Una tarea por sesión.** Una tarea = una entrada `T-XXX-NN` del plan.
2. **El documento maestro manda** (`docs/analisis-funcional.md`). Si algo no está ahí, se **pregunta**; no se inventan requisitos ni se amplía el alcance.
3. **Nunca se edita el documento maestro.** Si hace falta un cambio, se escribe una propuesta en `docs/propuestas/` y se espera la aprobación del Dueño.
4. **Dos paradas obligatorias:** después del plan (aprobación) y antes del commit (cierre). Fuera de esas, se para solo por los motivos de la sección 8.
5. **Pruebas primero.** Cada requisito que se cierra tiene una prueba que cita su ID (`// RF-63`, `// CP-40`) y falla antes de implementar.
6. **La revisión es independiente.** El revisor mira el diff, el plan y el documento maestro, no el razonamiento del que implementó.
7. **Todo queda escrito** en `docs/tareas/<ID>/`, para que otro agente u otra herramienta pueda retomar donde quedó.
8. **Mensajes al Dueño en español rioplatense**, cortos y sin jerga innecesaria.


---

## 2. Roles

Las definiciones están en `.agents/roles/<rol>.md` y su descripción ya viene cargada con el plugin. Por fase:
- **F1:** `analista-requisitos`; `investigador-apis` si hay un sistema externo o una librería dudosa.
- **F2:** `arquitecto`, `qa-pruebas` y `disenador` si falta una lámina.
- **F3:** `qa-pruebas`, `dev-backend` y `dev-frontend`.
- **F4:** los `revisor-*` que diga la matriz (§6, `fases/revisores.md`) y `disenador` para comparar pantallas.
- **F5 y F6:** `verificador` y `documentador`.
- **Cierre de etapa:** `auditor-etapa`, `cajero-simulado` y `revisor-rendimiento`.

Editan solo `qa-pruebas` (pruebas), `dev-*` (código), `documentador` (documentos) y `disenador` (láminas). El resto es de solo lectura.


---

## 4. Registro de la tarea (`docs/tareas/<ID>/`)

Se versiona en git. Plantillas en `.agents/plantillas/`.

| Archivo | Lo escribe | Contenido |
| :--- | :--- | :--- |
| `ESTADO.md` | orquestador | Fase actual, próximo paso, herramienta/agente, preguntas abiertas, decisiones. **Es el contrato de traspaso.** |
| `01-analisis.md` | analista-requisitos | Requisitos en alcance y fuera de alcance, escenarios, CP, reglas, huecos. |
| `02-plan.md` | arquitecto + qa-pruebas | Archivos, pruebas trazadas, migraciones, riesgos, revisores previstos. |
| `03-implementacion.md` | dev-* / qa-pruebas | Bitácora: prueba roja → verde, desvíos del plan. |
| `04-revision.md` | orquestador (consolida) | Línea `Revisores: alcance, …` con los que revisaron, hallazgos y cómo se resolvieron. |
| `05-verificacion.md` | verificador | Salida resumida de los comandos y checklist de terminado. |
| `06-cierre.md` | documentador | Entrada de CHANGELOG, mensaje de commit, pasos [Persona] pendientes. |

`ESTADO.md` se actualiza **al terminar cada fase** (y antes de cualquier parada).

**Un commit por fase, no por archivo.** `ESTADO.md` y el registro van en el mismo commit que el trabajo de la fase (o de la tanda). No se hacen commits sueltos de «estado», ni uno por revisor.

**Presupuesto de tamaño (para no inflar el contexto de las fases siguientes):**
- `01-analisis.md` ≤ 100 líneas (solo IDs, resumen de 1 línea y preguntas; sin copiar párrafos del maestro).
- `02-plan.md` ≤ 150 líneas (tablas compactas de archivos y pruebas, decisiones puntuales).
- `03-implementacion.md` ≤ 60 líneas (lista corta rojo → verde y desvíos; sin pegar firmas de código que ya están en los `*_test.go`).
- `04-revision.md`, `05-verificacion.md` y `06-cierre.md` ≤ 50 líneas cada uno.


---

## 5. Fases

Leé la fila de la fase en curso, y nada más. Los archivos están en `.agents/fases/`.

| Cuándo | Archivo | Además |
| :--- | :--- | :--- |
| F0 — Contexto | `F0-contexto.md` | — |
| F1 — Análisis | `F1-analisis.md` | `delegar.md` |
| F2 — Plan, con la **🛑 PARADA 1** | `F2-plan.md` | `delegar.md`, `revisores.md`; `pantallas.md` si cambia algo visible |
| F3 — Implementación | `F3-implementacion.md` | `delegar.md`; `pantallas.md` si cambia algo visible |
| F4 — Revisión | `F4-revision.md` | `revisores.md`, `delegar.md`; `pantallas.md` si cambia algo visible |
| F5 — Verificación | `F5-verificacion.md` | `delegar.md` si se delega |
| F6 — Documentación | `F6-documentacion.md` | `delegar.md` si se delega |
| F7 — Cierre, con la **🛑 PARADA 2** | `F7-cierre.md` | — |

Las secciones que faltan acá: **§3** (modos de ejecución) en `delegar.md`, **§6** (matriz de revisores) y **§7** (formato de hallazgos) en `revisores.md`, y **§11** (pantallas) en `pantallas.md`.


---

## 8. Cuándo parar y preguntar

Además de las dos paradas obligatorias, el orquestador para y pregunta cuando:

- **A.** Falta información en el documento maestro para decidir algo que el Dueño vería.
- **B.** La tarea tiene `[Bloquea: pendiente N]` sin resolver, o una tarea anterior no está tildada.
- **C.** El plan aprobado tiene que cambiar (alcance, tablas, teclas, mensajes, dependencias).
- **D.** Dos rondas de revisión y siguen los bloqueantes, o `make test` no se puede poner en verde.
- **E.** Una prueba pediría ARCA producción, credenciales reales de MP o la impresora real.
- **F.** Una operación destructiva: borrar archivos, `git reset`/`checkout` que pierde cambios, editar una migración ya aplicada, tocar datos de `/var/lib/pos`.
- **G.** Hay que cambiar el documento maestro (se escribe la propuesta y se espera).

**Alcance congelado (decisión del Dueño, 2026-12-11):** hasta que el sistema esté instalado y vendiendo en el local no se suman requisitos nuevos al documento maestro. Una idea nueva (del Dueño o de un agente) se anota en `docs/ideas.md` con una línea y se sigue con el plan. Las propuestas solo corrigen o aclaran lo que ya está (huecos, contradicciones, columnas que faltan).

Al parar: actualizar `ESTADO.md` (fase, motivo, pregunta exacta) y hacer **una** pregunta clara, con opciones si se puede.


---

## 9. Traspaso

`docs/tareas/<ID>/ESTADO.md` es el contrato: con ese archivo cualquier agente retoma la tarea (flujo `retomar <ID>`).


---

## 10. Lo que el orquestador nunca hace

- Editar `docs/analisis-funcional.md`.
- Implementar algo de una etapa posterior "porque ya estaba".
- Usar `float` para importes, redondear fuera de `shared/dinero`.
- Llamar a ARCA o a la impresora dentro de la transacción de la venta.
- Reintentar un cobro o un `FECAESolicitar` sin consultar antes.
- Escribir secretos en el repositorio, en los logs o en el registro de la tarea.
- Saltar una parada obligatoria, aunque "sea obvio".
- Hacer `git push`, borrar ramas o reescribir historia sin pedido explícito.
- Marcar como hecho un paso `[Persona]`.


---

## 12. Ahorro de contexto

- **`CLAUDE.md` ya viene cargado:** no se relee, tampoco en los subagentes. El detalle está en `.claude/rules/<tema>.md` y se carga solo al leer o editar un archivo del tema; para planificar sin abrir código, leer la del tema.
- **Este protocolo se lee por partes:** este archivo al empezar; después, solo el archivo de la fase en curso y los que nombra su fila del índice (§5).
- **Suites:** `python3 scripts/agentes/suite.py make test` guarda la salida entera en un archivo, muestra el resumen y las fallas y sale con el mismo código.
- **Primero buscar, después leer:** ubicar con `grep` y leer solo ese tramo. Los archivos grandes (`docs/analisis-funcional.md`, `docs/PLAN_IMPLEMENTACION.md`, `CHANGELOG.md`) nunca se leen enteros.
- **Skills:** solo las que tocan los archivos del encargo, y una vez por sesión.
- **Salidas largas** (pruebas, lint, diff): a un archivo temporal, y al chat solo el resumen y los errores.
- **Subagentes** para lo que obligue a leer mucho y devolver poco. Un cambio de pocos archivos se hace directo: cada subagente arranca de cero y cuesta su propio contexto.
- **Lo que se aprende se escribe una sola vez**, en el documento del tema; en los demás va un enlace.
