<script lang="ts">
  // Botón «Cobrar →» propio, debajo de las acciones del ticket (T-DIS-07, tanda 2, estilo Almacén). Hace lo
  // mismo que la tecla: abre el cobro. Solo presentación: no toma el foco (RN-15).
  import { formatearPantalla } from '../../lib/dinero'
  import { puedeAbrirCobro, type VentaTicket } from '../../lib/ticket'

  let {
    venta,
    enviando,
    teclaCobrar,
    onCobrar,
  }: {
    venta: VentaTicket | null
    enviando: boolean
    teclaCobrar: string
    onCobrar: () => void
  } = $props()
</script>

<button
  type="button"
  data-testid="boton-cobrar"
  aria-label="Cobrar {formatearPantalla(venta?.totalFinalCentavos ?? 0)}"
  tabindex="-1"
  class="mt-[0.65em] flex h-[4.5em] min-h-[72px] w-full shrink-0 items-center justify-center gap-[1em] rounded-[16px] bg-cobrar px-[1.25em] text-white hover:bg-cobrar-oscuro disabled:cursor-not-allowed disabled:bg-superficie-2 disabled:text-tinta-3"
  disabled={!puedeAbrirCobro(venta) || enviando}
  onmousedown={(ev) => ev.preventDefault()}
  onclick={onCobrar}
>
  <span class="text-[1.85em] font-extrabold">Cobrar</span>
  <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14M13 6l6 6-6 6"></path></svg>
  <kbd class="bg-cobrar-oscuro! text-white! border-cobrar-oscuro!">{teclaCobrar}</kbd>
</button>
