<script lang="ts">
  // Pie del Asistente (dibujos AsistenteVacio, Escribiendo, Respondiendo, Cupo): el campo «Consulta» (una línea,
  // 1000 letras) y «Enviar», apagado con el campo vacío. Mientras responde, el campo se apaga y «Enviar» pasa a
  // «Cancelar». Enter en el campo envía (lo reparte la caja con confirmar() o el propio campo).
  import { tick } from 'svelte'
  import { MAX_LETRAS_CONSULTA } from '../../lib/asistente'

  interface Props {
    texto: string
    respondiendo: boolean
    /** Campo y botón apagados (cupo agotado, no se puede usar). */
    apagado: boolean
    bordeRojo: boolean
    onTexto: (t: string) => void
    onEnviar: () => void
    onCancelar: () => void
    campo?: HTMLInputElement
  }
  let { texto, respondiendo, apagado, bordeRojo, onTexto, onEnviar, onCancelar, campo = $bindable() }: Props = $props()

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

<footer class="flex h-[calc(5.5em+1px)] shrink-0 items-center gap-[0.75em] border-t border-superficie-2 bg-suave px-[1.5em]">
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
      onclick={onCancelar}>Cancelar</button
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
</footer>
