<script lang="ts">
  // Una fila del visor (RF-52, lienzo C-Visor): cantidad, producto e importe.
  import { formatearCantidadEntera, formatearPantalla } from '../../lib/dinero'
  import { detalleFila, type VisorItem } from '../../lib/visor'

  let { item, ultimo }: { item: VisorItem; ultimo: boolean } = $props()
  const pesable = $derived(item.cantidadMilesimas % 1000 !== 0)
  const fila = $derived(detalleFila(item))
  // Un pesable muestra su peso en la columna de cantidad; el precio por kilo va al lado del nombre.
  const cantidad = $derived(pesable ? `${formatearCantidadEntera(item.cantidadMilesimas)}` : fila.cantidad)
</script>

<div class="flex h-12.5 shrink-0 items-center gap-3.5 border-b border-menu-linea text-titular" data-testid="visor-fila" data-ultimo={ultimo}>
  <span class="w-27.5 shrink-0 text-right whitespace-nowrap text-menu-texto">{cantidad}</span>
  <span class="min-w-0 flex-1 truncate">
    {item.descripcion}
    {#if fila.detalle !== null}
      <!-- C-Visor no dibuja el precio unitario: queda para lectores de pantalla. -->
      <span class="sr-only" data-testid="visor-detalle">{pesable ? fila.detalle.slice(fila.detalle.indexOf('×') + 2) : fila.detalle}</span>
    {/if}
  </span>
  <b>{formatearPantalla(item.importeCentavos)}</b>
</div>
