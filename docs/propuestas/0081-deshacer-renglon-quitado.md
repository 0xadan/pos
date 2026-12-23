# Propuesta 0081 — Deshacer el último renglón quitado

- Estado: aprobada y aplicada (2026-12-23, el Dueño delegó la decisión; maestro v3.22)
- Detectada en: rediseño «POS desde cero» (N5, T-NUE-03)
- Secciones del documento maestro: RF-02 y RN-21

## Motivo

Quitar por error un renglón obliga a buscar y cargar de nuevo el producto (y el peso, si era pesable). Deshacerlo revierte una acción auditada, así que también se audita.

## Cambios

### RF-02 (se agrega al final del requisito)

Texto actual:

```text
| **RF-02** | Pausar y retomar múltiples tickets en espera, persistidos en SQLite (sobreviven a un corte de luz). Un ticket en espera se puede descartar sin retomarlo, eligiendo el motivo («No lo lleva», «Error de carga» u «Otro»): queda como cancelado y auditado. Con un cobro abierto o un pago no se descarta. | Must | PC-1 | OBJ-01 |
```

Texto propuesto:

```text
| **RF-02** | Pausar y retomar múltiples tickets en espera, persistidos en SQLite (sobreviven a un corte de luz). Un ticket en espera se puede descartar sin retomarlo, eligiendo el motivo («No lo lleva», «Error de carga» u «Otro»): queda como cancelado y auditado. Con un cobro abierto o un pago no se descarta. El último renglón quitado del ticket se puede recuperar, con sus descuentos, mientras no se haya cargado nada más ni abierto un cobro. | Must | PC-1 | OBJ-01 |
```

### RN-21 (fila nueva después de «Borrar un ítem del ticket en curso»)

Texto actual:

```text
  | Borrar un ítem del ticket en curso (`Supr`) | No | Sí |
```

Texto propuesto:

```text
  | Borrar un ítem del ticket en curso (`Supr`) | No | Sí |
  | Deshacer el último renglón quitado | No | Sí |
```

## Qué no cambia

- Sin PIN ni estados nuevos. El «Deshacer» no sobrevive a un reinicio del sistema.
