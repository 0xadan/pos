# Propuesta 0079 — Descartar un ticket en espera

- Estado: aprobada y aplicada (2026-12-23, el Dueño delegó la decisión; maestro v3.22)
- Detectada en: rediseño «POS desde cero» (N1, T-NUE-01)
- Secciones del documento maestro: RF-02, RN-21 y 7.4

## Motivo

Un ticket en espera que el cliente abandonó solo se saca retomándolo (lo que manda el ticket abierto a espera) y cancelándolo.

## Cambios

### RF-02

Texto actual:

```text
| **RF-02** | Pausar y retomar múltiples tickets en espera, persistidos en SQLite (sobreviven a un corte de luz). | Must | PC-1 | OBJ-01 |
```

Texto propuesto:

```text
| **RF-02** | Pausar y retomar múltiples tickets en espera, persistidos en SQLite (sobreviven a un corte de luz). Un ticket en espera se puede descartar sin retomarlo, eligiendo el motivo («No lo lleva», «Error de carga» u «Otro»): queda como cancelado y auditado. Con un cobro abierto o un pago no se descarta. | Must | PC-1 | OBJ-01 |
```

### RN-21 (fila nueva después de «Cancelar un ticket con ítems»)

Texto actual:

```text
  | Cancelar un ticket con ítems (`F11`, con motivo) | No | Sí |
```

Texto propuesto:

```text
  | Cancelar un ticket con ítems (`F11`, con motivo) | No | Sí |
  | Descartar un ticket en espera (RF-02, con motivo) | No | Sí |
```

### 7.4, diagrama de Venta (transición nueva)

Texto actual:

```text
    Pausada --> EnCurso: Q y retomar
```

Texto propuesto:

```text
    Pausada --> EnCurso: Q y retomar
    Pausada --> Cancelada: descartar (motivo)
```

## Qué no cambia

- No hay estados nuevos ni PIN: es la misma cancelación que `F11`, con los motivos como lista cerrada.
