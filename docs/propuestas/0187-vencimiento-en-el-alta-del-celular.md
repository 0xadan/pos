# Propuesta 0187 — El vencimiento al dar de alta un producto desde el celular (RF-36)

- Estado: aprobada por el Dueño (2026-12-30, lista de decisiones para la corrida nocturna); aplicada al maestro (v3.63, 2026-12-31)
- Detectada en: T-AND2-05, pregunta «Para decidir»
- Sección del documento maestro: 3 (RF-36)

## Motivo
El Dueño lo pidió: «si doy de alta desde el celular quisiera también poder poner el vencimiento». RF-36 no dice dónde se pone la fecha en el celular, y hoy solo se puede en la PC.

## Texto actual
> La puede cambiar también el Cajero, sin PIN.

## Texto propuesto
> La puede cambiar también el Cajero, sin PIN. Se puede poner también al dar de alta un producto desde el celular.

## Límites
- Dar de alta pide conexión, así que la fecha no pasa por lo que se anota sin conexión. RN-29 no cambia.
- Cambiar la fecha de un producto que ya existe sigue siendo de la PC.

## Impacto
- Código: `vence_el` en `POST /api/celular/productos`, y el campo en las dos altas del celular. Sin migración.
- Láminas: `docs/diseno/android/04u-pantallas.html`.
