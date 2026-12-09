# Plan técnico — T-PC2-01 Prueba de concepto de transferencias y preparación de cuentas

## Enfoque
Tarea puramente `[Persona]` + decisión arquitectónica (ADR `0002`). No se escribe código de aplicación, ni migraciones, ni pruebas automáticas: es la única excepción de `CLAUDE.md` para usar credenciales reales de Mercado Pago de forma manual, fuera de `make test` y sin guardar secretos en el repositorio.

## Archivos a crear / modificar
| Archivo | Propósito |
| :--- | :--- |
| `docs/tareas/T-PC2-01/ESTADO.md` | Seguimiento de fases y traspaso |
| `docs/tareas/T-PC2-01/01-analisis.md` | Alcance, reglas y riesgos (listo) |
| `docs/tareas/T-PC2-01/02-plan.md` | Este plan |
| `docs/tareas/T-PC2-01/persona.md` | Guía paso a paso para el Dueño (PoC `/v1/payments/search` + alta de sucursal y caja v2 en cada cuenta MP) y registro del resultado saneado |
| `docs/decisiones/0002-deteccion-transferencias.md` | Resultado de la PoC (funciona o no), filtros/campos confirmados y decisión para T-PC2-05 (se redacta tras recibir el resultado del Dueño) |
| `docs/decisiones/README.md` | Cambiar estado de ADR `0002` de "reservado" a "aceptada" |
| `CHANGELOG.md` | Entrada visible en rioplatense en F6 |
| `docs/PLAN_IMPLEMENTACION.md` | Tildar `T-PC2-01` al cerrar (F7, con aprobación) |

## Hallazgos de API incorporados en `persona.md` (consultados 2026-12-08)
- `GET /v1/payments/search`: fechas en `yyyy-MM-dd'T'HH:mm:ss.SSSZ`; la referencia actual no lista `status` ni `operation_type` como query params obligatorios/garantizados → primero consultar solo por ventana temporal y probar `status=approved` aparte.
- `GET https://api.mercadolibre.com/users/me`: obtiene `mp_user_id`.
- `POST https://api.mercadopago.com/users/{user_id}/stores`: crea sucursal con `location` (para evitar problemas fiscales).
- `POST https://api.mercadopago.com/v2/pos`: endpoint vigente para Orders QR (reemplaza `/pos` v1); requiere `X-Idempotency-Key`, `config.qr.operating_mode: "pdv"` y `external_id` estrictamente alfanumérico (máx. 40 chars, sin guiones), que luego usa `POST /v1/orders` en `config.qr.external_pos_id`.

## Verificación y revisores previstos
- Sin pruebas nuevas de código (ningún archivo de `backend/` o `frontend/` cambia).
- En F4: `revisor-alcance`, `revisor-seguridad` (verificar cero secretos/PII en repo y ADR) y `revisor-pagos` (verificar que ADR `0002` deje criterios accionables para T-PC2-02 y T-PC2-05).
- En F5: `python3 scripts/agentes/guardarrailes.py --base aeaaeca9205ef8ed696918709ff28c5af600988f` + `make test` + `make lint` en verde.

## Fuera de alcance
- Todo código de T-PC2-02..T-PC2-08 (cuentas MP en SQLite, Orders QR, poller, transferencias automáticas, Point, aprobación manual).
- Cualquier edición a `docs/analisis-funcional.md`.
- Guardar tokens, IDs privados de cuentas reales o datos personales de pagadores en el repositorio.
