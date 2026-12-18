# Estado — T-PC5-10 Asistente IA: consultas

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | Ninguno: integrada. Pendiente del Dueño: diferencias con el lienzo y sección de la IA en Configuración |
| Plan aprobado | sí (Dueño delegado, vuelta 2, 2026-12-15) · Plan aprobado: sí (Dueño delegado, vuelta 2) para `02-plan-pantalla.md` |
| Commit base | 5b02f987b1aa8db152252e1ce189b668ea657e07 |
| Etapa | PC-5 |
| Marcas | ninguna |
| Modo | frontend (nivel 4) |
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

- **Diferencias menores con los dibujos de Almacén (para el Dueño, no bloquean):** (1) alturas de botones por `em`: «Enviar» 74 px en vez de 60, «Cargar más», «Ver datos» y «Usó N consultas» 39 px en vez de 44; (2) el aviso de fallo va arriba del pie, no dentro de la conversación bajo la burbuja; (3) falta «Ir a Configuración» dentro del aviso rojo de clave rechazada; (4) en los paneles «no se puede usar» no se dibuja el pie con el campo apagado y el panel se estira; (5) la tarjeta de respuesta tiene barra verde a la izquierda y el dibujo borde parejo; (6) las columnas PEDIDO/ESTADO de «Datos usados» no alinean píxel a píxel con la cabecera; «Ver datos» anida la tabla en una franja; (7) tras 409 `ocupado` la app pasa a «respondiendo» y el dibujo deja el campo editable; (8) tras fallo o tope el campo apagado conserva la pregunta, el dibujo lo deja vacío; (9) cupo a 8 px de la ✕ y no 16. Capturas en `../pos-rediseno/T-PC5-10/`.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (carril c3) | F0–F2 | Análisis, plan, abogado del diablo y aprobación del delegado en 2 vueltas |
| 2026-12-17 | Claude Code (carril c1, modo frontend) | F2 pantalla | Plan de pantalla escrito (`02-plan-pantalla.md`); zona `pantalla-asistente` tomada; tanda 0 de backend necesaria (falso legible y texto plano no están hechos); la zona `caja` se toma solo en la tanda final |
| 2026-12-17 | Claude Code (carril c1, modo frontend) | F3 tanda 4 | Componentes del Asistente (`components/asistente/*`), `cabeceraExtra` en `MarcoModal`, tests de componente; `make test-frontend` en verde (4762). Zona `caja` tomada por T-PC5-08: queda la tanda 5 |
| 2026-12-17 | Claude Code (carril c1, modo frontend) | F3 tanda 5 a F7 | Menú «Otros», bandera `asistente`, e2e 6/6, revisión (alcance, caja, pruebas, disenador), correcciones, make test y lint verdes, cierre |
