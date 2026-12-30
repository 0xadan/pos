# Revisión — T-AND2-03

Revisores: alcance, datos, dinero, seguridad, caja, pruebas, disenador

## Ronda 1 (2026-12-30): los siete piden cambios

### Backend (B)
- B1 [IMPORTANTE, datos] Tres cambios de nivel sin conexión subidos juntos: se pierde el último y contesta `APLICADA` (`servicio/faltantes.go:101`).
- B2 [IMPORTANTE, dinero] Un pesable que pesó más que lo pedido no se puede anotar. Decisión: `LLEVADO` de un pesable acepta la cantidad pedida o más.
- B3 [MENOR, dinero/alcance] Porcentaje de consulta: 1 a 100 % también en el servidor. Reemplazo: múltiplo del bulto si es normal, bulto 1 si es pesable.
- B4 [MENOR, datos/seguridad] Foto: reescribir siempre el archivo y serializar la escritura, con el tope de 20 mirado antes de escribir.
- B5 [BLOQUEANTE e IMPORTANTE, pruebas] Mutaciones de Go que sobrevivieron.

### Celular (C)
- C1 [IMPORTANTE, seguridad] `salio()` no siempre borra las compras de IndexedDB; `fijarOperador` puede descartar lo leído.
- C2 [IMPORTANTE, dinero] Pantalla del peso real de un pesable (B2).
- C3 [IMPORTANTE, disenador] Inicio simple a 360: el botón de la compra se desborda.
- C4 [MENOR] Porcentaje de 1 a 100 con aviso; textos de «Voy yo»; «Hacer las compras»; nivel en una etiqueta; filtro vacío; la compra baja cada minuto; renglones partidos en vista simple.
- C5 [BLOQUEANTE e IMPORTANTE, pruebas] Mutaciones del celular que sobrevivieron.

### PC (P)
- P1 [BLOQUEANTE, disenador] A 1024×768 se cortan Producto en el borrador y «Precio de hoy» en la compra.
- P2 [IMPORTANTE, dinero] El mismo producto a dos precios arma dos líneas y la compra no se puede guardar. Decisión: una sola línea con el costo promedio, y se avisa.
- P3 [IMPORTANTE, caja] La PC deja de consultar al ver «terminada» y las fotos llegan después.
- P4 [IMPORTANTE, alcance] «Armar pedido» desde el proveedor sigue mirando 30 días.
- P5 [IMPORTANTE, disenador] Precio por kilo truncado; tres hojas a 1024; «Leer la hoja 1» sin foto; quién y cuándo anotó en Reposición.
- P6 [MENOR] Foco inicial al mandar, «Llegó» con datos viejos, textos de «Voy yo», diferencias a dos precios, parpadeo de `DiferenciasEncargo`.
- P7 [BLOQUEANTE e IMPORTANTE, pruebas] Mutaciones de la PC que sobrevivieron.

### Quedan anotados, sin corregir
- Reloj del celular adelantado más un error interno al subir: la respuesta puede quedar rechazada, con su motivo a la vista.
- Se aceptan respuestas y fotos de un pedido ya recibido: el ADR 0152 lo quiere así. No mueven plata ni stock, y queda guardado lo gastado que mostró el celular.
- Una foto cuya transacción falla deja el archivo en disco: no se pierde nada.
- «Mandada» y la hoja de mandar en la vista simple: quedan como están.

## Ronda 2 (2026-12-30)
- datos y seguridad (B1, B3, B4, C1): resueltos. dinero (B2, B3, C2, P2, P6): resueltos. caja (C4, P3, P4, P6): resueltos.
- disenador (P1, P5, C3): resueltos. Corregido en la ronda: en vista simple el motivo va debajo del nombre y «Suma a la compra» no se parte (captura de la lista mirada; el importe de siete cifras no se volvió a capturar).
- pruebas (B5, C5, P7): 31 mutaciones de Go, 15 del celular y las pedidas de la PC ahora hacen fallar su prueba, según quien las corrigió; el revisor de pruebas no volvió a correr. La de `armarPedido` se reforzó.
- También corregido: en un pesable ya pesado, «Lo llevé» conserva el peso; con un solo precio no se promedia.
- El aviso rojo «Ese pedido todavía no se envió» de las capturas sale de haber simulado el encargo, no de la app.

Quedan anotados: si se anotó un producto a dos precios y la boleta lo cobra todo a uno de ellos, no se avisa; lo anotado mientras se revisa la boleta se ve al volver a entrar; a 1024 el borrador muestra pocos renglones por el texto de WhatsApp debajo; filtros de la lista en una tira que se desliza.
