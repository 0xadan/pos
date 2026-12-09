# Cierre — T-PC2-05 Transferencias automáticas

## Qué se hizo
- Puerto `PagosMP` con adaptador real (`GET /v1/payments/search`) y falso (por prefijo de token). Filtros de ADR 0002 (`account_fund`, CVU, `collector_id`), monto exacto y ventana fija de RN-03.
- Intento `TRANSFERENCIA` sin orden en Mercado Pago. Espera en caja (`2`) con tarjetas y **Confirmar**; nunca cierra sola; Revisar ahora, Cancelar y Pasar a Manual.
- Confirmación en una transacción con outbox. `UNIQUE` sobre `mp:<id>` (RN-12). Candidatas persistidas en `respuesta_json`.
- Documentación: ADR 0032, nota en ADR 0002, índice de decisiones (se agregó la fila 0031, que faltaba), CLAUDE.md (stack y regla Red), AGENTS.md regenerado, CHANGELOG.
- Verificación (F5): `make test` (71 paquetes; Vitest 1588), `make lint`, `make test-e2e` (158/158; transferencia 7/7), guardarraíles 0 errores y 1 aviso, trazabilidad 4/4 (RN-03, RN-12, CP-06, CP-21).
- Revisión (F4): 6 revisores, 0 bloqueantes. Importantes resueltos en dos rondas. Quedan como riesgos aceptados: #3 (pasar a Manual con candidata) y #11 (401/403 como sin conexión).
- `config/atajos.json` y la ayuda `H` no cambian (confirmado con `git status`): `↑ ↓ Enter` en la espera son locales a la pantalla.
- Documento maestro sin cambios. Sin migración ni dependencias nuevas.

## Qué quedó fuera
- MP→MP (`money_transfer`): T-PC2-09.
- Cobros sin venta, panel "A revisar" y aviso de pago tardío: T-PC2-09.
- "Aprobar manualmente" y vínculo del pago real a un `PAGO` manual; pagos mixtos digitales: T-PC2-07.
- Editar `transferencia_ventana` desde Configuración; centavos aleatorios; nombre del pagador.

## Aviso para T-PC2-07 (va acá y en ADR 0032, no en el plan)
- Pasar a Manual o Cancelar con una candidata visible deja el pago real de Mercado Pago sin `mp:<id>` en la base. T-PC2-07 tiene que vincularlo al `PAGO` manual sin duplicarlo.
- Formato del id: el QR guarda `mp:PAY…` y la transferencia `mp:<int>`. Hay que compatibilizarlos al vincular.
- 401/403 se ve como "sin conexión" en la caja (el adaptador sí devuelve `ErrMPTokenRechazado`).

## Entrada de CHANGELOG
```markdown
- T-PC2-05: transferencias automáticas al CVU con monto exacto, ventana fija y confirmación con un toque (`2`). Entrada completa en la sección Sin publicar.
```

## Mensaje de commit propuesto
```text
T-PC2-05: transferencias automáticas por monto exacto
```

## Pasos [Persona]
Ninguno obligatorio. Opcional, en `make dev` (`POS_MP=falso`, sin Mercado Pago real):
1. Prender `mp_integracion_enabled` en Configuración → Opciones y reiniciar. Crear una cuenta de Mercado Pago de prueba con token `TEST-transf-doble-…`.
2. **CP-06:** venta de $13.000 → cobro → `2` → «Esperar transferencia (Enter)». A los ~10 s aparecen dos tarjetas de $13.000. Verificá que no cierra sola, que elegir con el mouse o con ↑ ↓ + Enter funciona, y que Confirmar cierra la venta sin abrir el cajón.
3. **CP-21:** con un token `TEST-transf-una-…` confirmá una transferencia de $13.000. Abrí otra venta de $13.000 en la misma cuenta y esperá. La transferencia ya usada (misma hora y mismos últimos 6 caracteres) no debe aparecer.
4. Opcional, transferencia real: backend sin `POS_MP` (como en T-PC2-02) y una transferencia chica al CVU por el monto exacto. Debe aparecer una tarjeta. El token nunca va al repositorio.

## Aprobación
- Dueño aprobó: pendiente · Commit: —
- Plan: sin tildar (lo hace el orquestador con la aprobación del Dueño).
