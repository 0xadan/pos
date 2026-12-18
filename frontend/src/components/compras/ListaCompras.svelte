<script lang="ts">
  // Compras cargadas (RF-65; T-DIS-06 carril B, lienzo Compras). Tarjetas del mes sumadas en pantalla sobre
  // GET /api/compras (5.2); sin «Pagada / A pagar» (5.3 [REGLA]: no hay dato ni requisito), en su lugar «Compras del
  // mes». Buscador de proveedor o factura en pantalla (5.4) y chips de período con «Otro rango» (Desde / Hasta, 5.5).
  // La fila abre el detalle (#/compras/<id>).
  import { onMount } from 'svelte'
  import type { ClienteCompras, Compra } from '../../lib/comprasApi'
  import { fechaDiaMes, filtrarCompras, PERIODOS_COMPRAS, rangoPeriodoCompras, resumenCompras, type PeriodoCompras } from '../../lib/comprasVista'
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
  import TablaGestion from '../gestion/TablaGestion.svelte'
  import TarjetaResumen from '../gestion/TarjetaResumen.svelte'
  import AvisosPagos from './agenda/AvisosPagos.svelte'
  import { mensajeError } from './errores'
  import { hoyAR } from './fecha'

  interface Props {
    comprasApi: ClienteCompras
    proveedores: FichaProveedor[]
  }
  let { comprasApi, proveedores }: Props = $props()

  // Lienzo Compras: 90/1fr/190/130 (sin la columna Estado).
  const COLUMNAS = 'grid-cols-[5.625em_minmax(0,1fr)_11.875em_8.125em]'

  const hoy = hoyAR()
  let periodo = $state<PeriodoCompras>('este-mes')
  let desde = $state('')
  let hasta = $state('')
  let texto = $state('')
  let compras = $state<Compra[]>([])
  let delMes = $state<Compra[]>([])
  let cargando = $state(true)
  let error = $state<string | null>(null)
  let consulta = 0

  const nombre = (id: number): string => proveedores.find((p) => p.id === id)?.nombre ?? ''
  const visibles = $derived(filtrarCompras(compras, texto, nombre))
  const mes = $derived(resumenCompras(delMes))

  async function cargar(): Promise<void> {
    const mia = ++consulta
    const r = periodo === 'otro' ? { desde, hasta } : rangoPeriodoCompras(periodo, hoy)
    try {
      const lista = await comprasApi.listar(r)
      if (mia !== consulta) return
      compras = lista
      // La tarjeta del mes no depende del período elegido: se toma al entrar (Este mes es el de entrada).
      if (periodo === 'este-mes') delMes = lista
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

  onMount(() => void cargar())
</script>

<CabeceraGestion titulo="Compras">
  {#snippet acciones()}
    <a class="boton-gestion" href={hrefGestion('compras', 'proveedores')}>Proveedores</a>
    <a class="boton-gestion" href={hrefGestion('compras', 'listas')} data-testid="ir-listas-corredores-compras">Listas de corredores</a>
    <a class="boton-gestion" href={hrefGestion('compras', 'reposicion')} data-testid="ir-reposicion">Reposición</a>
    <a class="boton-gestion" href={hrefGestion('compras', 'boleta')} data-testid="ir-leer-boleta">Leer boleta</a>
    <a class="boton-gestion-primario" href={hrefGestion('compras', 'nueva')}>+ Cargar compra</a>
  {/snippet}
</CabeceraGestion>

{#if error}
  <AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />
{/if}

<AvisosPagos />

<div class="grid shrink-0 grid-cols-2 gap-[0.75em]">
  <TarjetaResumen rotulo="Comprado este mes" cifra={formatearPantalla(mes.totalCentavos)} testid="resumen-comprado" />
  <TarjetaResumen rotulo="Compras del mes" cifra={String(mes.cantidad)} testid="resumen-compras" />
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
  </div>
{/if}

<TablaGestion
  columnas={COLUMNAS}
  encabezados={[{ texto: 'Fecha' }, { texto: 'Proveedor' }, { texto: 'Factura' }, { texto: 'Total', alinear: 'derecha' }]}
  etiqueta="Compras"
  testid="tabla-compras"
  vacia={!cargando && visibles.length === 0}
>
  {#each visibles as c (c.id)}
    <FilaGestion columnas={COLUMNAS} testid="compra-fila" etiqueta="Compra de {nombre(c.proveedorId)}" onElegir={() => irA(hrefGestion('compras', c.id))}>
      <span role="cell" class="celda-gestion text-tinta-2">{fechaDiaMes(c.fecha, hoy)}</span>
      <span role="cell" class="celda-gestion font-semibold">{nombre(c.proveedorId)}</span>
      <span role="cell" class="celda-gestion text-tinta-2">{c.numeroComprobante ?? '—'}</span>
      <span role="cell" class="celda-gestion text-right font-extrabold">{formatearPantalla(c.totalCentavos)}</span>
    </FilaGestion>
  {/each}
  {#snippet vacio()}
    <EstadoVacio texto={texto.trim() ? 'Ninguna compra coincide con la búsqueda.' : 'No hay compras en este período.'} testid="compras-vacio">
      {#if !texto.trim()}<a class="boton-agregar" href={hrefGestion('compras', 'nueva')}>+ Cargar compra</a>{/if}
    </EstadoVacio>
  {/snippet}
</TablaGestion>

