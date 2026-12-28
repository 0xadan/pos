# 0061 — Escritor PDF propio con la biblioteca estándar para los carteles A4

- Estado: aceptada (2026-12-15; decisión del Dueño delegado, siempre la opción conservadora). Backend en T-PC5-03; pantalla programada (T-PC5-03, 2026-12-17; ver `docs/tareas/historial/FRONTEND-PENDIENTE-2026-12.md`). El PDF de texto del cartel lo reemplazó el ADR 0068 (el cartel sale como imagen); el escritor sigue para `POST /api/carteles/pdf`.
- Tarea: T-PC5-03
- Requisitos: RF-16 (carteles A4/PDF generados desde las ofertas); HU-11 (oferta publicada en WhatsApp); RN-21 no aplica (solo lectura).

## Contexto
RF-16 pide carteles A4 en PDF generados desde las ofertas. El cartel sale de la PC, sin internet, con el texto de la oferta (producto, precio o regla, vigencia y nombre del comercio). Hace falta un formato PDF y el stack de `CLAUDE.md` no tiene ninguna librería PDF: agregar una sería una dependencia nueva fuera de las versiones fijadas.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Librería PDF externa | Menos código propio; cubre más casos (imágenes, fuentes incrustadas, acentos con fuentes TTF) | Dependencia nueva que hay que fijar, auditar y mantener; el cartel usa solo texto y una página; hay que aprobarla con el Dueño y sumarla al stack |
| B. Escritor PDF propio con la biblioteca estándar | Sin dependencias nuevas; el formato es chico (un objeto por vez, xref de 20 bytes) y se prueba de punta a punta; salida determinista (el golden no cambia) | Código propio que mantener; solo texto con las fuentes base-14; sin acentos fuera de WinAnsi; sin compresión (archivos un poco más grandes) |
| C. Imprimir A4 por CUPS o desde el navegador | Sin escribir PDF | Fuera de alcance: el Dueño pidió el PDF para mandarlo o imprimirlo desde el sistema; depende de la impresora A4 del local |

## Decisión
Opción B. El escritor vive en `backend/internal/shared/pdf` y solo sabe de páginas, texto y fuentes; no conoce ofertas. La maqueta del cartel va en `backend/internal/ofertas/adaptadores/cartel`.
1. **Formato:** PDF 1.4, una o más páginas A4 (`/MediaBox [0 0 595 842]`), sin compresión, sin fechas ni `/ID`, así que la misma entrada da siempre el mismo archivo. Coordenadas en puntos enteros.
2. **Fuentes:** `Helvetica` y `Helvetica-Bold`, base-14 sin incrustar, con `/Encoding /WinAnsiEncoding`. Los anchos de texto salen de las métricas AFM públicas de Adobe, por código WinAnsi.
3. **Codificación:** tabla UTF-8 → WinAnsi propia. ASCII tal cual; Latin-1 (acentos, ñ, ü, ¡, ¿, º, ª, °, « y ») por su código; de 0x80 a 0x9F solo `…`, `–`, `—`, comillas y `•`. Lo demás (incluido `€` y emojis) sale `?`, como en el ticket con PC858.
4. **Escape:** `(`, `)` y `\` se escapan en las cadenas; un título no puede inyectar operadores PDF.
5. **Validación:** `shared/pdf/pdfprueba` (solo pruebas) revisa la estructura: `%PDF-1.4`, offsets del xref, `startxref`, `/Size`, `/Length` real y `%%EOF`. No reemplaza abrir el archivo en un visor real.
6. **Ubicación en el maestro:** ninguna. No hay migración, ni dependencia, ni sistema externo: no hay puerto ni adaptador falso.

## Consecuencias
- Sin dependencias nuevas: `go.mod` y `go.sum` no cambian.
- Solo caracteres de WinAnsi: un nombre de producto con un glifo fuera de la tabla aparece con `?`. Si el Dueño necesita más (por ejemplo, `€` o emojis), hay que incrustar una fuente TTF: eso es otra decisión.
- Sin compresión: un cartel de una página pesa unos pocos KB; no es problema con el HDD del local.
- Como el formato es propio, una falla de visor que el validador no detecta aparece recién en la primera impresión real. Pendiente de verificación en la PC del local (`docs/tareas/historial/FRONTEND-PENDIENTE-2026-12.md`).
- Cambios en `CLAUDE.md`: una línea en Stack → Backend (escritor PDF 1.4 propio, base-14, WinAnsi, sin dependencias nuevas).

## Cómo se revierte
Reemplazar `shared/pdf` por una librería aprobada y cambiar el adaptador que arma el PDF (`POST /api/carteles/pdf`) para que la llame. La maqueta y el servicio no cambian porque el dominio entrega textos, no PDF. Las goldens se regeneran con `-actualizar`. Un ADR nuevo debe registrar el cambio.
