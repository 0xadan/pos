# Diseño — T-PC6-13 Pendientes menores: dos variaciones

5 bocetos en `../pos-rediseno/bocetos/T-PC6-13/project/<Nombre>.dc.html`; PNG en `…/render/` (1366×768). Generador: `gen/gen.py` (ejecuta los de T-PC5-04 y T-PC5-08 sin que guarden nada y cambia solo lo nuevo). Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC6-13 PANTALLAS="ProductoFotoCajero ProductoFotoSinPermiso ProductoFotoTope ConciliacionNuevasFilas ConciliacionNuevasFilasTodos"`. **Aprobado por el Dueño (2026-12-16) con los ajustes de abajo, ya aplicados.**

| Artboard | Estado | Base aprobada |
| :--- | :--- | :--- |
| `ProductoFotoCajero` | Ficha con foto, opera un Cajero: sin «Quitar fondo» | `ProductoFoto` (T-PC5-04) |
| `ProductoFotoSinPermiso` | 403 `sin_permiso` al quitar el fondo | ídem + aviso de `ProductoFotoErrorFondo` |
| `ProductoFotoTope` | 429 `tope_quitar_fondo` (Dueño) | `ProductoFoto` |
| `ConciliacionNuevasFilas` | Un CUIT: filas `doble_comprobante` y `cuit_distinto` | `ConciliacionCuit` (T-PC5-08) |
| `ConciliacionNuevasFilasTodos` | Las mismas filas con «Todos» | `Conciliacion` |

Guía: 3.1 (deshabilitado con el motivo, peligro secundario), 3.4 (tabla con botones por fila), 3.9 (aviso de una línea y de dos líneas). Sin patrones nuevos.

## Textos
- Contrato (`02-plan.md` → «Contrato de la API»), tal cual: «Esto lo puede hacer solo el Dueño.», «Llegaste al tope de fondos quitados de hoy. Probá mañana.».
- Cambiados respecto del contrato (decisión del Dueño): `doble_comprobante` se muestra «Pago con dos facturas» (el contrato dice «El pago tiene más de un comprobante vigente.») y `cuit_distinto`, «Factura de otro CUIT» («El comprobante pertenece a otro CUIT que la cuenta del pago.»); la pantalla los pone por `tipo`.
- Ya aprobados: «Revisar», «Venta 0379», «Subir foto», «Sacar con la webcam», «Quitar fondo», «Quitar foto», «Sesión: Ana (Cajero)». Propios: ninguno.

## Decisiones
1. **Cajero: «Quitar fondo» oculto**, no apagado (decisión del Dueño en T-PC5-04, n.º 2). Se va también la línea de Google y «Quitar foto» ocupa todo el ancho.
2. **Resto de la ficha del Cajero** como T-PC4-02 (decisión 6): sin «Compras» en el menú y sin historial de precios. Costo, «Calcular con el margen de la categoría» y «Dar de baja» quedaron como en la base: no son de esta tarea.
3. **403:** aviso rojo de una línea arriba de la ficha, como los demás errores de la foto. Solo se ve si el operador cambió con la ficha abierta; después el botón ya no está.
4. **Tope del día:** aviso ámbar en el lugar de la línea de Google (decisión del Dueño) y «Quitar fondo» apagado hasta volver a abrir la ficha. No reintenta solo.
5. **Conciliación:** las dos filas llevan un título corto como las otras siete, «Venta 0000» debajo y «Revisar ›», que lleva a comprobantes. Mismo patrón que las demás.

## Decisiones del Dueño (2026-12-16)
1. Los títulos son «Pago con dos facturas» y «Factura de otro CUIT»; con «Todos» ya no se cortan.
2. La fila no muestra los números de los comprobantes ni el otro CUIT (el contrato no los trae).
3. Si la ficha del Cajero muestra el costo queda para T-PC4-02.
