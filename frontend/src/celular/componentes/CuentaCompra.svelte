<script lang="ts">
  // Lo que lleva contra el tope, fijo arriba (láminas 04 y 04m). Pasarse avisa y no traba.
  import { porcentajeSinCeros } from '../../lib/dinero'
  import { cuantosProductos, gastado, respondidos, type Compra } from '../lib/compra'
  import { plata } from '../lib/fichaCelular'
  import Icono from './Icono.svelte'

  let { compra }: { compra: Compra } = $props()

  const lleva = $derived(gastado(compra))
  const pasado = $derived(lleva - compra.tope)
  const cuantos = $derived(`${respondidos(compra)} de ${cuantosProductos(compra.renglones.length)}`)
</script>

<div class="cuenta-fija" class:pasada={pasado > 0} data-testid="cuenta-compra">
  <div class="n"><span>Llevás</span><b>{plata(lleva)}</b><span>de {plata(compra.tope)}</span></div>
  <progress class="avance" aria-hidden="true" max={compra.tope} value={Math.min(lleva, compra.tope)}></progress>
  <div class="n">
    {#if pasado > 0}
      <span class="estado" role="status"><Icono nombre="alerta" />Te pasaste por {plata(pasado)}</span><span>{cuantos}</span>
    {:else}
      <span>{cuantos}</span>{#if compra.conCostos}<span>Consultar si sube {porcentajeSinCeros(compra.consultarDesde)}&nbsp;% o más</span>{/if}
    {/if}
  </div>
</div>
