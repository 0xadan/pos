# F5 — Verificación (verificador)

Parte de `.agents/ORQUESTADOR.md`; los § son los de su índice. Si delegás: `delegar.md` (§3).

Salida: `05-verificacion.md`. Corre y resume:
- `make test` (siempre), `make lint` (siempre), `make test-e2e` (si la tarea toca la caja y ya existe el frontend, desde T-PC1-08). `make test` y `make lint` pueden correr a la vez; `make test-e2e` va solo, después (la carga de otras corridas hace fallar las specs del lector).
- **Tareas de pantalla** (el diff no toca `backend/`; decisión del Dueño, 2026-12-17): la e2e de F5 es la de las specs afectadas, no la suite entera. Specs que corre F5 en una pantalla: `python3 scripts/agentes/specs_afectadas.py <commit-base> <ID>` (las del diff, las que nombran `02-plan.md` y `03-implementacion.md` y las de la familia de cada archivo; `TODAS` si toca el núcleo: teclado, marco, cliente de la API, estilos, `config/`, ayudas de e2e cambiadas o el backend). Se corre `make test-e2e SPEC="<lo que imprime>"`, o la suite entera si imprime `TODAS`; si no imprime nada, «e2e: no aplica (sin specs afectadas)». La suite entera la corren el CI de GitHub en cada `main` que se sube y el cierre de etapa. La evidencia de `05-verificacion.md` es esa corrida en verde, con la salida del script.
- `make test-e2e` entera reparte las specs en 4 partes en paralelo, cada una con su backend (`E2E_PARTES`; unos 15 minutos). Si falla una spec: se corrige, se repite **esa spec** (`make test-e2e SPEC=…`) hasta que pase y recién entonces se repite la corrida de F5 (la suite entera o las specs afectadas) **una vez más**.
- `python3 scripts/agentes/guardarrailes.py --base <commit-base>`.
- `python3 scripts/agentes/trazabilidad.py --tarea <ID>`: cada RF/CP de la tarea con al menos una prueba que lo cita.
- Checklist `.agents/checklists/terminado.md` (sección 12 del documento maestro + `CLAUDE.md`).
- Criterio *Acepta* del plan: cómo lo prueba el Dueño a mano, en pasos.
Si algo falla → volver a F3 (cuenta como ronda de F4).
