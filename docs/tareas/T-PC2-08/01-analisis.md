# Análisis — T-PC2-08 Medición y criterio de PC-2

## Tarea (del plan)
> "50 cobros QR seguidos." *Acepta:* criterio de PC-2 (doc sección 9, línea ~1891): "Prueba de concepto de transferencias documentada; 50 cobros QR seguidos sin intervención; ningún pago asociado a dos ventas."

Marcas: ninguna en el plan. Por modo autónomo, la corrida con MP real queda como paso [Persona] opcional (no bloquea el cierre automatizable).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| Sección 9, PC-2 | 3 condiciones de cierre (PoC, 50 QR, 0 pagos en 2 ventas) | total: verificarlas y dejar evidencia |
| RF-08 | QR estático, 1 `INTENTO_COBRO` por orden, ref `venta-{id}-{n}`, clave UUID | solo medirlo en serie (ya construido en T-PC2-03) |
| RN-03 | referencia/clave por intento, vencimiento, nunca 2 pagos por venta | verificar en la serie |
| RN-12 | `UNIQUE` del ID externo (`pago_id_externo`, `pago_intento_cobro`) | verificar 0 duplicados con consultas SQL |
| RF-06 / RF-07 | digitales integrados; tokens y caja | uso, sin cambios |
| RNF (rendimiento/RAM) | si el maestro fija tope de consultas/latencia del poller | revisar (hueco 4) |

Escenarios Gherkin `@PC-2`: los ya cubiertos por T-PC2-03/04/05 (CP-05, CP-36, CP-06, CP-21). Esta tarea no agrega escenarios; agrega una **serie** que los repite.

### Casos de prueba
- CP-05 (QR detectado → venta confirmada, intento `Aprobado`) x50.
- CP-36 (intento nuevo: ref y clave nuevas) y CP-21 (un pago no cierra dos ventas): se verifican sobre el conjunto de 50.

### Reglas de CLAUDE.md que aplican
Dinero en centavos; idempotencia MP (`external_reference`, `X-Idempotency-Key` únicos por intento); `UNIQUE` del ID externo; pruebas solo con `POS_MP=falso`/`TEST-` (nunca token real); outbox al menos una vez; ayuda `H`/CHANGELOG si hay cambio visible (no se espera).

## Qué existe (no duplicar)
- Fake de órdenes `falso/ordenes.go`: token `TEST-` paga a los 10 s (`demoraPagoQR`), `TEST-qr-vence-` nunca paga, `-caido-`, `-limite-`/`-limite5-` (429). IDs derivados de la clave; reloj inyectable (`f.reloj`).
- Go: `pos/servicio/cobro_qr_test.go` (CP-05, CP-36, idempotencia, reinicio, uso único y monto), `pagos/servicio/mercadopago_test.go`, poller con 1 por cuenta (T-PC2-04), transferencias (T-PC2-05).
- e2e: `frontend/e2e/cobro-qr.spec.ts` (serial, 1 cobro por caso, 10 s de espera real), `cobro-mixto-digital`, `transferencia-automatica`.
- Último estado (T-PC2-07): Go 58 paquetes ok, Vitest 1660 ok, e2e 172 ok (11 min 27 s: una serie de 50 x 10 s sumaría ~8 min más).
- PoC de transferencias hecha por el Dueño y documentada en `docs/decisiones/0002-deteccion-transferencias.md` (T-PC2-01 cerrada): condición 1 de PC-2 ya cumplida; solo se cita.
- Deuda heredada: ADR 0035 manda **medir en T-PC2-08** los índices sobre `intento_cobro.respuesta_json` (`json_extract` en `PagoExternoUsado`, `pasado_manual`) y `cobro_recibido`; un índice de expresión exige migración.

## Propuesta: qué es la "medición"
**Automatizable (sin intervención, MP falso):**
1. Prueba de integración Go (`make test`), reloj falso adelantado: 50 ventas QR seguidas (1 cuenta, montos distintos, ids externos distintos), cada una con orden creada, poller `processed`, venta confirmada. Sin tocar nada entre cobros. Aserciones: 50 ventas `Confirmada`, 50 intentos `Aprobado`, 50 `PAGO` con ID externo distinto; 0 ID externo con más de una venta; 0 ventas con 2 pagos QR; `external_reference` y clave únicas (50/50); cuenta libre y poller detenido al final; 1 evento de outbox por venta.
2. Variante mezclada en la misma serie: algunos cobros con vencimiento (`TEST-qr-vence-` → intento 2, CP-36), una espera 429 y un reinicio del servicio a mitad; el criterio "sin intervención" se lee como "sin cancelar ni confirmar a mano". Intento de reusar un pago ya usado en otra venta → rechazado por `UNIQUE` (CP-21).
3. Mediciones registradas en `05-verificacion.md` (no umbrales frágiles en `make test`): consultas al fake por cobro y por segundo (tope 1 cada 2 s por cuenta), tiempo de cómputo por cobro, cantidad de locks/`SQLITE_BUSY` (debe ser 0), y `EXPLAIN QUERY PLAN` + tiempo de las consultas de ADR 0035 con 50 y con ~10.000 filas para decidir si hace falta el índice (si hace falta: migración nueva `0017+`, en esta tarea o diferida con ADR; hueco 3).
4. e2e opcional corto (`cobro-qr-serie.spec.ts`): N chico (ej. 5) por UI con `TEST-`; los 50 por UI llevan ~10 s cada uno (unos 8 min). Recomiendo no meter 50 en `make test-e2e` (hueco 1).
5. Documento de cierre de PC-2: sección en `docs/tareas/T-PC2-08/05-verificacion.md` con el cumplimiento de las 3 condiciones y link a ADR 0002; CHANGELOG si se agrega algo visible; marcar PC-2 cerrada en el plan solo con el Dueño.

**[Persona] (no automatizable, opcional):** 50 cobros QR reales con el QR impreso de la caja y token real (montos chicos, p. ej. $1–$5, un centavo distintivo por cobro), corrida fuera de `make test` con `make dev` sin `POS_MP`; guía `persona.md` con pasos y consulta SQL de verificación (0 pagos en 2 ventas). Requiere sucursal/caja v2 aún pendientes (alta diferida de T-PC2-01, Paso 3). Estado: sin verificar si el Dueño no la hace; el cierre automático lo declara así.

## Fuera de alcance
- Facturación ARCA de esos cobros → PC-3 (T-PC3-04). PIN Cajero en manual → T-PC4-06. Point en serie → T-PC2-06 ya cubierta (CP-22).
- Nuevas funciones de caja o pantallas; mejoras → `docs/ideas.md`.

## Dependencias
- Usa T-PC2-01..07 (todas cerradas). Deja listo: criterio de PC-2 documentado, insumo de PC-3 (cola por CUIT + PV sobre ventas ya pagadas).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | ¿Dónde corre la serie de 50? | a) Go integración con reloj falso; b) e2e UI x50 (~8 min); c) ambos (50 en Go, 5 en e2e) | c | no |
| 2 | "Sin intervención": ¿qué cuenta como intervención? | a) cero acciones del operador; b) permite vencer y regenerar QR (CP-36); c) solo pagos aprobados directo | a para la serie base más variante b separada | no |
| 3 | ¿Crear migración de índices si la medición lo justifica? | a) sí, en esta tarea; b) solo documentar umbral y diferir; c) no hacer nada | b si 10.000 filas dan <50 ms; si no, a (con ADR) | no |
| 4 | El maestro no da tope numérico de latencia/consultas para la medición | a) solo registrar; b) fijar umbrales propios (ej. ≤1 consulta/2 s/cuenta, 0 SQLITE_BUSY) | b, como aserciones del fake, no del tiempo | no |
| 5 | ¿La [Persona] real es requisito de cierre de PC-2? | a) sí; b) opcional, queda "sin verificar" (como las manuales descartadas el 2026-12-08) | b | no, pero es decisión del Dueño |
| 6 | Medición en la PC del local (HDD, CPU de entrada) vs. la de desarrollo | a) solo desarrollo; b) script para correrla en el local | a, con script reutilizable si es barato | no |
| 7 | Estado "cerrado" de PC-2 en plan/maestro: ¿se marca? | a) solo checkbox de la tarea; b) nota en sección 9 (cambio al maestro) | a; el maestro no se edita sin aprobación | no |

## Riesgos
- Serie con reloj falso no prueba tiempos reales del HDD; los 10 s del fake hacen lento el e2e.
- Una migración de índices tardía toca una base ya en uso: debe ir solo hacia adelante.
- Cerrar PC-2 sin la corrida real deja sin verificar sucursal/caja y QR impreso reales.
