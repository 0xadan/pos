<script lang="ts">
  // Botón «?» junto al título (T-DIS-19, boceto «Menos texto»): el texto explicativo fijo no se muestra siempre,
  // sale en un globo debajo del encabezado al tocar el botón y se cierra con otro toque o con Esc. El globo se
  // posiciona contra el ancestro `relative` (la fila del título). Botón de 44 px táctil (RNF-10).
  interface Props {
    texto: string
    /** Para los `data-testid`: `ayuda-<id>` (botón) y `ayuda-texto-<id>` (globo). */
    id?: string
  }
  let { texto, id = 'gestion' }: Props = $props()
  const idGlobo = `ayuda-globo-${Math.random().toString(36).slice(2, 8)}`
  let abierta = $state(false)

  function alTeclear(ev: KeyboardEvent): void {
    if (!abierta || ev.key !== 'Escape') return
    // Con un diálogo encima, Esc es del diálogo: el globo no se la quita.
    if (document.querySelector('[role="dialog"], [aria-modal="true"]') !== null) return
    ev.preventDefault()
    ev.stopPropagation()
    abierta = false
  }
</script>

<svelte:window onkeydowncapture={alTeclear} />

<button
  type="button"
  class="inline-flex h-[2.75em] w-[2.75em] shrink-0 cursor-pointer items-center justify-center rounded-full border-0 bg-transparent p-0 text-[1em] font-bold text-info-fuerte"
  aria-label="Ayuda"
  aria-expanded={abierta}
  aria-controls={idGlobo}
  data-testid={`ayuda-${id}`}
  onclick={() => (abierta = !abierta)}
>
  <span class="inline-flex h-[2em] w-[2em] items-center justify-center rounded-full border border-info-borde bg-superficie text-[0.875em]" aria-hidden="true">?</span>
</button>
{#if abierta}
  <div
    id={idGlobo}
    role="note"
    class="absolute top-full left-0 z-20 mt-[0.25em] max-w-[44em] rounded-[0.75em] border border-borde bg-superficie px-[1em] py-[0.75em] text-[0.9375em] text-tinta shadow-[0_6px_18px_rgb(0_0_0/0.14)]"
    data-testid={`ayuda-texto-${id}`}
  >
    {texto}
  </div>
{/if}
