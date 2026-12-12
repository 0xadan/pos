# Estado — T-PC3-08 Estados del comprobante y contingencia

| Campo | Valor |
| :--- | :--- |
| Fase actual | F2 — plan |
| Próximo paso | Arquitecto → 02-plan.md; Parada 1 (Dueño delegado + abogado del diablo, riesgo alto) |
| Plan aprobado | no |
| Commit base | f142f2a2901dd417125e4cbafc5e5af48f606bf8 |
| Etapa | PC-3 |
| Marcas | ninguna (T-PC2-08 cerrada salvo [Persona]; no se necesita su resultado) |
| Revisores previstos | revisor-alcance, verificador, fiscal, datos, pagos, seguridad, caja, pruebas |

## Preguntas abiertas
- (ninguna; las del análisis las resolvió el Dueño delegado)

## Decisiones tomadas en la tarea
(Dueño delegado, 2026-12-12; numeración de 01-analisis.md)
1. PIN + auditoría en descartar, destrabar y reenviar; propuesta 0033 suma las tres filas a RN-21. El detalle de auditoría no lleva el documento del cliente.
2. Sin tocar 7.4: destrabar re-consulta FECompConsultar y usa solo transiciones existentes: ARCA lo tiene → FacturadaCAE; no existe y último = N−1 → re-encola mismo número por Emitir; CONFLICTO_CAE o PV_CAMBIADO sin envío previo → RechazadaARCA liberando el número; consulta fallida/ambigua → no cambia nada. Si exige estado/transición nueva → PARAR.
3. Más de 5 días: sigue PendienteCAE con marca «Vencido» derivada (fecha_cbte + 5 días corridos, hora BA), corta el reenvío automático, bloquea la serie; salida = destrabe; el reenvío toma número y fecha nuevos.
4. Reenviar RechazadaARCA: mismo comprobante vuelve a PendienteCAE; solo se corrige receptor (tipo y número) y condición IVA; nunca monto/CUIT/tipo; revalida contra el tope congelado; evento outbox nuevo por Emitir.
5. NC RechazadaARCA: solo reenviar, no descartar.
6. Alerta 24 h: pantalla mínima «Facturación pendiente» (>24 h, rechazados, series bloqueadas, eventos en espera/ERROR, omitidos) + indicador en caja; sin atajo nuevo (botón visible o desde Alt+T); usa puerto Reloj.
7. Texto de ARCA solo en pantalla del Dueño (desde response_xml); nunca en logs/ultimo_error/auditoría.
8. Descartar factura de pago digital permitido; sin acción de refacturar.
9. Omitido por falta de receptor: solo aviso persistente.
10. Motivo obligatorio en descartar y destrabar; reenviar no.
- Propuesta 0033 + ADR nuevo (destrabe y límite 5 días); pruebas solo con ARCA falso.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-12 | Claude Code (autónomo) | F0 | Inicio 02:35; rama tarea/T-PC3-08 |
