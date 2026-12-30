<script lang="ts">
  // Lámina 04m §1: la compra para hacer, arriba de todo en el Inicio de quien compra.
  import { cuantosProductos, gastado, respondidos, type Compra } from '../lib/compra'
  import { plata } from '../lib/fichaCelular'
  import BotonGrande from './BotonGrande.svelte'
  import Icono from './Icono.svelte'

  let { compras, simple = false }: { compras: readonly Compra[]; simple?: boolean } = $props()

  const empezada = (c: Compra): boolean => respondidos(c) > 0
  const detalle = (c: Compra): string =>
    empezada(c) ? `${respondidos(c)} de ${cuantosProductos(c.renglones.length)} · llevás ${plata(gastado(c))}` : `${cuantosProductos(c.renglones.length)} · hasta ${plata(c.tope)}`
  const abrir = (c: Compra) => (location.hash = `#/compra/${c.id}`)
</script>

{#each compras as c (c.id)}
  {#if simple}
    <BotonGrande icono="carro" texto="Compra en {c.proveedor}" detalle={detalle(c)} onclick={() => abrir(c)} />
  {:else}
    <div class="panel tarjeta-compra">
      <div class="renglon largo">
        <Icono nombre="carro" /><span class="t"><b>Compra en {c.proveedor}</b><small>{detalle(c)}</small></span>
      </div>
      <button type="button" class="btn lleno principal" onclick={() => abrir(c)}>{empezada(c) ? 'Seguir la compra' : 'Empezar la compra'}</button>
    </div>
  {/if}
{/each}
