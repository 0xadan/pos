<script lang="ts">
  // «Para revisar» del panel vacío de Productos (lienzo 00f4, ProdFichaPanel «vacio»): cuántos productos vencen esta semana,
  // no tienen costo, hace meses que no cambian de precio o no tienen foto. Los números los da `paraRevisar`, que el backend
  // todavía no tiene (docs/tareas/BACKEND-PENDIENTE.md): sin él se ve el aviso ámbar «Todavía no está disponible.».
  import { onMount } from 'svelte'
  import { crearClienteGestionPaneles, mensajePendiente, type ParaRevisar } from '../../lib/gestionPanelesApi'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'

  interface Props {
    /** El Dueño tocó un renglón: la lista se filtra con eso. */
    alElegir?: (filtro: ParaRevisar['filtro']) => void
  }
  let { alElegir }: Props = $props()

  let filas = $state<ParaRevisar[]>([])
  let aviso = $state<string | null>(null)

  onMount(async () => {
    try {
      filas = await crearClienteGestionPaneles().paraRevisar()
    } catch (e) {
      aviso = mensajePendiente(e)
    }
  })
</script>

<div data-testid="para-revisar">
  <h3 class="m-0 mb-[0.5em] text-[0.8125em] leading-[1.3846] font-bold tracking-[0.06em] text-tinta-2 uppercase">Para revisar</h3>
  {#if aviso}<AvisoGestion tono="aviso" texto={aviso} testid="para-revisar-aviso" />{/if}
  {#if filas.length > 0}
    <div class="overflow-hidden rounded-[0.75em] border border-borde">
      {#each filas as f (f.filtro)}
        <button type="button" class="flex min-h-[3.75em] w-full items-center gap-[0.875em] border-0 border-b border-superficie-2 bg-superficie px-[1em] text-left last:border-b-0" onclick={() => alElegir?.(f.filtro)}>
          <b class="num w-[3.5em] flex-none text-[1.375em] font-extrabold {f.filtro === 'por_vencer' ? 'text-aviso-texto' : 'text-tinta'}">{f.cantidad}</b>
          <span class="flex-1 leading-[1.3125]">{f.texto}</span>
          <svg class="size-[1.125em] flex-none text-tinta-3" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 6l6 6-6 6" /></svg>
        </button>
      {/each}
    </div>
  {/if}
</div>
