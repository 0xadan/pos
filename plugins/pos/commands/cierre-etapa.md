---
description: "Verifica si una etapa (PC-1…PC-6, AND-1…AND-3) cumple su criterio de cierre de la sección 9 del documento maestro antes de empezar la siguiente — tareas tildadas, escenarios de la etapa en verde, trazabilidad y pasos [Persona]."
argument-hint: "<etapa, ej. PC-1>"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/cierre-etapa.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Cierre de la etapa $ARGUMENTS

Regla de oro: **no empezar una etapa hasta cerrar el criterio de la anterior.**

1. Leé el criterio de cierre de $ARGUMENTS en la sección 9 del documento maestro y la lista de RF de la etapa.
2. `python3 scripts/agentes/estado.py --etapa $ARGUMENTS`: ¿todas las tareas tildadas? ¿alguna `cerrada salvo [Persona]`?
3. `python3 scripts/agentes/trazabilidad.py --etapa $ARGUMENTS`: RF y CP de la etapa sin prueba.
4. `make test`, `make lint`, `make test-e2e`.
5. **Auditoría de la etapa** (los tres son de solo lectura; `auditor-etapa` y `cajero-simulado` en paralelo, `revisor-rendimiento` **después**, con la máquina sin otra carga, para no medir de más):
   - `auditor-etapa` → `docs/tareas/AUDITORIA-$ARGUMENTS.md`.
   - `cajero-simulado` → recorridos de jornada, errores del cajero, cortes y uso solo con mouse o táctil.
   - `revisor-rendimiento` → medidas contra RNF-01 y RNF-02 con la CPU limitada.
6. Cada hallazgo `BLOQUEANTE` o `IMPORTANTE` se corrige con el flujo `corregir` (prueba que falla primero) antes de cerrar la etapa; los `MENOR` quedan en la auditoría y las sugerencias sin regla en el maestro van a `docs/ideas.md`.
7. Separá lo que se verifica con pruebas de lo que solo puede verificar el Dueño (por ejemplo, "una semana registrando todas las ventas"). Por decisión del Dueño (plan, "Validación física final"), lo físico y lo que usa servicios reales **no bloquea** la etapa: se lista en `CIERRE-$ARGUMENTS.md` → "Para la validación final".
8. Escribí `docs/tareas/CIERRE-$ARGUMENTS.md` con el resultado y mostrá: ✅ cumplido / ❌ falta, con la lista.
**En modo backend** (`python3 scripts/agentes/autonomia.py valor modo` dice `backend`; `.agents/ORQUESTADOR.md` §12.2) el cierre es el del backend de la etapa:
- Paso 2: valen como cerradas las tareas `cerrada salvo [Frontend]`; las de `fuera_de_backend` no cuentan.
- Paso 3: la trazabilidad se mira sobre las pruebas de Go; lo que falta en pantalla tiene que figurar en `docs/tareas/FRONTEND-PENDIENTE.md`.
- Paso 4: `make test-e2e` entera una vez (las pantallas que ya existen tienen que seguir andando).
- Paso 5: sin `cajero-simulado`. El `auditor-etapa` revisa además que cada «Contrato de la API» coincida con las rutas del código.
- Paso 9: el tag es `backend-$ARGUMENTS` en minúsculas (`backend-pc-4`); `etapa-…` se pone cuando la etapa tenga sus pantallas.

9. Con todo ✅: `git tag -a etapa-$ARGUMENTS -m "Cierre de $ARGUMENTS"` (minúsculas en el nombre: `etapa-pc-2`). No declares cerrada la etapa sin la confirmación del Dueño (en modo autónomo, del Dueño delegado).
