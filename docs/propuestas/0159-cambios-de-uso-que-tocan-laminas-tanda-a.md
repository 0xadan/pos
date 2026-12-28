# Propuesta 0159 — Cambios de uso que tocan láminas aprobadas (tanda A)

- Estado: **decidida el 2026-12-27 por el Dueño delegado** (el Dueño pidió «Decidí vos todas las propuestas»). Programada el 2026-12-27 (Tanda 8.6 de la auditoría).
- Decisión: **Sí** a los puntos 1, 2, 5 y 6. Punto 3: opción **A** («Anotar una merma»), **deshecha por el Dueño el 2026-12-28**: Mermas vuelve a «Dar de baja mercadería» y su botón a «Dar de baja» (ver sección 3). El 6 cambia el renglón de CP-13.
- Detectada en: auditoría de uso del 2026-12-26, Tanda 8.1 (U-001, U-037, U-039, U-073, U-094; el punto de U-080 se retiró)
- Sección del documento maestro: solo el punto 6 toca un caso de prueba (CP-13); el resto son textos y lugares de pantalla
- Láminas del lienzo «POS desde cero» que cambian: C-Venta (avisos y chip de facturas), P-Productos y I-Mermas, P-Producto-nuevo, C-Producto-nuevo (alta rápida del Dueño)
- Al escribirla nada de esto estaba programado; los puntos decididos con «sí» se programaron el 2026-12-27 (Tanda 8.6, ver `docs/auditoria/AVANCE.md`). Lo que no tocaba láminas de estos mismos hallazgos ya se hizo y se nombra en cada punto.

## Por qué va como propuesta

Son cinco cambios chicos que el informe de uso recomienda, pero cada uno cambia algo que está dibujado en una lámina aprobada. No se programan sin que digas que sí. Ninguno cambia precios ni cobros; el punto 6 cambia el orden en que se carga un precio.

---

## 1. Caja: el aviso del certificado de ARCA y «Conviene hacer un retiro» en plena venta (U-001)

**Antes (hoy, como la lámina).** Entre el último renglón del ticket y el total sale la banda de «Cómo está el sistema» (por ejemplo, «El certificado de ARCA vence en 12 días»). Sale con el ticket cargado y también cuando opera un Cajero, que no puede hacer nada con eso. «Conviene hacer un retiro» lo ve solo el Dueño, pero también le sale con 30 renglones cargados.

**Después.**
- Las dos cosas salen **solo con el ticket vacío** (entre cliente y cliente).
- La banda de avisos del sistema la ve **solo el Dueño**. Al Cajero le quedan los avisos que sí puede atender: impresora, sin conexión, transferencia que llegó.
- Siguen completas en Hoy y en «Cómo está el sistema».

**Recomendación:** sí. **Riesgo:** un Cajero deja de ver que el certificado vence; el Dueño lo ve en Hoy.

## 2. Caja: el chip «1 sin facturar» (U-037)

**Antes.** Arriba en la caja, en ámbar: `⚠ 1 sin facturar`. Quiere decir «hay una factura que ARCA no aceptó o que quedó trabada». En Ventas, «Sin factura» quiere decir otra cosa (ventas en efectivo o fiado, que no llevan factura).

**Después.** `⚠ 1 factura trabada` (`2 facturas trabadas`). Lleva al mismo lugar.

**Recomendación:** sí. Es el mismo texto que ya usa el aviso de Hoy («Hay 1 factura trabada.»).

**Ya hecho sin tocar el título de la lámina:** en Facturas, debajo de «Ventas sin factura», una línea dice cuáles son: «Solo las que tenían que llevar factura y no la tienen. El efectivo y el fiado no la llevan si no la pedís.» Es un agregado que la lámina no dibuja: va en la lista para mostrarte.

## 3. Productos y Mermas: «Dar de baja» quiere decir dos cosas (U-039)

> **Deshecho el 2026-12-28 por el Dueño.** Ni la opción A ni la B se aplicaron en Mermas: el panel vuelve a «Dar de baja mercadería» y el botón a «Dar de baja», como en la lámina I-Mermas. Lo de abajo es la propuesta original, sin cambios.

**Antes.** En la ficha del producto, el botón rojo dice «Dar de baja el producto» (dejar de venderlo). En Informes › Mermas, el panel se llama «Dar de baja mercadería» (tirar mercadería vencida o rota).

**Después (opción A, recomendada).** Cambia solo Mermas: el panel pasa a «Anotar una merma» y su botón a «Anotar la merma». «Dar de baja» queda con un solo sentido en toda la aplicación (producto, proveedor, cliente, usuario, CUIT y cuenta).

**Después (opción B, la del informe).** El botón rojo de la ficha pasa a «Dejar de vender» y al lado de «Ajustar stock» se suma «Anotar una merma». Cambia una palabra que usás en seis pantallas.

**Recomendación:** A. La revisión encontró que el raro es Mermas.

## 4. Hoy: dos botones «Ver» pegados (U-080) — retirado, ya está hecho

Al mirar la lámina I-Hoy resultó que no dibuja el botón «Ver» del efectivo (muestra el importe directo), así que cambiarle el nombre no la toca. Quedó hecho en la Tanda 8.1: ese botón dice «Ver cuánto hay», y «Ver el turno» abre «Cómo va el turno» sin pasar por la caja. No hace falta que decidas nada acá.

## 5. Alta de producto: el texto que dice qué falta (U-094)

**Antes.** Debajo del título: «Completá el nombre y el precio para guardarlo.» Pero al guardar sin categoría sale «Falta la categoría.».

**Después.** «Completá el nombre, el precio y la categoría para guardarlo.»

**Recomendación:** sí. Mostrar el error debajo del campo que falta y dejar el foco ahí no toca la lámina: se programa en la tanda siguiente de Mercadería.

## 6. Alta rápida en la caja como Dueño: el precio después del nombre (U-073) — toca precios

**Antes (como la lámina).** El orden es Nombre → Costo → Margen → Precio, y el precio está dibujado como un cartel amarillo aunque es un campo. Después del nombre, `Tab` cae en Costo. Si escribís el precio ahí y das `Enter`: «Ingresá un precio mayor a $0», margen «−100» y precio «$0».

**Después.** Nombre → **Precio** (un campo común, como los demás) → Costo y Margen. Con costo y margen cargados el precio se sigue calculando igual que hoy; lo único que cambia es el orden y la forma del campo.

**Qué más toca:** CP-13 del documento maestro dice que el alta «deja el foco en costo y precio». Si aprobás este punto, ese renglón pasa a «deja el foco en el precio».

**Recomendación:** sí. Es lo que el informe marca como lo peor de la caja. Va con prueba de los importes (revisor de dinero) porque es la pantalla donde se pone un precio.

---

## Qué necesito de vos

Un sí o un no para cada punto (1, 2, 3, 5 y 6), y en el 3, A o B. Con cada sí: se programa con su prueba, se corrige la lámina en el lienzo y, en el 6, se cambia el renglón de CP-13.
