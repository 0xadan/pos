<script lang="ts">
  // Pie del Asistente (dibujos AsistenteVacio, Escribiendo, Respondiendo, Cupo): el campo «Consulta» (una línea,
  // 1000 letras) y «Enviar», apagado con el campo vacío. Mientras responde, el campo se apaga y «Enviar» pasa a
  // «Cancelar». Enter en el campo envía (lo reparte la caja con confirmar() o el propio campo).
  import { tick } from 'svelte'
  import { MAX_LETRAS_CONSULTA } from '../../lib/asistente'
  import type { AdjuntoVista } from '../../lib/asistenteVista'
  import TiraAdjunto from './TiraAdjunto.svelte'

  interface Props {
    texto: string
    respondiendo: boolean
    /** Campo y botón apagados (cupo agotado, no se puede usar). */
    apagado: boolean
    bordeRojo: boolean
    onTexto: (t: string) => void
    onEnviar: () => void
    onCancelar: () => void
    /** Se pidió cancelar y todavía no terminó: el botón dice «Cancelando…» y no se toca. */
    cancelando?: boolean
    campo?: HTMLInputElement
    /** La boleta elegida (RF-83); la tira se ve solo mientras no se está respondiendo. */
    adjunto?: AdjuntoVista | null
    proveedores?: Array<{ id: number; nombre: string }>
    onAdjuntar?: (f: File) => void
    onQuitar?: () => void
    onProveedor?: (id: number | null) => void
  }
  let { texto, respondiendo, apagado, bordeRojo, onTexto, onEnviar, onCancelar, cancelando = false, campo = $bindable(), adjunto = null, proveedores = [], onAdjuntar, onQuitar, onProveedor }: Props = $props()

  let archivo: HTMLInputElement | undefined = $state()
  const conTira = $derived(adjunto !== null && !respondiendo)
  const sinAdjuntar = $derived(respondiendo || apagado)

  function alElegir(ev: Event & { currentTarget: HTMLInputElement }): void {
    const f = ev.currentTarget.files?.[0]
    ev.currentTarget.value = '' // elegir la misma foto otra vez tiene que volver a disparar el cambio
    if (f) onAdjuntar?.(f)
  }

  const sinTexto = $derived(texto.trim() === '')

  // Al apagarse el campo el navegador le saca el foco: cuando vuelve a quedar libre (respuesta, fallo o cancelación)
  // se lo devolvemos para que Enter siga escribiendo y enviando.
  let estabaApagado = false
  $effect(() => {
    const apagadoAhora = respondiendo || apagado
    if (estabaApagado && !apagadoAhora) void tick().then(() => campo?.focus())
    estabaApagado = apagadoAhora
  })
</script>

<footer class="flex shrink-0 flex-col justify-center gap-[0.75em] border-t border-superficie-2 bg-suave px-[1.5em] {conTira ? 'py-[1em]' : 'h-[calc(5.5em+1px)]'}">
  {#if conTira && adjunto}
    <TiraAdjunto {adjunto} {proveedores} onProveedor={(id) => onProveedor?.(id)} onQuitar={() => onQuitar?.()} />
  {/if}
  <div class="flex items-center gap-[0.75em]">
  <input
    bind:this={archivo}
    type="file"
    accept="image/jpeg,image/png"
    class="hidden"
    tabindex="-1"
    aria-hidden="true"
    data-testid="asistente-archivo"
    onchange={alElegir}
  />
  <button
    type="button"
    disabled={sinAdjuntar}
    class="flex h-[3.5em] shrink-0 items-center justify-center gap-[0.5em] rounded-[0.625em] border px-[1.25em] font-semibold {sinAdjuntar
      ? 'border-superficie-2 bg-superficie-2 text-tinta-3'
      : 'border-borde bg-white text-tinta hover:bg-suave'}"
    data-testid="asistente-adjuntar"
    onclick={() => archivo?.click()}
  >
    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m21.4 11.1-9.2 9.2a6 6 0 0 1-8.5-8.5l9.2-9.2a4 4 0 0 1 5.7 5.7l-9.2 9.2a2 2 0 0 1-2.8-2.8l8.5-8.5" /></svg>
    {conTira ? 'Cambiar foto' : 'Adjuntar boleta'}
  </button>
  <input
    bind:this={campo}
    type="text"
    aria-label="Consulta"
    placeholder="Escribí tu consulta"
    maxlength={MAX_LETRAS_CONSULTA}
    autocomplete="off"
    disabled={respondiendo || apagado}
    value={texto}
    data-testid="asistente-campo"
    class="h-[3.5em] min-w-0 flex-1 rounded-[0.625em] border bg-white px-[0.875em] text-[1.0625em] text-tinta outline-none disabled:border-superficie-2 disabled:bg-superficie-2 {bordeRojo
      ? 'border-2 border-error'
      : 'border-borde-fuerte'}"
    oninput={(ev) => onTexto(ev.currentTarget.value)}
  />
  {#if respondiendo}
    <button
      type="button"
      class="h-[3.5em] shrink-0 rounded-[0.625em] border border-borde bg-white px-[1.5em] text-[1.0625em] font-semibold text-tinta hover:bg-suave"
      data-testid="asistente-cancelar"
      disabled={cancelando}
      aria-live="polite"
      onclick={onCancelar}>{cancelando ? 'Cancelando…' : 'Cancelar'}</button
    >
  {:else}
    <button
      type="button"
      disabled={apagado || sinTexto}
      class="h-[3.75em] shrink-0 rounded-[0.75em] bg-marca px-[1.75em] text-[1.25em] font-bold text-white hover:bg-marca-oscuro disabled:bg-superficie-2 disabled:text-tinta-3 disabled:hover:bg-superficie-2"
      data-testid="asistente-enviar"
      onclick={onEnviar}>Enviar</button
    >
  {/if}
  </div>
</footer>
