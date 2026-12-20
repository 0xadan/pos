# Propuesta 0064 — Registrar la PC del local (Elipos 4210) y cerrar el pendiente 9

- Estado: aprobada (2026-12-20) — aplicada en v3.19 del maestro
- Detectada en: conversación con el Dueño (2026-12-20)
- Sección del documento maestro: 10.3 (Decisiones del Dueño) y 10.6 (Pendientes Abiertos, ítem 9)

## Motivo
El Dueño informó el equipo real de la caja: **Elipos 4210 · Intel Core i5-4210U · 4 GB de RAM · 128 GB SSD · pantalla táctil**.

Esto cierra parcialmente el pendiente 9 de §10.6 y corrige dos suposiciones que figuraban en documentos técnicos (`docs/decisiones/0001-interfaz-pc.md`, `revisor-rendimiento.md` y `0070-diagnostico-puesta-en-marcha.md`), donde se asumía *"8 GB de RAM y disco HDD"*:
- **RAM real: 4 GB** (la mitad de los 8 GB supuestos). Hay que medir con rigor `RNF-02` (backend + Tauri/WebKitGTK) en la PC real; se recomienda usar un escritorio liviano (por ejemplo Linux Mint Xfce).
- **Disco real: 128 GB SSD** (no HDD). Mejora el arranque y los `COMMIT` de SQLite, pero obliga a vigilar el espacio ocupado por backups locales, fotos y logs.
- **Resolución:** queda pendiente de confirmar (`1366×768` vs `1024×768`, panel capacitivo o resistivo).
- **Sistema operativo confirmado (2026-12-20):** **Linux Mint Xfce** (versión exacta a confirmar).

## Texto actual
En `10.6 Pendientes Abiertos`:
> 9. RAM total y modelo de la PC del local (para RNF-02).

En `10.3 Decisiones del Dueño (registro)`:
> | 15/12/2026 | Payway sale del alcance: las tarjetas van por MP Point o en modo Manual (reemplaza la decisión del 27/11/2026). |

## Texto propuesto
En `10.6 Pendientes Abiertos`:
> 9. ~~RAM total y modelo de la PC del local (para RNF-02).~~ **Resuelto (2026-12-20):** Elipos 4210 (todo en uno táctil, Intel Core i5-4210U, 4 GB RAM, 128 GB SSD, Linux Mint Xfce). Falta confirmar la resolución real de pantalla y validar RNF-02 (RAM de backend + Tauri/WebKitGTK sobre 4 GB) al instalar.

En `10.3 Decisiones del Dueño (registro)` (agregar al final de la tabla):
> | 20/12/2026 | PC del local confirmada: Elipos 4210 táctil, Intel Core i5-4210U, 4 GB de RAM, 128 GB SSD y Linux Mint Xfce (reemplaza la suposición de 8 GB y HDD; pendiente 9 de 10.6). |

## Impacto
- Requisitos / CP: **RNF-02** (medir RAM en 4 GB reales; preferir escritorio liviano como Linux Mint Xfce) y **RNF-01** / **RNF-15** (SSD en lugar de HDD). Si la pantalla resultara `1024×768`, revisar el encuadre de las pantallas diseñadas para `1280×720`–`1920×1080`.
- Tareas del plan: validación final en la PC del local (**T-PC6-08** / medición de RAM de **T-PC1-26**).
- Documentos relacionados: `docs/decisiones/0001-interfaz-pc.md` (tabla `Datos de la PC` actualizada con estos datos). Cuando se apruebe, también conviene actualizar la descripción de `.agents/roles/revisor-rendimiento.md` (y regenerar con `scripts/agentes/generar.py`) y `docs/decisiones/0070-diagnostico-puesta-en-marcha.md`.
- Código ya hecho: sin cambios.

## Alternativas
- Ampliar la PC a 8 GB de RAM si la medición real de `RNF-02` con Linux Mint + Tauri/WebKitGTK queda por encima del 50 % de la RAM libre en reposo.
- Usar Linux Mint Xfce o Chromium en kiosco como plan B (ya previsto en ADR 0001) si WebKitGTK consumiera demasiado en 4 GB.
