<script lang="ts">
  // Conciliación del mes (#/conciliacion[/<AAAA-MM>[/<cuit>]]; I-Conciliacion; RF-89, RF-48, HU-12, CP-68, CP-69, ADR
  // 0056). Solo el Dueño. La pantalla solo lee y navega: no hay ningún POST, PUT ni PIN. El mes no se valida acá: lo
  // valida el backend con su 400. El lector se ignora con sonido de error (RN-15). La conciliación no consulta a ARCA:
  // la última pestaña es la hora de la última consulta de cada cuenta de Mercado Pago.
  import { onMount, untrack } from 'svelte'
  import AvisoLector from '../components/AvisoLector.svelte'
  import Aviso from '../components/base/Aviso.svelte'
  import Boton from '../components/base/Boton.svelte'
  import EncabezadoPantalla from '../components/base/EncabezadoPantalla.svelte'
  import EstadoVacio from '../components/base/EstadoVacio.svelte'
  import FilaBotones from '../components/base/FilaBotones.svelte'
  import ListaElegir from '../components/base/ListaElegir.svelte'
  import Menu from '../components/base/Menu.svelte'
  import Panel from '../components/base/Panel.svelte'
  import BotonPaquete from '../components/conciliacion/BotonPaquete.svelte'
  import PanelCuit from '../components/conciliacion/PanelCuit.svelte'
  import TablaCobrosAnulados from '../components/conciliacion/TablaCobrosAnulados.svelte'
  import TablaCuentas from '../components/conciliacion/TablaCuentas.svelte'
  import TablaDevoluciones from '../components/conciliacion/TablaDevoluciones.svelte'
  import TablaMedios from '../components/conciliacion/TablaMedios.svelte'
  import TablaNotasCredito from '../components/conciliacion/TablaNotasCredito.svelte'
  import TablaOtroMes from '../components/conciliacion/TablaOtroMes.svelte'
  import TablaRevisar from '../components/conciliacion/TablaRevisar.svelte'
  import BotonDescarga from '../components/descarga/BotonDescarga.svelte'
  import PestanasCobros from '../components/marco/PestanasCobros.svelte'
  import { cobrosRecibidos } from '../stores/cobrosRecibidos.svelte'
  import { ErrorApi } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteConciliacion, urlCsvComprobantes, type Conciliacion } from '../lib/conciliacionApi'
  import { descargarArchivo, guardarArchivo } from '../lib/descarga'
  import {
    cuitConGuiones,
    mesPorDefecto,
    mesValido,
    opcionesMes,
    textoMes,
    type DestinoAccion,
  } from '../lib/conciliacionVista'
  import { crearVigencia } from '../lib/vigencia'
  import { api } from '../stores/sesion.svelte'
  import { pedir } from '../stores/consultaPedida.svelte'
  import { irA, ruta } from '../stores/ruta.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'
  import Cargando from '../components/base/Cargando.svelte'

  const AVISO_LECTOR = 'En esta pantalla no se puede escanear.'
  const TEXTO_ERROR_CARGA = 'No se pudo cargar la conciliación.'
  const TEXTO_ERROR_PAQUETE = 'No se pudo descargar el paquete.'
  const TEXTO_ERROR_PLANILLA = 'No se pudo descargar la planilla.'

  type Pestana = 'revisar' | 'monto' | 'otro-mes' | 'nc' | 'devoluciones' | 'anulados' | 'cuentas'

  const audio = crearAudioWeb()
  const cliente = crearClienteConciliacion(api)
  const vigencia = crearVigencia()
  const ahora = new Date()

  const mesRuta = $derived(ruta.partes[0] ?? '')
  const cuitRuta = $derived(ruta.partes[1] ?? '')

  let datos = $state<Conciliacion | null>(null)
  // La respuesta «Todos» del mes: de ahí salen los chips, que no cambian al elegir uno.
  let todos = $state<Conciliacion | null>(null)
  let error = $state<{ tipo: 'mes'; mensaje: string } | { tipo: 'carga' } | null>(null)
  let errorDescarga = $state('')
  // Al cambiar de mes o de CUIT se ven las cifras anteriores atenuadas y un «Cargando…» hasta que llega lo nuevo.
  let cargando = $state(false)
  let pestana = $state<Pestana>('revisar')
  let reintento = $state(0)
  let avisoLector = $state<{ texto: string; marca: number } | null>(null)
  let marcaAviso = 0

  const hashDe = (mes: string, cuit = ''): string => `#/conciliacion/${mes}${cuit ? `/${cuit}` : ''}`

  // Sin mes en la ruta, la vista pone el que corresponde (decisión 2 del Dueño).
  $effect(() => {
    if (mesRuta === '') location.replace(hashDe(mesPorDefecto(new Date())))
  })

  $effect(() => {
    const mes = mesRuta
    const cuit = cuitRuta
    void reintento
    if (mes === '') return
    void cargar(mes, cuit)
  })

  async function cargar(mes: string, cuit: string): Promise<void> {
    const token = vigencia.nueva()
    errorDescarga = ''
    cargando = true
    try {
      const faltanTodos = untrack(() => todos?.mes !== mes)
      const [filtrada, completa] = await Promise.all([
        cuit !== '' ? cliente.obtener(mes, cuit) : null,
        cuit === '' || faltanTodos ? cliente.obtener(mes) : null,
      ])
      if (!vigencia.esVigente(token)) return
      if (completa) todos = completa
      // Un CUIT que no está entre los chips pasa a «Todos».
      if (cuit !== '' && todos && !todos.cuits.some((c) => c.cuit === cuit)) {
        location.replace(hashDe(mes))
        return
      }
      datos = filtrada ?? completa
      if (pestana === 'anulados' && datos?.cobrosAnulados.length === 0) pestana = 'revisar'
      error = null
    } catch (e) {
      if (!vigencia.esVigente(token)) return
      datos = null
      error = e instanceof ErrorApi && e.estado === 400 ? { tipo: 'mes', mensaje: e.message } : { tipo: 'carga' }
    } finally {
      if (vigencia.esVigente(token)) cargando = false
    }
  }

  const cuitElegido = $derived(cuitRuta !== '' && datos?.cuit === cuitRuta ? cuitRuta : null)
  const mesInvalido = $derived(error?.tipo === 'mes')
  const opcionesDeMes = $derived(opcionesMes(ahora, mesValido(mesRuta) ? mesRuta : undefined))
  const nombreCuit = (cuit: string): string => todos?.cuits.find((c) => c.cuit === cuit)?.razonSocial || cuitConGuiones(cuit)
  const opcionesCuit = $derived([
    { id: '', nombre: 'Todos los CUIT' },
    ...(todos?.cuits ?? []).map((c) => ({ id: c.cuit, nombre: c.razonSocial || cuitConGuiones(c.cuit) })),
  ])
  const nombreMes = $derived(datos ? textoMes(datos.mes).split(' ')[0] : '')

  // «Planilla» (RF-48) es por CUIT: con uno baja directo; con varios se elige en un menú.
  const cuitPlanilla = $derived(cuitElegido ?? (datos?.cuits.length === 1 ? (datos.cuits[0]?.cuit ?? null) : null))

  async function bajarPlanilla(cuit: string): Promise<void> {
    errorDescarga = ''
    try {
      const nombre = `comprobantes-${mesRuta}.csv`
      const r = await descargarArchivo((u, i) => fetch(u, i), urlCsvComprobantes(mesRuta, cuit), nombre)
      guardarArchivo(r.blob, r.nombre)
    } catch {
      fallar(TEXTO_ERROR_PLANILLA)
    }
  }

  function fallar(texto: string): void {
    audio.error()
    errorDescarga = texto
  }

  // La fecha con hora y la cuenta del cobro salen de los cobros recibidos ya cargados por el menú.
  const cobroDe = (id: number | null) => cobrosRecibidos.estado.cobros.find((c) => c.id === id) ?? null

  const distintos = $derived(datos?.inconsistencias.filter((i) => i.tipo === 'monto_distinto') ?? [])
  const paraRevisar = $derived(datos?.inconsistencias.filter((i) => i.tipo !== 'monto_distinto') ?? [])
  const pestanas = $derived([
    { id: 'revisar' as const, nombre: `Para revisar · ${paraRevisar.length}` },
    { id: 'monto' as const, nombre: `Monto distinto · ${distintos.length}` },
    { id: 'otro-mes' as const, nombre: `Facturado en otro mes · ${datos?.facturadoEnOtroMes.length ?? 0}` },
    { id: 'nc' as const, nombre: `Anuladas · ${datos?.notasCredito.length ?? 0}` },
    { id: 'devoluciones' as const, nombre: `Devoluciones · ${datos?.devoluciones.length ?? 0}` },
    // Solo si hubo (ADR 0126).
    ...(datos !== null && datos.cobrosAnulados.length > 0 ? [{ id: 'anulados' as const, nombre: `Cobros anulados · ${datos.cobrosAnulados.length}` }] : []),
    { id: 'cuentas' as const, nombre: 'Última consulta a Mercado Pago' },
  ])
  const vacioRevisar = $derived(datos !== null && datos.inconsistencias.length === 0 ? `${nombreMes} cierra: todo lo cobrado está facturado.` : 'Nada para revisar.')

  function elegirMes(m: string): void {
    if (m !== '' && m !== mesRuta) irA(hashDe(m))
  }

  function elegirCuit(id: string): void {
    irA(hashDe(mesRuta, id))
  }

  function ir(destino: DestinoAccion): void {
    if (typeof destino !== 'string') pedir({ ventaId: destino.caja?.ventaId ?? null, dia: destino.caja?.dia ?? null })
    irA(typeof destino === 'string' ? destino : '#/')
  }

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    void cobrosRecibidos.cargar()
    const quitar = instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: () => {
        audio.error()
        avisoLector = { texto: AVISO_LECTOR, marca: ++marcaAviso }
      },
    })
    return () => {
      quitar()
      vigencia.invalidar()
    }
  })
</script>

<EncabezadoPantalla titulo="Cobros" class="-mx-3 -mt-3">
  {#snippet pestanas()}<PestanasCobros elegida="conciliacion" />{/snippet}
  {#snippet acciones()}
    {#if cargando}
      <Cargando como="span" class="text-control" role="status" data-testid="conciliacion-cargando" />
    {/if}
    {#if todos}
      <ListaElegir etiqueta="Quién factura" data-testid="conciliacion-cuits" class="w-40 max-[1279px]:w-32" value={cuitElegido ?? ''} opciones={opcionesCuit} onchange={elegirCuit} />
    {/if}
    <ListaElegir
      etiqueta="Mes"
      data-testid="conciliacion-mes"
      class="w-40 max-[1279px]:w-32"
      value={mesInvalido || !mesValido(mesRuta) ? '' : mesRuta}
      error={mesInvalido ? 'Elegí un mes' : null}
      onchange={elegirMes}
    >
      {#if mesInvalido || !mesValido(mesRuta)}<option value="" disabled>Elegí un mes</option>{/if}
      {#each opcionesDeMes as o (o.id)}<option value={o.id}>{o.texto}</option>{/each}
    </ListaElegir>
    {#if cuitPlanilla !== null || datos === null || datos.cuits.length === 0}
      <BotonDescarga
        url={cuitPlanilla === null || datos === null ? null : urlCsvComprobantes(mesRuta, cuitPlanilla)}
        rotulo="Planilla"
        nombrePorDefecto="comprobantes-{mesRuta}.csv"
        clase="inline-flex h-8.5 shrink-0 cursor-pointer items-center rounded-control border border-borde-control bg-superficie px-3 text-control font-semibold whitespace-nowrap enabled:hover:bg-azul-muy-claro disabled:cursor-default disabled:opacity-45"
        claseHecho="border-listo-borde! bg-listo-fondo! text-listo!"
        testid="cuit-csv"
        avisarFallo={false}
        alEmpezar={() => (errorDescarga = '')}
        alFallar={() => fallar(TEXTO_ERROR_PLANILLA)}
      />
    {:else}
      <Menu
        class="[&>button>svg]:hidden"
        texto="Planilla"
        tamano="encabezado"
        testid="cuit-csv"
        items={datos.cuits.map((c) => ({ id: c.cuit, texto: nombreCuit(c.cuit), testid: `cuit-csv-${c.cuit}`, onElegir: () => void bajarPlanilla(c.cuit) }))}
      />
    {/if}
    <BotonPaquete mes={mesRuta} cuit={cuitElegido} deshabilitado={mesInvalido || datos === null} alEmpezar={() => (errorDescarga = '')} alFallar={() => fallar(TEXTO_ERROR_PAQUETE)} />
  {/snippet}
</EncabezadoPantalla>

{#if error?.tipo === 'mes'}
  <Aviso tipo="error" titulo={error.mensaje} rol="alert" testid="conciliacion-aviso" onCerrar={() => irA(hashDe(mesPorDefecto(new Date())))} />
{:else if errorDescarga}
  <Aviso tipo="error" titulo={errorDescarga} rol="alert" testid="conciliacion-aviso" onCerrar={() => (errorDescarga = '')} />
{/if}

{#if error?.tipo === 'carga'}
  <div role="alert" data-testid="conciliacion-error">
    <EstadoVacio titulo={TEXTO_ERROR_CARGA} icono="atencion" />
    <div class="flex justify-center"><Boton data-testid="conciliacion-reintentar" onclick={() => reintento++}>Reintentar</Boton></div>
  </div>
{:else if error?.tipo === 'mes'}
  <div data-testid="conciliacion-vacia-mes"><EstadoVacio titulo="Elegí un mes de la lista." icono="info" /></div>
{:else if datos}
  <div class="grid shrink-0 grid-cols-[repeat(auto-fit,minmax(24rem,1fr))] gap-3 {cargando ? 'opacity-50' : ''}" aria-busy={cargando}>
    {#each datos.cuits as c (c.cuit)}
      <PanelCuit totales={c} mes={nombreMes.toLowerCase()} aclaracion={datos.aclaracionTope} />
    {/each}
  </div>
  <Panel titulo="Lo que no cierra" class="shrink-0 {cargando ? 'opacity-50' : ''}">
    <FilaBotones opciones={pestanas} elegido={pestana} onElegir={(id) => (pestana = id)} etiqueta="Conciliación" semantica="pestanas" testid="pestana" estirar class="max-[1279px]:flex-wrap [&>*]:flex-auto!" />
    {#if pestana === 'revisar'}
      <TablaRevisar filas={paraRevisar} {cobroDe} negocio={nombreCuit} sinFilas={vacioRevisar} alIr={ir} />
    {:else if pestana === 'monto'}
      <TablaRevisar filas={distintos} {cobroDe} negocio={nombreCuit} etiqueta="Monto distinto" sinFilas="Ninguna factura por otro monto." alIr={ir} />
    {:else if pestana === 'otro-mes'}
      <TablaOtroMes filas={datos.facturadoEnOtroMes} negocio={nombreCuit} />
    {:else if pestana === 'nc'}
      <TablaNotasCredito filas={datos.notasCredito} negocio={nombreCuit} />
    {:else if pestana === 'devoluciones'}
      <TablaDevoluciones filas={datos.devoluciones} negocio={nombreCuit} />
    {:else if pestana === 'anulados'}
      <TablaCobrosAnulados filas={datos.cobrosAnulados} negocio={nombreCuit} />
    {:else}
      <TablaCuentas filas={datos.ultimaConsultaCuentas} negocio={nombreCuit} />
    {/if}
  </Panel>

  {#if datos.medios.length > 0}
    <Panel titulo="{nombreMes} por medio de pago" class="shrink-0 {cargando ? 'opacity-50' : ''}">
      <TablaMedios filas={datos.medios} />
      <p class="m-0 text-detalle text-tinta-suave">El efectivo y el fiado no entran: no se facturan salvo que lo pidas.</p>
    </Panel>
  {/if}
{/if}

{#if avisoLector}
  {#key avisoLector.marca}
    <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
  {/key}
{/if}
