<script lang="ts">
  // Si hay conexión y de cuándo son los datos guardados (láminas 04g). En las cinco secciones se toca y abre los datos.
  import { getContext } from 'svelte'
  import { momento, textoFranja } from '../lib/textoCopia'
  import Icono from './Icono.svelte'

  let {
    estado,
    precios = false,
    preciosDe = null,
  }: {
    estado: 'conectado' | 'sin_red'
    /** Vendiendo sin sistema: importan los precios. */
    precios?: boolean
    /** De cuándo son los del ticket: con la conexión de vuelta no se muestran los de la copia nueva. */
    preciosDe?: number | null
  } = $props()

  const copia = getContext<(() => { cuando: Date | null; ahora: Date; tocable: boolean }) | undefined>('celular-copia')
  const t = $derived.by(() => {
    const ahora = copia?.().ahora ?? new Date()
    if (estado === 'conectado' && preciosDe !== null) return { tono: 'bien' as const, texto: `Conectado · precios de ${momento(new Date(preciosDe), ahora)}` }
    return textoFranja(estado, copia?.().cuando ?? null, ahora, precios ? 'precios' : 'datos')
  })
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
