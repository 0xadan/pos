<script lang="ts">
  // Pie de la columna de rápidos (C-Venta): «Cobros recibidos · N nuevos» (los pagos que no pasaron por la caja,
  // RF-80). Mientras hay cobros resaltados (RESALTE_MS, D11) se ilumina (borde y fondo azul) y no hay aviso flotante arriba (ADR 0076.4). El sonido de RF-80 lo da el store.
  // Sin foco propio (RN-15): el lector sigue escribiendo en Código. Solo presentación.
  import { estadoBotonCobros, textoCobrosNuevos } from '../../lib/cobrosRecibidos'
  import Icono from '../base/Icono.svelte'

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
  class="flex min-h-11 w-full shrink-0 cursor-pointer items-center gap-2 border-0 border-t border-linea px-3 text-control font-semibold disabled:opacity-45 {iluminado
    ? 'bg-azul-claro text-azul shadow-[inset_0_0_0_2px_var(--color-azul)]'
    : 'bg-superficie text-tinta hover:bg-azul-muy-claro'}"
  data-testid="boton-cobros-recibidos"
  data-iluminado={iluminado ? 'true' : undefined}
  disabled={deshabilitado}
  onmousedown={(ev) => ev.preventDefault()}
  onclick={onAbrir}
>
  <Icono nombre="transferencia" tamano={16} />
  <span class="flex-1 text-left">Cobros recibidos</span>
  {#if cantidad > 0}
    <span class="sobre-azul rounded-full bg-azul px-2.5 py-px text-detalle font-bold text-white tabular-nums" data-testid="contador-cobros-recibidos">{textoCobrosNuevos(cantidad)}</span>
  {/if}
</button>
