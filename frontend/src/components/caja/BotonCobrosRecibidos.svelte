<script lang="ts">
  // Pie de la columna de productos (T-DIS-07, estilo Almacén; lienzo Main/CajaVacia): «Pagos que no pasaron por la
  // caja». En reposo es blanco con la píldora «N nuevos»; mientras hay cobros resaltados (RESALTE_MS, D11) se
  // ilumina (borde foco, fondo info) y no hay aviso flotante arriba (ADR 0076.4). El sonido de RF-80 lo da el store.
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
  class="flex h-[3em] min-h-[44px] w-full shrink-0 items-center justify-between gap-[0.75em] rounded-[10px] px-[0.9em] text-[0.9375em] font-semibold disabled:opacity-50 {iluminado
    ? 'border-2 border-foco bg-info-fondo text-info-fuerte'
    : 'border border-borde bg-superficie text-tinta hover:bg-superficie-2'}"
  data-testid="boton-cobros-recibidos"
  data-iluminado={iluminado ? 'true' : undefined}
  disabled={deshabilitado}
  onmousedown={(ev) => ev.preventDefault()}
  onclick={onAbrir}
>
  <span>Pagos que no pasaron por la caja</span>
  {#if cantidad > 0}
    <span
      class="rounded-full px-[0.55em] py-[0.1em] text-[0.85em] leading-[normal] tabular-nums {iluminado ? 'bg-foco text-white' : 'bg-info-fondo text-info-texto'}"
      data-testid="contador-cobros-recibidos">{textoCobrosNuevos(cantidad)}</span
    >
  {/if}
</button>
