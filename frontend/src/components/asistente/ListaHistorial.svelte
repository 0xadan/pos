<script lang="ts">
  // Historial (H-Asistente): la primera pregunta de cada consulta y «Cargar más» si hay cursor.
  import { fechaHistorial } from '../../lib/asistente'
  import type { ResumenConversacion } from '../../lib/asistenteApi'
  import Boton from '../base/Boton.svelte'
  import ErrorCarga from '../base/ErrorCarga.svelte'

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
    /** No se pudo leer: va el aviso con «Reintentar» en lugar de la lista. */
    sinLeer?: boolean
    cargando?: boolean
    onReintentar?: () => void
  }
  let { historial, elegida, hayMas, cargandoMas, bloqueada, ahora, onElegir, onMas, sinLeer = false, cargando = false, onReintentar = () => {} }: Props = $props()
</script>

{#if sinLeer}
  <ErrorCarga mensaje="No se pudieron leer las consultas." ocupado={cargandoMas} {onReintentar} />
{:else}
<div class="shrink-0 overflow-hidden rounded-control border border-linea text-control">
  {#if historial.length === 0}
    {#if cargando}
      <div class="px-3 py-2 text-tinta-suave">Cargando…</div>
    {:else}
      <div class="px-3 py-2 text-tinta-suave" data-testid="asistente-sin-historial">Todavía no hay consultas.</div>
    {/if}
  {/if}
  {#each historial as c (c.id)}
    <button
      type="button"
      disabled={bloqueada}
      aria-current={c.id === elegida ? 'true' : undefined}
      title={fechaHistorial(c.creadoEn, ahora)}
      class="flex h-8.5 w-full cursor-pointer items-center border-0 border-b border-linea-renglon px-3 text-left text-tinta disabled:cursor-default {c.id === elegida ? 'bg-azul-claro font-bold shadow-[inset_4px_0_0_var(--color-azul)]' : 'bg-superficie enabled:hover:bg-azul-muy-claro'}"
      data-testid="asistente-fila"
      onclick={() => onElegir(c.id)}
    >
      <span class="min-w-0 truncate">{c.primeraPregunta}</span>
    </button>
  {/each}
</div>
{#if hayMas}<Boton tamano="chico" class="shrink-0 self-start" disabled={cargandoMas} data-testid="asistente-mas" onclick={onMas}>Cargar más</Boton>{/if}
{/if}
