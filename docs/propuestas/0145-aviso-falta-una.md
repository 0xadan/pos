# Propuesta 0145 — La caja avisa cuando falta una para la oferta

- Estado: aprobada por el Dueño (2026-12-26: «si hacelo asi»); programada; aplicada al maestro (v3.33)
- Tarea: T-NUE-148
- Secciones del documento maestro: RF-84 y CP-101

## Motivo

La caja solo avisaba las ventas cruzadas. Con un «2 por», el cajero se enteraba recién al pasar el segundo y no podía ofrecérselo al cliente.

## Texto propuesto

- **RF-84**, al final: «La misma tarjeta avisa cuando a una **oferta por cantidad** le falta una sola unidad para entrar («Llevando 1 más: 2 x Pepsi 1,5 L por $3.500. Ahorra $500.»), con un botón para sumar una más de lo mismo; si la oferta es de todo un grupo, dice que puede ser cualquiera. Cuando ya entró una vez, no insiste. Los combos no avisan. Entre varias, sale la que más ahorra, y la que el cajero cerró no vuelve a salir en ese ticket.»
- **CP-101:** falta una para la oferta.

## Impacto

- Sin migración. Usa la misma tarjeta, las mismas rutas y el mismo registro de avisos (`oferta_aviso`).
- API: `GET /api/caja/ofertas/aviso` suma `falta_una` en la salida y acepta `?omitir=1,2` con las que ya se cerraron.
- El ahorro se calcula probando el ticket con una más, así que descuenta otras ofertas que se pisen. Si no conviene, no avisa.
- «Cómo le fue» muestra también cuántas veces se ofreció una oferta por cantidad.
