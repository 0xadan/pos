# Cierre — T-PC3-03 Cola por CUIT + PV e idempotencia

## Resumen
F6 hecha: ADR 0039, CHANGELOG, CLAUDE.md (una línea y adaptadores regenerados) y skills corregidas. Nada visible para el Dueño todavía. El cierre de la tarea espera la aprobación del Dueño delegado (F7) y el merge a `main`.

## Qué se hizo
- `docs/decisiones/0039-cola-cuit-pv-idempotencia.md` (nuevo) y fila en `docs/decisiones/README.md`.
- `CHANGELOG.md`: entrada T-PC3-03 en "Agregado" (base interna, sin nada visible).
- `CLAUDE.md`: una línea en las reglas de ARCA (un número en vuelo por serie, ADR 0039). Regenerado con `python3 scripts/agentes/generar.py` (`AGENTS.md` y adaptadores).
- Skills corregidas (y sus copias generadas en `plugins/pos/`):
  - `arca-wsfev1`: la firma CMS ya no dice "Go no firma" (ADR 0037); `R` y respuesta perdida siguen las reglas del ADR 0039; cola por serie.
  - `maquinas-estados`: `PendienteCAE → RechazadaARCA` es rechazo firme de `R`, no "error de validación".
  - `outbox-idempotente`: el orden por serie lo da el emisor, no el outbox FIFO.
- Revisor fiscal y demás roles: sin cambios (no contradecían el ADR).

## Desvíos del ADR frente al plan v2.1
- `NUMERO_AJENO` no existe: se eliminó en la revisión de F4. Un caso de "no existe y último ≠ N−1" queda como incierto.
- `shared/outbox` tiene `Resultado.Cierre` (no estaba en el plan).
- La migración 0019 se editó antes del merge (no está en `main`). Ya está escrito en el ADR.

## Qué quedó fuera
- Crear comprobantes desde la venta (T-PC3-04).
- Corregir un rechazo, descartar, reintentar a mano, alertas y RF-75 (T-PC3-08).
- Homologación real con ARCA (T-PC3-10).
- Sumar `error_codigo` a 7.2: solo propuesta futura. No se editó el documento maestro.

## Pendientes
- **Del Dueño:** cómo se destraba una serie bloqueada por un incidente (`CONFLICTO_CAE`, `PV_CAMBIADO`). Se propone en T-PC3-08. Hasta entonces la serie queda parada.
- **T-PC3-10:** confirmar contra ARCA real la respuesta de `FECompConsultar` a un número inexistente y el reenvío con último = N−1. Avisar que conviene un punto de venta exclusivo del POS (la web de ARCA comparte la numeración).
- **Antes de la primera factura real:** que T-PC3-08 muestre las series bloqueadas (hoy no hay alerta).
- **Verificación pendiente:** que `cmd/server` escuche solo en `127.0.0.1` (sin verificar en `05-verificacion.md`).
- **Registro:** `docs/decisiones/README.md` no lista 0035 a 0038 (ya existían). Se anota aparte, no lo tocó esta tarea.
- **Revisar:** `docs/tareas/AUTONOMO.md` figura en el diff de la rama; confirmar que el cambio es intencional al hacer merge.

## Entrada de CHANGELOG
```markdown
- T-PC3-03: base interna de la facturación, todavía sin nada visible. Cada factura guarda su número antes de pedirle el CAE a ARCA. Si la respuesta se pierde, primero se consulta a ARCA y se recupera el CAE, sin repetir números ni dejar huecos. Si ARCA rechaza una factura, el número se libera. Si aparece un problema, esa numeración queda parada hasta que se resuelva. Todavía no factura en la caja.
```

## Mensaje de commit propuesto
```text
T-PC3-03: cola por CUIT + PV e idempotencia de la emisión
```

## Pasos [Persona]
- (ninguno para esta tarea). Decisión pendiente del Dueño: cómo se destraba una serie bloqueada (ver Pendientes).

## Aprobación
- Dueño aprobó: <pendiente> · Commit: `<pendiente>`
