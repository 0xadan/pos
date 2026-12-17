# Estado — T-PC5-10 Asistente IA: consultas

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 (pantalla) — tandas 0 a 4 hechas; esperando zona caja para la tanda 5 |
| Próximo paso | Tanda 5 (zona `caja`, hoy de T-PC5-08): `reservar.py zona tomar caja T-PC5-10`; luego menú «Otros» en `CajaPC.svelte`, `modalesCaja`, `e2e/asistente.spec.ts` (aún no escrita), CHANGELOG, tilde, FRONTEND-PENDIENTE, comparación con los PNG de Almacén, revisión F4 y cierre. `ModalAsistente.svelte` expone `confirmar()` y recibe `onCerrar` y `onIrAConfiguracion`. |
| Plan aprobado | sí (Dueño delegado, vuelta 2, 2026-12-15) · Plan aprobado: sí (Dueño delegado, vuelta 2) para `02-plan-pantalla.md` |
| Commit base | 5b02f987b1aa8db152252e1ce189b668ea657e07 |
| Etapa | PC-5 |
| Marcas | ninguna (pantalla diferida: [Frontend]) |
| Modo | backend (nivel 4) |
| Riesgo | alto (migración, clave de IA, proveedor externo) — abogado del diablo hecho |
| Diseño | aprobado (Dueño, 2026-12-16) — 24 artboards, ../pos-rediseno/bocetos/T-PC5-10/ |
| Revisores previstos | revisor-alcance, verificador, revisor-datos, revisor-seguridad, revisor-pruebas, revisor-dinero |
| Reservas | migración 0045, ADR 0058 (asistente) y 0059 (function calling) |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea (Dueño delegado)
- Cupo diario en ia.json (30), 6 pasos y 90 s fijos; Interactions stateless store:false; solo Dueño verificado; sin llave enviar_costos (costos van, RN-24 no los veda); doble flag; texto y resultados recortados guardados; respuesta síncrona sin WebSocket; pasos en la respuesta. Ajustes 1–9 en 02-plan.md.
- ADR 0058: anotar que el filtro de 7+ dígitos rechaza también un EAN-13 pegado; el total por medio sale, el efectivo esperado y el fondo nunca.

## Diferencias con el lienzo (deliberadas)
- «Ir a Configuración» abre `#/configuracion/opciones` (Configuración no tiene sección de la IA; sin casilla `asistente_enabled` ni formulario de clave). Anotado en `docs/ideas.md`, pendiente del Dueño.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (carril c3) | F0–F2 | Análisis, plan, abogado del diablo y aprobación del delegado en 2 vueltas |
| 2026-12-17 | Claude Code (carril c1, modo frontend) | F2 pantalla | Plan de pantalla escrito (`02-plan-pantalla.md`); zona `pantalla-asistente` tomada; tanda 0 de backend necesaria (falso legible y texto plano no están hechos); la zona `caja` se toma solo en la tanda final |
| 2026-12-17 | Claude Code (carril c1, modo frontend) | F3 tanda 4 | Componentes del Asistente (`components/asistente/*`), `cabeceraExtra` en `MarcoModal`, tests de componente; `make test-frontend` en verde (4762). Zona `caja` tomada por T-PC5-08: queda la tanda 5 |
