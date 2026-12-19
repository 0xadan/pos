# T-DIS-21: proveedor (parte frontend)

La ficha de proveedor pasó de modal a página: `#/compras/proveedores/<id>` y `#/compras/proveedores/nuevo`
(`components/compras/ProveedorFicha.svelte`, ruteada desde `views/Compras.svelte`). Se borró `ModalProveedor.svelte`.

- Cabecera con nombre, miga «Compras › Proveedores › Ficha», «Volver a proveedores» y «Guardar» (sin PIN: el modal tampoco lo pedía).
- Mismos campos y validaciones; «Notas» ahora es un área de texto (mismo largo, 500).
- «Cómo pasa los precios»: segmentado `Ya incluidos | + IVA 21 % | + IVA 10,5 %` + «Otros %»
  (`SelectorImpuestosProveedor.svelte`, lógica en `lib/proveedorFicha.ts`). `SelectorImpuestos` no se tocó.
- «Últimas compras» (solo edición): `GET /api/compras?proveedor_id=` (ya existía), últimas 10, fecha, comprobante y total; la fila abre la compra.
- Altas mínimas en el lugar: ninguna hacía falta; los demás flujos ya usan `crear(nombre)` sin el modal.

## Desvíos del boceto
- Sin estado «Pagada / A pagar»: la compra no tiene ese dato en la API (ya lo dice `ListaCompras`). Se muestran fecha, comprobante y total.
- «Sin IVA» no tiene segmento: con «Otros %» sin IVA ningún segmento queda marcado (modo «falta sumar», IVA 0). Tipear «Otros» con «Ya incluidos» pasa a ese estado; elegir «Ya incluidos» pone otros en 0.
- Se perdió la frase «Se usa al cargar sus compras.» (regla de sin frases fijas).
- Esc en la ficha vuelve a `#/compras` (regla general `hashAlVolver`), no a la lista de proveedores.

## Specs editadas sin correr
`e2e/compras.spec.ts`, `e2e/gestion-diseno-b.spec.ts`, `e2e/costo-impuestos.spec.ts`.
