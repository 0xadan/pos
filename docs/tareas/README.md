# Registro de tareas

Una carpeta por tarea del plan (`T-PC1-05/`), por corrección (`FIX-20261203-vuelto/`) o por cierre de etapa (`CIERRE-PC-1.md`).

| Archivo | Fase | Lo escribe |
| :--- | :--- | :--- |
| `ESTADO.md` | todas | orquestador — **traspaso entre agentes y herramientas** |
| `01-analisis.md` | F1 | analista-requisitos |
| `02-plan.md` | F2 | arquitecto + qa-pruebas (aprobado por el Dueño) |
| `03-implementacion.md` | F3 | qa-pruebas + dev-* |
| `04-revision.md` | F4 | revisores (consolida el orquestador) |
| `05-verificacion.md` | F5 | verificador |
| `06-cierre.md` | F6–F7 | documentador |
| `persona.md` | — | guía de la parte [Persona] y su resultado |

Plantillas en `.agents/plantillas/`. Protocolo en `.agents/ORQUESTADOR.md`. **Nunca** se guardan secretos acá.
