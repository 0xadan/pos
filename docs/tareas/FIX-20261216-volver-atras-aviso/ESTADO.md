# Estado — Volver atrás borraba ventas sin avisar

Fase actual: cerrada (Dueño, 2026-12-16) · rama `corregir/outbox-carriles` · flujo corregir

- **Qué era:** `restaurar-backup` (con y sin `--volver-atras`) reemplazaba la base sin decir que había ventas, facturas con CAE o movimientos de cuenta posteriores al backup (RF-74).
- **Prueba:** `cmd/server/restaurarbackup_perdidas_test.go`.
- **Arreglo:** `cmd/server/restaurarbackup_perdidas.go`. Compara registro por registro la base actual con la del backup ya descifrado (las facturas, desde que tienen número), muestra las cantidades y pide escribir VOLVER. Si no se pierde nada, no pregunta: la vuelta atrás automática de `actualizar.sh` no cambia.
- **Límite:** `volver-atras.sh` corre el programa de la versión a la que se vuelve. El aviso sale cuando esa versión ya lo trae.
