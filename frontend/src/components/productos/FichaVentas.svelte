<script lang="ts">
  // «Ventas y compras» de la ficha (P-Productos): vendido en el mes, última compra y la oferta vigente. Solo el Dueño (el
  // backend le veda las dos consultas al Cajero). Es información: si algo falla, el renglón dice «—».
  import Boton from '../base/Boton.svelte'
  import { formatearPantalla } from '../../lib/dinero'
  import { crearClienteFichaProducto, type ResumenVentas } from '../../lib/fichaProductoApi'
  import { diaMes, textoCantidadVendida } from '../../lib/fichaProductoVista'
  import { crearClienteOfertasApi, type Oferta } from '../../lib/ofertasApi'
  import { api } from '../../stores/sesion.svelte'

  interface Props {
    productoId: number
    pesable: boolean
    /** Cambia después de guardar para releer. */
    version?: number
    /** El Cajero no recibe estos datos (el backend los veda): se dibujan con «—». */
    sinDatos?: boolean
  }
  let { productoId, pesable, version = 0, sinDatos = false }: Props = $props()

  let resumen = $state<ResumenVentas | null>(null)
  let oferta = $state<Oferta | null>(null)

  $effect(() => {
    void version
    const pid = productoId
    let vigente = true
    resumen = null
    oferta = null
    if (sinDatos) return
    crearClienteFichaProducto(api)
      .resumenVentas(pid)
      .then((r) => {
        if (vigente) resumen = r
      })
      .catch(() => {})
    crearClienteOfertasApi(api)
      .listar('ACTIVA')
      .then((l) => {
        if (vigente) oferta = l.find((o) => o.vigente && o.items.some((i) => i.productoId === pid)) ?? null
      })
      .catch(() => {})
    return () => {
      vigente = false
    }
  })

  const filas = $derived([
    { rotulo: 'Vendido este mes', valor: resumen === null ? '—' : textoCantidadVendida(resumen.vendidoMesMilesimas, pesable) },
    { rotulo: 'Última compra', valor: resumen === null || resumen.ultimaCompra === null ? '—' : diaMes(resumen.ultimaCompra) },
    ...(oferta === null
      ? sinDatos
        ? [{ rotulo: 'Oferta vigente', valor: '—' }]
        : []
      : [{ rotulo: 'Oferta vigente', valor: `${oferta.precioCentavos === null ? oferta.titulo : formatearPantalla(oferta.precioCentavos)} hasta el ${diaMes(oferta.vigenciaHasta)}` }]),
  ])
</script>

<section class="flex min-w-0 flex-col gap-2.5 text-texto" aria-label="Ventas y compras" data-testid="ventas-producto">
  <div class="flex min-h-6 items-end border-b border-linea pb-1"><h3 class="m-0 text-detalle font-bold text-azul">Ventas y compras</h3></div>
  <dl class="m-0 rounded-control border border-linea text-control">
    {#each filas as f (f.rotulo)}
      <div class="flex flex-wrap justify-between gap-x-2 border-b border-linea-renglon px-2.5 py-1.5 last:border-b-0"><dt class="whitespace-nowrap">{f.rotulo}</dt><dd class="m-0 ml-auto font-bold">{f.valor}</dd></div>
    {/each}
  </dl>
  {#if oferta !== null}<Boton class="self-start" href="#/ofertas/{oferta.id}">Ver la oferta</Boton>{:else if sinDatos}<Boton class="self-start" disabled>Ver la oferta</Boton>{/if}
</section>
