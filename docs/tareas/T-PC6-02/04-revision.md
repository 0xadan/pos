# T-PC6-02 — Revisión (F4)

Revisores: alcance, datos, dinero, seguridad, pruebas, rendimiento, caja, disenador. Una ronda (riesgo alto: `revisor-pruebas` con mutaciones a mano).

## Ronda 1
| Revisor | Hallazgo | Nivel | Estado |
| :--- | :--- | :--- | :--- |
| alcance | Falta `03-implementacion.md` con los desvíos (tope 999.999.999, ADR 0064) | IMPORTANTE | corregido (`03-implementacion.md`) |
| alcance | `ESTADO.md` desactualizado (seguía en F3) | IMPORTANTE | corregido |
| datos | Sin CHECK `cerrado_en >= enviado_en` | MENOR | sin cambio: `cerrado_en` lo escribe T-PC6-03; anotado para esa tarea |
| datos | `LeerPedido` trae el costo actual del producto | MENOR | sin cambio: desde `ENVIADO` el servicio no informa costos (inmutabilidad, Parada 1) |
| datos | `ReemplazarBorrador` no cambia `usuario_id` (lo pisa `MarcarEnviado`) | MENOR | sin cambio: coherente con el contrato (`usuario_id` = quien envía) |
| datos | Falta prueba de «última compra con pack 1 cae al código de barras» | MENOR | corregido (yerba con compras 6 y 1 → pack 12 del código) |
| dinero | `CantidadSugerida` sin tope (más de un millón de unidades no se podría guardar) | MENOR | sin cambio: inalcanzable en un almacén |
| dinero | Renglón con costo 0 no suma al total estimado | MENOR | sin cambio: anotado en las notas de diseño (la pantalla lo muestra «sin costo») |
| seguridad | `enviar` con cuerpo vacío no tiene prueba de 403 específica | MENOR | sin cambio: la prueba HTTP de HU-14 envía con cuerpo vacío como Dueño |
| rendimiento | Sin `LIMIT` en la lista (acotada por catálogo y ventana ≤ 90 días); usa `venta_estado_fecha`, `item_venta_venta`, `compra_item_producto`, `codigo_barra_producto` | MENOR | sin cambio |
| pruebas | Mutación sobreviviente: tope acumulado del total estimado | IMPORTANTE | corregido: caso de dos renglones que juntos pasan el tope y caso justo en el tope; la mutación ahora muere |
| pruebas | `Vedadas` no se cruza con el mux real | IMPORTANTE | ya cubierto: `TestHTTP_Cajero403_ReposicionYPedidos` recorre las 7 rutas por `permisos.Aplicar` sobre el mux real |

Mutaciones (9): devolución en la rotación, `AND estado='BORRADOR'` del envío, costos sin tilde, escape del enlace, ruta fuera de `Vedadas`, bultos → murieron. Tope acumulado → sobrevivía; corregido y verificado (muere).

Sin bloqueantes ni importantes abiertos.

## Pantalla (F4, 2026-12-18)
Revisores: alcance, caja, diseñador (comparación lado a lado contra `almacen/render`, ver `comparacion.md`).

| Revisor | Hallazgo | Severidad | Estado |
| :--- | :--- | :--- | :--- |
| alcance | Sin bloqueantes ni importantes; spec temporal sin trackear | MENOR | borrada |
| caja | La lectura entraba al buscador mientras se enviaba (`ocupado`, modal aún no abierto) | IMPORTANTE | corregido: `modalAbierto()` incluye `ocupado` |
| caja | Foco inicial del buscador al abrir el borrador | MENOR | sin cambio |
| diseñador | Pie «Incluir último costo» saltaba 20 px; fecha «9/12» sin cero; «✓ Copiado» sin verde; aviso del 409 sin ✕ | IMPORTANTE (4) | corregidos |
| diseñador | 12 diferencias de medidas e íconos | MENOR | sin cambio, listadas en `comparacion.md` |
