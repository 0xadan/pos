# Cierre — T-AND2-04

## Qué se hizo
- El celular vende sin conexión con la copia de precios y ofertas, guarda cada venta y la pasa a la caja en lote, una sola vez.
- La caja une cada pago digital con su cobro de Mercado Pago solo si no hay dudas; el resto espera al Dueño. El Cierre Z las muestra aparte.
- Migraciones 0138 y 0139, ADR 0149, propuestas 0178 y 0179 (maestro v3.55), láminas 04h y 04i, `docs/sistema/`, `cobros.md` y `CHANGELOG.md`.

## Qué quedó fuera
- Dar por perdida una venta cuya plata nunca entró, cuotas y alias de la cuenta: están como pregunta en `PARA-EL-DUENO.md`.
- Los menores aceptados de `04-revision.md` y los desvíos de `03-implementacion.md`.

## Mensaje de commit
```text
T-AND2-04: cierra vender sin sistema con la segunda ronda de revisión
```

## Pasos [Persona]
- QR suelto, Point sin vincular y celular real (`docs/tareas/PARA-EL-DUENO.md`).

## Aprobación
- Dueño aprobó: delegado 2026-12-30
