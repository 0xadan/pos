# Cierre — T-PC4-04

Estado: **cerrada** (API 2026-12-15; pantalla 2026-12-17). Tildada en el plan.

Mensaje de commit (pantalla): `T-PC4-04: cierre de la pantalla de avisos de salud y resumen diario`

## Para el Dueño (diferencias deliberadas y decisiones)
- La franja de avisos se calcula al abrir el turno (o al recargar): un problema nuevo a mitad del turno se ve en el próximo turno y siempre en el Cierre Z.
- «Copiar» que falla solo suena (el diseño no dibuja un texto para eso).
- El «✓» del Z y de «✓ Copiado» sale un poco más chico que en el dibujo: el dibujo usa una letra que la PC del local no tiene.
- La previa del Z conserva el renglón «Abrió … · Hasta … · Dueño», que el dibujo `CierreZAvisos` no trae (ya estaba antes).
- Botones de 44 px a 1366 (mínimo táctil) donde el dibujo tiene ~38.

Previo (API): `T-PC4-04: avisos de salud y resumen diario (API)`.
