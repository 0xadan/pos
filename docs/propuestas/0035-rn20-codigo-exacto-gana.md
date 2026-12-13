# Propuesta 0035 — En la lectura de etiquetas de balanza, un EAN exacto en `CODIGO_BARRA` gana al prefijo (RN-20.1) y la exportación de PLU sale completa (10.4)

- Estado: **aprobada y aplicada (2026-12-13)**, maestro v3.8.
- Detectada en: T-PC4-01 (análisis, pregunta 11; decisión 11 del Dueño, 2026-12-12)
- Sección del documento maestro: RN-20 (punto 1); 10.4 (punto 1)

## Motivo
RN-20.1 dice que un EAN-13 con prefijo de `balanza_ean.prefijos` **siempre** es etiqueta de balanza. Pero el importador de StarPOS puede traer productos con EAN interno que empiezan con `20`–`29`. Con la regla literal, esos productos no se pueden leer con el lector: la caja los toma como etiqueta y falla o cobra mal. El código ya se implementó con la regla del Dueño: si el código existe exacto en `CODIGO_BARRA` de un producto activo, gana el producto.

La decisión 1 de 10.4 dice «cada vez que cambia un precio de pesable». El Dueño pidió que el archivo salga completo ante cambios de PLU, nombre, precio o estado de un pesable (los software de balanza necesitan el estado completo), que un aumento masivo salga en una sola exportación, y que haya un botón «Exportar a la balanza». Eso amplía el texto actual.

## Texto actual
> **RN-20 (Orden de búsqueda de códigos), 1. Lectura del lector:** si es un EAN-13 con prefijo de balanza (`balanza_ean.prefijos`, desde PC-4) se interpreta como etiqueta de balanza; si no, se busca en `CODIGO_BARRA`.

> **10.4, 1.** El sistema exporta a una carpeta un archivo de PLU (PLU, nombre, precio por kg, tipo) cada vez que cambia un precio de pesable.

## Texto propuesto
> **RN-20 (Orden de búsqueda de códigos), 1. Lectura del lector:** si es un EAN-13 con prefijo de balanza (`balanza_ean.prefijos`, desde PC-4): (a) si el código existe exacto en `CODIGO_BARRA` de un producto activo, gana el producto; (b) si no, y el dígito verificador es válido, se interpreta como etiqueta de balanza; (c) si el dígito verificador es inválido, se rechaza con aviso y sonido de error. Si el código no es de balanza, se busca en `CODIGO_BARRA`.

> **10.4, 1.** El sistema escribe en una carpeta configurada el archivo completo de PLU (PLU, nombre, precio por kg, tipo) cada vez que cambia el PLU, el nombre, el precio por kg o el estado activo de un pesable. Un aumento masivo genera una sola exportación. El Dueño también puede exportarlo a mano («Exportar a la balanza»).

## Impacto
- Requisitos / CP: RF-03 (sin cambio de texto); RN-20 y 10.4 como arriba. Ningún CP cita hoy la etiqueta de balanza (CP-03 es serie, diferido).
- Tareas del plan: T-PC4-01 (ya implementada con esta regla). T-PC4-02 no depende de esto.
- Código ya hecho: `backend/internal/pos/servicio/balanza.go` (búsqueda exacta antes del prefijo), `backend/internal/catalogo/servicio/balanza.go` (exportación completa, `ExportarPLU`, `PedirExportacionPLU`), con pruebas `TestEscanear_*` y `TestCambioPesable_*`. ADR 0050.
- Si no se aprueba: el código hay que cambiarlo a RN-20.1 literal y la pregunta de los productos con EAN que empiezan con 20 queda sin resolver (el importador no los detecta).

## Alternativas
- Dejar RN-20.1 literal y que el importador renumere o avise los EAN con prefijo de balanza. Descartado por ahora: el importador ya renumera genéricos y PLU, pero no prefijos de balanza; agregarlo es un alcance nuevo.
- Aviso en el resumen del importador cuando hay un choque con el prefijo. Queda como idea para después; no es necesario para la regla.
- Mantener 10.4 como está y exportar solo al cambiar el precio. Descartado: un cambio de PLU o de estado dejaría la balanza con datos viejos.
