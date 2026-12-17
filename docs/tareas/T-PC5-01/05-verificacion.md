# Verificación — T-PC5-01
- `make lint`: verde (go vet, staticcheck, eslint, svelte-check 0 errores).
- `make test`: sin fallas nuevas tras la ronda de corrección (Go, Vitest, kit de agentes 23 pruebas, medir-ram e instalación ok). Preexistentes ajenas de main: ver ESTADO de la corrida (pos.db-wal, TestCien_CortesOutboxCeroDuplicados bajo carga).
- Sin e2e: modo backend (pantalla diferida a FRONTEND-PENDIENTE.md).
- Ronda 1 de F4 (4 revisores, 0 bloqueantes) corregida: Modificar con TieneVentas dentro de la transacción, bordes precio==normal, CRUZADA vencida no revive, tope CantidadMinima, aviso_id.
- No hecha: prueba de «PIN ausente del log» (menor).

## Pantalla (modo frontend, carril c3, 2026-12-17)
- `make test`: verde (salida 0): Go 105 paquetes ok, Vitest 157 archivos / 4177 pruebas, kit de agentes 71, instalación ok (commit c9da3d9f).
- `make lint`: verde (go vet, staticcheck, eslint, svelte-check 1034 archivos, 0 errores, 0 avisos).
- `make test-e2e` completo: 1.ª corrida 558 ok y 2 rojas (`caracterizacion-devolucion-errores` y `modales-diseno-d`: el ✕ nuevo del error de devolución entraba en el texto del aviso); corregido en 37cddee7 (✕ como contenido CSS), esas specs 21/21; 2.ª corrida entera: 210 + 167 + 189 = 566 ok, 0 rojas.
- `make test-frontend` tras la corrección: 157 / 4177 verde, svelte-check 0 errores.
- O3 (lector): `ofertas.spec.ts` «RN-15 AD-6» cubre buscador, precio, título y modal de terminar; en la lista el lector se ignora sin sonido.
- Escenarios `@PC-5` HU-11 «La oferta se aplica en caja», «Venta cruzada con piso de margen», «No se guarda una oferta por debajo del piso» y CP-26, CP-59, CP-60, CP-61: en `e2e/caja-ofertas.spec.ts` y `e2e/ofertas.spec.ts`.
