# Estado — T-PC2-03 Intentos de cobro y QR dinámico

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada (salvo prueba [Persona] con Mercado Pago real, ver 06-cierre.md) |
| Próximo paso | ninguno; PIN en stderr pasa a FIX-20261209-pin-en-stderr; diferidos a T-PC2-04 en 04-revision.md |
| Plan aprobado | sí (2026-12-08, con D1-D5 y propuesta 0018) |
| Commit base | 2867d5378a928f54bfc5b5bed3c0936cd6a1a525 (tras aplicar 0018) |
| Etapa | PC-2 |
| Marcas | ninguna |
| Revisores previstos | alcance, verificador, pagos, datos, dinero, seguridad, caja |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
Respuestas del Dueño (2026-12-08):
1. Consulta simple cada 2 s por intento abierto en el backend; T-PC2-04 la centraliza.
2. Si MP rechaza o no contesta al crear: verificar con la misma clave y, si no hay orden, `Creado → Rechazado/Cancelado` (propuesta al maestro).
3. Sin internet: salida a Manual con aviso (adelanta parte de T-PC2-07).
4. QR **estático** (impreso en la caja); el sistema carga el monto con la orden (`config.qr.mode: static`). Sin librería de QR. Va en propuesta al maestro (RF-08, CU-01, etc.).
5. QR integrado solo por el total; mixtos en T-PC2-07.
6. Integrado si `mp_integracion_enabled` y la cuenta tiene caja, con "Confirmar a mano"; flag y vencimiento editables en Configuración.
Recomendaciones 7-12 de 01-analisis.md: se toman salvo cambio en la parada del plan.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-08 | Claude Code | F0 | Inicio. T-PC2-01 y 02 tildadas. Hay 2 scripts sin versionar en docs/tareas/T-PC2-02/: no se tocan ni se commitean. |
| 2026-12-08 | Claude Code | F1 | Análisis y API verificada: QR con `mode: dynamic` explícito; cancelar solo en `created`, con clave propia, y siempre GET después; vencimiento mín. 30 s; ID de pago en Orders es `PAY…` (el número de /v1/payments no está confirmado, probar en real); caja con orden en curso sin documentar. |
| 2026-12-08 | Claude Code | F2 | QR estático verificado: `mode: static`, sin `qr_data`; la caja trae la imagen para imprimir. Sin documentar: segunda orden en la misma caja → un solo intento QR abierto por caja, cerrar y consultar antes de crear otro. |
| 2026-12-08 | Claude Code | F3 | Tandas 1 y 2 en verde. D6 (Dueño): si entra el pago tras pasar a Manual con la venta sin cobrar, avisar al toque "El cliente ya pagó $X con QR, no le cobres de otra forma"; se cobra QR a mano en esa cuenta y se vincula. Falta implementarlo (con prueba) antes de la tanda 3. |
| 2026-12-09 | Claude Code | F4 | Ronda 2 aprobada por pagos, dinero, datos y caja (seguridad y alcance aprobaron en ronda 1). Pendiente para T-PC2-04: M3, R2-1, F-D1 (ver 04-revision.md). Dos tests Go intermitentes vistos (CP33 rollback, Outbox reinicio): que el verificador los repita. |
| 2026-12-09 | Claude Code | F7 | Cierre aprobado por el Dueño. Tarea tildada y commiteada, sin push. |
