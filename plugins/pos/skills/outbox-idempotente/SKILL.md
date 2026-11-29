---
name: outbox-idempotente
description: Patrón Transactional Outbox del POS — evento guardado en la misma transacción que la venta, worker genérico con reintentos y espera creciente, entrega al menos una vez, manejadores idempotentes, recuperación tras reinicio y claves idempotentes en operaciones externas. Usala al confirmar ventas, facturar, imprimir, auditar efectos posteriores o integrar cualquier sistema externo.
---

# Outbox e idempotencia

Fuentes: `CLAUDE.md` (Arquitectura, Idempotencia), RNF-08, RNF-13, 7.3, T-PC1-03.

## Regla
Los efectos posteriores a confirmar una venta (facturar, imprimir, auditar, notificar) **no** se ejecutan en la transacción de la venta: se escribe un evento en `outbox` en esa misma transacción y lo procesa un worker. Si el proceso muere después del commit, el evento sigue ahí.

## Tabla (7.2)
`outbox(id, evento, payload_json, estado PENDIENTE|EN_PROCESO|PROCESADO|ERROR, intentos, proximo_intento, ultimo_error, procesado_en, created_at)`. Es de registro: cambia de estado, nunca se borra.

## Worker genérico
```text
loop:
  tomar uno:  UPDATE outbox SET estado='EN_PROCESO', intentos=intentos+1
              WHERE id = (SELECT id FROM outbox WHERE estado='PENDIENTE' AND proximo_intento <= :ahora
                          ORDER BY id LIMIT 1)
              RETURNING id, evento, payload_json, intentos
  si no hay: esperar (señal de "evento nuevo" o tick)
  manejador := registro[evento]
  err := manejador.Manejar(ctx, evento)
  ok  → estado='PROCESADO', procesado_en=:ahora
  err → estado='PENDIENTE', proximo_intento=:ahora + espera(intentos), ultimo_error=err (sin secretos)
        si intentos >= max → estado='ERROR' (visible en avisos de salud)
```
- Espera creciente: `min(base × 2^intentos, máximo)` + un poco de azar. Reloj inyectado.
- **Al arrancar**: el backend es un único proceso, así que todo `EN_PROCESO` quedó huérfano → volver a `PENDIENTE`.
- Un manejador por tipo de evento; el worker no conoce el dominio.
- Para la cola fiscal (PC-3): una cola por CUIT + Punto de Venta (orden estricto dentro de cada cola).

## "Al menos una vez" ⇒ manejadores idempotentes
El mismo evento puede llegar dos veces (murió entre el efecto y marcar `PROCESADO`). Cada manejador garantiza que el **efecto se observa una sola vez**:
- Efecto local: escribirlo con una clave natural `UNIQUE` (ej. `comprobante_fiscal(pago_id)` único) o una tabla `efecto_aplicado(evento_id, manejador)` en la misma transacción que el efecto.
- Efecto externo: clave idempotente estable derivada del evento/intento y **consultar antes de reintentar**:
  - ARCA: guardar el número antes de `FECAESolicitar`; antes de reintentar, `FECompConsultar`.
  - Mercado Pago: `X-Idempotency-Key` = UUID del `INTENTO_COBRO`; `external_reference = venta-{id}-{intento}`.
  - Terminal: `Consultar(id_intento)` antes de reintentar.
  - Impresora: no es idempotente por naturaleza; registrar "impreso" y, ante la duda, **no** reimprimir solo (la reimpresión es `P`, auditada).

## Prueba de aceptación de T-PC1-03
1. En una transacción: insertar un dato de prueba + un evento.
2. Manejador de prueba que aplica un efecto idempotente y **simula la muerte** antes de marcar `PROCESADO` (devuelve sin marcar / se cancela el contexto / se cierra la base).
3. Reabrir (recuperación de `EN_PROCESO`) y procesar de nuevo.
4. Afirmar: el evento se entregó ≥ 2 veces y el efecto existe **una** vez.

## Nunca
- Llamar a ARCA, MP o la impresora dentro de la transacción de la venta.
- Reintentar un cobro o una factura "a ciegas".
- Usar el id de venta como clave idempotente de un cobro.
- Borrar eventos procesados.
