---
name: outbox-idempotente
description: Patrón Transactional Outbox del POS — evento guardado en la misma transacción que la venta, worker genérico con reintentos y espera creciente, entrega al menos una vez, manejadores idempotentes, recuperación tras reinicio y claves idempotentes en operaciones externas. Usala al confirmar ventas, facturar, imprimir, auditar efectos posteriores o integrar cualquier sistema externo.
---

# Outbox e idempotencia

Fuentes: `CLAUDE.md` (Arquitectura, Idempotencia), `.claude/rules/base-de-datos.md`, `.claude/rules/cobros.md`, RNF-08, RNF-13, 7.3, T-PC1-03.

## Regla
Los efectos posteriores a confirmar una venta (facturar, imprimir, auditar, notificar) **no** se ejecutan en la transacción de la venta: se escribe un evento en `outbox` en esa misma transacción y lo procesa un worker. Si el proceso muere después del commit, el evento sigue ahí.

## Tabla (7.2)
`outbox(id, evento, payload_json, estado PENDIENTE|EN_PROCESO|PROCESADO|ERROR, intentos, proximo_intento, ultimo_error, procesado_en, created_at)`. Es de registro: cambia de estado, nunca se borra.

## Worker genérico (`shared/outbox`, ADR 0005)
```text
pasada (al arrancar, cada tick de 1 s o con Despertar()):
  Tx1 (toma): SELECT el próximo PENDIENTE del carril con proximo_intento <= :ahora y tipo registrado (fiscal: por id; caja: primero los que no fallaron, después por id);
              UPDATE estado='EN_PROCESO', intentos=intentos+1 WHERE id=? AND estado='PENDIENTE';
              Preparar(tx, ev) si el manejador lo implementa
  Manejar(ctx, ev) → (Resultado, err)          -- FUERA de toda transacción
  Tx2 (cierre):
    err         → estado='PENDIENTE', proximo_intento=:ahora + Espera(intento), ultimo_error
                  (al llegar al tope → estado='ERROR'; se reintenta a mano con Reintentar)
    SeguirEn>0  → Aplicar + estado='PENDIENTE', proximo_intento=:ahora+max(SeguirEn, 2 s), intentos-1,
                  ultimo_error=NULL (no es error ni cuenta para el tope)
    si no       → Aplicar + estado='PROCESADO', procesado_en=:ahora
  si Manejar, Preparar o Aplicar fallan (también por pánico): rollback y la falla se registra
                en otra tx (con espera)
  si el cierre falla con la base viva (no ErrEstadoCambiado): cuenta como falla con espera
  si ni siquiera la falla se puede anotar: queda en memoria y se anota al principio de la
                próxima pasada; con la base sin escribir, la pasada devuelve error y no entrega nada
  si se cancela el contexto (apagado): queda EN_PROCESO; RecuperarHuerfanos lo arregla al arrancar
```
- Espera: `min(2 s × 2^(n-1), 10 min)` tras la falla número `n` (2, 4, …, 512 s y después 600 s). **Sin azar**: hay un único worker por carril (ADR 0074): `CarrilCaja` por defecto y `CarrilFiscal` para lo que sale a la red: la emisión en ARCA y `CobroRecibidoFacturacionPedida`, que antes le pregunta a Mercado Pago (ADR 0114). Reloj inyectado.
- Tope: 10 intentos por defecto (unos 17 min); cada tipo puede fijar el suyo con `Politica{MaxIntentos}`; la facturación y el cupón del sorteo (`CuponSorteoImpresionPedida`, ADR 0157) van con `SinTope`. Un corte por apagado ya cuenta como intento (se contó en la toma).
- Cada cambio de estado es `WHERE id=? AND estado=?` y exige una fila (si no, `ErrEstadoCambiado`).
- `ultimo_error` se redacta (`registro.RedactarTexto`) y después se recorta a 1000 bytes sin partir caracteres. `Publicar` **rechaza** un payload con claves sensibles (también anidadas): en el payload van ids, nunca secretos. `RedactarTexto` es una heurística: no poner secretos en mensajes de texto libre.
- `Publicar(ctx, tx, tipo, payload)` va en la transacción de quien llama y devuelve el id. No llama a `Despertar`: quien llama lo hace después del commit.
- `Reintentar(id)` solo funciona sobre `ERROR` (pone intentos en 0 y despierta el worker); con otro estado o id inexistente, da error.
- **Claves idempotentes fuera del payload.** `clave_idempotencia`, tokens o `X-Idempotency-Key` contienen segmentos sensibles (`clave`, `token`) y `Publicar` los rechaza. La clave no es un secreto en sí, pero no se duplica: la fuente de verdad es la fila del intento. El payload lleva ids (`venta_id`, `intento_id`, `pago_id`); el manejador lee la clave idempotente (UUID del intento, `external_reference`) de la fila de `INTENTO_COBRO` (o del comprobante) en la base. Lo mismo en el detalle de auditoría, que se redacta.
- **Al arrancar**: el backend es un único proceso, así que todo `EN_PROCESO` quedó huérfano → `RecuperarHuerfanos` lo vuelve a `PENDIENTE` y avisa (Warn) de pendientes sin manejador. Se llama después de abrir y migrar la base y antes de escuchar. `Correr` hace una pasada al arrancar, sin esperar al primer tick.
- Un manejador por tipo de evento; el worker no conoce el dominio. En `Aplicar` solo se escribe en la base (nada de red).
- Para la emisión fiscal (PC-3): una serie por CUIT + Punto de Venta + tipo, con candado en el emisor y un número en vuelo (ADR 0039). El outbox no es FIFO global: cada carril procesa de a uno y entre carriles no hay orden (ADR 0074); el orden por serie lo da el emisor, no el outbox. La devolución de una venta facturada publica en su transacción el `ComprobanteEmisionPedida` de su NC (ADR 0044): el manejador es idempotente porque `UNIQUE(devolucion_id, comprobante_id)` impide duplicar la NC y `Emitir` sobre una NC resuelta no hace nada.

## "Al menos una vez" ⇒ manejadores idempotentes
El mismo evento puede llegar dos veces (murió entre el efecto y marcar `PROCESADO`). Cada manejador garantiza que el **efecto se observa una sola vez**:
- Efecto local: escribirlo con una clave natural `UNIQUE` (ej. `pago(intento_cobro_id)` único; ojo: el índice de `comprobante_fiscal(pago_id)` cubre solo la factura vigente y deja afuera `Descartado` y `AnuladaConNC`, así que el manejador mira cualquier estado con `yaTieneComprobante` antes de crear otra, ADR 0124) o una tabla `efecto_aplicado(evento_id, manejador)` en la misma transacción que el efecto.
- Efecto externo: clave idempotente estable derivada del evento/intento y **consultar antes de reintentar**:
  - ARCA: guardar el número antes de `FECAESolicitar`; antes de reintentar, `FECompConsultar`.
  - Mercado Pago: `X-Idempotency-Key` = UUID del `INTENTO_COBRO`; `external_reference = venta-{id}-{intento}` (en una deuda, `INTENTO_COBRO_CC` y `cuenta-{id}`, ADR 0128). Estas órdenes no van por el outbox: las siguen los pollers por cuenta (ADR 0031) y la clave se lee del intento.
  - Terminal: `Consultar(id_intento)` antes de reintentar.
  - Impresora: no es idempotente por naturaleza. El pulso del cajón se reintenta solo si no salió ningún byte, hasta 60 s desde la confirmación. El ticket se reintenta con cualquier error hasta 120 s, aunque pueda salir uno de más. Después se descartan y el ticket se reimprime con `Alt+P` o `Alt+T`, auditado (ADR 0018). El cupón del sorteo es la excepción: no vence y reintenta sin tope (ADR 0157).

## Prueba de aceptación de T-PC1-03
Implementada en `outbox/reinicio_test.go` (`TestReinicio_AlMenosUnaVezEfectoUnaVez`). Pasos:
1. En una transacción: insertar un dato de prueba + un evento.
2. Manejador de prueba que aplica un efecto idempotente y **simula la muerte** antes de marcar `PROCESADO` (devuelve sin marcar / se cancela el contexto / se cierra la base).
3. Reabrir (recuperación de `EN_PROCESO`) y procesar de nuevo.
4. Afirmar: el evento se entregó ≥ 2 veces y el efecto existe **una** vez.

## Nunca
- Llamar a ARCA, MP o la impresora dentro de la transacción de la venta.
- Reintentar un cobro o una factura "a ciegas".
- Usar el id de venta como clave idempotente de un cobro.
- Borrar eventos procesados.
