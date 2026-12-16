# T-PC6-17 — Revisión

Revisores: alcance, seguridad, fiscal

## Ronda 1 (sobre 1310890)
| Revisor | Veredicto | Hallazgos |
| :--- | :--- | :--- |
| alcance | APROBADO | MENOR: tilde del plan → en F7. MENOR: A9 solo en el plan → sumado a `01-analisis.md`. |
| seguridad | APROBADO | BAJO: `Environment="POS_ARCA=…"` con comillas no se leía y una reinstalación bajaba a `homologacion` → se acepta la forma con comillas (prueba A5). Informativo: el cambio a `produccion` no pide confirmación extra (exige escribirlo o la variable explícita). |
| fiscal | APROBADO con IMPORTANTE | IMPORTANTE: al cambiar de modo, la salida mandaba a `primer-arranque.sh` (que no reinicia) → ahora dice «Reiniciá el servicio… sudo systemctl restart pos.service» (prueba A1). MENOR: runbook decía que solo `produccion`/`homologacion` arrancan → corregido con `falso` y «el modo se cambia solo con el instalador». MENOR: comillas en la unidad → corregido. MENOR: la pregunta ofrecía `falso` → ahora solo `homologacion` o `produccion` (`falso` sigue por variable). |

## Ronda 2 (sobre e75d4d9, solo el diff de la corrección)
| Revisor | Veredicto | Notas |
| :--- | :--- | :--- |
| fiscal | APROBADO | Los 4 hallazgos resueltos; la corrección no rompe nada. MENOR opcional: si nunca se corrió `primer-arranque.sh`, el mensaje de reinicio debía recordarlo → sumado al mensaje. |

Sin BLOQUEANTE ni IMPORTANTE abiertos.
