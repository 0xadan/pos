# Propuesta 0087 — El Cierre Z cancela los tickets en espera y admite una nota

- Estado: aprobada por delegación (2026-12-23); pendiente de aplicar al maestro
- Detectada en: lienzo «POS desde cero», lámina Z-Cierre-Z (T-NUE-20)
- Secciones del documento maestro: RF-02, RF-20, CP-45, decisiones de la sección de supuestos y formato del Cierre Z

## Motivo

La lámina dice «Hay N tickets en espera. Al cerrar se cancelan.» y suma «Nota del cierre (opcional)».

## Cambios

### RF-02

Texto actual:

```text
Con un cobro abierto o un pago no se descarta.
```

Texto propuesto:

```text
Con un cobro abierto o un pago no se descarta. Al hacer el Cierre Z se cancelan los que queden, con el motivo «Cierre de caja», auditados.
```

### RF-20

Texto actual:

```text
Los tickets en espera sobreviven al Cierre Z y pasan al turno siguiente, con aviso en el cierre.
```

Texto propuesto:

```text
Antes de cerrar, el Cierre Z avisa cuántos tickets en espera hay; al cerrar se cancelan en la misma transacción (RF-02), salvo uno con plata cobrada sin cerrar, que pasa al turno siguiente. El cierre admite una nota opcional de hasta 200 caracteres, que queda guardada y se imprime.
```

### CP-45

Texto actual:

```text
| **CP-45** | Tickets en espera al Cierre Z | 1 ticket en espera | El Cierre Z avisa; el ticket aparece en `Q` en el turno siguiente. | Borde |
```

Texto propuesto:

```text
| **CP-45** | Tickets en espera al Cierre Z | 1 ticket en espera | El Cierre Z avisa que se cancela; al cerrar queda cancelado y auditado, y no aparece en `Q` en el turno siguiente. | Borde |
```

### Tabla de decisiones

Texto actual:

```text
| Tickets en espera al Cierre Z | Pasan al turno siguiente | RF-20 |
```

Texto propuesto:

```text
| Tickets en espera al Cierre Z | Se cancelan, con auditoría | RF-20 |
```

### Impresión del Cierre Z

Texto actual:

```text
- El **Cierre Z** suma **efectivo esperado** (RN-22), **efectivo contado**, **diferencia** (`Faltante`, `Sobrante` o `Sin diferencia`) y, si quedan tickets en espera, el aviso correspondiente en singular o plural (*"Hay 1 ticket en espera. Pasa al turno siguiente."* / *"Hay N tickets en espera. Pasan al turno siguiente."*).
```

Texto propuesto:

```text
- El **Cierre Z** suma **efectivo esperado** (RN-22), **efectivo contado**, **diferencia** (`Faltante`, `Sobrante` o `Sin diferencia`) y, si hubo tickets en espera, *"Se canceló 1 ticket en espera."* / *"Se cancelaron N tickets en espera."*, la nota del cierre como *"Nota: …"* y, si alguno quedó por tener plata sin cerrar, el aviso correspondiente en singular o plural (*"Hay 1 ticket en espera. Pasa al turno siguiente."* / *"Hay N tickets en espera. Pasan al turno siguiente."*).
```
