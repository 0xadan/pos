# T-PC5-03 — Carteles A4/PDF · Análisis (F1)

## Entrada del plan
> **T-PC5-03 Carteles A4/PDF.** Desde las ofertas (RF-16).
> *Acepta:* PDF A4 de una oferta con producto, precio y vigencia.

## Requisitos en alcance
- **RF-16** (Should, PC-5): «Carteles A4/PDF generados desde las Ofertas.»
- Contexto: RF-14 (oferta como entidad: productos, precio o combo, precio por cantidad, venta cruzada, vigencia, margen mínimo), sección 1 (hardware: «impresora A4 / PDF»), sección 9 de PC-5 («carteles A4»), tabla de pantallas (Ofertas: «carteles A4», PC-5).
- HU-11 cita RF-16, pero ningún escenario `@PC-5` trata del cartel; no hay CP propio. La aceptación es la del plan.

## Fuera de alcance
- Imagen para WhatsApp y plantillas de posteo/Estado (T-PC5-02, RF-57/RF-73).
- Foto del producto (T-PC5-04, RF-56): el cartel sale sin foto hasta que exista.
- Carteles preparados por el asistente IA (RF-83, PC-6).
- Imprimir en la impresora A4 por CUPS: el PDF se descarga/abre y se imprime desde el sistema (la TM-T20II no se usa para A4).

## Reglas de CLAUDE.md que aplican
- Precio en centavos `int64`, formato `$1.250,50`; vigencia mostrada en America/Argentina/Buenos_Aires.
- Toda función expuesta por API (la PWA reutiliza el backend) → endpoint que devuelve `application/pdf`.
- Sin dependencias fuera del stack: el PDF se arma con la biblioteca estándar (PDF 1.4, fuente base Helvetica con WinAnsiEncoding para acentos y ñ). Si se quisiera una librería PDF → ADR y bloqueo (motivo C). Propuesta conservadora: escritor propio mínimo (como la firma CMS de ADR 0037), con ADR.
- Offline: generar el cartel no consulta nada externo.
- Modo backend: sin pantalla; se anota en `FRONTEND-PENDIENTE.md`.

## Huecos (opción conservadora, a confirmar por el Dueño delegado en F2)
1. Contenido: nombre de la oferta/producto(s), precio de oferta (y precio de lista tachado si aplica), regla de cantidad («2 x $3.500»), vigencia «del … al …», nombre del comercio de `config/comercio.json`. Sin logo ni foto.
2. Una oferta por cartel, una página A4 vertical. Varias ofertas en un PDF: no (no lo pide el plan).
3. Venta cruzada: texto «Llevando X: $N menos en Y».
4. Oferta no vigente o en borrador: se permite generar el cartel (para prepararlo antes), sin auditoría ni PIN (no figura en RN-21).

## Bloqueo — motivo B
El cartel lee la oferta (productos, precio/regla, vigencia) del dominio y la tabla `oferta` que crea **T-PC5-01** (carril c2, en curso, sin commits ni migración reservada todavía). Inventar un esquema propio chocaría con su migración.
Opciones: (a) esperar a T-PC5-01 y seguir con F2 sobre su esquema real (**la que tomo**); (b) hacer ahora solo el escritor de PDF genérico sin la oferta (descartada: plan a medias que igual se reescribe al conocer el modelo).
