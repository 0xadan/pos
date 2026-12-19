# T-DIS-21, parte producto

Estado: implementada, `make test-frontend` en verde. Specs e2e ajustadas sin correr.

## Qué se hizo
- `lib/precioProducto.ts`: encadena `costo-con-impuestos` y `precio-sugerido` con espera de 250 ms y numeración de pedidos
  (la respuesta vieja se descarta); `precioAMano()` evita que un cálculo pise el precio escrito; `margenImplicitoPb` =
  (precio - costo final) x 10.000 / costo final, mitad lejos de cero, con BigInt (margen sobre costo, igual que el backend).
- `components/productos/BloquePrecioProducto.svelte`: forma B. Precio arriba y solo; debajo «Calcular desde el costo»
  (Costo → Impuestos [Ya incluidos | + IVA 21 % | + IVA 10,5 %] + Otros % → Margen %) y la línea «Costo final · Ganás».
  Solo el Dueño ve costo, impuestos y margen (RN-21). Un producto nuevo con proveedor arranca con lo que pasa ese proveedor.
- `FormProducto.svelte`: todos los campos a la vista, columna derecha con Foto (también en el alta) e Historial (solo ficha),
  «Imprimir etiqueta» → `pedirEtiquetasDeProductos([id])`, sin frases fijas. Precio libre oculta el bloque.
- `FotoProducto.svelte`: con `productoId` null guarda la foto en memoria (vista previa `data:`); se sube tras crear el
  producto (`subirFotoDiferida`); si falla, el producto queda creado y se avisa. «Quitar fondo» no se ofrece en el alta.
- Borrados: `BloqueCostoImpuestos` (+ prueba), `textoSugerencia`, `costoCampoDesdeFinal`.

## Contrato de guardado
Sin cambios: `costo_centavos` = costo final (con impuestos sumados por la API), precio tal cual, margen estimado en genéricos.

## Specs e2e editadas sin correr
`costo-impuestos`, `gestion-diseno-a`, `operador-cajero`, `compras` (alta modal), `compras-boleta` (alta modal).
