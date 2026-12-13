<script lang="ts">
  // Avisos del tope de Monotributo (T-PC3-09) y del rubro sin habilitar (RF-54, CP-28).
  import type { AvisoPendiente } from '../../lib/fiscalCobro'
  import { claseNivelTope, type NivelTope } from '../../lib/topeVista'

  interface Props {
    avisosTope: Array<{ cuit: string; nivel: NivelTope; texto: string }>
    avisoPendiente: AvisoPendiente | null
    hayVariosCuits: boolean
    enviando: boolean
    onCobrarIgual: () => void
    onElegirOtra: () => void
  }
  const { avisosTope, avisoPendiente, hayVariosCuits, enviando, onCobrarIgual, onElegirOtra }: Props = $props()
</script>

{#each avisosTope as av (av.cuit)}
  <p class="mt-3 rounded-lg px-3 py-2 text-base font-medium {claseNivelTope(av.nivel)}" role="status" data-testid="aviso-tope-cuit">{av.texto}</p>
{/each}

{#if avisoPendiente !== null}
  <div class="mt-4 space-y-3 rounded-xl border border-amber-300 bg-amber-50 p-4" role="alert" data-testid="aviso-rubro">
    <p class="text-base font-medium text-amber-900">{avisoPendiente.texto}</p>
    <div class="flex flex-wrap gap-3">
      <button
        type="button"
        class="min-h-11 rounded-lg bg-amber-600 px-4 text-base font-semibold text-white hover:bg-amber-700"
        disabled={enviando}
        onclick={onCobrarIgual}
      >
        Cobrar igual
      </button>
      {#if avisoPendiente.tramoId !== null || hayVariosCuits}
      <button
        type="button"
        class="min-h-11 rounded-lg border border-amber-600 bg-white px-4 text-base font-semibold text-amber-900 hover:bg-amber-100"
        disabled={enviando}
        onclick={onElegirOtra}
      >
        {avisoPendiente.tramoId === null ? 'Elegir otro CUIT' : 'Elegir otra cuenta'}
      </button>
      {/if}
    </div>
  </div>
{/if}
