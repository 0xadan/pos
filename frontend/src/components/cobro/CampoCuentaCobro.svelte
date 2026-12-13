<script lang="ts">
  // «Cuenta de cobro»: sigue siendo un <select> (data-campo="cuenta") de 52 px; debajo, alias y CVU o la terminal.
  // T-DIS-03, tanda 3: solo presentación.
  import type { CuentaCobro } from '../../lib/cobro'

  interface Props {
    id: string
    cuentas: CuentaCobro[]
    cuentaId: number | null
    elegida: CuentaCobro | null
    /** Tarjeta: la etiqueta lleva la terminal; transferencia y QR, el alias. */
    conTerminal?: boolean
    enviando: boolean
    onElegir: (ev: Event) => void
  }
  const { id, cuentas, cuentaId, elegida, conTerminal = false, enviando, onElegir }: Props = $props()
</script>

<div>
  <label class="block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2" for={id}>Cuenta de cobro</label>
  <select
    {id}
    value={cuentaId === null ? '' : String(cuentaId)}
    data-campo="cuenta"
    onchange={onElegir}
    disabled={enviando}
    class="mt-[0.375em] h-[3.25em] w-full rounded-[0.625em] border border-borde-fuerte bg-white px-[0.875em] text-[1.0625em] font-semibold text-tinta"
  >
    <option value="">Elegí una cuenta…</option>
    {#each cuentas as c (c.id)}
      <option value={String(c.id)}>{c.nombre}{conTerminal ? (c.terminalId ? ` (${c.terminalId})` : '') : c.alias ? ` (${c.alias})` : ''}</option>
    {/each}
  </select>
  {#if !conTerminal && (elegida?.alias || elegida?.cvu)}
    <p class="mt-[0.5em] text-[0.9375em] text-tinta-2">
      {#if elegida.alias}Alias: <span class="font-semibold text-tinta">{elegida.alias}</span>{/if}
      {#if elegida.alias && elegida.cvu} · {/if}
      {#if elegida.cvu}CVU: <span class="font-semibold text-tinta">{elegida.cvu}</span>{/if}
    </p>
  {/if}
  {#if conTerminal && elegida?.terminalId}
    <p class="mt-[0.5em] text-[0.9375em] text-tinta-2">Terminal Point: <span class="font-semibold text-tinta">{elegida.terminalId}</span></p>
  {/if}
</div>
