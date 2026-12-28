# 0060 — Combos sugeridos desde las ventas y resultado de ofertas

- Estado: aceptada (2026-12-15; decisión del Dueño delegado, siempre la opción conservadora). Backend en T-PC5-12; pantalla programada (T-PC5-12, 2026-12-17; ver `docs/tareas/historial/FRONTEND-PENDIENTE-2026-12.md`).
- Cambiado en parte por: ADR 0075 (un `combos.json` inválido ya no corta el arranque)
- Tarea: T-PC5-12
- Requisitos: RF-85 a y b, RF-84, RN-17, RN-21, RN-25; CP-58, CP-61; HU-11 @PC-5.

## Contexto
El maestro pide sugerir combos a partir de lo que se compra junto (RF-85 a) y medir el resultado de cada oferta (RF-85 b). La IA para redactar títulos es opcional y queda para T-PC6-09. No hay migración: `oferta.origen` ya admite `SUGERIDA` (0039) y todo lo demás se deriva al leer.

## Decisión
1. **Análisis**: los últimos 90 días (del inicio del día local de hace 89 días al inicio de mañana, America/Argentina/Buenos_Aires) de ventas `Confirmada` o `DevueltaParcial`. Una sola consulta agregada de `pos` (`venta_estado_fecha`, `item_venta_venta`), a pedido y en el pool de lectura. Quedan afuera pesables, genéricos, productos dados de baja, AJUSTE, SENA, ENVASE y líneas suprimidas o devueltas del todo.
2. **Conteo** (dominio puro, apriori): pares y ternas con al menos `minimo_tickets` tickets; una terna solo si sus tres pares llegan al mínimo. El **complemento** es el producto que aparece en menos tickets (empate: id mayor); los demás son disparadores. `frecuencia_pb` = tickets del grupo × 10000 / tickets con todos los disparadores, truncada hacia cero.
3. **Descuento**: el tope es el de `Evaluar` (RN-25). El propuesto es la mitad del tope (un cuarto con costo estimado, RN-17, con aviso) y nunca más de la mitad del precio del complemento. Sin costo real mayor a 0 ni margen estimado mayor a 0, el grupo no se sugiere. Sin margen se lista con descuento 0 y no aceptable.
4. **Aceptar**: el cuerpo trae solo los productos; el servidor recalcula todo antes de abrir la transacción de escritura y crea una CRUZADA en BORRADOR (`origen=SUGERIDA`), nacida sobre el piso (sin PIN ni auditoría de piso), con vigencia [ahora, ahora + `vigencia_dias`]. Dentro de la transacción, en este orden: duplicado (409 `sugerencia_ya_aceptada`), solape con ACTIVA o BORRADOR (409 `oferta_solapada`), alta. Activarla sigue igual que hoy.
5. **Resultado**: avisos mostrados y aceptados de `oferta_aviso`; ventas y margen por `item_venta.oferta_id` (índice `item_venta_oferta`), sin rango de fechas, con las devoluciones posteriores. Se informa lo de la oferta (líneas con su `oferta_id` o ajustadas por su AJUSTE) y el conjunto (más los disparadores de esas ventas), y si el conjunto cumplió el piso (ganancia ≥ ⌈costo × margen mínimo⌉, antes de comisión). La comisión es la de T-PC5-06. Una oferta ACTIVA en vigencia da `final:false`; un BORRADOR no tiene resultado (409).
6. **Configuración**: `config/combos.json` (`minimo_tickets` 5, `maximo_sugerencias` 20, `vigencia_dias` 30); se lee al arrancar y uno inválido corta el arranque.
7. **Módulos**: `ofertas` es dueño del análisis y lee las ventas por el puerto `Ventas`, implementado por `ofertas/adaptadores/ventas` sobre `pos/servicio`. `pos` y `ofertas` no se importan entre sí. Las tres rutas son del Dueño.

## Limitaciones aceptadas
- **Pesables y genéricos fuera.** El ADR 0054 admite pesables en CRUZADA, pero el ticket los trae en milésimas y el piso por kg necesita una cantidad que el análisis no fija. Va a `docs/ideas.md`.
- **Título por plantilla** («D1 + D2 → C» con los nombres del catálogo); la IA queda para T-PC6-09.
- **Resultado parcial**: una oferta en curso devuelve `final:false`; no hay corte por fecha ni comparación contra un período anterior.
- Grupos de hasta 3 productos; un grupo con más no se analiza.
- **Devoluciones sin detalle de líneas** no restan del resultado de una oferta (solo las devoluciones con líneas); si existieran, el resultado quedaría algo sobrestimado.
- **Conjunto**: suma todas las líneas de cada producto disparador de las ventas de la oferta, aunque sean de otra oferta.
- **Sin índice nuevo en `oferta_aviso(oferta_id)`**: el conteo de avisos recorre la tabla (una fila por venta y oferta, chica). Se agrega con una migración si el volumen lo pide.

## Consecuencias
Sin migración ni dependencias nuevas, y sin red ni IA (CP-61). El costo es una lectura de 90 días a pedido; con el HDD del local es una consulta indexada. Si el Dueño quiere pesables o más de 3 productos, hay que decidir cantidad y piso por kg primero.
