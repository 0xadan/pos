# ADR 0101: datos del envío del pedido y texto de WhatsApp

Estado: aceptada (2026-12-23). Reemplaza el punto 5 (texto) del ADR 0064 y su regla de no informar costos en un pedido enviado.

1. Texto: «Hola {nombre del contacto}, te paso el pedido de {comercio}:», un renglón «• 8 packs …», «• 6 u. …», «• 9 kg …» o «• 2 piezas … (9 kg)», con «, último costo $X» y «Total estimado: $X» solo si se pide, y «Gracias.». Sin fecha.
2. Al enviar, en la misma transacción, se fijan `ultimo_costo_centavos` por renglón, `total_estimado_centavos`, `contacto_envio`, `medio_envio` y `llega` (migración 0086); un trigger impide cambiarlos después. Los pedidos enviados antes quedan sin esos datos.
3. `llega`: la que manda la pantalla (no anterior a hoy) o el primer día posterior que nombre «Días de visita» del proveedor; si no nombra ninguno, vacía.
