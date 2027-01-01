# Cierre — T-NUE-160 Descuento por monto

## Resumen
- Ofertas tiene el tipo «Por monto»: un porcentaje para los productos que participan cuando la compra llega a un importe
  (RF-14, CP-136). Cada producto participa con su margen y su costo, igual que categoría (RN-31); los demás quedan afuera
  con su motivo.
- La caja aplica el descuento al final del ticket, en un solo renglón («Descuento 5 % por llevar $30.000 o más, sobre
  $22.950»). Un descuento a mano al total no se suma: vale el mayor, y el que pierde queda en pausa (CP-137).
- Una devolución parcial que hace perder el descuento lo descuenta una sola vez; la devolución total cierra exacta; si no
  queda plata para devolver, se rechaza sin escribir (CP-144). El importe lo calcula el servidor, y la previa no falla
  cuando la venta tiene varias facturas.
- El aviso «Le faltan $X para el N % de descuento» sale desde el 90 % del importe, con el ahorro neto (RF-84). Los envases
  no cuentan para llegar al importe ni reciben el descuento (CP-145).
- «Cómo le fue» cuenta los tickets con una consulta agregada, sin tope.
- Documentado en esta entrega: CHANGELOG, `docs/sistema/` (módulo nuevo `ofertas-monto.md`; enlaces y tablas en ofertas,
  ticket, devolución, flujos de ofertas, datos de ventas y de ofertas, y la puerta de entrada `README.md`; listas
  generadas), ADR 0156, propuesta 0196 (pendiente del Dueño), `docs/ideas.md` (dos pendientes).
- No hay teclas nuevas: `config/atajos.json` y la ayuda `H` no cambian.
- Sin push.

## Archivos (de esta entrega, solo documentación)
- `CHANGELOG.md` (entrada arriba de «Ofertas por categoría», en «Sin publicar»).
- `docs/sistema/modulos/ofertas-monto.md` (nuevo, 199 líneas).
- `docs/sistema/modulos/ofertas.md` (una fila más en «Para qué está»), `docs/sistema/modulos/pos-ticket.md` (siete tipos y el
  paso de monto en la sección «Ofertas»), `docs/sistema/flujos/devolucion.md` (sección «Con descuento por monto»),
  `docs/sistema/flujos/ofertas.md` (sección «Oferta por monto en la caja»), `docs/sistema/datos/ventas.md` (columnas y
  tabla de la venta), `docs/sistema/datos/ofertas-carteles-etiquetas.md` (`oferta.monto_minimo_centavos`), `docs/sistema/README.md`
  (una fila en la tabla «Si querés cambiar X»).
- `docs/sistema/generado/{rutas,tablas,columnas,configuracion}.md`: regenerados con `python3 -B scripts/documentacion/generar.py`.
- `docs/decisiones/0156-oferta-por-monto-marcas-al-cargar-y-devolucion-recalculada.md` (nuevo) y su fila en `docs/decisiones/README.md`.
- `docs/propuestas/0196-oferta-por-monto-rn-18-rn-31-7-2-y-rf-84.md` (nuevo) y su fila en `docs/propuestas/README.md`.
- `docs/ideas.md`: «Pendientes de T-NUE-160» (dos líneas).
- `docs/tareas/T-NUE-160/ESTADO.md` y este `06-cierre.md`.
- No se tocó: `CLAUDE.md`, `.claude/`, `docs/analisis-funcional.md`, `docs/PLAN_IMPLEMENTACION.md`, `docs/tareas/T-NUE-161/`, código ni pruebas.

## Qué quedó fuera
- **Evidencia de F5 (verificación) pendiente.** Esta entrega no corrió `make test`, `make test-frontend`, `make lint` ni el
  e2e `oferta-monto.spec.ts`. Los registros de F3 dicen que pasaron en su momento (`03-implementacion.md`), pero el árbol
  todavía tiene cambios de pantalla en curso. Hay que correrlos antes del commit.
- **Hallazgos 2 y 8 de la revisión** (`04-revision.md`): mensaje del servidor tapado por «No se pudo calcular…» en la
  devolución, y `renglonMonto` y `usaPreviaDevolucion` que cuentan ajustes anulados. Quedan para la ronda de pantalla.
- **Láminas del celular:** `docs/diseno/android/04w-pantallas.html` (tanda 23) falta pasarla al lienzo «POS en el celular»
  de Claude Design.
- **Propuesta 0196:** pendiente de la decisión del Dueño. Hasta entonces, el maestro sigue en v3.65 y el código hace lo que
  dice la propuesta.
- **Dos pendientes de `docs/ideas.md`:** `/resultado` lento con muchas ventas con descuento (común a todos los tipos) y
  «aceptado» del aviso no recordado al recargar.
- **Índice de propuestas:** `docs/propuestas/README.md` no tiene la 0195 (la 159 no la agregó). Se agregó la 0196 y queda
  pendiente sumar la 0195 en otra tarea.

## Entrada de CHANGELOG
```markdown
- **Ofertas por monto.** En Ofertas elegís «Por monto»: un porcentaje para los productos que participan cuando la compra llega a un importe (por ejemplo, 5 % si lleva $30.000 o más). La caja lo aplica al final del ticket, en un solo renglón, «Descuento 5 % por llevar $30.000 o más, sobre $22.950». Lo reciben los productos que conservan tu margen mínimo; un producto nuevo entra solo cuando lo aceptás con «Sumarlo». Un pesable cargado por importe tecleado suma para llegar al importe, pero no recibe el descuento. Cuando falta poco, la caja dice «Le faltan $X para el N % de descuento» (sale desde el 90 % del importe y muestra el ahorro neto; no aparece si el cliente no ahorra). Si un descuento a mano al total es mayor, gana ese, y el de monto queda en pausa hasta que vuelva a ser el mejor. En una devolución, si lo que se queda ya no llega al importe, se descuenta una sola vez lo que se pierde; la devolución muestra cuánto vuelve y por qué medio antes de confirmar, y si no queda plata para devolver te lo avisa sin registrar nada. Tu PIN se pide igual que antes cuando la devolución pasa la mitad de la venta, medida con lo mayor entre lo que sale y lo que se pagó. Tiene cartel de 80 mm, A4 y texto para WhatsApp, que dicen «en productos participantes» y no muestran precios por producto. «Cómo le fue» cuenta los tickets que llegaron al importe, contra el período anterior igual. Solo vos la armás, en la PC. Las ventas anteriores no cambian (T-NUE-160, ADR 0156; la propuesta 0196 espera tu aprobación).
```

## Mensaje de commit propuesto
```text
T-NUE-160: descuento por monto
```

## Pedidos al Dueño
1. **Láminas.** `docs/tareas/T-NUE-160/laminas.md` pide que las mire el Dueño (ofertas y caja las aprueba solo él, según
   `CLAUDE.md`). La fila 64 del registro delegado ya las marca como aprobadas. Hay que confirmar cuál vale. Las preguntas
   son las de `laminas.md`, «Para que mire el Dueño».
2. **Propuesta 0196.** Aprobar o corregir cada punto. Puntos que más importan: el texto del renglón con el importe mínimo; el
   aviso con ahorro neto desde el 90 %; que el pesable por importe tecleado no reciba el descuento (D1, difiere del análisis);
   que el producto nuevo espere «Sumarlo» (D5, agrega «antes de Sumarlo»); devolución con efectivo primero; y el tope de PIN
   con lo mayor.
3. **`.claude/rules/dinero.md`** (no editada): que el descuento por monto se calcula al final, trunca por unidad al centavo
   (`DescuentoTruncado`) y guarda la regla en la venta. No hay ninguna línea del descuento por monto en ese archivo.
   Propuesta de texto: «El descuento por monto trunca por unidad al centavo (`DescuentoTruncado`) y guarda su importe mínimo y su
   porcentaje en cada ajuste de la venta; un cambio de la oferta no altera una venta hecha.»
4. **`.claude/rules/cobros.md`** (no editada, línea 30 sobre devoluciones): que la devolución de una venta con descuento por
   monto se recalcula en el servidor, con la previa `POST /api/ventas/{id}/devoluciones/previa`, y que nunca se calcula en la
   pantalla.
5. **Orden de los medios en la devolución** con dos pagos (efectivo primero): confirmar, o pedir otro orden.

## Pasos [Persona]
- Mirar las láminas y decir si valen (punto 1 de «Pedidos»). Sin eso no se aprueba el diseño de ofertas y caja.
- Decidir la propuesta 0196 (punto 2). Si se aprueba, pasarla al maestro es otra tarea; esta no toca `docs/analisis-funcional.md`.
- Decidir las reglas de `.claude/rules/` (puntos 3 y 4): las cambia el Dueño.
- Pasar la lámina del celular al lienzo «POS en el celular» de Claude Design (`docs/diseno/android/04w-pantallas.html`).
- Marcar T-NUE-160 en `docs/PLAN_IMPLEMENTACION.md` cuando apruebe la verificación (lo hace el orquestador).

## Evidencia
- `python3 -B scripts/documentacion/generar.py --check`: «Documentación al día.» (corrido al final de esta entrega).
- Pruebas: no corridas por esta entrega (ver «Qué quedó fuera»).

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente
