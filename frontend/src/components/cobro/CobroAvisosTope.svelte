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
  <p class="mt-[0.75em] rounded-[0.625em] px-[1em] py-[0.625em] font-medium {claseNivelTope(av.nivel)}" role="status" data-testid="aviso-tope-cuit">{av.texto}</p>
{/each}

{#if avisoPendiente !== null}
  <div class="mt-[1em] space-y-[0.75em] rounded-[0.75em] border border-aviso-borde bg-aviso-fondo p-[1em]" role="alert" data-testid="aviso-rubro">
    <p class="font-medium text-aviso-texto">{avisoPendiente.texto}</p>
    <div class="flex flex-wrap gap-[0.75em]">
      <button
        type="button"
        class="h-[3em] rounded-[0.625em] bg-aviso px-[1.25em] font-semibold text-white hover:opacity-90"
        disabled={enviando}
        onclick={onCobrarIgual}
      >
        Cobrar igual
      </button>
      {#if avisoPendiente.tramoId !== null || hayVariosCuits}
      <button
        type="button"
        class="h-[3em] rounded-[0.625em] border border-aviso bg-white px-[1.25em] font-semibold text-aviso-texto hover:bg-aviso-fondo"
        disabled={enviando}
        onclick={onElegirOtra}
      >
        {avisoPendiente.tramoId === null ? 'Elegir otro CUIT' : 'Elegir otra cuenta'}
      </button>
      {/if}
    </div>
  </div>
{/if}
