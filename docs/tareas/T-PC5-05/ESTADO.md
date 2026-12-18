# Estado — T-PC5-05 Visor cliente

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | — (integrar a main) |
| Plan aprobado | sí (Dueño delegado, 2026-12-17, sin cambios; 4 observaciones anotadas) · Cierre: APROBADO (Dueño delegado, 2026-12-17) |
| Commit base | 6eedd0a1 |
| Etapa | PC-5 |
| Modo | frontend (nivel 4, carril c1, motor claude) |
| Riesgo | bajo-medio (solo lectura, sin migración) |
| Diseño | aprobado (Dueño, 2026-12-16); referencia: ../pos-rediseno/almacen/project/Visor*.dc.html |
| Zona | pantalla-visor-cliente |
| Revisores | alcance, caja, pruebas, dinero; disenador (comparación, 2 rondas) |

## Decisiones tomadas en la tarea (Dueño delegado)
- Ajustes del ticket como `descuento_centavos` (≤ 0) y `recargo_centavos` (≥ 0), sin descripción; `items` sin líneas AJUSTE ni suprimidas.
- Flag apagado (404 `visor_apagado`): mensaje del backend en el molde de «Sin conexión» (sin artboard; diferencia para el Dueño).
- Último ítem destacado = última fila (con agrupación RF-60 puede no ser la que cambió: diferencia para el Dueño).

- «¡Gracias!» solo si el QR aprobado cubre el total o el ticket ya quedó vacío (pago mixto: solo se quita el aviso). Una venta abierta sin ítems se ve como «¡Bienvenido!».
- El backend e2e trae `visor_cliente_enabled` encendido (`frontend/e2e/servidor.sh`): el flag no se edita desde Configuración ni se aplica en caliente (no es «instante»).

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-16 | Claude Code (carril c3) | F3-F7 | Backend cerrado salvo [Frontend] |
| 2026-12-17 | Claude Code (carril c1, motor claude) | F1-F2 | Retomada en modo frontend; zona pantalla-visor-cliente; plan de pantalla APROBADO (Dueño delegado) |
| 2026-12-17 | Claude Code (carril c1, motor claude) | F3 | Tanda 0 (backend): descuento/recargo aparte, sin líneas internas; Go verde (TestVisor 5/5) |
| 2026-12-17 | Claude Code (carril c1, motor claude) | F3 | Tanda 1 (pantalla): vista, store, lib y Vitest; make test-frontend verde (4102) |
| 2026-12-17 | Claude Code (carril c1, motor claude) | F3 | Tanda 2: e2e `visor-cliente.spec.ts` 3/3; flag encendido en la config del backend e2e (`servidor.sh`), apagado simulado con 404 |
| 2026-12-17 | Claude Code (carril c1, motor claude) | F4-F5 | Revisores (alcance, caja, pruebas, dinero) + disenador; ronda 1 corregida; e2e completo 546/546 |
| 2026-12-17 | Dueño delegado (fable) | F7 | Cierre APROBADO, sin cambios; tilde en el plan |
