# Cierre — T-PC5-03 Carteles A4/PDF

Modo backend (§12.2): backend y API cerrados; la pantalla queda en `docs/tareas/FRONTEND-PENDIENTE.md`.

## Qué se hizo
- Escritor PDF 1.4 propio en `backend/internal/shared/pdf` (una o más páginas A4, Helvetica y Helvetica-Bold base-14, WinAnsi, sin compresión, salida determinista). Sin dependencias nuevas.
- Dominio `ofertas/dominio/cartel.go`: arma los textos del cartel por tipo de oferta (PRECIO, CANTIDAD, COMBO, CRUZADA) con importes en pesos y porcentajes con `FormatearPorcentaje`. Sin precio de lista ni «antes».
- Maqueta en `ofertas/adaptadores/cartel` (márgenes de 40 pt, todo centrado, lo que no entra se corta con «…») con goldens en `testdata/carteles/`.
- Servicio `Cartel(ctx, id)` (solo lectura, cualquier estado y vigencia) y ruta `GET /api/ofertas/{id}/cartel.pdf`, vedada al Cajero como el resto del ABM de ofertas. Sin PIN ni auditoría.
- Validador estructural `pdfprueba` (solo pruebas).
- ADR 0061 (escritor PDF propio), fila en `docs/decisiones/README.md`, entrada en CHANGELOG, línea en CLAUDE.md (Stack, backend) e idea en `docs/ideas.md` (precio anterior tachado).
- Entrada en `docs/tareas/FRONTEND-PENDIENTE.md`.

## Qué quedó fuera
- Pantalla de Ofertas con el botón «Cartel A4» (diferida a `FRONTEND-PENDIENTE.md`, con su prueba en Playwright y la verificación del visor en Tauri).
- Precio anterior tachado en el cartel (no lo pide RF-16; idea en `docs/ideas.md`).
- Varias ofertas en un PDF, foto o logo, impresión directa por CUPS, carteles del asistente (PC-6), imagen para WhatsApp (T-PC5-02), foto del producto (T-PC5-04).
- Glifos fuera de WinAnsi (como `€` o emojis) salen `?`. Si hacen falta, es una decisión nueva (fuente TTF).

## Entrada de CHANGELOG
```markdown
- T-PC5-03: **carteles A4 en PDF de tus ofertas** (solo por dentro; la pantalla llega después). Pedís el cartel de una oferta y sale un PDF de una hoja, listo para imprimir: nombre del comercio, título, productos, precio o regla de la oferta y la vigencia. Sale para ofertas en borrador, activas o terminadas, sin internet y sin foto ni logo. Se arma con el texto de la oferta: los acentos y la ñ se ven bien; los símbolos raros (como el €) salen como «?». Solo lo puede pedir el Dueño. Ver `docs/decisiones/0061-escritor-pdf-propio.md`.
```

## Mensaje de commit propuesto
```text
T-PC5-03: carteles A4/PDF de ofertas (backend)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
```

## Pasos [Persona]
- (ninguno)

## Aprobación
- Dueño delegado aprobó (2026-12-15, Parada 2) · Commit: el de cierre en tarea/T-PC5-03


---
# Cierre de la pantalla (modo frontend, 2026-12-17)

## Qué se hizo
- Pantalla de carteles: modal «Cartel» (Dónde va · Modelo · Copias / Por hoja · Destacar), moldes de Góndola, Mostrador, Estante, Vidriera (A4 de 1, 2 o 4) y Fiambrería, lote «Imprimir carteles», «Lista de ofertas» de la cabecera, «Cartel» en la fila y la ficha, «Imprimir cartel» tras guardar. Letra Liberation 2.1.5 (OFL) incluida.
- Backend: se retira `cartel.pdf`; `Partes.productos[]` suma precio normal e importe (en Go).
- Propuesta 0052: el Dueño eligió B (sin «Lista de ofertas» de las elegidas).

## Quedan para el Dueño (sin decidir por él)
- Orden de los modelos (dibujo: Precio gigante primero, Fiambrería primera en un combo; app: el que manda el backend), formato de importes con centavos y «Válido del…» en los moldes, «−» apagado con 1 copia, tira de precio para el estante de almacén.
- [Persona]: la primera impresión real en la TM-T20II.

## Mensaje de commit
```text
T-PC5-03: pantalla de carteles de ofertas (cierre)

Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
```
