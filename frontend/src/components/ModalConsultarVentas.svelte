<script lang="ts">
  // Consultar ventas (Alt+T; RF-33, RF-47, RF-55, RN-08, RN-15, RN-21, RN-22, HU-17, CP-41) como el lienzo Ventas
  // (T-DIS-04 carril D): 1240×592 sin pie; buscador único «Número o importe» (un entero busca por número Y por
  // importe: dos consultas a GET /api/ventas que se unen), píldoras Hoy / Ayer / Esta semana con «Otro rango»,
  // tabla Nº / Hora / Medio / Total / Factura y panel de la venta con Reimprimir, Devolver productos y Anular venta.
  // La devolución es una ventana propia (ModalDevolucion) que vuelve acá con volver(); Enter llega por confirmar().
  // Se conservan la entrega de la factura, el reintento y el acceso a Facturación pendiente. P reimprime la venta de
  // la fila con foco o la elegida. Modo MODAL 'ignorar'; blindado contra ráfagas del lector con esDeRafaga.
  import { onDestroy, onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteComprobantes, type ComprobanteVenta } from '../lib/comprobantesApi'
  import { AVISO_DEVOLUCION_REPETIDA, crearClienteDevoluciones, type DetalleVenta, type ResultadoDevolucion, type VentaResumen } from '../lib/devolucionesApi'
  import { formatearPantalla } from '../lib/dinero'
  import { mediosConSaldo } from '../lib/devolucionForm'
  import { hoyLocal, periodoCompleto } from '../lib/fecha'
  import { resultadoCargaFacturas, resumenNotasCredito, type EstadoFacturas } from '../lib/notaCredito'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { interpretarBusqueda, unirVentas } from '../lib/ventasLista'
  import { crearVigencia } from '../lib/vigencia'
  import { api } from '../stores/sesion.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { idDeEvento } from '../teclado/mapa'
  import ComprobantesVenta from './ComprobantesVenta.svelte'
  import PanelVenta from './consultar/PanelVenta.svelte'
  import TablaVentas from './consultar/TablaVentas.svelte'
  import MarcoModal from './marco/MarcoModal.svelte'
  import PildorasPeriodo from './marco/PildorasPeriodo.svelte'
  import ModalDevolucion from './ModalDevolucion.svelte'

  let {
    teclaReimprimir = 'Alt+P',
    ventaInicial,
    onDevolucionRegistrada,
    onEnviandoChange,
    onCerrar,
  }: {
    teclaReimprimir?: string
    /** RF-89: la Conciliación pide esta venta; arranca con ese día y la deja elegida. Sin la prop no cambia nada. */
    ventaInicial?: { ventaId: number; dia: string }
    onDevolucionRegistrada?: (res: ResultadoDevolucion) => void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
  } = $props()

  const devolucionesApi = crearClienteDevoluciones(api)
  const comprobantesApi = crearClienteComprobantes(api)
  const TOPE = 200
  const audio = crearAudioWeb()
  const hoy = hoyLocal()

  let dialogo: HTMLDivElement | undefined = $state()
  let campoBuscar: HTMLInputElement | undefined = $state()

  // svelte-ignore state_referenced_locally
  let desde = $state(ventaInicial?.dia ?? hoy)
  // svelte-ignore state_referenced_locally
  let hasta = $state(ventaInicial?.dia ?? hoy)
  let reimprimiendo = false
  let filtro = $state('')
  let ventas = $state<VentaResumen[]>([])
  let ventaSeleccionadaId = $state<number | null>(null)
  let detalle = $state<DetalleVenta | null>(null)
  let comprobantes = $state<ComprobanteVenta[]>([])
  let telefono = $state('')
  let errorFacturas = $state(false)
  let cargandoFacturas = $state(false)
  let registrandoEntrega = $state(false)
  const vigenciaVenta = crearVigencia()
  let temporizadorFacturas: ReturnType<typeof setTimeout> | null = null
  let pidiendoFactura = $state(false)

  let cargandoLista = $state(true)
  let cargandoDetalle = $state(false)
  let enviando = $state(false)
  let error = $state<string | null>(null)
  let mensajeExito = $state<string | null>(null)
  let resumenNC = $state<string | null>(null)
  let avisoDevolucion = $state<string | null>(null)

  // Ventana de devolución (null = cerrada).
  let devolucion = $state<{ anular: boolean; nc: { medio: string; comprobanteId: number; montoCentavos: number } | null } | null>(null)
  let devolucionRef: { confirmar(): void; volver(): boolean } | undefined = $state()

  const puedeDevolver = $derived(detalle !== null && detalle.venta.estado !== 'Anulada' && detalle.remanenteCentavos > 0)
  const estadoFacturas = $derived<EstadoFacturas>(cargandoFacturas ? 'cargando' : errorFacturas ? 'error' : 'listo')
  const ocupado = $derived(enviando || pidiendoFactura || registrandoEntrega)

  interface SnapshotEstado {
    filtro: string
    telefono: string
    error: string | null
  }

  const guardaRafaga = crearGuardaRafaga<SnapshotEstado>({
    capturar: () => ({ filtro, telefono, error }),
    aplicar: (s) => {
      filtro = s.filtro
      telefono = s.telefono
      error = s.error
    },
    esDeRafaga,
  })

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  function limpiarMensajes(): void {
    error = null
    mensajeExito = null
    resumenNC = null
    avisoDevolucion = null
  }

  async function reimprimir(id: number): Promise<void> {
    if (reimprimiendo || enviando) return
    reimprimiendo = true
    limpiarMensajes()
    try {
      const r = await devolucionesApi.reimprimirVenta(id)
      mensajeExito = `Reimpresión del ticket Nº ${r.numero_ticket} enviada.`
    } catch (e) {
      audio.error()
      error = mensajeError(e)
    } finally {
      reimprimiendo = false
    }
  }

  // El foco vuelve a la fila para que Enter no haga otra cosa.
  function reimprimirDesdeBoton(id: number): void {
    const fila = dialogo?.querySelector<HTMLElement>(`[data-venta-id="${id}"]`)
    ;(fila ?? campoBuscar)?.focus()
    void reimprimir(id)
  }

  function alTeclearModal(ev: KeyboardEvent): void {
    // P reimprime la venta de la fila con foco o la elegida; escrita en un campo no.
    const t = ev.target
    const enCampo = t instanceof HTMLTextAreaElement || (t instanceof HTMLInputElement && t.type !== 'checkbox')
    const fila = t instanceof HTMLElement ? t.dataset.ventaId : undefined
    const id = fila ? Number(fila) : detalle?.venta.id
    if (!enCampo && id !== undefined && idDeEvento(ev) === teclaReimprimir && !ev.repeat && !esDeRafaga(ev)) {
      ev.preventDefault()
      void reimprimir(id)
    }
    guardaRafaga.alTeclear(ev)
  }

  /** La lista según el buscador: vacío = el período; un entero = por número (todas las fechas) y por importe. */
  async function listar(): Promise<VentaResumen[] | null> {
    const b = interpretarBusqueda(filtro)
    if (b.tipo === 'invalida') {
      audio.error()
      error = 'Escribí un número de ticket o un importe.'
      return null
    }
    const periodoOk = periodoCompleto(desde, hasta)
    if (b.tipo === 'vacia') {
      if (!periodoOk) {
        error = 'Completá las dos fechas.'
        return []
      }
      return devolucionesApi.listarVentas({ desde, hasta, limite: TOPE })
    }
    const [porNumero, porImporte] = await Promise.all([
      b.numero !== null ? devolucionesApi.listarVentas({ numeroTicket: b.numero, limite: TOPE }) : Promise.resolve([]),
      b.totalCentavos !== null && periodoOk
        ? devolucionesApi.listarVentas({ desde, hasta, totalCentavos: b.totalCentavos, limite: TOPE })
        : Promise.resolve([]),
    ])
    return unirVentas(porNumero, porImporte)
  }

  // Una respuesta vieja (otro período) no pisa a la nueva.
  let secuenciaLista = 0

  async function cargarLista(): Promise<void> {
    const n = ++secuenciaLista
    cargandoLista = true
    limpiarMensajes() // un solo aviso vigente: los de la lista anterior se van
    try {
      const r = await listar()
      if (n === secuenciaLista && r !== null) ventas = r
    } catch (e) {
      if (n !== secuenciaLista) return
      audio.error()
      error = mensajeError(e)
    } finally {
      if (n === secuenciaLista) cargandoLista = false
    }
  }

  async function buscar(): Promise<void> {
    if (cargandoLista || enviando) return
    mensajeExito = null
    await cargarLista()
  }

  async function cargarComprobantes(ventaId: number, token: number = vigenciaVenta.nueva(), silenciosa = false): Promise<void> {
    if (!silenciosa) {
      errorFacturas = false
      cargandoFacturas = true
    }
    let nueva: ComprobanteVenta[] | null = null
    try {
      nueva = await comprobantesApi.listar(ventaId)
    } catch {
      /* queda null: la lista no se pudo traer */
    }
    if (!vigenciaVenta.esVigente(token)) return
    const r = resultadoCargaFacturas(comprobantes, nueva, silenciosa)
    comprobantes = r.comprobantes
    if (!silenciosa) {
      errorFacturas = r.error
      cargandoFacturas = false
    }
  }

  function limpiarTemporizadorFacturas(): void {
    if (temporizadorFacturas !== null) clearTimeout(temporizadorFacturas)
    temporizadorFacturas = null
  }

  function recargarFacturasEnUnRato(ventaId: number, silenciosa: boolean): void {
    limpiarTemporizadorFacturas()
    temporizadorFacturas = setTimeout(() => {
      temporizadorFacturas = null
      if (detalle && detalle.venta.id === ventaId) void cargarComprobantes(ventaId, undefined, silenciosa)
    }, 1500)
  }

  onDestroy(() => {
    limpiarTemporizadorFacturas()
    vigenciaVenta.invalidar()
  })

  // Imprimir y "No la quiere" son acciones explícitas del cajero (RF-55, ADR 0028).
  async function imprimirFactura(cid: number): Promise<void> {
    if (!detalle || pidiendoFactura || registrandoEntrega || enviando) return
    pidiendoFactura = true
    limpiarMensajes()
    try {
      const r = await comprobantesApi.imprimir(detalle.venta.id, cid)
      mensajeExito = `Factura del ticket Nº ${r.numeroTicket} enviada a imprimir.`
      recargarFacturasEnUnRato(detalle.venta.id, false)
    } catch (e) {
      audio.error()
      error = mensajeError(e)
    } finally {
      pidiendoFactura = false
    }
  }

  async function registrarEntrega(cid: number, entrega: 'DIGITAL' | 'RECHAZADO'): Promise<void> {
    if (!detalle || registrandoEntrega || enviando) return
    const ventaId = detalle.venta.id
    registrandoEntrega = true
    error = null
    try {
      await comprobantesApi.registrarEntrega(cid, entrega)
      if (detalle && detalle.venta.id === ventaId) await cargarComprobantes(ventaId)
    } catch (e) {
      audio.error()
      error = mensajeError(e)
    } finally {
      registrandoEntrega = false
    }
  }

  async function seleccionarVenta(id: number): Promise<void> {
    // Con una impresión o una entrega en vuelo no se cambia de venta: el aviso no puede caer sobre otra.
    if (ocupado || devolucion !== null) return
    ventaSeleccionadaId = id
    const token = vigenciaVenta.nueva()
    limpiarTemporizadorFacturas()
    comprobantes = []
    telefono = ''
    errorFacturas = false
    detalle = null
    cargandoDetalle = true
    limpiarMensajes()
    try {
      const det = await devolucionesApi.detalleVenta(id)
      if (!vigenciaVenta.esVigente(token)) return
      detalle = det
      telefono = det.venta.cliente?.telefono ?? ''
      await cargarComprobantes(id, token)
    } catch (e) {
      if (!vigenciaVenta.esVigente(token)) return
      audio.error()
      error = mensajeError(e)
    } finally {
      if (vigenciaVenta.esVigente(token)) cargandoDetalle = false
    }
  }

  function abrirDevolucion(anular: boolean, nc: { medio: string; comprobanteId: number; montoCentavos: number } | null = null): void {
    if (!detalle || !puedeDevolver || ocupado) return
    limpiarMensajes()
    devolucion = { anular, nc }
  }

  // «Hacer nota de crédito» en una factura: abre la devolución con esa factura elegida para su medio.
  function hacerNotaCredito(cid: number): void {
    const c = comprobantes.find((x) => x.id === cid)
    if (!c || !detalle) return
    if (c.medio === null) return abrirDevolucion(false)
    const disp = mediosConSaldo(detalle.mediosRemanentes).find((m) => m.medio === c.medio)?.disponible ?? 0
    abrirDevolucion(false, { medio: c.medio, comprobanteId: c.id, montoCentavos: Math.min(c.saldoCentavos ?? 0, disp) })
  }

  async function cerrarDevolucion(): Promise<void> {
    devolucion = null
    await tick()
    const fila = dialogo?.querySelector<HTMLElement>(`[data-venta-id="${ventaSeleccionadaId}"]`)
    ;(fila ?? dialogo)?.focus()
  }

  async function alDevolver(res: ResultadoDevolucion): Promise<void> {
    if (!detalle) return
    const ventaId = detalle.venta.id
    await cerrarDevolucion()
    const n = ++secuenciaLista
    try {
      detalle = await devolucionesApi.detalleVenta(ventaId)
      const r = await listar()
      if (n === secuenciaLista && r !== null) ventas = r
    } catch (e) {
      error = mensajeError(e)
    } finally {
      if (n === secuenciaLista) cargandoLista = false
    }
    mensajeExito = res.repetida
      ? AVISO_DEVOLUCION_REPETIDA
      : `Devolución registrada por ${formatearPantalla(res.devolucion.montoCentavos)}.`
    resumenNC = resumenNotasCredito(res.notasCredito)
    avisoDevolucion = res.aviso
    if (res.notasCredito.length > 0) {
      await cargarComprobantes(ventaId)
      recargarFacturasEnUnRato(ventaId, true)
    }
    onDevolucionRegistrada?.(res)
  }

  /** Esc o Alt+V: con la devolución abierta, vuelve a Ventas (la caja no cierra el modal). */
  export function volver(): boolean {
    if (devolucion === null) return false
    return devolucionRef?.volver() ?? true
  }

  export async function confirmar(): Promise<void> {
    if (devolucion !== null) return devolucionRef?.confirmar()
    if (enviando) return
    const activo = document.activeElement
    if (activo === campoBuscar || (activo instanceof HTMLElement && activo.dataset.periodo !== undefined)) {
      await buscar()
      return
    }
    if (activo instanceof HTMLElement && activo.dataset.ventaId) {
      const id = Number(activo.dataset.ventaId)
      if (Number.isSafeInteger(id) && id > 0) {
        await seleccionarVenta(id)
        return
      }
    }
    if (detalle === null && ventas.length > 0) await seleccionarVenta(ventas[0].id)
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    campoBuscar?.focus()
    void cargarLista().then(() => {
      // La venta pedida que no aparece (otro día o inexistente) deja Alt+T sin elegir, sin error.
      if (ventaInicial && ventas.some((v) => v.id === ventaInicial.ventaId)) void seleccionarVenta(ventaInicial.ventaId)
    })
    return () => {
      onEnviandoChange?.(false)
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })
</script>

{#snippet facturas()}
  {#if comprobantes.length > 0 || errorFacturas}
    <div class="mt-[0.75em] flex flex-col gap-[0.5em]">
      <div>
        <label class="etiqueta-campo" for="factura-telefono">Teléfono</label>
        <input
          id="factura-telefono"
          value={telefono}
          oninput={(ev) => {
            const v = (ev.currentTarget as HTMLInputElement).value
            if (guardaRafaga.restaurarSi(ev, (s) => v === s.telefono)) return
            telefono = v
          }}
          class="h-[3em] w-full rounded-[0.625em] border border-borde-fuerte bg-white px-[0.75em]"
          type="tel"
          maxlength="30"
          autocomplete="off"
        />
      </div>
      <ComprobantesVenta
        {comprobantes}
        errorCarga={errorFacturas}
        alReintentar={() => detalle && void cargarComprobantes(detalle.venta.id)}
        {telefono}
        ocupado={ocupado}
        alImprimir={(cid) => void imprimirFactura(cid)}
        alWhatsApp={(cid) => void registrarEntrega(cid, 'DIGITAL')}
        alRechazar={(cid) => void registrarEntrega(cid, 'RECHAZADO')}
        alHacerNotaCredito={puedeDevolver ? hacerNotaCredito : undefined}
      />
    </div>
  {/if}
{/snippet}

{#if devolucion !== null && detalle !== null}
  <ModalDevolucion
    bind:this={devolucionRef}
    {detalle}
    {comprobantes}
    {estadoFacturas}
    {devolucionesApi}
    anular={devolucion.anular}
    ncInicial={devolucion.nc}
    onReintentarFacturas={() => detalle && void cargarComprobantes(detalle.venta.id)}
    onRecargarFacturas={() => detalle && void cargarComprobantes(detalle.venta.id)}
    onEnviandoChange={(v) => {
      enviando = v
      onEnviandoChange?.(v)
    }}
    onListo={(res) => void alDevolver(res)}
    onVolver={() => void cerrarDevolucion()}
  />
{:else}
  <MarcoModal
    bind:dialogo
    titulo="Consultar ventas"
    idTitulo="titulo-consultar-ventas"
    {onCerrar}
    cerrarDeshabilitado={enviando}
    tamano="h-[37em] max-w-[77.5em]"
    testid="modal-consultar-ventas"
    claseCuerpo="flex flex-col gap-[0.875em] px-[1.5em] py-[1.25em]"
    onkeydown={alTeclearModal}
  >
    <div class="flex shrink-0 flex-wrap items-center gap-[0.5em]">
      <input
        id="ventas-buscar"
        bind:this={campoBuscar}
        aria-label="Buscar venta"
        placeholder="Número o importe"
        value={filtro}
        oninput={(ev) => {
          const v = (ev.currentTarget as HTMLInputElement).value
          if (guardaRafaga.restaurarSi(ev, (s) => v === s.filtro)) return
          filtro = v
          error = null
          if (v.trim() === '') void cargarLista()
        }}
        class="num h-[3em] w-[13em] min-w-0 shrink-0 rounded-[0.625em] border border-borde-fuerte bg-white px-[1em] text-[1.0625em] text-tinta"
        type="text"
        inputmode="decimal"
        autocomplete="off"
        spellcheck="false"
      />
      <PildorasPeriodo id="ventas" bind:desde bind:hasta onCambio={() => void cargarLista()} />
      <a
        class="ml-auto flex h-[3em] min-h-[44px] shrink-0 items-center px-[0.25em] font-bold text-marca underline hover:text-marca-oscuro"
        href="#/facturacion-pendiente"
        tabindex="-1"
        aria-disabled={enviando}
        onclick={(ev) => {
          if (enviando) ev.preventDefault()
        }}
        data-testid="ir-facturacion-pendiente">Facturación pendiente</a
      >
    </div>

    {#if error}
      <p class="shrink-0 rounded-[0.75em] bg-error-fondo px-[1em] py-[0.5em] font-semibold text-error-texto" role="alert">{error}</p>
    {/if}
    {#if resumenNC}
      <p data-testid="resumen-nc" class="shrink-0 rounded-[0.75em] bg-exito-fondo px-[1em] py-[0.5em] font-semibold text-exito-texto" role="status">{resumenNC}</p>
    {/if}
    {#if avisoDevolucion}
      <p data-testid="aviso-devolucion" class="shrink-0 rounded-[0.75em] bg-aviso-fondo px-[1em] py-[0.5em] font-semibold text-aviso-texto" role="status">{avisoDevolucion}</p>
    {/if}
    {#if mensajeExito}
      <p class="shrink-0 rounded-[0.75em] bg-exito-fondo px-[1em] py-[0.5em] font-semibold text-exito-texto" role="status">{mensajeExito}</p>
    {/if}

    <div class="flex min-h-0 flex-1 gap-[1em]">
      <TablaVentas
        {ventas}
        cargando={cargandoLista}
        seleccionadaId={ventaSeleccionadaId}
        tope={TOPE}
        {hoy}
        onElegir={(id) => void seleccionarVenta(id)}
      />
      <PanelVenta
        {detalle}
        cargando={cargandoDetalle}
        {comprobantes}
        {puedeDevolver}
        {ocupado}
        onReimprimir={() => detalle && reimprimirDesdeBoton(detalle.venta.id)}
        onDevolver={() => abrirDevolucion(false)}
        onAnular={() => abrirDevolucion(true)}
        {facturas}
        resumen={ventas.find((v) => v.id === ventaSeleccionadaId) ?? null}
      />
    </div>
  </MarcoModal>
{/if}
