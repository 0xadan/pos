<script lang="ts">
  // Compras cargadas (RF-65; lienzo Q-Compras). Tres tarjetas (comprado en el mes, lo que se debe y lo que falta reponer),
  // un buscador de proveedor o factura, el período (con «Otro rango») y el proveedor, y la tabla. La fila abre el detalle
  // (#/compras/<id>). Las anuladas se ven pero no suman.
  import { onMount } from 'svelte'
  import type { ClienteAgenda, PagoPendiente } from '../../lib/agendaApi'
  import { resumenPorPagar } from '../../lib/agendaVista'
  import type { ClienteReposicion } from '../../lib/reposicionApi'
  import type { ClienteCompras, Compra } from '../../lib/comprasApi'
  import { errorOtroRango, fechaDiaMes, filtrarCompras, textoPagoCompra, PERIODOS_COMPRAS, rangoPeriodoCompras, resumenCompras, textoCompras, type PeriodoCompras } from '../../lib/comprasVista'
  import { formatearPantalla } from '../../lib/dinero'
  import { hrefGestion } from '../../lib/gestion'
  import type { FichaProveedor } from '../../lib/proveedores'
  import { irA } from '../../stores/ruta.svelte'
  import Cargando from '../base/Cargando.svelte'
  import ErrorCarga from '../base/ErrorCarga.svelte'
  import CampoFecha from '../base/CampoFecha.svelte'
  import Boton from '../base/Boton.svelte'
  import Buscador from '../base/Buscador.svelte'
  import Estado from '../base/Estado.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Tabla from '../base/Tabla.svelte'
  import type { ColumnaTabla } from '../base/tabla'
  import TarjetaNumero from '../base/TarjetaNumero.svelte'
  import ComprasTabs from './ComprasTabs.svelte'
  import PieTotal from './PieTotal.svelte'
  import { hoyAR } from '../../lib/fechaAR'

  interface Props {
    comprasApi: ClienteCompras
    proveedores: FichaProveedor[]
    agendaApi: Pick<ClienteAgenda, 'pagos'>
    reposicionApi: Pick<ClienteReposicion, 'reposicion'>
  }
  let { comprasApi, proveedores, agendaApi, reposicionApi }: Props = $props()

  const COLUMNAS: readonly ColumnaTabla[] = [
    { id: 'fecha', titulo: 'Fecha', ancho: 60 },
    { id: 'proveedor', titulo: 'Proveedor' },
    { id: 'factura', titulo: 'Factura', ancho: 170 },
    { id: 'pago', titulo: 'Pago', ancho: 240 },
    { id: 'total', titulo: 'Total', ancho: 100, derecha: true },
  ]

  const hoy = hoyAR()
  let periodo = $state<PeriodoCompras>('este-mes')
  let proveedorElegido = $state<number>(0)
  let desde = $state('')
  let hasta = $state('')
  let texto = $state('')
  let compras = $state<Compra[]>([])
  /** Las compras de este mes; null = todavía no llegaron o no se pudieron cargar (la tarjeta muestra «—»). */
  let delMes = $state<Compra[] | null>(null)
  let pagos = $state<PagoPendiente[] | null>(null)
  let reponer = $state<number | null>(null)
  let cargando = $state(true)
  let error = $state<string | null>(null)
  let consulta = 0

  const nombre = (id: number): string => proveedores.find((p) => p.id === id)?.nombre ?? ''
  const visibles = $derived(
    filtrarCompras(
      (periodo === 'sin-pagar' ? compras.filter((c) => c.pago?.estado === 'PENDIENTE' && c.anulada !== true) : compras).filter((c) => proveedorElegido === 0 || c.proveedorId === proveedorElegido),
      texto,
      nombre,
    ),
  )
  const suma = $derived(resumenCompras(visibles))
  const porPagar = $derived(pagos === null ? null : resumenPorPagar(pagos))
  const vencidas = $derived(pagos === null ? 0 : pagos.filter((p) => p.situacion === 'VENCIDO').length)
  const mes = $derived(delMes === null ? null : resumenCompras(delMes))
  const errorRango = $derived(periodo === 'otro' ? errorOtroRango(desde, hasta) : null)
  const filtrado = $derived(periodo !== 'este-mes' || texto.trim() !== '' || proveedorElegido !== 0)

  /** Las tarjetas no dependen del período elegido; lo de este mes sale de la lista, que abre ahí. Si una falla muestra «—». */
  async function cargarTarjetas(): Promise<void> {
    const sinFalla = <T,>(p: Promise<T>): Promise<T | null> => p.catch(() => null)
    const [pg, r] = await Promise.all([sinFalla(agendaApi.pagos({ estado: 'PENDIENTE', limite: 500 })), sinFalla(reposicionApi.reposicion({ dias: 7 }))])
    pagos = pg
    reponer = r === null ? null : r.grupos.reduce((n, g) => n + g.items.length, 0) + r.sinProveedor.length
  }

  async function cargar(): Promise<void> {
    const mia = ++consulta
    // «Otro rango» no pide nada hasta tener las dos fechas y que vayan en orden.
    if (periodo === 'otro' && errorOtroRango(desde, hasta) !== null) {
      compras = []
      error = null
      cargando = false
      return
    }
    const pedido = periodo
    cargando = true
    error = null
    const r =periodo === 'otro' ? { desde, hasta } : rangoPeriodoCompras(periodo, hoy)
    try {
      const lista = await comprasApi.listar(r)
      if (pedido === 'este-mes') delMes = lista
      if (mia !== consulta) return
      compras = lista
    } catch {
      if (mia !== consulta) return
      compras = []
      error = 'No se pudieron leer las compras.'
    } finally {
      if (mia === consulta) cargando = false
    }
  }

  onMount(() => {
    void cargar()
    void cargarTarjetas()
  })
</script>

<ComprasTabs activa="compras">
  {#snippet acciones()}
    <Boton tamano="encabezado" icono="imagen" href={hrefGestion('compras', 'boleta')} data-testid="leer-boleta-desde-lista">Leer una boleta</Boton>
    <Boton variante="principal" tamano="encabezado" icono="mas" href={hrefGestion('compras', 'nueva')}>Cargar una compra</Boton>
  {/snippet}
</ComprasTabs>

<div class="grid shrink-0 grid-cols-3 gap-3 text-texto max-[1099px]:grid-cols-1">
  <TarjetaNumero rotulo="Comprado este mes" valor={mes === null ? '—' : formatearPantalla(mes.totalCentavos)} testid="resumen-comprado" />
  <TarjetaNumero rotulo="Por pagar" valor={porPagar === null ? '—' : formatearPantalla(porPagar.totalCentavos)} testid="resumen-por-pagar">
    {#if vencidas > 0}<Estado tono="error" texto={vencidas === 1 ? '1 vencida' : `${vencidas} vencidas`} />{/if}
    {#snippet accion()}<Boton tamano="chico" href={hrefGestion('compras', 'reposicion', 'agenda')}>Ver pagos</Boton>{/snippet}
  </TarjetaNumero>
  <TarjetaNumero rotulo="Productos para reponer" valor={reponer === null ? '—' : String(reponer)} testid="resumen-reponer">
    {#snippet accion()}<Boton tamano="chico" href={hrefGestion('compras', 'reposicion')}>Ver qué reponer</Boton>{/snippet}
  </TarjetaNumero>
</div>

<section class="flex min-h-0 flex-1 flex-col gap-2.5 rounded-bloque border border-linea bg-superficie p-3 text-texto" aria-label="Lista de compras">
  <div class="flex shrink-0 flex-wrap items-center gap-2">
    <Buscador class="min-w-56 flex-1" bind:value={texto} etiqueta="Buscar compras" placeholder="Buscar por proveedor o número de factura" data-testid="buscar-compras" />
    <ListaElegir
      class="w-40"
      etiqueta="Período"
      data-testid="periodo-compras"
      bind:value={periodo}
      opciones={PERIODOS_COMPRAS.map((p) => ({ id: p.id, nombre: p.texto }))}
      onchange={() => void cargar()}
    />
    <ListaElegir
      class="w-55"
      etiqueta="Proveedor"
      data-testid="filtro-proveedor-compras"
      bind:value={proveedorElegido}
      opciones={[{ id: 0, nombre: 'Todos los proveedores' }, ...proveedores.map((p) => ({ id: p.id, nombre: p.nombre }))]}
    />
  </div>

  {#if periodo === 'otro'}
    <div class="flex shrink-0 flex-wrap items-end gap-2" data-testid="otro-rango">
      <CampoFecha class="w-44" rotulo="Desde" bind:value={desde} alCambiar={() => void cargar()} />
      <CampoFecha class="w-44" rotulo="Hasta" bind:value={hasta} alCambiar={() => void cargar()} />
      {#if errorRango}<p class="m-0 pb-2 text-control font-semibold {desde === '' || hasta === '' ? 'text-tinta-suave' : 'text-error'}" role="status" data-testid="otro-rango-error">{errorRango}</p>{/if}
    </div>
  {/if}

  <!-- Si no cargó, el aviso va en lugar de la tabla: una vacía diría que no hay compras. -->
  {#if error}
    <ErrorCarga mensaje={error} testid="compras-error-carga" onReintentar={() => void cargar()} />
  {:else}
  <Tabla
    class="min-h-0 [&_table]:min-w-190 [&_tbody_tr]:h-10"
    columnas={COLUMNAS}
    filas={visibles}
    clave={(c) => c.id}
    etiqueta="Compras"
    testid="tabla-compras"
    testidFila={() => 'compra-fila'}
    onElegir={(c) => irA(hrefGestion('compras', c.id))}
  >
    {#snippet celda(c, col)}
      {#if col.id === 'fecha'}
        {fechaDiaMes(c.fecha, hoy)}
      {:else if col.id === 'proveedor'}
        {nombre(c.proveedorId)}
      {:else if col.id === 'factura'}
        {c.numeroComprobante ?? 'sin factura'}
      {:else if col.id === 'pago'}
        {@const pago = textoPagoCompra(c.pago, hoy)}
        <span data-testid="compra-pago">
          {#if c.anulada}
            <Estado tono="apagado" texto="Anulada" />
          {:else if pago.tono === 'sin-dato'}
            <span class="text-tinta-suave">—</span>
          {:else}
            <Estado tono={pago.tono === 'pagada' ? 'listo' : pago.tono === 'vencida' ? 'error' : 'atencion'} texto={pago.texto.replace(/^[✓!] /, '')} />
          {/if}
        </span>
      {:else}
        {formatearPantalla(c.totalCentavos)}
      {/if}
    {/snippet}
    {#snippet vacio()}
      {#if cargando}
        <Cargando class="p-4 text-center text-control" />
      {:else if errorRango === null}
        <EstadoVacio
          titulo={texto.trim() ? 'Ninguna compra coincide con la búsqueda.' : periodo === 'sin-pagar' ? 'No le debés nada a nadie.' : 'No hay compras en este período.'}
          testid="compras-vacio"
        />
      {/if}
    {/snippet}
  </Tabla>
  {/if}

  <!-- Con «Este mes» sin filtrar, el total ya está en la tarjeta. -->
  {#if visibles.length > 0 && filtrado}
    <PieTotal texto={textoCompras(suma.cantidad)} totalCentavos={suma.totalCentavos} testid="compras-pie" />
  {/if}
</section>
