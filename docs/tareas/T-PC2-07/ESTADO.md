# Estado — T-PC2-07 Aprobación manual y pagos mixtos digitales

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | Ninguno. Tarea cerrada y mergeada a `main` (modo autónomo). Sigue T-PC2-08 |
| Plan aprobado | sí — v3, Dueño delegado (2026-12-11), abogado del diablo sin objeciones |
| Commit base | `7b2c2f9` (main al crear `tarea/T-PC2-07`; antes de eso no había código de la tarea) |
| Etapa | PC-2 |
| Marcas | ninguna |
| Riesgo | alto (cobros, estados, outbox) |
| Rama | `tarea/T-PC2-07` |
| Revisores previstos | revisor-alcance, revisor-pagos, revisor-dinero, revisor-datos, revisor-seguridad, revisor-caja, revisor-pruebas, verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- **Mixtos integrados (P1):** secuencial tramo a tramo; cada tramo integrado aprobado queda guardado para la venta (en `EnCurso`/`EsperandoPago`) y la venta se confirma (con todos sus `PAGO`s y evento de `outbox`) recién cuando la suma completa el total.
- **Repetir medio digital (P2):** se permite repetir un medio digital (`QR`, `TRANSFERENCIA`, `TARJETA`) si cambia `cuenta_cobro_id`, manteniendo el límite de 5 tramos y sin repetir `EFECTIVO`, `FIADO` ni el mismo `(medio, cuenta_cobro_id)`.
- **Vínculo de transferencia aprobada a mano (P4):** vincular automáticamente (`pago.id_externo` + `cobro_recibido.pago_id`) si hay exactamente 1 `PAGO` `TRANSFERENCIA` `aprobado_manual=1` sin `id_externo` de igual monto y cuenta en la ventana de `RN-03`; si hay 2 o más candidatos ambiguos, dejar el cobro recibido en `ARevisar`.
- **Respaldo manual en espera y Point tardío (P3/P5):** mantener `SinConexion` en `EsperaQR`/`EsperaPoint` (`ModalCobro` ya ofrece `Confirmar a mano` antes de abrir orden) y en Point pasado a Manual dejar `Timeout` si no hubo orden cerrada para poder vincular `id_externo` si luego llega `processed`.
- **RN-23.3 con 1 candidato (Dueño delegado, 2026-12-11):** se vinculan `pago.id_externo` + `cobro_recibido.pago_id` y el cobro queda `ARevisar`, visible ("vinculado a la venta N"), sin ocultarlo; no hace falta propuesta al maestro. En T-PC3-11, `ARevisar → AFacturar` debe rechazarse si `pago_id` no es nulo.
- **Transferencia integrada con `COBRO_RECIBIDO` previo (Dueño delegado, 2026-12-11):** al insertar el `PAGO` se anota `cobro_recibido.pago_id` sin cambiar el estado (queda `Recibido`, "vinculado a la venta N", sin sonido); se corrige también el cobro simple. T-PC3-11 debe excluir de `→ AFacturar` todo cobro con `pago_id`.
- **Pago tardío sobre venta `Cancelada` (Dueño delegado, 2026-12-11):** D1 auditado y cierre del intento (como QR hoy); `F11`/Supr/pausa/edición se bloquean con `ErrPagoSinCerrar` si el `Timeout` ya guardó `processed`.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-10 | Antigravity | F0 | Inicio. Precondiciones verificadas (PC-1 28/28, PC-2 7/9). Nota: 2 scripts untracked preexistentes en `docs/tareas/T-PC2-02/` (no se tocan). |
| 2026-12-10 | Antigravity | F1 | `01-analisis.md` listo (`analista-requisitos`). Parada Motivo A por 3 definiciones; el Dueño aprobó las 3 opciones recomendadas. |
| 2026-12-10 | Antigravity | F2 | `02-plan.md` completo (`arquitecto` + `qa-pruebas`, sin migraciones SQL nuevas). Esperando aprobación del Dueño (Parada 1). |
| 2026-12-11 | Claude Code (autónomo) | F2 | Parada 1, vuelta 1: Dueño delegado APROBADO con 4 condiciones; abogado del diablo, 7 objeciones → CAMBIOS. Dueño delegado eligió la opción (b) para RN-23.3. `arquitecto` rehízo el plan (v2, sin migración). |
| 2026-12-11 | Claude Code (autónomo) | F2 | Parada 1, vuelta 2: Dueño delegado APROBADO (v2); abogado del diablo, 2 objeciones nuevas (pago tardío sobre venta `Cancelada`; transferencia integrada con `COBRO_RECIBIDO` previo) → CAMBIOS. `arquitecto` prepara ajustes v3. |
| 2026-12-11 | Claude Code (autónomo) | F2 | Parada 1, 3.ª consulta: plan v3 **APROBADO** por el Dueño delegado (eligió `Recibido` con `pago_id` para la transferencia integrada); abogado del diablo SIN OBJECIONES, 5 notas para F3 incorporadas al plan. |
| 2026-12-11 | Claude Code (autónomo) | F3 | Tanda 1 (dominio Go + lógica TS) en verde; `make test` ok. |
| 2026-12-11 | Claude Code (autónomo) | F3 | Tandas 2a (`pagos`) y 2b (`pos`, HTTP, Cierre Z) en verde: `go test ./...` 58 paquetes ok. Se actualizaron 2 pruebas HTTP viejas al criterio nuevo (Point a mano → `Timeout`; transferencia parcial válida). Pendiente de mirar: carrera preexistente con `-race` en `TestServicio_PollerCobros_IntervaloYDespertar` (no es de esta tarea). |
| 2026-12-11 | Claude Code (autónomo) | F3 | Tanda 3 (pantalla) en verde: Vitest 1654/1654, `make test-e2e` 172/172, `make test` y `make lint` ok. El E2E de vínculo manual simula el listado con `page.route` (el servidor e2e no puede inyectar un cobro en ventana); el vínculo real lo cubren las pruebas Go. |
| 2026-12-11 | Claude Code (autónomo) | F4 | Ronda 1: 1 BLOQUEANTE (recargo con dos tarjetas manuales), 8 IMPORTANTES y 9 MENORES en `04-revision.md`. Alcance y seguridad sin hallazgos de peso. Mutación: 16/20 muertas. |
| 2026-12-11 | Claude Code (autónomo) | F4 | Ronda 1 corregida (hallazgos 1–12) y ronda 2: dinero, pagos, datos y caja RESUELTO; pruebas: 2 mutaciones restantes cerradas con 2 pruebas nuevas. Sin BLOQUEANTE ni IMPORTANTE abiertos. |
| 2026-12-11 | Claude Code (autónomo) | F5–F6 | Verificación en verde (`make test` 71 paquetes Go + 1660 Vitest; `make lint`; `make test-e2e` 172/172; guardarraíles y trazabilidad ok). Documentación: ADR 0035, CHANGELOG, skills al día, `06-cierre.md`. |
| 2026-12-11 | Claude Code (autónomo) | F7 | Parada 2: cierre **APROBADO** por el Dueño delegado (corrió por su cuenta 3 pruebas de los *Acepta* y `go test ./...`: 58 paquetes ok). Tarea tildada, commit final y merge `--no-ff` a `main`. |
