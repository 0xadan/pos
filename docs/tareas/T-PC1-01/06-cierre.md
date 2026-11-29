# Cierre — T-PC1-01 Repositorio y esqueleto

## Qué se hizo
- `CHANGELOG.md` creado con la sección "Sin publicar" y la entrada de T-PC1-01.
- `docs/decisiones/README.md`: índice de ADR. `0001` queda reservado para la interfaz de PC (T-PC1-08).
- `docs/decisiones/0003-estructura-backend.md` (aceptada): estructura `backend/`, variables `POS_*`, módulo `pos/backend`, logs, servidor. Anota que `backend/migrations/` llega en T-PC1-03 y deja como deuda abierta la validación de `Host`/`Origin` (DNS rebinding), que se resuelve antes de la primera ruta con efectos (T-PC1-03/04).
- `CLAUDE.md`, sección Stack: Go 1.27.4 y staticcheck 2026.2.2 (`honnef.co/go/tools` v0.8.2). Se anotó que las demás librerías se fijan al incorporarlas, con aprobación del Dueño.
- `make agentes` corrido: `AGENTS.md` y los adaptadores regenerados.

## Qué quedó fuera
- El ADR de estructura quedó como 0003: el 0002 está reservado por el plan para la detección de transferencias (T-PC2-01).
- Validación de `Host`/`Origin`: deuda del ADR 0003, para T-PC1-03/04.
- Atajos (`config/atajos.json`) y ayuda `H`: no cambian en esta tarea (T-PC1-11).
- Documento maestro: sin cambios. No hubo propuestas (`docs/propuestas/` sin archivos nuevos).
- Plan: sin tildar; lo tilda el orquestador con la aprobación del Dueño.

## Entrada de CHANGELOG
```markdown
- T-PC1-01: el programa del POS ya arranca en la PC y responde en `http://127.0.0.1:7070/salud`, solo desde la misma máquina. Todavía no hay pantallas ni ventas: es la base sobre la que se construye el resto. Si la carpeta de datos `/var/lib/pos` no existe, el programa no arranca y avisa.
```

## Mensaje de commit propuesto
```text
T-PC1-01: esqueleto del backend con config y /salud
```

## Pasos [Persona]
- (ninguno)

## Aprobación
- Dueño aprobó: sí (2026-11-29) · Commit: el que lleva este registro (`T-PC1-01: …`)
