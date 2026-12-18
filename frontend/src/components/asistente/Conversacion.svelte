<script lang="ts">
  // Área de conversación del Asistente (dibujos AsistenteVacio, Respondiendo, Respuesta): vacío con los 4 ejemplos,
  // la pregunta a la derecha, la respuesta en tarjeta (texto plano, nunca HTML), los datos usados y los avisos.
  // Baja sola al final cuando llega algo nuevo.
  import { tick } from 'svelte'
  import { EJEMPLOS } from '../../lib/asistente'
  import type { MensajeVista } from '../../lib/asistenteVista'
  import DatosUsados from './DatosUsados.svelte'

  interface Props {
    mensajes: MensajeVista[]
    pendiente: string | null
    cargando: boolean
    /** Sin consulta elegida ni escrita: se muestran los ejemplos. */
    vacio: boolean
    ejemplosActivos: boolean
    onEjemplo: (t: string) => void
  }
  let { mensajes, pendiente, cargando, vacio, ejemplosActivos, onEjemplo }: Props = $props()

  let area: HTMLDivElement | undefined = $state()
  $effect(() => {
    void mensajes.length
    void pendiente
    void tick().then(() => {
      if (area) area.scrollTop = area.scrollHeight
    })
  })
</script>

<div bind:this={area} aria-label="Conversación" class="flex min-h-0 flex-1 flex-col gap-[0.875em] overflow-y-auto px-[1.5em] py-[1.25em]" data-testid="asistente-conversacion">
  {#if cargando}
    <div class="m-auto text-tinta-2" role="status">Cargando…</div>
  {:else if vacio && mensajes.length === 0 && pendiente === null}
    <div class="m-auto flex w-full max-w-[45em] flex-col gap-[1em]" data-testid="asistente-vacio">
      <div class="flex items-center justify-center gap-[0.5em] text-tinta-suave">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 12a8 8 0 0 1-11.6 7.1L4 20l1-4.6A8 8 0 1 1 21 12Z" /></svg>
        <span>Escribí tu consulta o tocá un ejemplo</span>
      </div>
      <div class="grid grid-cols-2 gap-[0.75em]">
        {#each EJEMPLOS as ej (ej)}
          <button
            type="button"
            disabled={!ejemplosActivos}
            class="min-h-[3.5em] rounded-[0.75em] border border-borde bg-white px-[1em] py-[0.5em] text-left text-[0.9375em] font-semibold text-tinta hover:bg-suave disabled:opacity-60"
            data-testid="asistente-ejemplo"
            onclick={() => onEjemplo(ej)}>{ej}</button
          >
        {/each}
      </div>
    </div>
  {:else}
    {#each mensajes as m (m.clave)}
      {#if m.rol === 'DUENO'}
        <div class="max-w-[40em] shrink-0 self-end rounded-[0.75em] bg-fondo px-[1em] py-[0.75em] font-semibold whitespace-pre-line" data-testid="asistente-pregunta">{m.texto}</div>
      {:else if m.rol === 'ASISTENTE'}
        <div class="max-w-[47.5em] shrink-0 self-start rounded-[0.75em] border border-borde border-l-[0.25em] border-l-marca bg-white px-[1.125em] py-[0.875em] leading-normal whitespace-pre-line tabular-nums" data-testid="asistente-respuesta">{m.texto}</div>
        <DatosUsados pasos={m.pasos} />
      {:else}
        <DatosUsados pasos={m.pasos} abierto={m.estado === 'CORTADO_PASOS'} />
      {/if}
    {/each}
    {#if pendiente !== null}
      <div class="max-w-[40em] shrink-0 self-end rounded-[0.75em] bg-fondo px-[1em] py-[0.75em] font-semibold whitespace-pre-line" data-testid="asistente-pregunta">{pendiente}</div>
      <div class="shrink-0 self-start rounded-[0.75em] border border-borde bg-white px-[1.125em] py-[0.875em] text-tinta-suave" role="status" data-testid="asistente-respondiendo">… El asistente está respondiendo…</div>
    {/if}
  {/if}
</div>
