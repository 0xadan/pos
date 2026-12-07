<script lang="ts">
  // Detalle de una compra (RF-65). T-PC1-21.
  import type { Compra } from '../../lib/comprasApi'
  import { formatearCantidadEntera, formatearPantalla, importeLinea } from '../../lib/dinero'
  import { fechaCorta } from './fecha'

  let { compra, proveedor }: { compra: Compra; proveedor: string } = $props()
</script>

<div class="mt-5 rounded-xl border border-slate-300 bg-white p-6 shadow" data-testid="compra-detalle">
  <h2 class="text-xl font-bold">{proveedor} · {fechaCorta(compra.fecha)} {compra.numeroComprobante ?? ''}</h2>
  <table class="mt-3 w-full text-left">
    <thead class="text-sm text-slate-600">
      <tr><th>Producto</th><th>Cantidad</th><th>Costo unitario</th><th>Importe</th></tr>
    </thead>
    <tbody>
      {#each compra.items as it (it.productoId)}
        <tr class="border-t border-slate-200">
          <td class="py-2">{it.descripcion}</td>
          <td>
            {formatearCantidadEntera(it.cantidadMilesimas)}{it.unidadesPorPack > 1 ? ` (packs de ${it.unidadesPorPack})` : ''}
          </td>
          <td>{formatearPantalla(it.costoUnitarioCentavos)}</td>
          <td>{formatearPantalla(importeLinea(it.costoUnitarioCentavos, it.cantidadMilesimas))}</td>
        </tr>
      {/each}
    </tbody>
  </table>
  <p class="mt-3 text-lg font-bold">Total: {formatearPantalla(compra.totalCentavos)}</p>
</div>
