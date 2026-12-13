<script lang="ts">
  // «Sumar otro medio» del cobro mixto (RF-06): solo presentación.
  import type { MedioPago } from '../../lib/cobro'
  import { etiquetaSumar, testidSumar } from '../../lib/tramosCobro'

  interface Props {
    medios: MedioPago[]
    enviando: boolean
    fiadoEnabled: boolean
    onSumar: (m: MedioPago) => void
  }
  const { medios, enviando, fiadoEnabled, onSumar }: Props = $props()
</script>

{#if medios.length > 0}
  <div class="flex flex-wrap items-center gap-2 rounded-lg border border-dashed border-slate-300 bg-slate-50 px-3 py-2">
    <span class="text-xs font-medium text-slate-600">Sumar otro medio:</span>
    {#each medios as m (m)}
      <button
        type="button"
        data-testid={testidSumar(m)}
        tabindex="-1"
        disabled={enviando || (m === 'FIADO' && !fiadoEnabled)}
        onclick={() => onSumar(m)}
        class="rounded border border-slate-300 bg-white min-h-11 px-4 text-base font-semibold text-slate-800 hover:bg-slate-100 disabled:opacity-50"
      >
        {etiquetaSumar(m)}
      </button>
    {/each}
  </div>
{/if}
