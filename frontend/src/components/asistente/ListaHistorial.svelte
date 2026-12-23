<script lang="ts">
  // Historial (H-Asistente): «Antes preguntaste», la primera pregunta de cada consulta y «Cargar más» si hay cursor.
  import { fechaHistorial } from '../../lib/asistente'
  import type { ResumenConversacion } from '../../lib/asistenteApi'
  import Boton from '../base/Boton.svelte'

  interface Props {
    historial: ResumenConversacion[]
    elegida: number | null
    hayMas: boolean
    cargandoMas: boolean
    /** Mientras responde no se cambia de conversación. */
    bloqueada: boolean
    ahora?: Date
    onElegir: (id: number) => void
    onMas: () => void
  }
  let { historial, elegida, hayMas, cargandoMas, bloqueada, ahora, onElegir, onMas }: Props = $props()
</script>

<div class="shrink-0 overflow-hidden rounded-control border border-linea text-control">
  <div class="sobre-azul flex h-6.5 items-center bg-azul px-3 text-minimo font-bold text-white">Antes preguntaste</div>
  {#if historial.length === 0}
    <div class="px-3 py-2 text-tinta-suave" data-testid="asistente-sin-historial">Todavía no hay consultas.</div>
  {/if}
  {#each historial as c (c.id)}
    <button
      type="button"
      disabled={bloqueada}
      aria-current={c.id === elegida ? 'true' : undefined}
      title={fechaHistorial(c.creadoEn, ahora)}
      class="flex h-8.5 w-full cursor-pointer items-center border-0 border-b border-linea-renglon px-3 text-left text-tinta disabled:cursor-default disabled:opacity-60 {c.id === elegida ? 'bg-azul-claro font-bold shadow-[inset_4px_0_0_var(--color-azul)]' : 'bg-superficie enabled:hover:bg-azul-muy-claro'}"
      data-testid="asistente-fila"
      onclick={() => onElegir(c.id)}
    >
      <span class="min-w-0 truncate">{c.primeraPregunta}</span>
    </button>
  {/each}
</div>
{#if hayMas}<Boton tamano="chico" class="shrink-0 self-start" disabled={cargandoMas} data-testid="asistente-mas" onclick={onMas}>Cargar más</Boton>{/if}
