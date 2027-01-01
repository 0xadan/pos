# Cierre — T-NUE-159 Oferta por categoría

## Resumen
- Ofertas tiene el tipo «Por categoría»: un porcentaje para los productos de una categoría (RF-14). Participa cada producto que tiene costo real, conserva el margen mínimo y no queda bajo el costo después de la comisión más alta cargada (RN-31). Los demás quedan afuera con su motivo; no se fuerza con PIN.
- Un producto que deja de cumplir sale solo en la misma transacción del cambio (costo, precio, categoría, baja, comisión), y vuelve únicamente con «Sumarlo», que queda en la auditoría (`OFERTA_PRODUCTO_ACEPTADO`).
- En la caja, cada unidad lleva su descuento truncado al centavo; el reparto con otras ofertas nunca encarece el ticket (RN-18). Una devolución parcial devuelve lo pagado por la parte.
- Carteles de 80 mm y A4, y texto de WhatsApp, con «en productos participantes» y sin precios. Si la oferta se queda sin productos, sigue vigente sin aplicar y avisa «Sacá el cartel».
- Documentado: ADR 0155, propuesta 0195 para el maestro (pendiente del Dueño), `docs/sistema/` (ofertas, nuevo módulo de la oferta por categoría, carteles, flujos, ticket, catálogo, pagos, datos, auditoría, arquitectura y `generado/`), y `docs/ideas.md`.
- No hay teclas nuevas: `config/atajos.json` y la ayuda `H` no cambian.

## Archivos clave
- Código: `backend/migrations/0149_oferta_categoria.sql`; `backend/internal/ofertas/dominio/participantes.go` (piso por producto, motivos, situaciones, `Resumir`); `backend/internal/ofertas/servicio/participantes.go` (fijar, revisar, «Sumarlo», salidas, `RevisarComisiones`); `backend/internal/pos/dominio/ofertas_categoria.go` y `ofertas_competencia.go`; `backend/internal/pagos/dominio/comision_alta.go`; `backend/internal/shared/dinero/dinero.go` (`DescuentoTruncado`); `backend/cmd/server/main.go` (`tickOfertas`, cableado de `pagos`).
- Pantalla: `frontend/src/lib/participantesOferta.ts`, `frontend/src/components/ofertas/ParticipantesOferta.svelte`, `ConvieneParticipantes.svelte`.
- Documentación: `docs/sistema/modulos/ofertas-categoria.md` (nuevo; `ofertas.md` quedó en 198 líneas y `pos-ticket.md` en 199, con el detalle aparte), `docs/decisiones/0155-…`, `docs/propuestas/0195-…`.

## Decisiones (ADR 0155 y delegación)
- Participantes en `oferta_participante`, de solo agregado: manda la última fila de cada producto; la vista `oferta_participante_vigente` da el estado.
- Piso producto por producto, con costo real y comisión más alta (`ComisionMasAlta`: la mayor tarifa vigente de transferencia, QR y tarjeta en un pago, entre cuentas activas). Motivos en el orden de la lámina: sin costo, no llega al margen, no cubre la comisión.
- Descuento truncado por unidad, multiplicado por las unidades. La fila 28 de la delegación decía «sobre el importe del renglón»; la fila 55 lo corrigió y se documentó por unidad.
- Sin PIN (RN-21, RN-31). `forzar_bajo_piso` no tiene efecto.
- `RevisarComisiones` cada minuto: una comisión con fecha futura saca productos cuando empieza a regir, sin esperar a otro cambio.
- Límite conocido (fila 60): la búsqueda del reparto puede no dar el óptimo con grupos y categorías mezclados (19 de 120.000 tickets de prueba); nunca cobra más que sin la categoría.

## Desvíos respecto del plan y de la delegación
- Se creó `docs/sistema/modulos/ofertas-categoria.md` en lugar de agrandar `ofertas.md` y `pos-ticket.md`, que están en el límite de 200 líneas. Ambos enlazan a él.
- El aviso del descuento a mano (hueco 12) lo hizo T-NUE-158. No hay prueba de 159 que confirme que también avisa con un producto de una oferta por categoría: queda en `docs/ideas.md`.
- Rótulos de «Cómo le fue»: quedan los de las demás ofertas (fila 57), no los de la lámina.

## Entrada de CHANGELOG
- **Ofertas por categoría.** En Ofertas elegís «Por categoría»: un porcentaje para todos los productos de una categoría (por ejemplo, 10 % menos en Lácteos). Un producto entra solo si, con el descuento, te deja tu margen mínimo y no queda por debajo de lo que te cuesta después de la comisión más alta que tenés cargada. La ficha te lista los que quedan afuera, cada uno con su motivo (sin costo cargado, no llega a tu margen o no cubre la comisión). Si un costo o una comisión cambia y un producto deja de cumplir, sale solo y te avisa en Ofertas y en Hoy; vuelve únicamente si lo aceptás con «Sumarlo», y eso queda en la auditoría. No se puede forzar con tu PIN. En la caja, cada unidad lleva su descuento (redondeado hacia abajo, al centavo). Tiene cartel de 80 mm, A4 y texto para WhatsApp, que dicen «en productos participantes». Si una oferta por categoría se queda sin productos, sigue vigente sin aplicarse y te pide sacar el cartel (T-NUE-159, ADR 0155).

## Pedido para el Dueño: regla de `.claude/rules/dinero.md` (no editada)
Las reglas las cambia el Dueño; esta tarea no toca `.claude/`. Se pide:
1. Línea 20, después de «ofertas que arma el sistema»: «La oferta por categoría trunca el descuento por unidad al centavo (`DescuentoTruncado`), sin llevar al múltiplo.»
2. Línea 28 (comisiones): «La comisión más alta cargada (`ComisionMasAlta`, RN-31) es la mayor tarifa vigente de transferencia, QR y tarjeta en un pago entre las cuentas activas; cambiarla saca productos de las ofertas por categoría.»
3. Línea 24: sigue el pedido de T-NUE-158 (ESCALERA). La categoría no es de grupo de precio, así que no se suma ahí.
`CLAUDE.md`: no cambia ninguna línea.

## Evidencia
- `python3 -B scripts/documentacion/generar.py --check`: «Documentación al día.»
- `docs/sistema/generado/` regenerado (tabla `oferta_participante` y su vista; rutas `…/aceptar`, `/api/ofertas/salidas`, `/salidas/vistas`).
- `make test`, `make lint` y la e2e de `oferta-categoria.spec.ts`: no se corrieron en esta fase (las corre el orquestador). Según `03-implementacion.md` y `04-revision.md`, las tandas estaban en verde y las correcciones de la ronda 1 con pruebas nuevas.

## Pendientes para el Dueño
1. Aprobar o cambiar la propuesta 0195 (RN-31: comisión más alta y cero productos; RN-31: línea con precio menor; RN-31: truncado por unidad y orden de motivos; 7.2: columnas de `OFERTA_PARTICIPANTE` y `salidas_vistas_id`; respuestas de la API).
2. Preguntas de la propuesta 0195:
   - Rótulos de «Cómo le fue» (fila 57): ¿los de la lámina o los de las demás ofertas?
   - Cartel A4 «de a 2 por hoja» apaisado (fila 58): sin lámina aprobada; `P-Cartel-categoria-A4-de-a-2` está pendiente de que lo mire.
   - Orden de los motivos (fila 51).
   - Botón «Publicar en WhatsApp» y texto de la pieza (hueco 15).
   - Límite conocido de la búsqueda del ticket (fila 60): ¿se acepta para esta etapa?
3. Pedido de regla de `dinero.md` (ver arriba).
4. Pendientes de diseño y prueba en `docs/ideas.md` (sección T-NUE-159).

## Mensaje de commit propuesto
```
T-NUE-159: oferta por categoría

Agrega la oferta por categoría: un porcentaje para los productos de una
categoría, con el piso de margen producto por producto (costo real y
comisión más alta) y lista de los que quedan afuera con su motivo (RF-14,
RN-31, RN-18, RF-16, RN-30).

Participantes en oferta_participante, de solo agregado (migración 0149).
Un producto que deja de cumplir sale en la misma transacción; vuelve
solo con «Sumarlo», auditado (ADR 0155).

Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>
Claude-Session: https://claude.ai/code/session_01Rxqm1mQ1uBV9Yp6i9Wtz62
```

## Pasos [Persona]
- Dueño: mirar en Ofertas el tipo «Por categoría», la lista de afuera y la ficha; responder las preguntas de la propuesta 0195 cuando quiera.
- Dueño: aprobar la propuesta 0195 y decidir el pedido de `dinero.md`. Hasta entonces el maestro sigue en v3.65.
- Sin pruebas a mano: el Dueño pidió no hacerlas.
