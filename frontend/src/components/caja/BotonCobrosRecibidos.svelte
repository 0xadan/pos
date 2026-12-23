<script lang="ts">
  // Botón «Cobros recibidos · N nuevo» de la fila «Avisos» (lienzo 00f4, CajaVacia; los pagos que no pasaron por la
  // caja, RF-80). En reposo es blanco con la píldora verde «N nuevo(s)»; mientras hay cobros resaltados (RESALTE_MS, D11)
  // se ilumina (borde foco, fondo info) y no hay aviso flotante arriba (ADR 0076.4). El sonido de RF-80 lo da el store.
  // Sin foco propio (RN-15): el lector sigue escribiendo en Código. Solo presentación.
  import { estadoBotonCobros, textoCobrosNuevos } from '../../lib/cobrosRecibidos'

  let {
    pendientes,
    resaltados,
    deshabilitado = false,
    onAbrir,
  }: {
    pendientes: number
    resaltados: number
    deshabilitado?: boolean
    onAbrir: () => void
  } = $props()

  const iluminado = $derived(estadoBotonCobros(pendientes, resaltados) === 'iluminado')
  const cantidad = $derived(Math.max(pendientes, resaltados))
</script>

<button
  type="button"
  tabindex="-1"
  class="inline-flex min-h-[44px] items-center gap-[0.5em] rounded-[10px] px-[1em] text-[0.9375em] font-semibold whitespace-nowrap disabled:opacity-50 {cantidad > 0
    ? 'pr-[0.6em]'
    : ''} {iluminado
    ? 'border-2 border-foco bg-info-fondo text-info-fuerte'
    : 'border border-borde bg-superficie text-tinta hover:bg-superficie-2'}"
  data-testid="boton-cobros-recibidos"
  data-iluminado={iluminado ? 'true' : undefined}
  disabled={deshabilitado}
  onmousedown={(ev) => ev.preventDefault()}
  onclick={onAbrir}
>
  <span>Cobros recibidos</span>
  {#if cantidad > 0}
    <span
      class="rounded-full px-[0.6em] py-[0.15em] text-[0.85em] leading-[normal] font-bold tabular-nums {iluminado ? 'bg-foco text-white' : 'bg-marca text-white'}"
      data-testid="contador-cobros-recibidos">{textoCobrosNuevos(cantidad)}</span
    >
  {/if}
</button>
