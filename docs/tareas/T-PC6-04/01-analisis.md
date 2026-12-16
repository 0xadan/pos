# T-PC6-04 Stock opcional — análisis (F1)

Analista: `analista-requisitos` (2026-12-16). Modo backend.

## 1. Entrada de la tarea
- Plan: «Global, por categoría o producto; `Alt+S` en la búsqueda (RF-19, RN-05)». Va al final de PC-6 (decisión del Dueño, 2026-12-15).
- Acepta: con stock apagado no se bloquea ni se descuenta; con stock activo se descuenta al confirmar.
- Sin [Persona] ni [Bloquea].

## 2. Requisitos y reglas citados
- **RF-19** (§2.5, Could, PC-6): control de stock opcional (global/categoría/producto).
- **RN-05**: con stock desactivado no se descuenta inventario ni se bloquea el cobro.
- **§5 atajos**: `Alt+S` muestra el stock del artículo seleccionado, dentro de la búsqueda y solo si el stock está activo.
- **§10.5**: flag `stock_control_global` = `false` por defecto; búsqueda muestra stock (`Alt+S`) si está activo.
- **7.2**: `producto.controla_stock` (bool), `producto.stock_milesimas` (int), `categoria.controla_stock` (bool).
- **Inmovilizado (RF-22, línea 304)**: si el stock está activo se muestra además el capital parado (stock × costo). El mapa existe en `backend/internal/pos/dominio/mapa_productos.go`.
- **RF-90 / CP-71**: la comparación pedido-recibido no cambia stock.
- **HU-14 escenario `@PC-6`**: con stock apagado para «Verdulería», las ventas no exigen stock y alimentan la reposición (ya cubierto por T-PC6-02; acá por no regresión).
- **RN-24**: el asistente nunca cambia stock.

## 3. Estado del código
- `stock_control_global` ya existe en `shared/flags` (etapa PC-6) y en `config/features.json` (ADR 0025).
- Las columnas de stock no existen en ninguna migración (ADR 0007: las agrega la migración de su etapa) → migración nueva.
- Confirmación de venta: `pos/servicio/cobro.go` (`VentaConfirmada`) y `pos/servicio/cobro_parcial.go`. Devolución: `pos/servicio/devolucion.go`. Compras RF-65: `catalogo/servicio/compras.go`.
- Cantidades en milésimas ya en uso (pesables).

## 4. Escenarios y CP
- No hay escenario `@PC-6` propio de stock ni CP de stock. Pruebas nuevas citan RF-19 y RN-05 (sin inventar CP).

## 5. Reglas de CLAUDE.md que aplican
Milésimas `int64`; tablas de registro de solo agregado (movimientos de stock); descuento en la misma transacción de la confirmación (no es efecto externo, no va por outbox); idempotencia (no descontar dos veces); API para Android; migración solo hacia adelante con número reservado; auditoría según RN-21; sin editar el maestro.

## 6. Backend (en alcance)
1. Migración: `producto.controla_stock`, `producto.stock_milesimas`, `categoria.controla_stock`, tabla de movimientos de stock de solo agregado.
2. Regla de dominio pura «controla stock efectivo».
3. Descuento al confirmar (las dos rutas), en la misma transacción, idempotente.
4. API de catálogo: leer/editar `controla_stock` de producto y categoría; `stock_milesimas` en búsqueda y detalle solo con stock efectivo activo.
5. Flag global como interruptor maestro.
6. No regresión con el flag apagado.

## 7. Pantalla diferida
`Alt+S` en la búsqueda; casilla «Controlar stock» en producto y categoría; interruptor global en Configuración; ayuda `H` con `Alt+S` habilitada; cualquier aviso visual.

## 8. Fuera de alcance
Stock mínimo/máximo (ADR 0064), lotes y vencimientos (T-PC6-05), escritura de stock por el asistente (RN-24), etiquetas, ofertas y fiscal.

## 9. Huecos (motivo A → Dueño delegado)
1. Combinación global/categoría/producto. A (recomendada): global = interruptor maestro; con global activo controla el producto con `controla_stock` o cuya categoría lo tenga. B: producto > categoría > global con nulos (no está en 7.2).
2. ¿Bloquea el cobro sin stock suficiente? A (recomendada): no bloquea, permite negativo. B: bloquear con PIN (amplía alcance).
3. ¿Devolución repone? ¿Compra RF-65 suma? A (recomendada): sí, en la misma transacción, solo si el producto controla stock. B: no.
4. ¿Ajuste manual (stock inicial/corrección)? A: endpoint solo Dueño, motivo obligatorio, movimiento + auditoría. B: sin ajuste.
5. API de `Alt+S`: `stock_milesimas` y `controla_stock` efectivo en búsqueda y detalle; sin endpoint nuevo.
6. Pesables, combos, ofertas: delta = cantidad en milésimas del ítem del producto real.
7. Capital parado en inmovilizado: el mapa ya existe → ¿se incluye?
8. Al activar el control, el stock arranca como está (0 si nunca se cargó); al apagarlo se conserva.
