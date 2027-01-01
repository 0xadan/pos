<script lang="ts">
  // «Ventas y compras» de la ficha (P-Productos, P-Vista-del-cajero): vendido en el mes, última compra y la oferta vigente,
  // sin costos, para los dos roles (RN-24). Es información: si algo falla, el renglón dice «—».
  import Boton from '../base/Boton.svelte'
  import { formatearPantalla } from '../../lib/dinero'
  import { crearClienteFichaProducto, type VentasYOferta } from '../../lib/fichaProductoApi'
  import { diaMes, textoCantidadVendida } from '../../lib/fichaProductoVista'
  import { api } from '../../stores/sesion.svelte'
  import { fechaEnAR } from '../../lib/fechaAR'

  interface Props {
    productoId: number
    pesable: boolean
    /** Cambia después de guardar para releer. */
    version?: number
    /** El Cajero no entra a Ofertas: «Ver la oferta» queda apagado. */
    cajero?: boolean
  }
  let { productoId, pesable, version = 0, cajero = false }: Props = $props()

  let resumen = $state<VentasYOferta | null>(null)
  const oferta = $derived(resumen?.oferta ?? null)

  $effect(() => {
    void version
    const pid = productoId
    let vigente = true
    resumen = null
    crearClienteFichaProducto(api)
      .ventasYOferta(pid)
      .then((r) => {
        if (vigente) resumen = r
      })
      .catch(() => {})
    return () => {
      vigente = false
    }
  })

  /** `hasta` llega en UTC: el día es el de Buenos Aires. */
  function dia(iso: string): string {
    const f = new Date(iso)
    return diaMes(Number.isNaN(f.getTime()) || iso.length === 10 ? iso : fechaEnAR(f))
  }

  const filas = $derived([
    { rotulo: 'Vendido este mes', valor: resumen === null ? '—' : textoCantidadVendida(resumen.vendidoMesMilesimas, pesable) },
    { rotulo: 'Última compra', valor: resumen === null || resumen.ultimaCompra === null ? '—' : diaMes(resumen.ultimaCompra) },
    ...(oferta === null ? [] : [{ rotulo: 'Oferta vigente', valor: `${oferta.escalones ? oferta.escalones.map((e) => `${e.cantidadDesde} o más: ${formatearPantalla(e.precioCentavos)} c/u`).join(' · ') : oferta.precioCentavos === null ? oferta.titulo : formatearPantalla(oferta.precioCentavos)} hasta el ${dia(oferta.hasta)}` }]),
  ])
</script>

<section class="flex min-w-0 flex-col gap-2.5 text-texto" aria-label="Ventas y compras" data-testid="ventas-producto">
  <div class="flex min-h-6 items-end border-b border-linea pb-1"><h3 class="m-0 text-detalle font-bold text-azul">Ventas y compras</h3></div>
  <dl class="m-0 rounded-control border border-linea text-control">
    {#each filas as f (f.rotulo)}
      <div class="flex flex-wrap justify-between gap-x-2 border-b border-linea-renglon px-2.5 py-1.5 last:border-b-0"><dt class="whitespace-nowrap">{f.rotulo}</dt><dd class="m-0 ml-auto font-bold">{f.valor}</dd></div>
    {/each}
  </dl>
  {#if oferta !== null}<Boton class="self-start" href={cajero ? undefined : `#/ofertas/${oferta.id}`} disabled={cajero}>Ver la oferta</Boton>{/if}
</section>
