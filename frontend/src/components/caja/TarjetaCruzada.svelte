<script lang="ts">
  // Tarjeta de venta cruzada (RF-84; lienzo CajaTicket 00f4, «esOferta»): va dentro del ticket, debajo de la
  // última línea, con borde punteado verde y la etiqueta. El texto lo arma el backend. No suena y ningún
  // control toma el foco (RN-15): el lector sigue yendo al ticket.
  let {
    texto,
    motivo = null,
    bloqueada = false,
    onAgregar,
    onCerrar,
  }: {
    texto: string
    /** Segundo renglón: por qué sale la oferta (PENDIENTE-BACKEND: hoy no llega). */
    motivo?: string | null
    /** Mientras se agrega, no admite otro toque (AD-2). */
    bloqueada?: boolean
    onAgregar: () => void
    onCerrar: () => void
  } = $props()
  const sinFoco = (ev: Event): void => ev.preventDefault()
</script>

<div
  class="mx-[0.75em] my-[0.5em] flex flex-none items-center gap-[0.65em] rounded-[12px] border-[1.5px] border-dashed border-oferta-borde bg-oferta-fondo py-[0.6em] pr-[0.5em] pl-[0.8em] text-exito-texto"
  role="status"
  aria-label="Oferta"
  data-testid="tarjeta-cruzada"
>
  <svg class="flex-none" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 12V4h8l10 10-8 8z"></path><circle cx="7.5" cy="8.5" r="1.4"></circle></svg>
  <span class="flex min-w-0 flex-1 flex-col leading-[1.25]">
    <span class="font-bold tabular-nums" data-testid="cruzada-texto">{texto}</span>
    {#if motivo}<span class="text-[0.8125em] text-oferta-texto-2" data-testid="cruzada-motivo">{motivo}</span>{/if}
  </span>
  <button
    type="button"
    tabindex="-1"
    data-testid="cruzada-agregar"
    disabled={bloqueada}
    class="h-[3em] min-h-[48px] flex-none rounded-[10px] border-0 bg-marca px-[1em] text-[0.875em] font-bold text-white hover:brightness-110 disabled:opacity-60"
    onmousedown={sinFoco}
    onclick={onAgregar}>Agregar</button
  >
  <button
    type="button"
    tabindex="-1"
    data-testid="cruzada-cerrar"
    aria-label="No, gracias"
    title="No, gracias"
    class="size-[3em] min-h-[48px] min-w-[48px] flex-none rounded-[10px] border-0 bg-transparent text-[1.05em] hover:bg-superficie/50"
    onmousedown={sinFoco}
    onclick={onCerrar}>✕</button
  >
</div>
