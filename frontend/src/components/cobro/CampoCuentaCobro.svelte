<script lang="ts">
  // Cuenta que cobra (T-DIS-05, tanda 5): chips como el lienzo (role="radio", «✓» en la elegida) con hasta
  // 4 cuentas; con más, un <select> con el mismo rótulo. El contenedor lleva data-campo="cuenta" (ahí va el
  // foco al elegir el medio): ← → cambian de chip. Su foco se ve como halo en el chip elegido (sin recuadro). Los chips no roban el foco (tabindex -1, RN-15).
  // Cada chip es un <button value=id>: onElegir lee ev.currentTarget.value igual que con el <select>.
  import type { CuentaCobro } from '../../lib/cobro'

  interface Props {
    id: string
    cuentas: CuentaCobro[]
    cuentaId: number | null
    elegida: CuentaCobro | null
    /** Rótulo del lienzo: «Cuenta que recibe», «Cuenta que cobra» o «Terminal». */
    titulo: string
    /** Tarjeta: debajo va la terminal; transferencia y QR, el alias. */
    conTerminal?: boolean
    /** Sin alias ni terminal debajo (la espera ya los dice). */
    sinDetalle?: boolean
    enviando: boolean
    /** Solo se muestra (la espera): no se puede cambiar. */
    bloqueado?: boolean
    onElegir: (ev: Event) => void
  }
  const { id, cuentas, cuentaId, elegida, titulo, conTerminal = false, sinDetalle = false, enviando, bloqueado = false, onElegir }: Props = $props()

  /** Hasta 4 cuentas entran como chips (decisión del plan, 12.1). */
  const MAX_CHIPS = 4
  const conChips = $derived(cuentas.length <= MAX_CHIPS)
  const deshabilitado = $derived(enviando || bloqueado)
  const idTitulo = $derived(`${id}-titulo`)

  /** ← → eligen el chip vecino (sin dar la vuelta), como un radiogroup. */
  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'ArrowLeft' && ev.key !== 'ArrowRight') return
    if (ev.altKey || ev.ctrlKey || ev.metaKey || deshabilitado) return
    ev.preventDefault()
    const chips = [...(ev.currentTarget as HTMLElement).querySelectorAll<HTMLButtonElement>('[role="radio"]')]
    const i = chips.findIndex((b) => b.getAttribute('aria-checked') === 'true')
    const j = i < 0 ? 0 : i + (ev.key === 'ArrowRight' ? 1 : -1)
    if (j >= 0 && j < chips.length && j !== i) chips[j].click()
  }
</script>

<div class="flex flex-col gap-[0.875em]">
  {#if conChips}
    <span id={idTitulo} class="text-[0.8125em] leading-[normal] font-bold uppercase tracking-[0.05em] text-tinta-2">{titulo}</span>
    <div
      {id}
      role="radiogroup"
      aria-labelledby={idTitulo}
      data-campo="cuenta"
      tabindex="-1"
      onkeydown={alTeclear}
      class="group sin-aro flex flex-wrap gap-[0.5em] outline-none"
    >
      {#each cuentas as c (c.id)}
        {@const marcada = c.id === cuentaId}
        <button
          type="button"
          role="radio"
          aria-checked={marcada}
          value={String(c.id)}
          data-cuenta-id={c.id}
          tabindex="-1"
          disabled={deshabilitado}
          onmousedown={(ev) => ev.preventDefault()}
          onclick={onElegir}
          class="flex h-[3.25em] items-center rounded-full px-[1.125em] text-[1em] font-semibold disabled:cursor-default {marcada
            ? 'border-2 border-foco bg-seleccion text-info-texto group-focus-visible:shadow-[0_0_0_4px_var(--color-foco-halo)]'
            : 'border border-borde bg-white text-tinta enabled:hover:bg-suave'}"
        >
          {marcada ? '✓ ' : ''}{c.nombre}
        </button>
      {/each}
    </div>
  {:else}
    <label class="text-[0.8125em] leading-[normal] font-bold uppercase tracking-[0.05em] text-tinta-2" for={id}>{titulo}</label>
    <select
      {id}
      value={cuentaId === null ? '' : String(cuentaId)}
      data-campo="cuenta"
      onchange={onElegir}
      disabled={deshabilitado}
      class="h-[3.25em] w-full rounded-[0.75em] border border-borde bg-white px-[1.125em] text-[1em] font-semibold text-tinta"
    >
      <option value="">Elegí una cuenta…</option>
      {#each cuentas as c (c.id)}
        <option value={String(c.id)}>{c.nombre}</option>
      {/each}
    </select>
  {/if}
  {#if !sinDetalle && !conTerminal && (elegida?.alias || elegida?.cvu)}
    <p class="-mt-[0.25em] text-[0.875em] text-tinta-2">
      {#if elegida.alias}Alias <span class="font-semibold text-tinta">{elegida.alias}</span>{/if}
      {#if elegida.alias && elegida.cvu} · {/if}
      {#if elegida.cvu}CVU <span class="font-semibold text-tinta">{elegida.cvu}</span>{/if}
    </p>
  {/if}
  {#if !sinDetalle && conTerminal && elegida?.terminalId}
    <p class="-mt-[0.25em] text-[0.875em] text-tinta-2">Terminal Point <span class="font-semibold text-tinta">{elegida.terminalId}</span></p>
  {/if}
</div>
