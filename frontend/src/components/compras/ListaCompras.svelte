<script lang="ts">
  // Compras cargadas (RF-65; T-DIS-06 carril B, lienzo Compras). Tarjetas: lo comprado en el mes (sumado en pantalla,
  // 5.2), lo que se debe (enlace a la agenda) y lo que falta reponer (enlace a Reposición); columna «Pago» (lienzo 64be; el dato es pendiente del backend). Buscador de proveedor o factura en pantalla (5.4) y chips de período con «Otro rango» (Desde / Hasta, 5.5).
  // La fila abre el detalle (#/compras/<id>).
  import { onMount } from 'svelte'
  import type { ClienteAgenda, PagoPendiente } from '../../lib/agendaApi'
  import { resumenPorPagar } from '../../lib/agendaVista'
  import type { ClienteReposicion } from '../../lib/reposicionApi'
  import PieTotal from './PieTotal.svelte'
  import type { ClienteCompras, Compra } from '../../lib/comprasApi'
  import { errorOtroRango, fechaDiaMes, filtrarCompras, textoPagoCompra, PERIODOS_COMPRAS, rangoPeriodoCompras, resumenCompras, textoCompras, type PeriodoCompras } from '../../lib/comprasVista'
  import { formatearPantalla } from '../../lib/dinero'
  import { hrefGestion } from '../../lib/gestion'
  import type { FichaProveedor } from '../../lib/proveedores'
  import { irA } from '../../stores/ruta.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import Buscador from '../gestion/Buscador.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import Chips from '../gestion/Chips.svelte'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'
  import TarjetaResumen from '../gestion/TarjetaResumen.svelte'
  import ComprasTabs from './ComprasTabs.svelte'
  import { mensajeError } from './errores'
  import { hoyAR } from './fecha'

  interface Props {
    comprasApi: ClienteCompras
    proveedores: FichaProveedor[]
    agendaApi: Pick<ClienteAgenda, 'pagos'>
    reposicionApi: Pick<ClienteReposicion, 'reposicion'>
  }
  let { comprasApi, proveedores, agendaApi, reposicionApi }: Props = $props()

  // Lienzo 64be: 90/1fr/180/170/120 (Fecha, Proveedor, Factura, Pago, Total).
  const COLUMNAS = 'grid-cols-[5.625em_minmax(0,1fr)_11.25em_12.5em_7.5em]'

  const hoy = hoyAR()
  let periodo = $state<PeriodoCompras>('este-mes')
  let desde = $state('')
  let hasta = $state('')
  let texto = $state('')
  let compras = $state<Compra[]>([])
  /** Las compras de este mes; null = todavía no llegaron o no se pudieron cargar (las tarjetas muestran «—»). */
  let delMes = $state<Compra[] | null>(null)
  let delMesPasado = $state<Compra[] | null>(null)
  let pagos = $state<PagoPendiente[] | null>(null)
  let reponer = $state<{ productos: number; proveedores: number } | null>(null)
  let cargando = $state(true)
  let error = $state<string | null>(null)
  let consulta = 0

  const nombre = (id: number): string => proveedores.find((p) => p.id === id)?.nombre ?? ''
  const visibles = $derived(filtrarCompras(periodo === 'sin-pagar' ? compras.filter((c) => c.pago?.estado === 'PENDIENTE' && c.anulada !== true) : compras, texto, nombre))
  const suma = $derived(resumenCompras(visibles))
  const porPagar = $derived(pagos === null ? null : resumenPorPagar(pagos))
  const mes = $derived(delMes === null ? null : resumenCompras(delMes))
  const errorRango = $derived(periodo === 'otro' ? errorOtroRango(desde, hasta) : null)

  /** Las tarjetas no dependen del período elegido; lo de este mes sale de la lista, que abre ahí. Si una falla muestra «—» y la lista sigue sirviendo. */
  async function cargarTarjetas(): Promise<void> {
    const sinFalla = <T,>(p: Promise<T>): Promise<T | null> => p.catch(() => null)
    const [mp, pg, r] = await Promise.all([
      sinFalla(comprasApi.listar(rangoPeriodoCompras('mes-pasado', hoy))),
      sinFalla(agendaApi.pagos({ estado: 'PENDIENTE', limite: 500 })),
      sinFalla(reposicionApi.reposicion({ dias: 7 })),
    ])
    delMesPasado = mp
    pagos = pg
    reponer = r === null ? null : { productos: r.grupos.reduce((n, g) => n + g.items.length, 0) + r.sinProveedor.length, proveedores: r.grupos.length }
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
    const r = periodo === 'otro' ? { desde, hasta } : rangoPeriodoCompras(periodo, hoy)
    try {
      const lista = await comprasApi.listar(r)
      if (pedido === 'este-mes') delMes = lista
      if (mia !== consulta) return
      compras = lista
      error = null
    } catch (e) {
      if (mia === consulta) error = mensajeError(e)
    } finally {
      if (mia === consulta) cargando = false
    }
  }

  function elegirPeriodo(p: PeriodoCompras): void {
    periodo = p
    void cargar()
  }

  onMount(() => {
    void cargar()
    void cargarTarjetas()
  })
</script>

<CabeceraGestion titulo="Compras">
  {#snippet acciones()}
    <!-- Las dos formas de cargar, a la vista desde la lista (antes «Con foto» aparecía recién adentro de «Cargar compra»). -->
    <a class="boton-gestion" href={hrefGestion('compras', 'boleta')} data-testid="leer-boleta-desde-lista">Cargar con foto de la boleta</a>
    <a class="boton-gestion-primario" href={hrefGestion('compras', 'nueva')}>+ Cargar compra</a>
  {/snippet}
</CabeceraGestion>

<ComprasTabs activa="compras" />

{#if error}
  <AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />
{/if}

<div class="grid shrink-0 grid-cols-3 gap-[0.75em]">
  <TarjetaResumen
    rotulo="Comprado este mes"
    cifra={mes === null ? '—' : formatearPantalla(mes.totalCentavos)}
    detalle={mes === null ? undefined : `${textoCompras(mes.cantidad)}${delMesPasado === null ? '' : ` · mes pasado ${formatearPantalla(resumenCompras(delMesPasado).totalCentavos)}`}`}
    testid="resumen-comprado"
  />
  <TarjetaResumen
    rotulo="Por pagar"
    cifra={porPagar === null ? '—' : formatearPantalla(porPagar.totalCentavos)}
    detalle={porPagar === null ? undefined : porPagar.texto}
    tono={porPagar !== null && porPagar.vencidoCentavos > 0 ? 'aviso' : 'neutro'}
    href={hrefGestion('compras', 'reposicion', 'agenda')}
    testid="resumen-por-pagar"
  />
  <TarjetaResumen
    rotulo="Para reponer"
    cifra={reponer === null ? '—' : reponer.productos === 1 ? '1 producto' : `${reponer.productos} productos`}
    detalle={reponer === null ? undefined : reponer.productos === 0 ? 'Según las ventas de 7 días' : `${reponer.proveedores === 1 ? 'De 1 proveedor' : `De ${reponer.proveedores} proveedores`} · ventas de 7 días`}
    href={hrefGestion('compras', 'reposicion')}
    testid="resumen-reponer"
  />
</div>

<div class="flex shrink-0 items-center gap-[0.75em]">
  <Buscador bind:valor={texto} indicacion="Proveedor o número de factura" etiqueta="Buscar compras" testid="buscar-compras" />
  <Chips opciones={PERIODOS_COMPRAS} elegido={periodo} onElegir={elegirPeriodo} etiqueta="Período" testid="periodo-compras" />
</div>

{#if periodo === 'otro'}
  <div class="flex shrink-0 items-end gap-[0.875em]" data-testid="otro-rango">
    <div class="flex w-[13em] flex-col">
      <label class="etiqueta-campo" for="compras-desde">Desde</label>
      <input id="compras-desde" class="campo-gestion" type="date" bind:value={desde} onchange={() => void cargar()} />
    </div>
    <div class="flex w-[13em] flex-col">
      <label class="etiqueta-campo" for="compras-hasta">Hasta</label>
      <input id="compras-hasta" class="campo-gestion" type="date" bind:value={hasta} onchange={() => void cargar()} />
    </div>
    {#if errorRango}<p class="m-0 pb-[0.75em] text-[0.9375em] font-semibold {desde === '' || hasta === '' ? 'text-tinta-2' : 'text-error'}" role="status" data-testid="otro-rango-error">{errorRango}</p>{/if}
  </div>
{/if}

<TablaGestion
  columnas={COLUMNAS}
  encabezados={[{ texto: 'Fecha' }, { texto: 'Proveedor' }, { texto: 'Factura' }, { texto: 'Pago' }, { texto: 'Total', alinear: 'derecha' }]}
  etiqueta="Compras"
  testid="tabla-compras"
  vacia={!cargando && !error && errorRango === null && visibles.length === 0}
>
  {#each visibles as c (c.id)}
    <FilaGestion columnas={COLUMNAS} testid="compra-fila" etiqueta="Compra de {nombre(c.proveedorId)}" onElegir={() => irA(hrefGestion('compras', c.id))}>
      <span role="cell" class="celda-gestion text-tinta-2">{fechaDiaMes(c.fecha, hoy)}</span>
      <span role="cell" class="celda-gestion font-semibold {c.anulada ? 'text-tinta-2 line-through' : ''}">{nombre(c.proveedorId)}</span>
      <span role="cell" class="celda-gestion text-tinta-2">{c.numeroComprobante ?? '—'}</span>
      {@const pago = textoPagoCompra(c.pago, hoy)}
      <span role="cell" class="celda-gestion" data-testid="compra-pago">
        {#if c.anulada}
          <Insignia tono="neutra" texto="Anulada" />
        {:else if pago.tono === 'vencida'}
          <Insignia tono="aviso" texto={pago.texto} />
        {:else if pago.tono === 'debe'}
          <Insignia tono="neutra" texto={pago.texto} />
        {:else}
          <span class="text-tinta-2">{pago.texto}</span>
        {/if}
      </span>
      <span role="cell" class="celda-gestion text-right font-extrabold {c.anulada ? 'text-tinta-2 line-through' : ''}">{formatearPantalla(c.totalCentavos)}</span>
    </FilaGestion>
  {/each}
  {#snippet vacio()}
    <EstadoVacio texto={texto.trim() ? 'Ninguna compra coincide con la búsqueda.' : periodo === 'sin-pagar' ? 'No le debés nada a nadie.' : 'No hay compras en este período.'} testid="compras-vacio" />
  {/snippet}
</TablaGestion>

<!-- Con «Este mes» sin buscar, el total ya está en la tarjeta. -->
{#if visibles.length > 0 && (periodo !== 'este-mes' || texto.trim() !== '')}
  <PieTotal texto={textoCompras(suma.cantidad)} totalCentavos={suma.totalCentavos} testid="compras-pie" />
{/if}
