<script lang="ts">
  // Si hay conexión y de cuándo son los datos guardados (láminas 04g). En las cinco secciones se toca y abre los datos.
  import { getContext } from 'svelte'
  import { textoFranja } from '../lib/textoCopia'
  import Icono from './Icono.svelte'

  let { estado, precios = false }: { estado: 'conectado' | 'sin_red'; /** Vendiendo sin sistema: importan los precios. */ precios?: boolean } = $props()

  const copia = getContext<(() => { cuando: Date | null; ahora: Date; tocable: boolean }) | undefined>('celular-copia')
  const t = $derived(textoFranja(estado, copia?.().cuando ?? null, copia?.().ahora ?? new Date(), precios ? 'precios' : 'datos'))
  const icono = $derived(t.tono === 'aten' ? 'alerta' : estado === 'sin_red' ? 'sinred' : 'aldia')
</script>

{#if copia?.().tocable}
  <div class="franja-tocable" role="status">
    <button type="button" class="franja" class:sin-red={t.tono === 'sin_red'} class:aten={t.tono === 'aten'} onclick={() => (location.hash = '#/mas/datos')}>
      <Icono nombre={icono} /><span class="t">{t.texto}</span><Icono nombre="ir" clase="ir" />
    </button>
  </div>
{:else}
  <div class="franja" class:sin-red={t.tono === 'sin_red'} class:aten={t.tono === 'aten'} role="status"><Icono nombre={icono} /><span class="t">{t.texto}</span></div>
{/if}
