<script lang="ts">
  // «Pagar una parte con otro medio» del cobro mixto (RF-06; T-DIS-03, tanda 5): botón punteado que despliega
  // los medios que se pueden sumar. Solo presentación; no roba el foco (RN-15).
  import type { MedioPago } from '../../lib/cobro'
  import { etiquetaSumar, testidSumar } from '../../lib/tramosCobro'

  interface Props {
    medios: MedioPago[]
    enviando: boolean
    fiadoEnabled: boolean
    onSumar: (m: MedioPago) => void
  }
  const { medios, enviando, fiadoEnabled, onSumar }: Props = $props()
  let abierto = $state(false)
  const sinFoco = (ev: MouseEvent) => ev.preventDefault()
</script>

{#if medios.length > 0}
  <div class="flex flex-col gap-[0.5em]">
    <button
      type="button"
      tabindex="-1"
      aria-expanded={abierto}
      disabled={enviando}
      onmousedown={sinFoco}
      onclick={() => (abierto = !abierto)}
      class="min-h-[3.5em] rounded-[0.625em] border border-dashed border-borde-fuerte bg-white px-[0.75em] py-[0.375em] text-[0.875em] leading-tight font-semibold text-tinta-2 hover:bg-fondo disabled:opacity-60"
    >
      + Pagar una parte con otro medio
    </button>
    {#if abierto}
      {#each medios as m (m)}
        <button
          type="button"
          data-testid={testidSumar(m)}
          tabindex="-1"
          disabled={enviando || (m === 'FIADO' && !fiadoEnabled)}
          onmousedown={sinFoco}
          onclick={() => { abierto = false; onSumar(m) }}
          class="h-[3em] rounded-[0.625em] border border-borde bg-white px-[0.75em] text-[1em] font-semibold text-tinta hover:bg-fondo disabled:opacity-50"
        >
          {etiquetaSumar(m)}
        </button>
      {/each}
    {/if}
  </div>
{/if}
