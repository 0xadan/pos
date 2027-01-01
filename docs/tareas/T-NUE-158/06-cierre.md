# Cierre — T-NUE-158 Oferta por escalera

## Resumen
- Ofertas tiene el tipo «Escalera»: de 1 a 3 escalones para un producto o un grupo de precio (RF-14). En la caja, todas las unidades llevan el precio del escalón alcanzado; si se pisa con otra oferta, cobra lo más conveniente para el cliente (RN-18).
- Cada escalón muestra cuánto deja; uno por debajo del margen se guarda solo con PIN (RN-25, RN-31). Un escalón bajo el costo apaga la escalera entera.
- Tiene cartel de 80 mm y texto de WhatsApp con todos los escalones. El celular muestra la escalera que rige en la ficha y, sin sistema, solo el título y la vigencia de las escaleras en «Vender».
- Un descuento a mano que deja un producto en oferta bajo su margen avisa al cajero con el nombre, sin costos ni márgenes, y no frena (RN-31).
- Documentado: ADR 0154, propuesta 0194 para el maestro (pendiente de aprobación), `docs/sistema/` de ofertas, carteles, ticket, catálogo, flujos y datos, y `generado/` regenerado (`generar.py --check` en verde).
- Desvíos y comportamiento final: `OfertasBajoMargen` nombra solo las líneas a las que el descuento les baja el neto; en una escalera de grupo, una línea más barata que todos los escalones cuenta como unidad solo si algún escalón le sirve a otro producto del grupo; la ficha del celular muestra la escalera vigente. Todo eso ya está documentado en `modulos/pos-ticket.md`, `modulos/ofertas.md` y `modulos/catalogo-productos.md`.
- No hay teclas nuevas: `config/atajos.json` y la ayuda `H` no cambian.

## Archivos tocados (documentación)
- `CHANGELOG.md`: cuatro entradas nuevas al principio de «Agregado» (escalera, aviso del descuento a mano, celular sin sistema).
- `docs/decisiones/0154-oferta-por-escalera-en-ajuste-y-unidad-a-unidad.md` (nuevo) y fila en `docs/decisiones/README.md`.
- `docs/propuestas/0194-oferta-por-escalera-rn-25-rn-31-y-rf-95.md` (nuevo, pendiente de aprobación del Dueño).
- `docs/sistema/`: `modulos/ofertas.md`, `modulos/ofertas-carteles.md`, `modulos/pos-ticket.md`, `modulos/catalogo-productos.md`, `flujos/ofertas.md`, `datos/ofertas-carteles-etiquetas.md`; `generado/` (`tablas.md`, `columnas.md`) regenerado.
- `docs/ideas.md`: cinco pendientes fuera de alcance.
- No se toca: `docs/analisis-funcional.md` (lo cambia el Dueño con la propuesta 0194), `docs/PLAN_IMPLEMENTACION.md`, `docs/tareas/DELEGADO-20261231.md`, `docs/tareas/SIM-*`, `docs/diseno/`, `config/atajos.json`, `CLAUDE.md`, `.claude/`, `.agents/`.
- `.claude/rules/dinero.md`: la línea de grupos de precio ya no es exacta (ver «Cambio propuesto a la regla»). Sin editar: lo aplica el orquestador.

## Cambio propuesto a la regla (`.claude/rules/dinero.md`, línea 24)
Texto actual: «Una oferta PRECIO o CANTIDAD puede ser de todo el grupo (`oferta.grupo_precio_id`, ADR 0134): `oferta_item` … se evalúa y se anuncia como un producto (`Oferta.ComoUno`) y por cantidad los productos se mezclan.»

Texto propuesto: «Una oferta PRECIO, CANTIDAD o ESCALERA puede ser de todo el grupo (`oferta.grupo_precio_id`, ADR 0134, T-NUE-158): `oferta_item` … se evalúa y se anuncia como un producto (`Oferta.ComoUno`) salvo la escalera, que usa el mayor costo y el menor precio normal del grupo (RN-31); por cantidad y por escalera los productos se mezclan.»

Motivo: la escalera también puede ser de un grupo (7.2 y RF-14), y su piso no se mira como un producto.

## Evidencia
- `make test`, `make lint`, `make test-e2e` (`oferta-escalera.spec.ts`): pendiente, la completa el orquestador con las suites. (Esta tarea no corrió suites de código; solo `generar.py`.)
- `python3 -B scripts/documentacion/generar.py --check`: «Documentación al día.»
- Revisión (`04-revision.md`): ronda 1 con correcciones hechas (C1/S1, S2, C2, S5, D1, C3, A1, A2, D2); S3 y S4 decididos por delegación (filas 38 y 39) y pasados al Dueño.

## Entrada de CHANGELOG
- **Ofertas por escalera.** En Ofertas elegís «Escalera»: hasta 3 precios según cuántas unidades lleve el cliente (por ejemplo, «2 o más a $1.750 c/u, 3 o más a $1.650»), para un producto o para un grupo de precio. En la caja, todas las unidades llevan el precio del escalón que alcanzaron. Cada escalón te dice cuánto te deja; uno por debajo de tu margen mínimo se guarda solo con tu PIN. Si se pisa con otra oferta, la caja cobra lo más conveniente para el cliente. Tiene cartel de 80 mm y texto para WhatsApp con todos los escalones (T-NUE-158, ADR 0154).
- **Aviso al hacer un descuento a mano.** Si tu descuento deja un producto en oferta por debajo de su margen mínimo, la caja te avisa antes de aplicarlo y te dice qué producto es. No frena el cobro y no muestra costos.
- **El celular, sin sistema.** La ficha del producto muestra la escalera que rige. Con «Vender» sin conexión, las ofertas que no se pueden aplicar sin el sistema aparecen solo con título y vigencia, para que sepas que no rigen.

## Mensaje de commit propuesto
```
T-NUE-158: oferta por escalera

Agrega la oferta por escalera: de 1 a 3 escalones para un producto o un
grupo de precio, con el descuento en AJUSTE y unidad por unidad (RF-14,
RN-18).

Un escalón bajo el costo apaga toda la escalera (RN-25); uno bajo el
margen pide PIN (RN-31). Rehace oferta una sola vez en la 0148 y suma
oferta_escalon (ADR 0154).

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
Claude-Session: https://claude.ai/code/session_01Rxqm1mQ1uBV9Yp6i9Wtz62
```

## Pendientes para el Dueño
- Aprobar o cambiar la propuesta 0194: (a) RN-25 y (b) RN-31 en grupo, (c) 7.2 con `grupo_precio_id` en escalera, (d) RF-95 en la copia del celular.
- Pregunta 5.1: ¿va «Llevando 1: $X» en el cartel y en la lista impresa? Se dejó (recomendado).
- Pregunta 5.2 (fila 39): el aviso del descuento a mano lo ve también el cajero, sin costo ni margen, con la frase «queda por debajo del margen mínimo». Se dejó así (recomendado); un cajero que prueba importes podría deducir el costo.
- Pregunta 5.3 (fila 38): «Borrador» y «Cómo le fue» en una oferta sin guardar. Ningún tipo los muestra; la escalera se dejó igual (recomendado).
- Pendientes de diseño y prueba en `docs/ideas.md` (capturas a 1920×1080, botón rápido de la caja, lámina del celular en el lienzo).

## Pasos [Persona]
- Ninguno obligatorio: el Dueño pidió no hacer pruebas a mano.
- Cuando quiera, puede mirar en Ofertas el tipo «Escalera» y su ficha, y responder las tres preguntas de arriba.
