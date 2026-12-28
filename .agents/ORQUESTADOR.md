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
- **F4:** los `revisor-*` que diga la matriz (§6) y `disenador` para comparar pantallas.
- **F5 y F6:** `verificador` y `documentador`.
- **Cierre de etapa:** `auditor-etapa`, `cajero-simulado` y `revisor-rendimiento`.

Editan solo `qa-pruebas` (pruebas), `dev-*` (código), `documentador` (documentos) y `disenador` (láminas). El resto es de solo lectura.

---

## 3. Modos de ejecución

**Modo A — con subagentes** (Claude Code). El orquestador es la sesión principal.
- Los roles **de solo lectura** (analista, investigador, arquitecto, revisores, verificador) se delegan como subagentes. Los revisores de F4 se pueden lanzar **en paralelo**.
- **Paralelo por defecto.** Todo lo que no depende de otra cosa se lanza en el mismo mensaje: análisis e investigación de APIs (F1), arquitecto y plan de pruebas una vez que el arquitecto fijó archivos y contrato (F2), pruebas e implementación en cadena (F3, abajo), todos los revisores (F4), `make test` con `make lint` y el borrador del documentador (F5–F6). Esperar a un subagente sin adelantar otra cosa es la excepción y se justifica en `ESTADO.md`.
- Los roles **que editan** (qa-pruebas, dev-backend, dev-frontend, documentador) pueden ir a la vez **solo si sus rutas no se pisan**: qa-pruebas escribe solo archivos de prueba (`*_test.go`, `*.test.ts`, `e2e/`, `testdata/`), dev-* solo código, documentador solo documentación. Nunca dos roles que editan las mismas rutas.
- **Pruebas e implementación en cadena (F3):** mientras dev-* implementa la tanda N, qa-pruebas ya escribe las pruebas de la tanda N+1 contra el contrato de `02-plan.md`. Cuando la tanda N queda en verde, el orquestador corre las pruebas de N+1 y confirma que **fallan por el motivo correcto** (no por la compilación a medias de N) antes de que dev-* las tome. Así las pruebas siguen yendo primero, pero nadie espera.
- **Backend y frontend a la vez:** un rol que edita solo `backend/` y otro que edita solo `frontend/` pueden ir en paralelo (pruebas rojas de cada lado, implementación de la pantalla contra una API ya en verde, correcciones de F4). Condiciones: el contrato de la API está escrito en `02-plan.md`; cada uno corre solo lo suyo (`go test` de sus paquetes o `pnpm vitest run`); ninguno corre `make test-e2e`, `make build` ni `make lint`, ni toca `config/`, migraciones ajenas o el registro del otro; cada uno devuelve su bitácora al orquestador, que es el único que escribe `03-implementacion.md` y hace el commit. Cuando terminan los dos, el orquestador corre `make test` completo. Si una corrección cruza los dos lados (cambia el contrato), va de a uno.
- A cada subagente se le pasa: el ID de la tarea, la ruta `docs/tareas/<ID>/`, qué archivo tiene que escribir o devolver y los archivos de entrada (plan, diff). No se le pasa el razonamiento propio.

**Modo B — secuencial** (herramienta sin subagentes, o si el Dueño lo pide). El orquestador "se pone el sombrero" de cada rol:
1. Anuncia `▶ Rol: <rol>`.
2. Lee `.agents/roles/<rol>.md` y las skills que ese rol indica.
3. Hace su trabajo y escribe su salida en el registro.
4. Anuncia `■ Fin de <rol>` y vuelve a orquestador.
Para la revisión en modo B: releer el diff desde cero (`git diff`) como si fuera de otra persona, con la checklist del revisor.

Si el subagente no está disponible o falla, se sigue en modo B para ese rol y se anota en `ESTADO.md`.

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

### F0 — Contexto (orquestador)
1. Correr `python3 scripts/agentes/estado.py --tarea <ID>` para ubicar la tarea (título, descripción, *Acepta*, marcas e IDs citados) y el estado del registro. **No leer todavía** `docs/analisis-funcional.md`: ese análisis lo hace `analista-requisitos` en F1 (evita leer el documento maestro dos veces).
2. Comprobar precondiciones:
   - Todas las tareas anteriores del plan están tildadas (dependencias). Si no, avisar y preguntar.
   - Regla de oro: la etapa anterior cerró su criterio (sección 9 del documento maestro).
   - `[Bloquea: pendiente N]`: leer solo ese pendiente en 10.6. Si no está resuelto → **parada** (motivo B).
   - `[Persona]`: anotar qué parte hace el Dueño; nunca simularla.
   - `git status` limpio (si no, preguntar qué hacer con los cambios).
3. Crear `docs/tareas/<ID>/ESTADO.md` desde la plantilla (o leerlo si ya existe → ver flujo `retomar`).

### F1 — Análisis (analista-requisitos; investigador-apis si hay sistema externo)
Salida: `01-analisis.md`. Debe listar:
- RF/RN/RNF en alcance **de esta tarea** (con la parte que corresponde si el RF es de varias etapas).
- Escenarios Gherkin con la etiqueta de la etapa en curso que esta tarea cumple; los de otras etapas se nombran como "fuera de alcance".
- CP del criterio *Acepta*.
- Reglas de `CLAUDE.md` que aplican (dinero, idempotencia, offline, auditoría, teclado…).
- **Huecos y preguntas**: todo lo que el documento no define. Si alguno impide planificar → parada (motivo A).

### F2 — Plan (arquitecto + qa-pruebas)
Salida: `02-plan.md` (plantilla). Contenido mínimo:
- Archivos a crear/modificar, por módulo, con una línea de propósito.
- Puertos y adaptadores (real y falso) que aparecen.
- Migraciones nuevas (número y tablas).
- Plan de pruebas: cada prueba con su ID (`RF-xx`, `CP-xx`, escenario) y tipo (tabla, integración, golden, Vitest, Playwright), agrupadas por tanda de F3.
- Comandos para verificar y criterio manual para el Dueño.
- Decisiones técnicas que merecen ADR y propuestas de cambio al documento maestro.
- Si la tarea cambia algo visible: láminas del lienzo «POS desde cero» que aplican y, para lo que no tiene, la **lámina nueva** de `disenador`, que se muestra en la Parada 1 con el plan (§11, skill `diseno-pantallas`).
- Revisores previstos para F4 (matriz de la sección 6).
- Fuera de alcance explícito.

**🛑 PARADA 1 — Aprobación del plan.** Mostrar al Dueño el plan corto (no el archivo entero: un resumen de 10–25 líneas con archivos y pruebas) y preguntar: "¿Lo apruebo así o cambiamos algo?". Anotar en `ESTADO.md`: `fase: F2 — esperando aprobación`. No escribir código hasta el "sí".

### F3 — Implementación con pruebas primero (qa-pruebas → dev-backend / dev-frontend)
**Por tandas**, en este orden y salteando las que la tarea no tenga: (1) dominio (Go, pruebas de tabla), (2) integración (SQLite, API, adaptadores, golden), (3) pantalla (Vitest y Playwright). Cada tanda hace los pasos 1 a 3 antes de empezar la siguiente.
- Cada tanda usa un **subagente nuevo** de qa-pruebas y de dev-*: no se continúa el de la tanda anterior (así el contexto no se acumula).
- Las tandas van **en cadena** (§3): qa-pruebas de la tanda N+1 corre a la vez que dev-* de la tanda N. Si la tarea tiene backend y frontend, las dos cadenas corren a la vez (la de pantalla arranca con la API de su tanda ya en verde o con su contrato escrito en `02-plan.md`).
- El encargo nombra la tanda, los archivos a leer y a tocar, las secciones de `02-plan.md` y los IDs del documento maestro que hacen falta.
- Al cerrar cada tanda, anotar en `03-implementacion.md` qué quedó hecho; la siguiente arranca desde esa bitácora.
- En modo B: hacer las tandas igual, una por vez.

1. qa-pruebas escribe las pruebas de la tanda. Correrlas y comprobar que **fallan por el motivo correcto** (no por un error de compilación ajeno).
2. dev-* implementa lo mínimo para ponerlas en verde, respetando la arquitectura hexagonal y las reglas de `CLAUDE.md`.
3. Refactor con las pruebas en verde.
4. `make test` al cerrar cada tanda (y `make lint` al final). **Tandas de pantalla** (el diff no toca `backend/`): `make test-frontend` (Vitest, eslint y svelte-check) en vez de `make test`; `make test` completo y `make lint` se corren una sola vez, en F5 (decisión del Dueño, 2026-12-17). Capturas: solo los estados que la tanda cambia, no `make capturas-diseno` entero. Mientras se itera, se corren solo los paquetes tocados (`go test ./internal/<módulo>/...`, `pnpm vitest run <archivo>`).
   - Playwright en F3 y en las correcciones de F4: **solo las specs tocadas o afectadas**, con `make test-e2e SPEC="e2e/<a>.spec.ts e2e/<b>.spec.ts"`. En F5 de una pantalla tampoco se corre la suite entera, salvo que el núcleo cambie (sección F5).
   - **Un solo `make test-e2e` a la vez** en la máquina (usa puertos fijos desde 7171 y recompila la interfaz embebida): lo corre el orquestador o un único subagente. Lo garantiza un candado (`scripts/agentes/candado.sh`): si ya hay otra corriendo en la PC, `make test-e2e` espera su turno.
5. Bitácora en `03-implementacion.md`: qué prueba, rojo → verde, desvíos.
- Si el plan aprobado tiene que cambiar **en algo que el Dueño vería** (alcance, tablas, teclas, mensajes, dependencias nuevas) → parada (motivo C).
- Dependencias nuevas fuera del stack de `CLAUDE.md` → ADR + parada.

### F4 — Revisión (revisores según matriz, en paralelo)
1. Armar la lista de revisores con la matriz (sección 6) sobre `git diff --name-only <commit-base>` y el contenido.
2. A cada revisor especialista se le pasa: ID, `02-plan.md`, su checklist y **solo el diff de sus rutas** (`git diff <commit-base> -- <rutas del revisor>`), nunca el diff entero si no toca su dominio. `revisor-alcance` recibe `git diff --stat <commit-base>` y el diff acotado a archivos de código/config. Cada uno devuelve hallazgos con el formato de la sección 7.
   Los revisores **devuelven sus hallazgos en la respuesta**; no escriben archivos. No hay `04-revision-<rol>.md`: el único archivo es `04-revision.md`.
3. El orquestador consolida en `04-revision.md` y decide:
   - `BLOQUEANTE` o `IMPORTANTE` → volver a F3 para corregir; después, **solo el revisor que lo marcó** revisa la corrección.
   - `MENOR` → se corrige si es barato o queda anotado.
4. Máximo **2 rondas**. Si sigue habiendo bloqueantes → parada (motivo D). No hay ronda 3.
   - La ronda 2 no es otra revisión completa: cada revisor que marcó algo recibe **solo el diff de la corrección** (`git diff <commit de la ronda 1>`) y contesta si su hallazgo quedó resuelto y si la corrección rompió algo de su dominio. No se buscan hallazgos nuevos en código que la corrección no tocó.
   - Las correcciones de backend y de frontend de una misma ronda van en paralelo (sección 3).

### F5 — Verificación (verificador)
Salida: `05-verificacion.md`. Corre y resume:
- `make test` (siempre), `make lint` (siempre), `make test-e2e` (si la tarea toca la caja y ya existe el frontend, desde T-PC1-08). `make test` y `make lint` pueden correr a la vez; `make test-e2e` va solo, después (la carga de otras corridas hace fallar las specs del lector).
- **Tareas de pantalla** (el diff no toca `backend/`; decisión del Dueño, 2026-12-17): la e2e de F5 es la de las specs afectadas, no la suite entera. Specs que corre F5 en una pantalla: `python3 scripts/agentes/specs_afectadas.py <commit-base> <ID>` (las del diff, las que nombran `02-plan.md` y `03-implementacion.md` y las de la familia de cada archivo; `TODAS` si toca el núcleo: teclado, marco, cliente de la API, estilos, `config/`, ayudas de e2e cambiadas o el backend). Se corre `make test-e2e SPEC="<lo que imprime>"`, o la suite entera si imprime `TODAS`; si no imprime nada, «e2e: no aplica (sin specs afectadas)». La suite entera la corren el CI de GitHub en cada `main` que se sube y el cierre de etapa. La evidencia de `05-verificacion.md` es esa corrida en verde, con la salida del script.
- `make test-e2e` entera reparte las specs en 3 partes en paralelo, cada una con su backend (`E2E_PARTES`; unos 6 minutos). Si falla una spec: se corrige, se repite **esa spec** (`make test-e2e SPEC=…`) hasta que pase y recién entonces se repite la corrida de F5 (la suite entera o las specs afectadas) **una vez más**.
- `python3 scripts/agentes/guardarrailes.py --base <commit-base>`.
- `python3 scripts/agentes/trazabilidad.py --tarea <ID>`: cada RF/CP de la tarea con al menos una prueba que lo cita.
- Checklist `.agents/checklists/terminado.md` (sección 12 del documento maestro + `CLAUDE.md`).
- Criterio *Acepta* del plan: cómo lo prueba el Dueño a mano, en pasos.
Si algo falla → volver a F3 (cuenta como ronda de F4).

### F6 — Documentación (documentador)
- Entrada en `CHANGELOG.md` (sección "Sin publicar") con el ID de la tarea.
- Ayuda `H` / `config/atajos.json` si la tarea agrega teclas (las de etapas posteriores, deshabilitadas).
- ADR en `docs/decisiones/NNNN-*.md` si hubo una decisión técnica. Si la decisión cambia una regla, actualizar el archivo de su tema en `.claude/rules/` (y `CLAUDE.md` solo si cambia su línea), con el enlace al ADR.
- **Skills al día:** si hubo ADR o propuesta aplicada, buscar en `.agents/skills/` y `.agents/roles/` lo que la contradiga (`grep` por los términos que cambiaron) y corregirlo en el mismo cierre. Una skill vieja hace que la próxima tarea arranque mal.
- Propuestas al documento maestro en `docs/propuestas/` (nunca editarlo).
- `06-cierre.md` con el mensaje de commit propuesto.

### F7 — Cierre
**🛑 PARADA 2 — Cierre.** Presentar al Dueño:
- Qué se hizo (3–6 líneas) y qué quedó fuera.
- Evidencia: pruebas y comandos en verde (números).
- Pasos `[Persona]` pendientes y cómo probar a mano el criterio *Acepta*.
- Mensaje de commit propuesto: `T-PC1-05: catálogo y proveedores por API`.
- "¿Tildo la tarea y hago el commit?"

Con el "sí":
1. Tildar la tarea en `docs/PLAN_IMPLEMENTACION.md` (`- [ ]` → `- [x]`). Si queda un paso `[Persona]` pendiente, no se tilda: se anota en `ESTADO.md` como `cerrada salvo [Persona]`.
2. `git add` de los archivos de la tarea (nunca `git add -A` a ciegas: revisar `git status`).
3. `git commit` con el mensaje aprobado (en español, imperativo, con el ID).
4. `ESTADO.md` → `fase: cerrada`.
5. **Nunca `git push`** salvo que el Dueño lo pida.
---

## 6. Matriz de revisores

`revisor-alcance` y `verificador` participan **siempre**. `disenador` (trabajo C, comparación lado a lado) participa siempre que el diff cambie algo visible en `frontend/src/`. Los demás, si el diff toca:

| Revisor | Rutas | O el contenido menciona |
| :--- | :--- | :--- |
| `revisor-dinero` | `internal/shared/dinero`, `internal/pos`, `internal/contabilidad`, `internal/pagos`, cálculos en `frontend/src/**` | importes, `Centavos`, `Milesimas`, redondeo, prorrateo, pesable, vuelto, recargo, descuento |
| `revisor-datos` | `backend/migrations/`, `**/sqlite*`, `**/repositorio*`, outbox, auditoría | `CREATE TABLE`, `INSERT`, `UPDATE`, transacciones, índices |
| `revisor-pagos` | `internal/pagos`, `internal/pos` (cobro), outbox | `INTENTO_COBRO`, `IntentoCobro`, `external_reference`, idempotencia, `PAGO`, terminal |
| `revisor-fiscal` | `internal/fiscal` | ARCA, CAE, comprobante, CUIT, NC, `CondicionIVAReceptorId` |
| `revisor-seguridad` | `internal/shared` (cripto, usuarios, logs, config), `cmd/server`, `scripts/` | secreto, token, clave, PIN, Argon2, AES, `slog`, `Listen`, auditoría |
| `revisor-caja` | `frontend/src/teclado`, vistas de caja, `config/atajos.json`, **cualquier `.svelte` o `app.css`** (diseño «POS desde cero») | atajos, modo, lector, modal, sonido, mensajes al usuario, clases, colores |
| `revisor-pruebas` | `internal/shared/dinero`, `internal/pagos`, `internal/fiscal`, cobro y estados en `internal/pos`, outbox, `backend/migrations/` | tarea de **riesgo alto** (ver abajo) |
| `revisor-rendimiento` | búsqueda del catálogo, consultas de informes, vista principal de caja | `SELECT` nuevo sobre tablas de registro, búsqueda, listados |

**Riesgo alto:** una tarea es de riesgo alto si toca dinero (`shared/dinero`, cálculos de cobro), cobros o pagos, fiscal, máquinas de estados, outbox, migraciones, cripto o secretos. En esas tareas `revisor-pruebas` participa siempre. Se anota `Riesgo: alto` en `ESTADO.md` al terminar F2.

`auditor-etapa`, `cajero-simulado` y `revisor-rendimiento` corren juntos **una vez por etapa**, en el flujo `cierre-etapa`: no frenan cada tarea. Para revisar una parte suelta, flujo `auditar`.

Ante la duda, se incluye el revisor: una revisión de más es barata; un error de dinero o fiscal no.

---

## 7. Formato de hallazgos

En `.agents/plantillas/hallazgos.md` (archivo corto aparte: los revisores leen solo eso, no este protocolo).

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

## 11. Pantallas: primero el diseño, después el código

El diseño vigente es el lienzo **«POS desde cero»** (aprobado por el Dueño el 2026-12-23): `docs/diseno/desde-cero/`. Reemplaza a «Mostrador» y «Almacén». Cómo se usa: skill `diseno-pantallas`.

- Una pantalla con lámina se programa igual a la lámina. «Parecido» no alcanza: cada diferencia se corrige o se lista para el Dueño.
- Una pantalla o un estado **sin lámina** se dibuja primero (rol `disenador`, flujo `disenar`) y se aprueba antes de programar.
- **Caja, cobro, ofertas y cierre los aprueba solo el Dueño.** Las demás también, salvo que delegue la decisión: en ese caso se le lista lo que se decidió.
- **Gana el lienzo, también sobre el backend** (Dueño, 2026-12-23): si la lámina dibuja algo que el backend no tiene, se programa el backend; no se recorta la pantalla. No se negocian: seguridad, PIN, idempotencia, centavos y que el cajero no vea costos.

---

## 12. Ahorro de contexto

- **`CLAUDE.md` ya viene cargado:** no se relee, tampoco en los subagentes. El detalle está en `.claude/rules/<tema>.md` y se carga solo al leer o editar un archivo del tema; para planificar sin abrir código, leer la del tema.
- **Este protocolo se lee por partes:** al empezar, §1, §4 y §8; después, solo la fase en curso. Ejemplo: `sed -n '/^### F3/,/^### F4/p' .agents/ORQUESTADOR.md`.
- **Primero buscar, después leer:** ubicar con `grep` y leer solo ese tramo. Los archivos grandes (`docs/analisis-funcional.md`, `docs/PLAN_IMPLEMENTACION.md`, `CHANGELOG.md`) nunca se leen enteros.
- **Skills:** solo las que tocan los archivos del encargo, y una vez por sesión.
- **Salidas largas** (pruebas, lint, diff): a un archivo temporal, y al chat solo el resumen y los errores.
- **Subagentes** para lo que obligue a leer mucho y devolver poco. Un cambio de pocos archivos se hace directo: cada subagente arranca de cero y cuesta su propio contexto.
- **Lo que se aprende se escribe una sola vez**, en el documento del tema; en los demás va un enlace.
