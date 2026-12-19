# Propuesta 0062 — Más fuentes de códigos de barras y foto sugerida (RF-12)

- Estado: aprobada y aplicada (Dueño, 2026-12-18, v3.17: «sí, aplicá todo», sobre la investigación del mismo día)
- Detectada en: pedido del Dueño (2026-12-18: «quisiera agregar más proveedores de código de barra, donde también pueda completar con la imagen»)
- Secciones del documento maestro: RF-12

## Motivo
El alta por código consulta solo Open Food Facts (alimentos) y no trae foto. La investigación del 2026-12-18 (17 códigos argentinos) midió: familia Open Food Facts con un solo pedido 13/17 con foto; Precios Claros 10/17 con nombre, marca y presentación más prolijos y sin foto; UPCitemdb 1/13; Mercado Libre descartado por sus Términos (uso solo dentro de Mercado Libre, sin guardar).

## Texto actual (RF-12)
> Consultar API de códigos de barras al dar de alta un EAN (con caché local en `CACHE_EAN`). Sin internet, el alta sigue con los campos vacíos.

## Texto propuesto (RF-12)
> Consultar API de códigos de barras al dar de alta un EAN (con caché local en `CACHE_EAN`). **Fuentes, en orden: la familia Open Food Facts (alimentos, limpieza, mascotas y perfumería, con un solo pedido) y Precios Claros (nombre, marca y presentación de productos argentinos); solo viaja el código de barras. Si la fuente trae foto, el alta la ofrece como sugerencia y el Dueño decide usarla; se guarda en la PC del local con su atribución. El alta muestra de dónde vino cada dato y todo se puede corregir. Cada fuente se prende o apaga en Configuración.** Sin internet, o sin datos en ninguna fuente, el alta sigue con los campos vacíos.

## Impacto
- Requisitos / CP: RF-12 amplía; CP-13 no cambia (autocompleta y deja el foco en costo y precio).
- Tareas: T-DIS-22. ADR 0080 (reemplaza de ADR 0021 «solo Open Food Facts» y «no bajar imágenes»).
- Riesgos aceptados por el Dueño: Precios Claros no es una API documentada y puede cambiar o cerrarse sin aviso (el alta sigue con las otras fuentes); las fotos de Open Food Facts son CC BY-SA 3.0 y exigen atribución. Precios Claros pide coordenadas: se envían unas fijas y genéricas, nunca las del local.
- `CLAUDE.md` («Red» y stack) se actualiza con los hosts nuevos.
