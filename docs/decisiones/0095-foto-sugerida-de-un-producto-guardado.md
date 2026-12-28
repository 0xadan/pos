# 0095 — Buscar la foto sugerida de un producto ya guardado

- Estado: aceptada (2026-12-23, T-NUE-28)
- Cambia: ADR 0021 y 0080 en un punto (cuándo se consultan las fuentes de códigos)

## Decisión

Además del alta de un código que no está en la caché, las fuentes se consultan cuando el Dueño toca «Usar la foto sugerida» en un producto ya guardado (`POST /api/productos/{id}/foto/sugerida/buscar`). Usa la misma cadena, plazos, caché y `User-Agent`; se envía solo el código. La foto no se baja al buscar: la baja el servidor cuando se muestra la miniatura o se toca «Usar esta foto».

## Motivo

La lámina P-Foto ofrece la foto sugerida para cualquier producto, incluidos los traídos de StarPOS, cuyos códigos nunca pasaron por el alta.
