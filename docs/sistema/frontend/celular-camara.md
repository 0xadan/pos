# La cámara del celular

Cómo se lee un código con la cámara y qué hace cada modo. Leelo si tocás `frontend/src/celular/vistas/Escaner.svelte` o la hoja
que abre una lectura. Lo demás de la app está en [celular.md](celular.md).

- `celular/lib/camara.ts` usa `zxing-wasm` 3.1.9 (ADR 0145): el `.wasm` sale del build (`?url`) y `locateFile` lo apunta a la
  app. Se carga la primera vez que se abre la cámara. Sin permiso, «Escribir el código».
- `celular/lib/lecturas.ts`: EAN-13, EAN-8, UPC-A y UPC-E; dos lecturas iguales y el dígito verificador bien. UPC-A y UPC-E
  llegan como EAN-13 del lector y se vuelven a su forma corta.
- **Modo Mayorista** (RF-42, ADR 0150; láminas `04b` y `04k`): `celular/componentes/HojaMayorista.svelte` y `celular/lib/mayorista.ts`.
  Lo tienen el Dueño y el Encargado; sin conexión y con la app bloqueada, solo si la copia es del Dueño (`conCostos`). Desde
  Compras la cámara abre ahí (`#/escanear/mayorista`). Con la cuenta abierta no se lee otro código. Guardar el costo es del
  Dueño; sin conexión queda anotado.
- **Modo Foto** (RF-56, láminas `04o`): solo el Dueño. Leído el código, `Escaner.svelte` encuadra ese producto y
  `celular/componentes/FotoRapida.svelte` guarda la foto, saca otra o le quita el fondo. El recorte y la subida están en
  `celular/lib/fotoRapida.ts`. La vista va como `data:`, porque la CSP no admite `blob:`. La nitidez y la linterna se
  piden por separado: Chrome rechaza las dos juntas.
- **Modo Control** (RF-96, láminas `04b` y `04r`): `HojaControl.svelte` y `celular/lib/controlGondola.ts`. Lo contestado va
  siempre por la cola de anotaciones, y después imprime la etiqueta o, sin conexión, la pide. Con la pregunta abierta no se lee
  otro código. La cuenta (`celular/stores/recorrida.svelte.ts`) vive en memoria, por persona y por día. En la vista simple la
  cámara abre sin los otros modos.
- **Contar stock** (RF-97, láminas `04b` y `04s`) no es un modo: `ContarStock.svelte` abre la cámara simple y, con la hoja
  «¿Cuántos hay?» abierta, no se lee otro código. Si se corta al guardar, repetir usa la misma clave hasta que se vuelve a leer
  el producto (`celular/lib/conteo.ts`): releer la lista por detrás no alcanza, y «Sumar» sumaría dos veces.
- La cámara se apaga al ocultarse la app (`visibilitychange`).
