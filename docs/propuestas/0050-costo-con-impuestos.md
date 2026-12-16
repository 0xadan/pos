# Propuesta 0050 — Costo con impuestos: sumar IVA y otros, o usar el precio final

- Estado: aprobada y aplicada (Dueño, 2026-12-16, v3.14)
- Detectada en: pedido del Dueño (2026-12-16, revisión del estilo Almacén)
- Secciones del documento maestro: 2.4 (RF nuevo), 7.2 (`PROVEEDOR`)

## Motivo
Algunos proveedores pasan el precio sin IVA ni otros impuestos y otros pasan el precio final. Si se carga el precio sin impuestos como costo, el margen y la ganancia salen más altos de lo que son. El cálculo con IVA hoy solo existe en el importador de StarPOS.

## Texto actual
No existe. El costo se carga como un importe único.

## Texto propuesto (2.4, RF-92)
> **Costo con impuestos.** Al cargar el costo en la ficha, en el alta o en una compra, el operador elige «Falta sumar impuestos» (IVA 21 %, 10,5 % o sin IVA, más un porcentaje de otros impuestos) o «Ya es el precio final». Los dos porcentajes se calculan sobre el precio del proveedor, sin IVA. La pantalla muestra el desglose, y el costo que se guarda es siempre el **final**. En una compra se aplica a toda la boleta, el IVA se puede cambiar en cada producto, y la elección se puede recordar para el proveedor. | Should | PC-6 | OBJ-04

En 7.2, `PROVEEDOR` suma `boolean costo_sin_impuestos`, `int iva_pb` y `int otros_impuestos_pb` (puntos básicos).

## Impacto
- Dinero: el cálculo vive en `shared/dinero`, en un único redondeo al centavo, mitad lejos de cero (como `ParsearCostoConIVA`).
- No cambia la facturación, los precios ya cargados ni el historial: `costo_centavos` sigue siendo el costo final.
- Pruebas: $1.200 + 21 % + 3 % = $1.488; precio final sin cambios; preferencia del proveedor; redondeo.

## Confirmado por el Dueño (2026-12-16)
1. «Otros impuestos» se calcula sobre el precio sin IVA.
2. Hay boletas que mezclan 21 % y 10,5 %: el IVA se puede elegir por producto.

## Alternativas
- Guardar el costo neto y los impuestos por separado: toca rentabilidad, compras, boletas y listas sin mejorar el dato que se usa. Descartada.
