# Análisis — T-AND3-05

## En alcance
- **RF-97:** el Dueño o un cajero escanea productos seguidos y carga cuántos hay; se ve lo que dice el sistema y las diferencias. Nada cambia hasta «Aplicar el conteo», con PIN del Dueño: un ajuste de stock por diferencia (RF-19), auditado (RN-21). Un conteo sin aplicar se retoma o se descarta.
- **CP-116:** con una diferencia sin aplicar, el stock no cambia; al aplicar con PIN queda un ajuste por la diferencia.
- **RN-29:** aplicar un conteo pide conexión.
- Lámina: `04b-pantallas.html`, «Contar stock por pasillo».

## Ya existe
- `movimiento_stock` con tipo `AJUSTE`, el ajuste a mano (solo el Dueño, en la PC), la hoja del PIN y la cámara del celular con una sola función.

## Huecos, decididos por delegación
1. **Se vende mientras se cuenta.** Se guarda lo que decía el sistema al contar cada producto. Al aplicar se suma la diferencia al stock de ese momento; no se pisa con lo contado.
2. **El Dueño corrigió a mano un producto ya contado.** La diferencia ya no vale: ese producto se cuenta de nuevo antes de aplicar.
3. **Un solo conteo abierto en el local,** compartido entre celulares. Con dos, el mismo producto se corregiría dos veces.
4. **El mismo producto en dos lugares:** al leerlo otra vez se elige «Sumar» o «Contar de nuevo».
5. **Contar pide conexión,** además de aplicar: hay que saber qué dice el sistema en ese momento. Lo contado vive en la PC.
6. **Dónde se guarda:** `conteo_stock` y `conteo_stock_renglon` (7.2, propuesta 0185).
7. **El Encargado no cuenta:** RF-97 nombra al Dueño y al cajero, y al Encargado no se le muestra el stock.
8. **El cajero sí ve «Contar stock» en Más.** La nota de `04b` decía que no; manda RF-97.
9. **PIN:** el Dueño ya lo puso al entrar (RN-21); con un cajero se pide cada vez. Descartar no lo pide: no cambia nada.
10. **Sin nombre de pasillo:** la lámina lo dibuja, pero RF-97 no lo pide y hay un solo conteo. Va quién lo empezó y cuándo.
