# Comparación lado a lado — T-PC4-05 (pantalla)
Comparador: rol `disenador` (fable), capturas de `e2e/control-diseno.spec.ts` (1366×768) contra `../pos-rediseno/almacen/render/{Control,ControlPorUsuario,ControlVacio,ControlError,ControlCsv}.png`. Marco 960×680, cabecera, segmentado, tarjetas, recuadro, pie, colores, textos y orden idénticos en los cinco.

| # | Diferencia | Visible | Qué se hizo |
| :--- | :--- | :--- | :--- |
| 1 | Filas de 52 px con el borde adentro; el dibujo es 52 + 1 | leve | Corregido: `min-h-[3.3125em]` en `CuerpoControl.svelte` |
| 2 | ControlVacio capturado con «Esta semana»; el dibujo es «Hoy» | captura | Corregido: la captura elige «Hoy» |
| 3 | Tilde de «✓ Descargado» más fino | leve | Aceptado: el dibujo usa el mismo carácter «✓»; la diferencia es la letra (Inter en la app, Adwaita en el render) |
| 4 | Anchos de texto 1–3 px, píldoras de período 1 px | no | Aceptado: letra y componente compartido `PildorasPeriodo` (decisión 2: sin cambios) |
| 5 | Caja de fondo detrás del modal | no | Esperable |
