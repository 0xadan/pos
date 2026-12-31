# Implementación — T-AND3-05

- **Backend:** migración 0144, `Conteos` en `catalogo/servicio/conteo.go` y cinco rutas bajo `/api/celular/conteo`, solo en la entrada de los celulares.
- **Celular:** `ContarStock.svelte`, `HojaContar.svelte`, `lib/conteo.ts` y el renglón «Contar stock» en Más.
- **Pruebas primero, a medias:** las del backend y su código se escribieron casi juntos, sin una corrida en rojo antes. Las de los hallazgos de la revisión sí fallaron antes del arreglo (`Descartar` no compilaba; dos de Vitest), salvo la e2e del «Sumar» repetido y la de aplicar a la vez.
- **Cambia algo fuera del conteo:** el adaptador del PIN de `catalogo` ahora conserva los intentos que quedan (`usuarios/pin.go`), y los botones de los estados vacíos del celular muestran el ícono del color del texto (`celular.css`).
- **Distinto de la lámina 04s:** «Contalo de nuevo» muestra el número sin − ni +, porque hay que volver a contarlo. Sin conexión, si la lista ya se había leído, queda a la vista con los botones apagados.
