# `.agents/` — núcleo neutral del kit multiagente

Todo lo de esta carpeta es independiente de la herramienta. Guía de uso: `docs/agentes/GUIA.md`.

| Carpeta / archivo | Qué es | ¿Se edita? |
| :--- | :--- | :--- |
| `ORQUESTADOR.md` | Protocolo de fases, paradas, matriz de revisores, formato de hallazgos | sí |
| `roles/` | Los 21 roles (subagentes) en formato neutral | sí |
| `flujos/` | Los 20 comandos en formato neutral (`{{ARGUMENTOS}}`) | sí |
| `skills/<nombre>/` | Skills de dominio (formato Agent Skills) | sí |
| `skills/pos-*/` | Comandos convertidos a skills | **no** (generado) |
| `agents/` | Subagentes de Antigravity | **no** (generado) |
| `rules/` | Reglas de Antigravity que se activan por tipo de archivo | sí |
| `plantillas/` | Plantillas del registro de tareas, ADR, propuestas | sí |
| `checklists/` | Definición de terminado | sí |
| `config/agentes.json` | Destinos (Claude Code y Antigravity), modelos, herramientas, parámetros de guardarraíles | sí |
| `config/autonomia.json` | Hasta dónde trabajan los agentes sin el Dueño: nivel, límite, modo, carriles (`/pos:autonomia`) | sí |
| `adaptadores/claude/hooks/` | Hooks del plugin de Claude Code | sí |
| `.generado.json` | Lista de archivos generados (la usan el generador y los hooks) | **no** |

Después de editar: `python3 scripts/agentes/generar.py`.
