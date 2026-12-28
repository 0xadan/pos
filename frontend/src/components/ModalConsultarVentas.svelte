<script lang="ts">
  // «Ventas» (Alt+T; RF-33, RF-44, RF-47, RF-55, RN-08, RN-15, RN-21, RN-22, HU-17, CP-41) como el lienzo C-Ventas:
  // buscador «Número o importe» (un entero busca por número Y por importe: dos consultas que se unen), período,
  // medio y cliente; la tabla, la venta elegida con sus facturas y al pie reimprimir, mandar el ticket por WhatsApp y
  // «Deshacer esta venta…», que pregunta qué pasó y abre la devolución o la anulación (ModalDevolucion, que vuelve
  // acá con volver(); Enter llega por confirmar()). Alt+P reimprime la venta de la fila con foco o la elegida. Modo
  // MODAL 'ignorar'; blindado contra ráfagas del lector con esDeRafaga.
  import { onDestroy, onMount, tick } from 'svelte'
  import { crearClienteClientesApi } from '../lib/clientesApi'
  import { crearClienteConfiguracion } from '../lib/configuracionApi'
  import { mensajeError } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteComprobantes, type ComprobanteVenta } from '../lib/comprobantesApi'
  import { AVISO_DEVOLUCION_REPETIDA, crearClienteDevoluciones, type DetalleVenta, type ResultadoDevolucion, type VentaResumen } from '../lib/devolucionesApi'
  import { formatearPantalla } from '../lib/dinero'
  import { puedeRefacturar } from '../lib/facturaDeNuevo'
  import { hoyLocal, periodoCompleto } from '../lib/fecha'
  import { resultadoCargaFacturas, resumenNotasCredito, type EstadoFacturas } from '../lib/notaCredito'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { periodoElegido, rangoDe, type Periodo, type PeriodoRapido } from '../lib/periodo'
  import { crearBusquedaSola, interpretarBusqueda, numeroComprobante, unirVentas } from '../lib/ventasLista'
  import { mostrarEnVisor } from '../lib/visorFactura'
  import { urlWhatsAppTicket } from '../lib/whatsapp'
  import { crearVigencia } from '../lib/vigencia'
  import { api } from '../stores/sesion.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { idDeEvento } from '../teclado/mapa'
  import Boton from './base/Boton.svelte'
  import Buscador from './base/Buscador.svelte'
  import Campo from './base/Campo.svelte'
  import CampoFecha from './base/CampoFecha.svelte'
  import ListaElegir from './base/ListaElegir.svelte'
  import Ventana from './base/Ventana.svelte'
  import ComprobantesVenta from './ComprobantesVenta.svelte'
  import PanelVenta from './consultar/PanelVenta.svelte'
  import TablaVentas from './consultar/TablaVentas.svelte'
  import VentanaFacturaDeNuevo from './consultar/VentanaFacturaDeNuevo.svelte'
  import VentanaNotaCreditoVenta from './consultar/VentanaNotaCreditoVenta.svelte'
  import HechoDevolucion from './consultar/HechoDevolucion.svelte'
  import VentanaDeshacer, { type OpcionDeshacer } from './consultar/VentanaDeshacer.svelte'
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
  const TEXTO_BUSQUEDA_INVALIDA = 'Escribí un número de ticket o un importe.'
  const audio = crearAudioWeb()
  const hoy = hoyLocal()

  let dialogo: HTMLDivElement | undefined = $state()
  let campoBuscar: HTMLInputElement | undefined = $state()

  type Medio = '' | 'efectivo' | 'transferencia' | 'qr' | 'tarjeta' | 'fiado'
  let medio = $state<Medio>('')
  let clienteFiltro = $state('')
  let clientes = $state<{ id: number; nombre: string }[]>([])
  let comercio = ''
  let pideTelefono = $state(false)
  let campoTelefono: HTMLInputElement | undefined = $state()
  let deshaciendo = $state(false)
  let opcionDeshacer = $state<OpcionDeshacer>('devolver')
  let pidiendoQR = $state(false)
  // svelte-ignore state_referenced_locally
  let periodo = $state<Periodo>(ventaInicial ? periodoElegido(ventaInicial.dia, ventaInicial.dia, hoy) : 'hoy')

  // svelte-ignore state_referenced_locally
  let desde = $state(ventaInicial?.dia ?? hoy)
  // svelte-ignore state_referenced_locally
  let hasta = $state(ventaInicial?.dia ?? hoy)
  /** Una fecha escrita a medias: el campo lo dice y no se busca con la fecha anterior. */
  let desdeMal = $state(false)
  let hastaMal = $state(false)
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
  let devolucion = $state<{ anular: boolean } | null>(null)
  let devolucionRef: { confirmar(): void; volver(): boolean } | undefined = $state()

  let corrigiendo = $state(false)
  let refacturando = $state(false)
  let refacturaRef: ReturnType<typeof VentanaFacturaDeNuevo> | undefined = $state()
  let correccionRef: { confirmar(): void } | undefined = $state()
  const facturasConSaldo = $derived(
    comprobantes.filter((c) => c.tipoCbte === 11 && (c.estado === 'FacturadaCAE' || c.estado === 'ConNCParcial') && (c.saldoCentavos ?? 0) > 0),
  )
  // Si un cobro de la cuenta ya usó el saldo de la «C», el backend responde que no queda nada.
  const conDevoluciones = $derived(detalle !== null && detalle.devoluciones.length > 0)
  const refacturable = $derived(detalle !== null && puedeRefacturar({ estado: detalle.venta.estado, conDevoluciones, refacturableCentavos: detalle.refacturableCentavos }, comprobantes))
  const puedeDevolver = $derived(detalle !== null && detalle.venta.estado !== 'Anulada' && detalle.remanenteCentavos > 0)
  const estadoFacturas = $derived<EstadoFacturas>(cargandoFacturas ? 'cargando' : errorFacturas ? 'error' : 'listo')
  const ocupado = $derived(enviando || pidiendoFactura || registrandoEntrega || pidiendoQR)
  const urlTicket = $derived(
    detalle === null
      ? null
      : urlWhatsAppTicket(telefono, {
          comercio,
          numeroTicket: detalle.venta.numeroTicket,
          items: detalle.itemsDevolvibles.map((it) => ({ descripcion: it.descripcion, importeCentavos: it.valorTotalCentavos })),
          totalCentavos: detalle.venta.totalFinalCentavos,
        }),
  )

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
      error = TEXTO_BUSQUEDA_INVALIDA
      return null
    }
    const periodoOk = periodoCompleto(desde, hasta)
    const filtros = {
      ...(medio !== '' ? { medio } : {}),
      ...(clienteFiltro !== '' ? { clienteId: Number(clienteFiltro) } : {}),
      limite: TOPE,
    }
    if (b.tipo === 'vacia') {
      if (periodo === 'otro' && (desdeMal || hastaMal)) return []
      if (!periodoOk) {
        error = 'Completá las dos fechas.'
        return []
      }
      return devolucionesApi.listarVentas({ desde, hasta, ...filtros })
    }
    const [porNumero, porImporte] = await Promise.all([
      b.numero !== null ? devolucionesApi.listarVentas({ numeroTicket: b.numero, ...filtros }) : Promise.resolve([]),
      b.totalCentavos !== null && periodoOk
        ? devolucionesApi.listarVentas({ desde, hasta, totalCentavos: b.totalCentavos, ...filtros })
        : Promise.resolve([]),
    ])
    return unirVentas(porNumero, porImporte)
  }

  // Una respuesta vieja (otro período) no pisa a la nueva.
  let secuenciaLista = 0
  let falloLista = $state(false)

  async function cargarLista(): Promise<void> {
    const n = ++secuenciaLista
    cargandoLista = true
    limpiarMensajes() // un solo aviso vigente: los de la lista anterior se van
    try {
      const r = await listar()
      if (n !== secuenciaLista) return
      falloLista = false
      if (r !== null) ventas = r
    } catch {
      if (n !== secuenciaLista) return
      audio.error()
      ventas = []
      falloLista = true
    } finally {
      if (n === secuenciaLista) cargandoLista = false
    }
  }

  // Busca solo al dejar de escribir, como la búsqueda de productos; Enter busca ya.
  const busquedaSola = crearBusquedaSola({
    buscar: () => void cargarLista(),
    // Lo que no es número ni importe se dice sin sonido: puede estar a medio escribir («12,»).
    invalida: () => (error = TEXTO_BUSQUEDA_INVALIDA),
  })

  async function buscar(): Promise<void> {
    if (enviando) return
    busquedaSola.dejar()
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
    // Una nota de crédito que salió después de abrir la venta cambia lo que queda por facturar: se relee (F-041).
    if (detalle?.venta.id !== ventaId || detalle.refacturableCentavos !== 0 || !r.comprobantes.some((c) => c.tipoCbte === 11 && c.ncConCaeCentavos > 0)) return
    try {
      const det = await devolucionesApi.detalleVenta(ventaId)
      if (vigenciaVenta.esVigente(token)) detalle = det
    } catch {
      /* queda el detalle que había */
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
    busquedaSola.dejar()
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
    pideTelefono = false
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

  function cambiarPeriodo(p: Periodo): void {
    if (p === 'otro') return
    desdeMal = hastaMal = false
    const r = rangoDe(p as PeriodoRapido, hoy)
    desde = r.desde
    hasta = r.hasta
    void cargarLista()
  }

  function abrirDeshacer(): void {
    if (!detalle || !puedeDevolver || ocupado) return
    limpiarMensajes()
    opcionDeshacer = 'devolver'
    deshaciendo = true
  }

  async function cerrarDeshacer(): Promise<void> {
    deshaciendo = false
    await tick()
    dialogo?.querySelector<HTMLElement>(`[data-venta-id="${ventaSeleccionadaId}"]`)?.focus()
  }

  async function alCorregir(montoCentavos: number): Promise<void> {
    if (!detalle) return
    const ventaId = detalle.venta.id
    corrigiendo = false
    await tick()
    dialogo?.querySelector<HTMLElement>(`[data-venta-id="${ventaId}"]`)?.focus()
    mensajeExito = `Nota de crédito pedida por ${formatearPantalla(montoCentavos)}.`
    await cargarComprobantes(ventaId)
    recargarFacturasEnUnRato(ventaId, true)
  }

  async function alRefacturar(montoCentavos: number): Promise<void> {
    if (!detalle) return
    const ventaId = detalle.venta.id
    refacturando = false
    await tick()
    dialogo?.querySelector<HTMLElement>(`[data-venta-id="${ventaId}"]`)?.focus()
    mensajeExito = montoCentavos > 0 ? `Factura pedida por ${formatearPantalla(montoCentavos)}.` : 'La factura ya estaba pedida.'
    await cargarComprobantes(ventaId)
    recargarFacturasEnUnRato(ventaId, true)
  }

  function seguirDeshacer(): void {
    deshaciendo = false
    if (opcionDeshacer === 'corregir') {
      corrigiendo = facturasConSaldo.length > 0
      return
    }
    devolucion = { anular: opcionDeshacer === 'anular' }
  }

  async function pedirTelefono(): Promise<void> {
    pideTelefono = true
    await tick()
    campoTelefono?.focus()
  }

  // RF-55: la entrega digital se anota solo si el visor del cliente confirmó que la mostró.
  async function mostrarQR(cid: number): Promise<void> {
    const c = comprobantes.find((x) => x.id === cid)
    if (!c || c.urlQr === null || c.numero === null || ocupado) return
    const cual = c.tipoCbte === 13 ? 'la nota de crédito' : 'la factura'
    pidiendoQR = true
    limpiarMensajes()
    const visto = await mostrarEnVisor({ urlQr: c.urlQr, titulo: `${c.tipoCbte === 13 ? 'Nota de crédito' : 'Factura'} C ${numeroComprobante(c.puntoVenta, c.numero)}`, montoCentavos: c.montoCentavos })
    pidiendoQR = false
    if (!visto) {
      audio.error()
      error = `No hay un visor del cliente abierto. Abrilo o imprimí ${cual}.`
      return
    }
    mensajeExito = `El QR de ${cual} está en la pantalla del cliente.`
    await registrarEntrega(cid, 'DIGITAL')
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
    if (refacturando) {
      refacturando = false
      return true
    }
    if (corrigiendo) {
      corrigiendo = false
      return true
    }
    if (deshaciendo) {
      void cerrarDeshacer()
      return true
    }
    if (devolucion === null) return false
    return devolucionRef?.volver() ?? true
  }

  export async function confirmar(): Promise<void> {
    if (devolucion !== null) return devolucionRef?.confirmar()
    if (corrigiendo) return correccionRef?.confirmar()
    if (refacturando) return refacturaRef?.confirmar()
    if (enviando) return
    const activo = document.activeElement
    if (deshaciendo) {
      if (activo instanceof HTMLButtonElement) activo.click()
      else seguirDeshacer()
      return
    }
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
    void crearClienteClientesApi(api)
      .listar({ incluirBajas: true })
      .then((l) => (clientes = l.map((c) => ({ id: c.id, nombre: c.nombre }))))
      .catch(() => {})
    void crearClienteConfiguracion(api)
      .obtener()
      .then((c) => (comercio = String(c.comercio.valores.nombre_fantasia ?? '')))
      .catch(() => {})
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
  {#if pideTelefono}
    <Campo
      bind:elemento={campoTelefono}
      rotulo="Teléfono"
      type="tel"
      maxlength={30}
      autocomplete="off"
      ayuda="Con el número, tocá otra vez «Mandar por WhatsApp»."
      value={telefono}
      oninput={(ev) => {
        const v = (ev.currentTarget as HTMLInputElement).value
        if (guardaRafaga.restaurarSi(ev, (s) => v === s.telefono)) return
        telefono = v
      }}
    />
  {/if}
  {#if comprobantes.length > 0 || errorFacturas}
    <ComprobantesVenta
      {comprobantes}
      errorCarga={errorFacturas}
      alReintentar={() => detalle && void cargarComprobantes(detalle.venta.id)}
      {telefono}
      {ocupado}
      alImprimir={(cid) => void imprimirFactura(cid)}
      alWhatsApp={(cid) => void registrarEntrega(cid, 'DIGITAL')}
      alRechazar={(cid) => void registrarEntrega(cid, 'RECHAZADO')}
      alMostrarQR={(cid) => void mostrarQR(cid)}
      alPedirTelefono={() => void pedirTelefono()}
    />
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
    onReintentarFacturas={() => detalle && void cargarComprobantes(detalle.venta.id)}
    onRecargarFacturas={() => detalle && void cargarComprobantes(detalle.venta.id)}
    onEnviandoChange={(v) => {
      enviando = v
      onEnviandoChange?.(v)
    }}
    onListo={(res) => void alDevolver(res)}
    onVolver={() => void cerrarDevolucion()}
  />
{:else if corrigiendo && detalle !== null}
  <VentanaNotaCreditoVenta
    bind:this={correccionRef}
    ventaId={detalle.venta.id}
    numeroTicket={detalle.venta.numeroTicket}
    {conDevoluciones}
    facturas={facturasConSaldo}
    onListo={(m) => void alCorregir(m)}
    onVolver={() => (corrigiendo = false)}
  />
{:else if refacturando && detalle !== null}
  <VentanaFacturaDeNuevo
    bind:this={refacturaRef}
    ventaId={detalle.venta.id}
    numeroTicket={detalle.venta.numeroTicket}
    onListo={(m) => void alRefacturar(m)}
    onVolver={() => (refacturando = false)}
  />
{:else if deshaciendo && detalle !== null}
  <VentanaDeshacer conFactura={facturasConSaldo.length > 0} {detalle} {hoy} bind:elegida={opcionDeshacer} onSeguir={seguirDeshacer} onVolver={() => void cerrarDeshacer()} />
{:else}
  <Ventana
    bind:dialogo
    titulo="Ventas"
    idTitulo="titulo-consultar-ventas"
    {onCerrar}
    cerrarDeshabilitado={enviando}
    tamano="max-h-180 min-h-136 max-w-372"
    testid="modal-consultar-ventas"
    claseCuerpo="flex flex-col gap-3 px-4 py-3.5"
    alinearPie="libre"
    onkeydown={alTeclearModal}
  >
    {#if error}
      <p class="m-0 shrink-0 rounded-control border border-error-borde bg-error-fondo px-2.5 py-2 text-control font-semibold" role="alert">{error}</p>
    {/if}
    <HechoDevolucion exito={mensajeExito} nc={resumenNC} />
    {#if avisoDevolucion}
      <p data-testid="aviso-devolucion" class="m-0 shrink-0 rounded-control border border-atencion-borde bg-atencion-fondo px-2.5 py-2 text-control font-semibold" role="status">{avisoDevolucion}</p>
    {/if}

    <div class="flex min-h-0 flex-1 gap-4">
      <div class="flex min-w-0 flex-1 flex-col gap-2.5">
        <div class="flex items-start gap-2">
          <Buscador
            etiqueta="Buscar venta"
            placeholder="Número o importe"
            class="min-w-0 flex-1"
            bind:elemento={campoBuscar}
            value={filtro}
            inputmode="decimal"
            oninput={(ev) => {
              const v = (ev.currentTarget as HTMLInputElement).value
              if (guardaRafaga.restaurarSi(ev, (s) => v === s.filtro)) return
              filtro = v
              error = null
              busquedaSola.escribir(v)
            }}
          />
          <ListaElegir
            etiqueta="Período"
            data-periodo=""
            data-testid="ventas-periodo"
            class="w-32 shrink-0"
            bind:value={periodo}
            onchange={cambiarPeriodo}
            opciones={[
              { id: 'hoy', nombre: 'Hoy' },
              { id: 'ayer', nombre: 'Ayer' },
              { id: 'semana', nombre: 'Esta semana' },
              { id: 'otro', nombre: 'Otro rango' },
            ]}
          />
        </div>
        {#if periodo === 'otro'}
          <div class="flex gap-2">
            <CampoFecha rotulo="Desde" id="ventas-desde" data-periodo="" value={desde} bind:mal={desdeMal} alCambiar={(f) => { if (f !== '') { desde = f; void cargarLista() } }} />
            <CampoFecha rotulo="Hasta" id="ventas-hasta" data-periodo="" value={hasta} bind:mal={hastaMal} alCambiar={(f) => { if (f !== '') { hasta = f; void cargarLista() } }} />
          </div>
        {/if}
        <div class="flex gap-1.5">
          <ListaElegir
            etiqueta="Medio de pago"
            class="w-38.5 [&_select]:h-7.5 [&_select]:text-control [&_select]:font-semibold"
            bind:value={medio}
            onchange={() => void cargarLista()}
            opciones={[
              { id: '', nombre: 'Cualquier medio' },
              { id: 'efectivo', nombre: 'Efectivo' },
              { id: 'transferencia', nombre: 'Transferencia' },
              { id: 'qr', nombre: 'QR' },
              { id: 'tarjeta', nombre: 'Tarjeta' },
              { id: 'fiado', nombre: 'Fiado' },
            ]}
          />
          <ListaElegir
            etiqueta="Cliente"
            class="w-40 [&_select]:h-7.5 [&_select]:text-control [&_select]:font-semibold"
            bind:value={clienteFiltro}
            onchange={() => void cargarLista()}
            opciones={[{ id: '', nombre: 'Cualquier cliente' }, ...clientes.map((c) => ({ id: String(c.id), nombre: c.nombre }))]}
          />
        </div>
        <TablaVentas
          {ventas}
          cargando={cargandoLista}
          fallo={falloLista}
          onReintentar={() => void cargarLista()}
          seleccionadaId={ventaSeleccionadaId}
          tope={TOPE}
          {hoy}
          onElegir={(id) => void seleccionarVenta(id)}
        />
      </div>
      <PanelVenta {detalle} cargando={cargandoDetalle} {hoy} {facturas} resumen={ventas.find((v) => v.id === ventaSeleccionadaId) ?? null} />
    </div>

    {#snippet pie()}
      <Boton sinFoco icono="impresora" data-testid="btn-reimprimir" disabled={!detalle || ocupado} onclick={() => detalle && reimprimirDesdeBoton(detalle.venta.id)}>
        Reimprimir el ticket
      </Boton>
      {#if urlTicket !== null && !ocupado}
        <Boton sinFoco data-testid="btn-whatsapp-ticket" href={urlTicket} target="_blank">Mandar el ticket por WhatsApp</Boton>
      {:else}
        <Boton sinFoco data-testid="btn-whatsapp-ticket" disabled={!detalle || ocupado} onclick={() => void pedirTelefono()}>Mandar el ticket por WhatsApp</Boton>
      {/if}
      <span class="flex-1"></span>
      {#if refacturable}
        <Boton
          sinFoco
          data-testid="btn-facturar-de-nuevo"
          disabled={ocupado}
          onclick={() => {
            limpiarMensajes()
            refacturando = true
          }}>Facturar de nuevo…</Boton
        >
      {/if}
      <Boton variante="peligro" sinFoco data-testid="btn-deshacer-venta" disabled={ocupado || !puedeDevolver} onclick={abrirDeshacer}>Deshacer esta venta…</Boton>
      <Boton variante="principal" sinFoco data-testid="btn-cerrar-ventas" disabled={enviando} onclick={onCerrar}>Cerrar</Boton>
    {/snippet}
  </Ventana>
{/if}
