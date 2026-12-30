# §3 — Modos de ejecución

Parte de `.agents/ORQUESTADOR.md`; los § son los de su índice.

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
