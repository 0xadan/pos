# Estado — T-PC2-07 Aprobación manual y pagos mixtos digitales

| Campo | Valor |
| :--- | :--- |
| Fase actual | F2 — esperando aprobación |
| Próximo paso | Esperar aprobación del Dueño sobre `02-plan.md` (Parada 1) y pasar a F3 Tanda 1 |
| Plan aprobado | no |
| Commit base | `e1031520b24f88fee325685faaefdd6cc6010d94` |
| Etapa | PC-2 |
| Marcas | ninguna |
| Revisores previstos | revisor-alcance, revisor-pagos, revisor-dinero, revisor-datos, revisor-seguridad, revisor-caja, verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- **Mixtos integrados (P1):** secuencial tramo a tramo; cada tramo integrado aprobado queda guardado para la venta (en `EnCurso`/`EsperandoPago`) y la venta se confirma (con todos sus `PAGO`s y evento de `outbox`) recién cuando la suma completa el total.
- **Repetir medio digital (P2):** se permite repetir un medio digital (`QR`, `TRANSFERENCIA`, `TARJETA`) si cambia `cuenta_cobro_id`, manteniendo el límite de 5 tramos y sin repetir `EFECTIVO`, `FIADO` ni el mismo `(medio, cuenta_cobro_id)`.
- **Vínculo de transferencia aprobada a mano (P4):** vincular automáticamente (`pago.id_externo` + `cobro_recibido.pago_id`) si hay exactamente 1 `PAGO` `TRANSFERENCIA` `aprobado_manual=1` sin `id_externo` de igual monto y cuenta en la ventana de `RN-03`; si hay 2 o más candidatos ambiguos, dejar el cobro recibido en `ARevisar`.
- **Respaldo manual en espera y Point tardío (P3/P5):** mantener `SinConexion` en `EsperaQR`/`EsperaPoint` (`ModalCobro` ya ofrece `Confirmar a mano` antes de abrir orden) y en Point pasado a Manual dejar `Timeout` si no hubo orden cerrada para poder vincular `id_externo` si luego llega `processed`.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-10 | Antigravity | F0 | Inicio. Precondiciones verificadas (PC-1 28/28, PC-2 7/9). Nota: 2 scripts untracked preexistentes en `docs/tareas/T-PC2-02/` (no se tocan). |
| 2026-12-10 | Antigravity | F1 | `01-analisis.md` listo (`analista-requisitos`). Parada Motivo A por 3 definiciones; el Dueño aprobó las 3 opciones recomendadas. |
| 2026-12-10 | Antigravity | F2 | `02-plan.md` completo (`arquitecto` + `qa-pruebas`, sin migraciones SQL nuevas). Esperando aprobación del Dueño (Parada 1). |
