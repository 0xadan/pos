# Propuesta 0196 — Oferta por monto: RN-18, RN-31, RF-84, 7.2 y 10.5

- Estado: aprobada (2027-01-01, por delegación del Dueño) y aplicada en v3.67; láminas aprobadas por el Dueño el mismo día
- Detectada en: T-NUE-160 (análisis `docs/tareas/T-NUE-160/01-analisis.md`, huecos 1 a 16; plan `02-plan.md`, D1 a D6;
  láminas `laminas.md`, «Para que mire el Dueño»).
- Sección del documento maestro: RN-18 (descuento por monto), RN-31 (piso por producto), RF-84 (aviso), RF-14, 7.2
  (columnas de `item_venta` y `oferta`, tabla nueva) y 10.5 (llave `oferta_monto_aviso_pb`).
- Decisión de arquitectura: `docs/decisiones/0156-oferta-por-monto-marcas-al-cargar-y-devolucion-recalculada.md`.

## Resolución (2027-01-01)
Cada punto se comprobó contra el código. Donde el texto propuesto no coincidía, el maestro dice lo que hace el código.


- Aplicados los puntos 1 a 7 y, del 8, el orden de los medios en la devolución parcial. El alta rápida ya la cubre RN-31 (sin costo real no participa).
- Corregido el 2: el ahorro también descuenta el otro descuento por monto que el ticket ya tenga.
- Corregido el 5: lo que el cliente conserva vale su precio **sin** el descuento por monto.
- Las preguntas 1, 2, 3 y 5 de las láminas quedan como funciona hoy.
- **Cerrado (2027-01-01):** el Dueño aprobó las láminas de `docs/tareas/T-NUE-160/laminas.md`. El aviso «Le faltan…» no va en el celular (por delegación).

## Motivo
El maestro ya dice que el descuento por monto se calcula al final, sobre los renglones que no tienen otra oferta, y
que la devolución recalcula el descuento sobre lo que el cliente conserva (RN-18). Pero no dice qué pasa en los casos
que la implementación tuvo que resolver: el texto del renglón, qué aviso gana cuando se mide el ahorro, qué orden de
medios se propone en una devolución con dos pagos, cómo se mide el tope de PIN cuando sale menos plata de la que se
pagó, y qué renglones reciben el descuento. Sin aprobar estos puntos, el maestro no dice lo que hace el sistema.

## 1. RN-18: el texto del renglón del descuento

### Texto actual
> «La caja y el ticket impreso lo muestran en un solo renglón con la suma («Descuento 5 % sobre $22.950»).»

### Texto propuesto
> «La caja y el ticket impreso lo muestran en un solo renglón con la suma, con el importe mínimo de la oferta
> («Descuento 5 % por llevar $30.000 o más, sobre $22.950»). En el ticket impreso de 42 columnas el renglón se parte por
> palabra y el importe va en el último renglón.»

Motivo: la lámina aprobada por el Dueño (`C-Venta-descuento-por-monto-1920`) dice «Descuento 5 % por llevar $30.000 o
más», con «sobre $22.950» debajo, en tinta normal. Sin el importe mínimo, el cliente no ve por qué se le descontó.

## 2. RF-84: el ahorro del aviso «Le faltan…»

### Texto actual
> «El ahorro del aviso por monto es el descuento que tendría el ticket actual.»

### Texto propuesto
> «El ahorro del aviso por monto es el neto: lo que el cliente pagaría de menos frente a lo que paga hoy, con su
> descuento a mano si lo tiene. Si no ahorra nada, no avisa. El aviso sale desde el 90 % del importe mínimo
> (`oferta_monto_aviso_pb`, 9000 puntos básicos), siempre que el descuento que daría sea mayor que el descuento a mano
> del ticket.»

Motivo: si el ticket ya tiene un descuento a mano mayor que el de monto, el bruto del monto no le ahorra nada al cliente, y
el aviso no debe prometerlo. El neto lo dice. El 90 % evita avisar con la compra lejos del importe mínimo (decisión 74).

## 3. RN-18 y 7.2: qué renglones reciben el descuento

### Texto actual
> «Un pesable por gramos o por importe tecleado recibe el descuento por categoría como una oferta por kilo (RN-06).»
> (el maestro no dice qué pasa con el descuento por monto en un pesable por importe tecleado)

### Texto propuesto
> «El descuento por monto recibe los renglones de productos que participan, incluidos los pesables por gramos. Un pesable
> cargado por importe tecleado suma para llegar al monto, pero no recibe el descuento (D1). Tampoco reciben: el importe
> libre, los renglones sin costo real, las etiquetas con importe impreso, los packs, ni un renglón que tiene parte de sus
> unidades en otra oferta o es disparador de una venta cruzada aplicada (D4). Un producto se marca al cargarlo: si entra
> antes de que empiece la oferta o antes de que el Dueño lo acepte con «Sumarlo», no recibe el descuento (D5).»

Motivo: RN-06 dice que el importe tecleado no se recalcula, y la decisión 34 del registro delegado nombra solo el pesable
por gramos. El análisis (hueco 6) recomendaba que el importe tecleado recibiera el descuento; el plan, D1, eligió lo que
menos descuenta. D5 agrega «antes de Sumarlo», que el análisis no tenía: en categoría, «Sumarlo» alcanza a todo el
ticket abierto; acá, a los renglones cargados después. Es la diferencia con categoría que hay que aprobar.

## 4. RN-18: descuento a mano y descuento por monto

### Texto actual
> «Un descuento a mano al total no se suma al descuento por monto: vale el mayor de los dos.»

### Texto propuesto
> «Un descuento a mano al total no se suma al descuento por monto: vale el mayor de los dos. Cuando el de monto gana, el
> descuento a mano queda en pausa, sin importe, y vuelve con su valor si el de monto deja de alcanzar. Un descuento a mano
> que le haría pagar más al cliente, porque pierde el de monto, se rechaza con el texto «Con ese descuento el cliente
> pagaría más: pierde el descuento por monto.» (D2). El descuento a mano al total no baja la base del monto; el de un
> renglón, sí (D3).»

Motivo: CP-137 fija el resultado (se aplica el que más le conviene). Que el de mano se guarde en pausa y vuelva, y que el
de mano que empeora el total se rechace, no está en el maestro. Sin la pausa, un descuento que el cajero puso se perdería
sin aviso.

## 5. RN-18: devolución parcial cuando sale el descuento por monto

### Texto actual
> «Con descuento por monto se recalcula el descuento sobre lo que el cliente conserva: si ya no llega al importe, lo pierde,
> y se le devuelve lo pagado por lo que trae menos el descuento que deja de corresponderle.»

### Texto propuesto
> «Con descuento por monto, lo que el cliente conserva vale su precio menos el descuento que ya no le corresponde, y el
> descuento que deja de corresponder se descuenta una sola vez, en la devolución que lo hace perder. Lo que queda por
> devolver es el total pagado menos lo que conserva, menos lo ya devuelto. Si eso da $0 o menos, la devolución se rechaza
> con «Con esto no queda plata para devolver: devolvé más o hacé la devolución total.» (hueco 1). Si lo que se conserva
> todavía llega al importe, se devuelve lo pagado por cada renglón, sin redistribuir centavos (hueco 3). La regla de la
> venta (importe mínimo y porcentaje) es la que se guardó al cobrar, aunque la oferta haya cambiado o terminado (hueco 4).»

Motivo: el maestro dice qué se devuelve, pero no qué pasa cuando hay varias devoluciones parciales seguidas (hueco 2), ni
qué hacer con un importe que da cero. Sin esto, dos devoluciones parciales podían restar el descuento dos veces, o
devolver de más.

## 6. RN-21 y el tope de PIN de la devolución

### Texto actual
> Tabla de RN-21: «Devolución parcial mientras lo devuelto de la venta, sumando lo anterior, no pase la mitad de su total»
> (PIN: «Sí, salvo cajero con el permiso»).

### Texto propuesto
> «Para ese tope se mide el mayor entre la plata que sale y lo que se pagó por lo que se trae. Así una devolución que pierde
> el descuento por monto no pasa sin PIN por salir menos plata que lo pagado.»

Motivo: revisión de seguridad, hallazgo 7 (decisión 76). La opción más estricta: con un descuento perdido, lo que sale
puede ser menos de la mitad y lo pagado más.

## 7. 7.2 y 10.5: columnas, tabla y llave

- 7.2, `oferta`: columna `monto_minimo_centavos` (obligatoria solo en `MONTO`; `NULL` en los demás tipos).
- 7.2, `item_venta`: `monto_minimo_centavos` y `monto_descuento_pb` (las dos `NULL` o las dos con valor, solo en un
  `AJUSTE` con oferta); `en_pausa` (0 o 1; solo un descuento a mano al total que no suma).
- 7.2, tabla nueva `item_venta_monto` (`item_venta_id`, `oferta_id`, `created_at`): marca de que el renglón participaba al
  cargarlo. De solo agregado.
- 10.5: la llave `oferta_monto_aviso_pb` pasa a estar en `config/features.json` (9000 = 90 %), en lugar de «etapa POST
  todavía fuera del archivo». Editable solo en el archivo, sin pantalla (D6).

Motivo: la implementación necesita la regla en la venta (decisión 33), la pausa y la marca por renglón. El maestro 7.2
no las nombra.

## 8. Lo que no está en el maestro y se decidió sin preguntar

- **Alta rápida (decisión 74).** Un producto creado por alta rápida en la caja no entra solo al descuento por monto: sin
  costo cargado no se puede saber si el descuento deja pérdida. Se acepta con «Sumarlo», igual que categoría.
- **Botón «Publicar» (decisión 75).** La ficha dice «Publicar», como en los otros tipos. La lámina dice «Publicar en
  WhatsApp». Es la misma pregunta que queda en la propuesta 0195.
- **Renglón de la devolución parcial con dos medios (decisión 73).** Se propone devolver primero en efectivo, y después
  por el otro medio. El Cajero puede cambiarlo antes de confirmar. El total a devolver no cambia con el reparto. Pregunta:
  ¿el Dueño prefiere otro orden?
- **Ejemplo y «Cómo le fue» (decisión 37).** «Ganás con este ticket de ejemplo» usa el último ticket real que llega al
  monto; si no hay, no se muestra. «Cómo le fue» cuenta los tickets del monto o más por día contra el período anterior
  igual.

## 9. Preguntas de las láminas para el Dueño

Las láminas están aprobadas (2027-01-01) y las respuestas, en `docs/tareas/T-NUE-160/laminas.md`. El diseñador había dejado estas preguntas:

1. «¿Conviene?» sin ticket de ejemplo queda con una sola frase. ¿Alcanza, o se quiere ver cuántos productos participan y
   cuál deja menos?
2. Con 64 productos afuera, los que se pueden sumar quedan al final de la lista. ¿Se suben arriba en esta oferta?
3. El descuento a mano en pausa se muestra como «En pausa», «−$500 sin aplicar» y «$0». ¿Está bien?
4. En el celular no hay aviso «Le faltan…». ¿Se quiere?
5. La lámina aprobada muestra «Descontaste en 38 tickets» con los campos libres; con ventas va el candado.

## Impacto
- Requisitos / CP: RN-18, RN-21, RN-31, RF-14, RF-84, 7.2, 10.5; CP-136, CP-137, CP-144 y CP-145.
- Tareas del plan: T-NUE-160 (ya hecha en el código; cierre pendiente de la verificación). T-NUE-161 usa el total con
  descuentos de esta tarea.
- Código ya hecho: `backend/migrations/0150_oferta_monto.sql`, `pos/dominio/ofertas_monto.go`,
  `pos/dominio/devolucion_monto.go`, `ofertas/servicio/monto.go`, `fiscal/servicio/nota_credito_previa.go`, las pantallas
  de Ofertas, la caja y la devolución.
- Reglas de `.claude/rules/`: `dinero.md` no dice que el descuento por monto trunca por unidad, y `cobros.md` no dice que
  la devolución de una venta con descuento por monto se recalcula en el servidor. Se piden al Dueño en el cierre de
  T-NUE-160; no se editan acá.

## Alternativas
- Aprobar el maestro como está: la caja y la devolución siguen funcionando, pero el texto del renglón, el aviso, la pausa
  y la devolución en dos pasos quedan sin respaldo en el documento.
- Dar el descuento también al pesable por importe tecleado (análisis, hueco 6, y la lámina): descuenta más. Contra eso
  está RN-06, que dice que el importe tecleado no se recalcula. Queda como alternativa si el Dueño prefiere lo primero.
