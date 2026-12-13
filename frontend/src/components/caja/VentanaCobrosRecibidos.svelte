<script lang="ts">
  // Ventana de cobros recibidos sin venta (T-DIS-02, decisión 5; RF-80, RF-81, RN-23, CP-51). Se abre con
  // el botón de la caja; muestra la lista y, por cobro, «Facturar» y «No es venta». Es un modal más de la
  // caja (lib/modalesCaja, bandera `cobrosRecibidos`): Esc la cierra, el lector se ignora (RN-15).
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import {
    accionesCobro,
    crearClienteCobrosFacturacion,
    leerTopeConsumidorFinal,
    type CobroConFactura,
  } from '../../lib/cobrosFacturacion'
  import type { CobroRecibido, EstadoCuentaCobros } from '../../lib/cobrosRecibidos'
  import { api } from '../../stores/sesion.svelte'
  import PanelCobrosRecibidos from '../PanelCobrosRecibidos.svelte'

  let {
    cobros,
    cuentas,
    resaltados,
    cargando,
    actualizando,
    error,
    onActualizar,
    onRecargar,
    onCerrar,
  }: {
    cobros: CobroRecibido[]
    cuentas: EstadoCuentaCobros[]
    resaltados: readonly number[]
    cargando: boolean
    actualizando: boolean
    error: string | null
    onActualizar: () => void
    /** Releer la lista tras facturar o marcar «No es venta». */
    onRecargar: () => Promise<void>
    onCerrar: () => void
  } = $props()

  const facturacion = crearClienteCobrosFacturacion(api)
  let topeCentavos = $state<number | null>(null)
  let ocupado = $state(false)
  let errorAccion = $state('')
  let cuerpo: HTMLDivElement | undefined = $state()

  onMount(() => {
    void leerTopeConsumidorFinal(api).then((t) => (topeCentavos = t))
    // El foco queda en la ventana: lo que se teclea no llega al campo Código.
    cuerpo?.focus()
  })

  function comoFactura(c: CobroRecibido): CobroConFactura {
    return {
      id: c.id,
      estado: c.estado,
      pagoId: c.pagoId,
      comprobante: c.comprobante ?? null,
      motivoARevisar: c.motivoARevisar ?? null,
      montoCentavos: c.montoCentavos,
    }
  }

  function accionesDe(c: CobroRecibido) {
    const rubroId = cuentas.find((x) => x.cuentaCobroId === c.cuentaCobroId)?.rubroId ?? null
    return accionesCobro(comoFactura(c), { rubroId }, topeCentavos)
  }

  async function ejecutar(accion: () => Promise<void>): Promise<void> {
    if (ocupado) return
    ocupado = true
    errorAccion = ''
    try {
      await accion()
      await onRecargar()
    } catch (e) {
      errorAccion = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    } finally {
      ocupado = false
    }
  }
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div
  class="fixed inset-0 z-20 flex items-center justify-center bg-[rgba(27,29,31,0.45)] p-[1em]"
  onclick={(ev) => {
    if (ev.target === ev.currentTarget) onCerrar()
  }}
>
  <div
    class="flex max-h-[90vh] w-full max-w-[40em] flex-col rounded-[16px] bg-superficie p-[1.25em] shadow-[0_1px_2px_rgba(27,29,31,0.12),0_12px_32px_rgba(27,29,31,0.25)]"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-ventana-cobros"
    data-testid="ventana-cobros-recibidos"
  >
    <div class="flex shrink-0 items-center justify-between gap-[1em]">
      <h2 id="titulo-ventana-cobros" class="text-[1.375em] font-bold text-tinta">Cobros recibidos</h2>
      <button
        type="button"
        tabindex="-1"
        class="min-h-[2.75em] rounded-[8px] border border-borde bg-superficie px-[1em] font-semibold text-tinta hover:bg-superficie-2"
        onmousedown={(ev) => ev.preventDefault()}
        onclick={onCerrar}
      >
        Cerrar <kbd>Esc</kbd>
      </button>
    </div>
    <div class="mt-[0.75em] min-h-0 flex-1 overflow-y-auto outline-none" tabindex="-1" bind:this={cuerpo}>
      <PanelCobrosRecibidos
        {cobros}
        {cuentas}
        {resaltados}
        {cargando}
        {actualizando}
        {error}
        limite={50}
        {accionesDe}
        {ocupado}
        {errorAccion}
        onFacturar={(id) => void ejecutar(() => facturacion.facturar(id))}
        onNoEsVenta={(id) => void ejecutar(() => facturacion.noEsVenta(id))}
        {onActualizar}
      />
    </div>
  </div>
</div>
