# Láminas nuevas y textos — T-NUE-158

Dibujadas por `disenador` el 2026-12-31 y aprobadas por delegación del Dueño. Generador: `docs/diseno/desde-cero/propuestas-2026-12-31-sorteo-ofertas/gen_escalera.py`. Están en `project/` de esa carpeta (`.dc.html`); la del celular, en `docs/diseno/android/04v-pantallas.html` (tanda 22; falta pasarla al lienzo «POS en el celular» de Claude Design).

Archivos: `P-Oferta-escalera-{sin-escalones,un-escalon,errores-cantidad,errores-precio,producto-no-admitido,pin-incorrecto,pin-bloqueado,forzada,con-ventas,apagada,apagada-con-ventas,terminada,conviene-sin-ventas,no-conviene-con-ventas,costo-estimado}-1920`, `C-Busqueda-escalera-1920`, `C-Consultor-escalera-1920`, `C-Descuento-oferta-bajo-margen-1920`, `P-Cartel-escalera-80mm`, `P-Cartel-escalera-un-escalon-80mm`, `P-Lista-ofertas-escalera-80mm`, `P-WhatsApp-escalera-1920`.

## Textos
1. **Ficha.** Tabla vacía: «Sin escalones.», «0 de 3»; al guardar, debajo: «Agregá al menos un escalón.». «¿Conviene?» vacío: «Para ver cuánto ganás, completá un escalón.»; con errores: «Para ver cuánto ganás, corregí los escalones.». El error va debajo de su celda, con borde rojo y el texto del contrato tal cual; ese renglón muestra «—» en «Ganás», sin «Bien» ni fondo rojo. Producto no admitido: renglón rojo bajo la tabla de productos con «Los productos por peso no van en una escalera.» (también «Un producto de precio libre no puede ir en una oferta.» y «Una escalera lleva un solo producto o un grupo.»); la misma frase va en «¿Conviene?».
2. **Estados.** PIN, dentro del pedido y debajo del campo, con ícono: «PIN incorrecto.» y «Demasiados intentos. Probá de nuevo en 5 min.»; el campo queda vacío y con foco. Forzada: «Vigente», el escalón sigue rojo, sin pedido de PIN. Con ventas: aviso azul y candado de siempre; «Sacar» y «Agregar un escalón» apagados, sin buscador. Apagada: aviso de T-NUE-157; sin ventas pide PIN con «No llega a tu margen mínimo: se activa con el PIN del Dueño y queda registrado.»; con ventas, «Sigue por debajo del costo: se activa con el PIN del Dueño y queda registrado.» y el renglón dice solo «No llega a tu margen». Terminada: «Esta oferta ya terminó: se puede ver, no cambiar.», sin botones.
3. **«¿Conviene?».** Sin ventas y todo sobre el margen: sin aviso. Con ventas y peor: aviso ámbar «No conviene.» / «Con la oferta ganaste menos que sin ella.». Escalón bajo el costo: «El escalón de N no conviene.» / «Con ese precio perdés $30 por unidad.» (sale de `margen_centavos` negativo). Costo estimado: abajo, «Con el costo estimado.».
4. **Caja.** «2 o más: $1.750 c/u» en azul y negrita, antes del stock, donde va «2 por $5.800». En el botón de producto va arriba del precio; si no entra, baja después de los dos puntos y el botón crece. Consultor: «Oferta vigente» con un tramo por renglón (se parte la frase por « · »); el precio amarillo es el normal.
5. **`ModalAjuste`.** Aviso ámbar entre el total y el PIN: «Leche La Serenísima 1 L ya está en oferta.» / «Con este descuento queda por debajo del margen mínimo.». Con dos: «A y B ya están en oferta.»; con más: «A y 2 más ya están en oferta.». No frena.
6. **Papel y WhatsApp.** Cartel con varios escalones: «OFERTA», nombre en mayúsculas, un renglón por escalón «2 o más  $1.750 c/u», «Llevando 1: $1.850» y «Hasta el 05/01/2027» (con días: «Martes y jueves» / «hasta el 05/01/2027»). Con un escalón: «LLEVANDO 2 O MÁS», precio gigante, «c/u». Lista impresa: nombre, «Llevando 1: $1.850» y un renglón por escalón. WhatsApp: «• Leche La Serenísima 1 L: 2 o más a *$1.750* c/u, 3 o más a *$1.650* c/u, 6 o más a *$1.490* c/u»; en la imagen, un renglón por escalón, sin tachado.
7. **Celular, «Vender» sin sistema.** Debajo del ticket (también vacío), rótulo «Sin sistema no se aplican estas ofertas» y un panel con título y «Hasta el 05/01» o «Martes y jueves · hasta el 31/01». Sin ninguna, o con copia vieja, no se muestra nada.

## Ajustes al contrato que salen de las láminas
- Los `400 datos_invalidos` de los escalones suman `"escalon": <índice desde 0>` y `"campo": "cantidad_desde" | "precio_centavos"` para poner el error en su celda. La pantalla además valida con los mismos textos antes de enviar.
- Pack: la ficha no rechaza el producto; en la caja las unidades de un pack no cuentan para la escalera.
- Las dos fichas apagadas se dibujaron con un solo escalón: con tres, el panel necesita scroll propio en la app.

## Para que mire el Dueño
- ¿Va «Llevando 1: $1.850» en el cartel y en la lista impresa?
- ¿El aviso del descuento a mano puede decirle «margen mínimo» al cajero (sin números)?
