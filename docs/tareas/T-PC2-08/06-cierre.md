# Cierre — T-PC2-08 Medición y criterio de PC-2

**Estado: cerrada salvo [Persona].** La parte técnica está hecha. La corrida real de 50 cobros con Mercado Pago es opcional y queda pendiente. **PC-2 no se marca como terminada sin aprobación del Dueño.**

Verificación: `make test`, `make lint`, `make test-e2e` y `POS_MEDIR=1` en verde (ver `05-verificacion.md`); revisión en `04-revision.md`.

## Qué se hizo
- **Serie de 50 cobros QR sin intervención** (`serie_qr_test.go`): Mercado Pago falso y reloj falso, sin `time.Sleep`. Las 50 ventas quedan `Confirmada` con 50 intentos `Aprobado`, un `pago` y un evento de outbox por venta, montos y referencias únicos. Cubre RF-08, CP-05 y CP-21.
- **"Un pago, una venta"** (CP-21, RN-12): una prueba de repositorio con dos `pago` con el mismo `id_externo` o el mismo `intento_cobro_id` (falla por `UNIQUE`), y una prueba de servicio donde una orden de otra venta devuelve el mismo pago ya usado (`PagoExternoUsado` lo frena y la venta no queda confirmada).
- **RN-03 / CP-36**: vencimiento con cancelación y consulta antes de cerrar el intento; carrera "paga al vencer" con cancelación fallida; intento 2 con `external_reference` y clave nuevas.
- **Reinicio y 429** (RNF-08, ADR 0031): una orden ya `processed` se confirma una sola vez al retomar.
- **Concurrencia** (`-race`, 3 cuentas en paralelo): 0 `SQLITE_BUSY`/`LOCKED` y una venta por pago (según bitácora de F3).
- **Serie corta en pantalla** (`cobro-qr-serie.spec.ts`, Playwright, 5 cobros seguidos con `POS_MP=falso`).
- **Migración `0017_indices_intento_cobro.sql`** (ADR 0036): índice de expresión sobre `CAST(json_extract(respuesta_json,'$.id_externo') AS TEXT)` para `estado = 'Aprobado'`. Cierra la deuda de ADR 0035. Medición con 10.000 filas (PC de desarrollo, mediana de 20): `cobrosSinVinculo` 108 s → 65 ms; `pagosPendientes` 82 ms → 72 ms (devuelve las 10.000 filas, costo de leerlas); `PagoExternoUsado` 14 ms → 0,06 ms. Con 50 filas todo está por debajo de 1,1 ms.
- **Documentación:** `CHANGELOG.md` (entrada T-PC2-08 en "Agregado"), `persona.md` (guía opcional de 50 cobros reales con la consulta SQL de verificación), `docs/PLAN_IMPLEMENTACION.md` (nota "cerrada salvo [Persona]" debajo de T-PC2-08, **sin tildar**).
- **No se cambió:** `docs/analisis-funcional.md`, la caja, la API ni el frontend. `CLAUDE.md` no cambia: ADR 0036 no modifica ninguna regla ni el stack (no hace falta regenerar adaptadores). No hay propuestas nuevas ni dependencias nuevas. Los skills y roles no contradicen el ADR 0036, así que no se corrigieron.

## Qué quedó fuera
- Corrida real de 50 cobros con Mercado Pago (opcional, [Persona]).
- Medición de índices en el HDD del local (la medición es de la PC de desarrollo; `revisor-rendimiento` corre en el cierre de la etapa PC-2).
- Cobro con Point en serie (T-PC2-06 ya tiene su prueba), facturación de esos cobros (PC-3).
- Mejoras que aparezcan en la revisión van a `docs/ideas.md`.

## Entrada de CHANGELOG
```markdown
- T-PC2-08: **medición de PC-2 con cobros QR seguidos**. Probamos 50 cobros con QR uno atrás del otro (con un Mercado Pago simulado, sin plata real): las 50 ventas quedaron cobradas y confirmadas, cada una con un solo pago, y ningún pago de Mercado Pago se usó en dos ventas. Si un mismo pago llega a dos ventas, la caja no lo confirma en la segunda, y la base de datos también lo impide.
  - **Búsqueda de pagos y cobros más rápida:** se agregaron índices a los intentos de cobro (QR, tarjeta y transferencia). Buscar un pago ya usado y vincular un pago real con su venta ya no depende de cuántos cobros hay guardados. Se aplica sola al arrancar la próxima versión, sin cambiar nada en la pantalla.
  - La prueba con 50 cobros **reales** de Mercado Pago es opcional y la hacés vos cuando quieras (guía en la tarea). Hasta que la hagas, PC-2 sigue sin marcarse como terminada.
```

## Mensaje de commit propuesto
```text
T-PC2-08: medición de PC-2, serie de 50 cobros QR e índices
```

## Pasos [Persona]
1. (Opcional) Hacer la corrida real de 50 cobros QR con token real, según `docs/tareas/T-PC2-08/persona.md`, y pasar la fila de la consulta SQL al orquestador.
2. Decidir si PC-2 se marca como terminada o si se pide más medición (el Dueño decide; el agente no tilda PC-2 ni el checkbox de T-PC2-08 sin esa aprobación).
3. Aprobar el cierre de T-PC2-08 (ver Aprobación).

## Aprobación
- Aprobado por el Dueño delegado (2026-12-11): cerrada salvo [Persona]; 65/83 ms con 10.000 filas sintéticas aceptable, se vuelve a medir en el HDD del local en el cierre de PC-2 (si molesta: paginar, no otro índice). Commit: ver `git log`.
