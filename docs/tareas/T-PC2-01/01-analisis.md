# Análisis — T-PC2-01 Prueba de concepto de transferencias y preparación de cuentas

## Tarea (del plan)
> Con una cuenta real y transferencias chicas, verificar si las transferencias al CVU aparecen en `/v1/payments/search` y con qué campos; crear sucursal y caja en cada cuenta MP. Única excepción a "no usar credenciales reales": prueba manual fuera de `make test`, con el token cargado a mano y sin guardarlo en el repositorio.
> *Acepta:* `docs/decisiones/0002-deteccion-transferencias.md` con el resultado (funciona o no) y los filtros a usar.

Marcas: `[Persona]` (prueba manual con cuenta MP real fuera de `make test`). Sin `[Bloquea]` en el plan; pendiente 3 de 10.6 define cuántas cuentas MP preparar.

## En alcance
| ID / Sección | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-07 | Cuentas MP con token, sucursal y caja (`external_pos_id`) en PC-2 | Solo alta manual de sucursal y caja en cada cuenta MP real (persistencia en POS es T-PC2-02) |
| RF-08 | Detección de transferencias por polling sujeta a la PoC de T-PC2-01 | Solo ejecutar la PoC manual sobre `GET /v1/payments/search` |
| RF-77 | Transferencia y QR en modo Manual como respaldo | Alternativa vigente si la PoC concluye que no es viable |
| RN-03 | Búsqueda por cuenta, monto exacto, ventana temporal, datos del pagador | Verificar en respuesta real de MP qué campos devuelve (monto, estado, fecha, pagador) |
| RN-12 | Un pago externo, una venta (`UNIQUE` sobre ID externo) | Confirmar qué ID único estable entrega `/v1/payments/search` para transferencias |
| RNF-04 | Secretos nunca en repositorio ni en logs | Token solo en sesión manual efímera; prohibido guardarlo en repo, chat, logs o ADR |
| 1.3 y 1.5 `[S3]` | `GET /v1/payments/search` sujeto a PoC; sucursal y caja creadas por cuenta MP | Validar viabilidad de `/v1/payments/search` antes de programar T-PC2-02..05 |
| 7.2 `CUENTA_COBRO` | Campos `mp_user_id`, `mp_store_id`, `mp_external_pos_id` | Obtener los IDs reales en poder del Dueño (sin subirlos al repo) para T-PC2-02 |
| 9 (Criterio PC-2) | "Prueba de concepto de transferencias documentada" | Cumplido al aceptar `docs/decisiones/0002-deteccion-transferencias.md` |
| 10.2 (Riesgos) | Riesgos "transferencias al CVU no aparecen" y "sin datos del pagador" | Mitigación directa mediante la PoC real |
| 10.5 (`features.json`) | `transferencia_ventana` (`antes_min: 3`, `despues_min: 5`), `mp_integracion_enabled` | Referencia de ventana horaria para filtrar pagos en la PoC (`mp_integracion_enabled` sigue `false`) |
| 10.6 (Pendiente 3) | Cuántos CUITs, cuentas MP y terminales habrá al arrancar | Define en cuántas cuentas reales repetir la creación de sucursal y caja |

### Escenarios de la etapa en curso
- No hay escenarios Gherkin etiquetados `@PC-2` en la sección 6.A del documento maestro (PC-2 se especifica en `CU-01`, `7.3`, `7.4` y `CP-05/06/21/22/36`). Esta tarea valida manualmente la precondición y factibilidad de `CU-01 Alternativo B`.

### Casos de prueba del criterio *Acepta*
- Sin `CP-XX` automáticos propios. *Acepta:* `docs/decisiones/0002-deteccion-transferencias.md` con el resultado y los filtros a usar (o continuidad de `RF-77`), destrabando `CP-06` y `CP-21` en T-PC2-05.

### Reglas de CLAUDE.md que aplican
- **Excepción única de credenciales reales:** T-PC2-01 es la única excepción; la ejecuta el Dueño a mano fuera de `make test` y `make test-e2e`.
- **Secretos:** nunca guardar tokens, claves ni credenciales reales en el repositorio, `01-analisis.md`, `0002-deteccion-transferencias.md`, logs ni chat (usar `read -s` en terminal para evitar historial).
- **ADR 0002:** número reservado en `docs/decisiones/README.md`; redactar con `.agents/plantillas/adr.md` y actualizar `README.md`.
- **Documento maestro:** no editar `docs/analisis-funcional.md`; cualquier ajuste derivado se canaliza por `docs/propuestas/`.
- **Alcance:** sin código de aplicación ni migraciones en esta tarea.

## Fuera de alcance (y quién lo hace)
- Alta en el POS de cuentas MP con token cifrado y verificación (`RF-07`) → T-PC2-02.
- `INTENTO_COBRO`, API de Orders QR (`CP-05`, `CP-36`), diagramas `7.3` y `7.4` → T-PC2-03.
- Poller central, manejo de HTTP 429 y eventos WebSocket → T-PC2-04.
- Implementación automática de transferencias (`CP-06`, `CP-21`, `RN-03`) → T-PC2-05 (se cancela si 0002 da negativo).
- Adaptador MP Point (`RF-53`, `CP-22`) → T-PC2-06; aprobación manual integrada y pagos mixtos → T-PC2-07; 50 cobros QR → T-PC2-08.
- Pruebas automáticas en `make test` / `make test-e2e` contra la API real de MP (prohibido por `CLAUDE.md`).
- Facturación ARCA (`RF-09..11`) → PC-3; credenciales de Payway (pendiente 5 de 10.6) → PC-6.

## Dependencias
- Tareas previas que esta usa: PC-1 cerrada (28/28); `T-PC1-23`/`T-PC1-24` dejaron `CUENTA_COBRO` y `CUIT_MONOTRIBUTO` en modo Manual. T-PC2-01 no depende de código nuevo.
- Lo que deja preparado para: `T-PC2-02` (cuentas MP reales con sucursal y caja creadas) y `T-PC2-05` (decisión `0002` con filtros o cancelación a favor de `RF-77`).

## Huecos y preguntas
No hay bloqueos que impidan armar la guía `[Persona]` para el Dueño:

| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Pendiente 3 (10.6): ¿cuántas cuentas MP reales habrá al arrancar? | a) Armar guía de PoC para 1 cuenta y repetir sucursal/caja en N cuentas según defina el Dueño b) Esperar definición exacta previa | a | No para PoC; define cuántas cuentas preparar |
| 2 | ¿Qué transferencias chicas probar al CVU? | a) Solo interna MP→MP b) Al menos 1 desde banco/billetera externa al CVU + 1 MP→MP opcional | b (cubre el caso real del local) | No |
| 3 | ¿Cómo crea sucursal y caja el Dueño? | a) Vía API MP (`curl` con `read -s`) b) Desde el panel web de MP | a (devuelve `mp_store_id` y `mp_external_pos_id` exactos) | No |
| 4 | ¿Qué salida reporta el Dueño para redactar `0002`? | a) JSON completo sin filtrar b) Solo campos relevantes anonimizados (sin token, email ni PII) | b | No |

## Riesgos
- Transferencias bancarias/COELSA al CVU no visibles o demoradas en `/v1/payments/search`, o sin nombre del pagador; mitigado documentándolo en `0002` y manteniendo `RF-77`.
- Exposición accidental del token real en historial de shell o chat si la guía no exige lectura sin eco (`read -s`) y saneamiento antes de reportar.
