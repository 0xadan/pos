# `.agents/` — fuentes del kit de agentes

Guía de uso: `docs/agentes/GUIA.md`.

| Carpeta / archivo | Qué es |
| :--- | :--- |
| `ORQUESTADOR.md` | Protocolo de fases, paradas, matriz de revisores, formato de hallazgos |
| `roles/` | Los roles (subagentes) |
| `flujos/` | Los comandos `/pos:…` (`{{ARGUMENTOS}}` es lo que se escribe al invocarlos) |
| `skills/<nombre>/` | Skills de dominio (formato Agent Skills) |
| `plantillas/` | Plantillas del registro de tareas, ADR, propuestas |
| `checklists/` | Definición de terminado |
| `config/agentes.json` | Modelos, herramientas y parámetros de guardarraíles |
| `adaptadores/claude/hooks/` | Hooks del plugin de Claude Code |
| `.generado.json` | Lista de archivos generados (la usan el generador y los hooks). **No se edita** |

Después de editar: `python3 scripts/agentes/generar.py` y `make plugin`.
