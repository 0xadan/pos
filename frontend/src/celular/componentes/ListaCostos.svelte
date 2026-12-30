<script lang="ts">
  // La última lista de cada proveedor (lámina 04f): solo lectura.
  import type { Cotizacion } from '../lib/costosCelular'
  import { plata } from '../lib/fichaCelular'
  import Icono from './Icono.svelte'

  let { cotizaciones }: { cotizaciones: Cotizacion[] } = $props()
</script>

<div class="panel">
  {#each cotizaciones as c (c.proveedorId)}
    <div class="renglon">
      <span class="t">
        <b>{c.proveedor}</b><small>{c.visto ? 'Visto el' : 'Lista del'} {c.lista}</small>
        {#if c.mejor}<span class="sello listo"><Icono nombre="ok" />El más barato</span>{/if}
        {#if c.vieja}<span class="sello aten"><Icono nombre="alerta" />Más de 30 días</span>{/if}
        {#if c.estimado}<span class="sello apagado">Estimado</span>{/if}
      </span>
      <span class="n">{plata(c.costo)}</span>
    </div>
  {/each}
</div>
