# Propuesta 0110: deshacer el descarte de un ticket en espera

**Estado:** aprobada por delegación (2026-12-23); pendiente de aplicar al maestro.

La lámina C-En-espera muestra «Descartaste el ticket de las 10:27 ($5.840). Deshacer».

## Cambio a RF-02
Después de «queda como cancelado y auditado.» agregar:

> El descarte se puede deshacer durante 10 minutos, en la misma caja y el mismo turno: se crea un ticket en espera nuevo con los mismos renglones; el cancelado queda como está y la auditoría liga los dos.

## Cambio a 7.4, Venta
Debajo del diagrama (que no cambia: `Cancelada` sigue siendo final) agregar:

> Deshacer un descarte no es una transición: nace otra venta en `Pausada` (`[*] --> Pausada: deshacer descarte`), copia de la cancelada.

Y en el diagrama agregar la línea `[*] --> Pausada: deshacer descarte`.

## Cambio a RN-21
Sumar a las acciones auditadas sin PIN: «recuperar un ticket en espera descartado».
