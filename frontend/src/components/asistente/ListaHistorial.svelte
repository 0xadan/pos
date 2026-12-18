<script lang="ts">
  // Historial del Asistente (dibujos AsistenteVacio, DatosFilas): «+ Nueva consulta», «ANTERIORES» con la primera
  // pregunta y la fecha, la fila elegida con la barra azul de Ventas y «Cargar más» solo si hay cursor. Se ve
  // siempre, también cuando el asistente no se puede usar.
  import { fechaHistorial } from '../../lib/asistente'
  import type { ResumenConversacion } from '../../lib/asistenteApi'

  interface Props {
    historial: ResumenConversacion[]
    elegida: number | null
    /** Hay un cursor para pedir más. */
    hayMas: boolean
    cargandoMas: boolean
    /** Mientras responde no se cambia de conversación. */
    bloqueada: boolean
    ahora?: Date
    onElegir: (id: number) => void
    onNueva: () => void
    onMas: () => void
  }
  let { historial, elegida, hayMas, cargandoMas, bloqueada, ahora, onElegir, onNueva, onMas }: Props = $props()
</script>

<aside aria-label="Consultas anteriores" class="flex w-[18.75em] shrink-0 flex-col gap-[0.25em] overflow-y-auto border-r border-superficie-2 px-[0.75em] py-[1em]">
  <button
    type="button"
    disabled={bloqueada}
    class="mb-[0.5em] h-[3em] shrink-0 rounded-[0.625em] border border-dashed border-borde-fuerte bg-white text-[0.9375em] font-semibold text-tinta-suave hover:bg-suave disabled:opacity-60"
    data-testid="asistente-nueva"
    onclick={onNueva}>+ Nueva consulta</button
  >
  <div class="px-[0.75em] pt-[0.25em] pb-[0.375em] text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase">Anteriores</div>
  {#if historial.length === 0}
    <div class="px-[0.75em] py-[0.5em] text-[0.9375em] text-tinta-2" data-testid="asistente-sin-historial">Todavía no hay consultas.</div>
  {/if}
  {#each historial as c (c.id)}
    {@const elegidaFila = c.id === elegida}
    <button
      type="button"
      disabled={bloqueada}
      aria-current={elegidaFila ? 'true' : undefined}
      class="flex h-[3.75em] shrink-0 flex-col justify-center gap-[0.125em] rounded-[0.625em] px-[0.75em] text-left text-tinta disabled:opacity-60 {elegidaFila
        ? 'bg-seleccion shadow-[inset_4px_0_0_var(--color-foco)]'
        : 'hover:bg-suave'}"
      data-testid="asistente-fila"
      onclick={() => onElegir(c.id)}
    >
      <span class="max-w-full truncate text-[0.9375em] font-semibold">{c.primeraPregunta}</span>
      <span class="text-[0.8125em] tabular-nums text-tinta-2">{fechaHistorial(c.creadoEn, ahora)}</span>
    </button>
  {/each}
  {#if hayMas}
    <button
      type="button"
      disabled={cargandoMas}
      class="mt-[0.25em] h-[2.75em] shrink-0 rounded-[0.5em] border border-borde bg-white text-[0.875em] font-semibold text-tinta hover:bg-suave disabled:opacity-60"
      data-testid="asistente-mas"
      onclick={onMas}>Cargar más</button
    >
  {/if}
</aside>
