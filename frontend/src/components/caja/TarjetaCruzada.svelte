<script lang="ts">
  // Tarjeta de venta cruzada (RF-84; lienzo CajaCruzada): el texto lo arma el backend. No suena y ningún
  // control toma el foco (RN-15): el lector sigue yendo al ticket.
  let {
    texto,
    bloqueada = false,
    onAgregar,
    onCerrar,
  }: {
    texto: string
    /** Mientras se agrega, no admite otro toque (AD-2). */
    bloqueada?: boolean
    onAgregar: () => void
    onCerrar: () => void
  } = $props()
  const sinFoco = (ev: Event): void => ev.preventDefault()
</script>

<div
  class="flex flex-none items-center gap-[0.5em] rounded-[12px] border border-info-borde bg-info-fondo py-[0.6em] pr-[0.25em] pl-[0.75em] text-info-texto"
  role="status"
  aria-label="Oferta"
  data-testid="tarjeta-cruzada"
>
  <span class="min-w-0 flex-1 text-[0.9375em] leading-[1.25] font-bold tabular-nums" data-testid="cruzada-texto">{texto}</span>
  <button
    type="button"
    tabindex="-1"
    data-testid="cruzada-agregar"
    disabled={bloqueada}
    class="h-[3.5em] min-h-[56px] flex-none rounded-[10px] border border-current bg-superficie px-[1em] text-[0.875em] font-bold hover:brightness-95 disabled:opacity-60"
    onmousedown={sinFoco}
    onclick={onAgregar}>Agregar</button
  >
  <button
    type="button"
    tabindex="-1"
    data-testid="cruzada-cerrar"
    aria-label="Cerrar la oferta"
    class="size-[2.75em] min-h-[56px] min-w-[56px] flex-none rounded-[8px] border-0 bg-transparent text-[1.1em] hover:bg-superficie/50"
    onmousedown={sinFoco}
    onclick={onCerrar}>✕</button
  >
</div>
