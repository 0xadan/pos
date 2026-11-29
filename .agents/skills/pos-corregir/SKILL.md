---
name: pos-corregir
description: "Corrige un error encontrado (en la caja, en una prueba o en el piloto) reproduciéndolo primero con una prueba que falla, sin ampliar el alcance, con revisión y verificación. Se invoca a pedido: /pos-corregir (Antigravity), $pos-corregir (Codex)."
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/corregir.md. No editar a mano: editá la fuente y regenerá. -->

> **Argumento:** <descripción del error y, si se sabe, la tarea o RF relacionado>. Es lo que el usuario escribió al invocar esta skill; donde dice `<argumento>`, usá ese valor. Si falta y hace falta, preguntalo (o usá `pos-siguiente`).

# Corregir: <argumento>

1. **Entender.** Ubicá qué requisito (RF/RN/CP) o regla de `CLAUDE.md` se incumple. Si el comportamiento esperado no está en el documento maestro, preguntá cuál es antes de tocar nada.
2. **Registro.** Si pertenece a una tarea abierta, usá su `docs/tareas/<ID>/`. Si es de una tarea cerrada, creá `docs/tareas/FIX-<AAAAMMDD>-<tema>/` con `ESTADO.md`.
3. **Reproducir.** `qa-pruebas` escribe una prueba que falla mostrando el error (citando el ID del requisito). Mostrá el rojo.
4. **Plan corto.** Si el arreglo toca más de 3 archivos, cambia datos, migraciones o algo visible → 🛑 mostrá el plan y esperá aprobación. Si es chico e interno, seguí.
5. **Arreglar** (`dev-*`) hasta verde, sin "aprovechar" para otras mejoras.
6. **Revisar** con los revisores de la matriz y **verificar** (`make test`, `make lint`, guardarraíles).
7. **🛑 Cierre:** qué era, por qué pasaba, cómo se probó, mensaje de commit (`T-PC1-10: corrige agrupación con precio distinto` o con el ID de la tarea original). Entrada "Corregido" en el CHANGELOG.
