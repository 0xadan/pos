# Cierre — T-DIS-04

## Qué se hizo
- Todos los modales de la caja pasan a la forma del diseño «Mostrador»: pesable, genérico, producto nuevo, cliente, espera, cancelar, ajuste, retiro/ingreso, proveedor, fondo fijo, seña/envase, declaración, cierre Z, cierre X, reimprimir cierre, informe, ventas, devolución, precio, etiquetas y ayuda.
- Teclado numérico en pantalla en los modales con importes, reutilizando `lib/tecladoNumerico.ts`. Ventanita de PIN aparte, con teclado, que dice para qué es; `G` la abre directo. Misma regla RN-21 y misma auditoría.
- Cierre Z nuevo (conteo por billete con $5.000, $200 y $100; cierre del turno con ventas por medio, efectivo, declarado y diferencia). Cierre X aparte y ciego, con el mismo estilo.
- Informe con ticket promedio, impresión (`POST /api/informes/ventas/imprimir`), píldoras Hoy / Ayer / Esta semana y «Otro rango».
- Ventas con columnas de medio y factura, búsqueda por número o por importe. Devolución en ventana propia con − / +, «Devolvele $X por <medio>» y «Anular venta».
- Consultor de precio por nombre (`GET /api/caja/consultor?q=`), etiquetas con precio anterior y ayuda `H` por temas en cuatro columnas.
- API chicas: ticket promedio e impresión del informe, medios y factura y filtro por importe en la lista de ventas, precio anterior en etiquetas, `tema` y `corto` en la ayuda, previa del ajuste (`POST /api/caja/ticket/ajustes/previa`).
- Revisión: una lectura del lector no confirma PIN ni cierra el turno; Monedas como los demás importes; error de descuento sin perder lo escrito; NC de anulación completas; «Sin facturar (omitida)» en Ventas.
- Verificado en la integración: Vitest 3440, `make lint`, `make test` y `make test-e2e` en 3 partes (420 sin fallas). Lado a lado en `pos-rediseno/t-dis-04/final/`.

## Desvíos aceptados respecto del lienzo
Vienen de las bitácoras (`03-a.md` a `03-d.md`, `03-b`, `03-c`, `03-d`) y de las decisiones del Dueño (`ESTADO.md`).

- **Ajuste:** «Todo el ticket / Solo la línea» en la misma fila que Porcentaje / Importe (el lienzo no lo dibuja). Fondo fijo sin vista previa (el importe se ve en el campo).
- **Movimiento:** el retiro puede ir sin motivo; el ingreso exige motivo (decisión 9).
- **Proveedor:** Importe y Factura se ocultan mientras se busca o se da de alta; la factura viaja como concepto «Factura <texto>».
- **Seña/Envase:** Devolver conserva el campo «Motivo» (obligatorio en el backend).
- **Producto nuevo:** Categoría en lista (sin Rubro, sin API nueva); Costo opcional; la marca de Open Food Facts se guarda pero no se muestra.
- **Cliente:** alta con nombre y teléfono, límite 0 («Fiado sin tope»).
- **Espera:** «Guardar el actual en espera» deja la lista abierta y al día.
- **Cancelar:** los números 1, 2 y 3 eligen el motivo (acelerador).
- **Pesable:** «Por importe» sin atajos de gramos. La devolución de un pesable es parcial con un campo de kilos en lugar de − / + (decisión 10, RF-33).
- **Declaración:** el conteo mide 860 px y las filas 46 px; la frase del backup va en el pie del Z (obligatoria, T-PC1-25); el Z no tiene paso de confirmación (Enter solo cierra con la frase escrita); el F2 conserva el paso «Resultado del arqueo».
- **Z conservado (el lienzo no lo dibuja):** lotes de tarjeta, cobros de cuenta, gastos y devoluciones en efectivo, detalle de movimientos, línea de apertura y operador, aviso de tickets en espera antes y después de cerrar.
- **X:** «Movimientos del turno» en lugar de «Debería haber»; no muestra esperado, declarado ni diferencia.
- **Informe:** «Vendido» es lo bruto (como el ticket promedio); el neto va aparte. Por día queda como tabla. Informe de 960×680 px.
- **Devolución:** motivos en píldoras debajo del recuadro; el tramo se arma solo con un medio; − desactivado en 0 y + en el tope; «Devolvele $X por <medio>» en lugar de «…a la cuenta del cliente» (decisión 9).
- **Ventas:** búsqueda por importe dentro del período (por número, en todas las fechas); la fecha va bajo la hora solo si la venta no es de hoy; el número de comprobante tiene punto de venta de 5 dígitos (formato de ARCA).
- **Precio:** con varios resultados por nombre, lista para elegir sin ↑/↓.
- **Etiquetas:** campo «Sumar un producto» a la derecha de la frase.
- **Ayuda:** filas en el orden del catálogo; las teclas de etapas futuras en gris con «· PC-4»; «No hacen nada» en la columna más corta.
- **Cambio de costumbre:** en los importes el punto separa miles (`2.500` = $2.500). Los puntos del PIN son 4 de guía que llegan hasta 8.

## Qué quedó fuera
- **Pendiente de decisión del Dueño:** el tamaño del JS subió +6,7 % (224.404 B gzip frente a 210.380 B; el tope era +5 %, 220.899 B). Lo decide el Dueño.
- **Pendientes a `docs/ideas.md`:** rubro en el alta rápida; atajos de valores configurables; mostrar la marca de Open Food Facts; ↑/↓ en la lista de Precio; factura de proveedor con columna propia; ubicación de «Sumar un producto» en Etiquetas; orden de la ayuda.
- **Pendiente de otro agente:** `05-verificacion.md`.
- **Por el orquestador:** tildar T-DIS-04 en el plan con la aprobación del Dueño.

## Entrada de CHANGELOG
Ya está en la sección «Sin publicar» (entrada de T-DIS-04 con sus subitems, incluido el cambio de costumbre de los puntos de miles).

## Mensaje de commit propuesto
```text
T-DIS-04: modales de la caja como el diseño
```

## Pasos [Persona]
- Decidir si se acepta el aumento de +6,7 % del tamaño del JS (o se pide bajarlo).
- Revisar el lado a lado de `pos-rediseno/t-dis-04/final/` contra el diseño, si quiere confirmar los desvíos.

## Aprobación
- Dueño aprobó: sí (2026-12-14), con las decisiones 10 (pesables parciales con kilos) y 11 (tamaño del JS aceptado). Commit: «T-DIS-04: modales de la caja como el diseño».
