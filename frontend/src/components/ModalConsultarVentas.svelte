<script lang="ts">
  // Modal para consultar ventas recientes, buscar por número de ticket y
  // registrar devoluciones parciales o totales (anulaciones) con motivo y
  // PIN del Dueño (Alt+T; RF-33, RN-08, RN-15, RN-21, RN-22, HU-17, CP-41).
  // Filtra por período y reimprime con el botón o P sobre la fila (RF-47).
  // Modo MODAL 'ignorar'; blindado contra ráfagas del lector con esDeRafaga.
  import { onDestroy, onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteComprobantes, type ComprobanteVenta } from '../lib/comprobantesApi'
  import {
    crearClienteDevoluciones,
    textoEstadoVenta,
    type DetalleVenta,
    type ResultadoDevolucion,
    type VentaResumen,
  } from '../lib/devolucionesApi'
  import {
    formatearCantidadEntera,
    formatearKg,
    centavosAEntrada,
    formatearPantalla,
    parsearCantidadMilesimas,
    parsearCentavos,
  } from '../lib/dinero'
  import { hoyLocal, periodoCompleto } from '../lib/fecha'
  import {
    armarTramos,
    avisoFacturas,
    bloqueoDeVenta,
    debeRecargarFacturas,
    eleccionDelMedio,
    resultadoCargaFacturas,
    resumenNotasCredito,
    type EstadoFacturas,
  } from '../lib/notaCredito'
  import { crearVigencia } from '../lib/vigencia'
  import { api } from '../stores/sesion.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { idDeEvento } from '../teclado/mapa'
  import ComprobantesVenta from './ComprobantesVenta.svelte'
  import FiltroPeriodo from './FiltroPeriodo.svelte'

  let {
    teclaReimprimir = 'P',
    onDevolucionRegistrada,
    onEnviandoChange,
    onCerrar,
  }: {
    teclaReimprimir?: string
    onDevolucionRegistrada?: (res: ResultadoDevolucion) => void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
  } = $props()

  const devolucionesApi = crearClienteDevoluciones(api)
  const comprobantesApi = crearClienteComprobantes(api)
  const TOPE = 200
  const audio = crearAudioWeb()

  const fechaHora = new Intl.DateTimeFormat('es-AR', {
    timeZone: 'America/Argentina/Buenos_Aires',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })

  let dialogo: HTMLDivElement | undefined = $state()
  let campoBuscar: HTMLInputElement | undefined = $state()
  let campoMotivo: HTMLInputElement | undefined = $state()
  let campoPin: HTMLInputElement | undefined = $state()

  let desde = $state(hoyLocal())
  let hasta = $state(hoyLocal())
  let reimprimiendo = false
  let filtroTicket = $state('')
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

  let devolucionTotal = $state(false)
  let cantidadesTexto = $state<Record<number, string>>({})
  let tramosTexto = $state<Record<string, string>>({})
  let motivo = $state('')
  let pin = $state('')
  // Nota de crédito (RF-38, T-PC3-07): factura o "Sin nota de crédito" elegida por medio, y lo que se pidió al terminar.
  let eleccionNC = $state<Record<string, { comprobanteId: number | null; sin: boolean }>>({})
  let resumenNC = $state<string | null>(null)
  let avisoDevolucion = $state<string | null>(null)

  const mediosActivos = $derived.by(() => {
    if (!detalle) return [] as Array<{ medio: string; disponible: number }>
    return Object.entries(detalle.mediosRemanentes)
      .filter(([, disp]) => disp > 0)
      .map(([medio, disponible]) => ({ medio, disponible }))
  })
  const esMixto = $derived(mediosActivos.length > 1)
  const elecciones = $derived.by(() => {
    const r: Record<string, ReturnType<typeof eleccionDelMedio>> = {}
    if (!detalle) return r
    for (const m of mediosActivos) {
      r[m.medio] = eleccionDelMedio({
        medio: m.medio,
        pagos: detalle.pagos,
        comprobantes,
        disponibleCentavos: m.disponible,
      })
    }
    return r
  })
  // Con un solo medio y más de una factura posible también hay que decir cuánto y contra cuál.
  const mostrarReparto = $derived(esMixto || Object.values(elecciones).some((e) => e.modo === 'elegir'))
  const bloqueo = $derived(bloqueoDeVenta(comprobantes))
  const puedeDevolver = $derived(
    detalle !== null && detalle.venta.estado !== 'Anulada' && detalle.remanenteCentavos > 0,
  )

  interface SnapshotEstado {
    filtroTicket: string
    cantidadesTexto: Record<number, string>
    tramosTexto: Record<string, string>
    motivo: string
    pin: string
    telefono: string
    error: string | null
  }

  let enRafaga = false
  let candidatoPrevio: SnapshotEstado | null = null
  let previoALaRafaga: SnapshotEstado | null = null

  function capturar(): SnapshotEstado {
    return {
      filtroTicket,
      cantidadesTexto: { ...cantidadesTexto },
      tramosTexto: { ...tramosTexto },
      motivo,
      pin,
      telefono,
      error,
    }
  }

  function aplicarSnapshot(s: SnapshotEstado): void {
    filtroTicket = s.filtroTicket
    cantidadesTexto = { ...s.cantidadesTexto }
    tramosTexto = { ...s.tramosTexto }
    motivo = s.motivo
    pin = s.pin
    telefono = s.telefono
    error = s.error
    enRafaga = false
    previoALaRafaga = null
    candidatoPrevio = null
  }

  function restaurarSiRafaga(ev: Event, coincide: (s: SnapshotEstado) => boolean): boolean {
    if (!enRafaga || previoALaRafaga === null || ev.isTrusted || !coincide(previoALaRafaga)) return false
    aplicarSnapshot(previoALaRafaga)
    return true
  }

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  async function reimprimir(id: number): Promise<void> {
    if (reimprimiendo || enviando) return
    reimprimiendo = true
    error = null
    mensajeExito = null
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

  // El foco vuelve a la fila para que Enter no intente devolver.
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
    if (
      !enCampo &&
      id !== undefined &&
      idDeEvento(ev) === teclaReimprimir &&
      !ev.repeat &&
      !esDeRafaga(ev)
    ) {
      ev.preventDefault()
      void reimprimir(id)
    }
    if (esDeRafaga(ev)) {
      if (!enRafaga) {
        enRafaga = true
        previoALaRafaga = candidatoPrevio ?? capturar()
      }
    } else if (ev.key !== 'Shift') {
      enRafaga = false
      previoALaRafaga = null
      candidatoPrevio =
        ev.key.length === 1 && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !ev.repeat ? capturar() : null
    }
  }

  // Con número de ticket se busca en todas las fechas.
  function listar(numeroTicket: number | null): Promise<VentaResumen[]> {
    const filtro = numeroTicket === null ? { desde, hasta } : { numeroTicket }
    return devolucionesApi.listarVentas({ ...filtro, limite: TOPE })
  }

  async function cargarLista(numeroTicket: number | null = null): Promise<void> {
    if (numeroTicket === null && !periodoCompleto(desde, hasta)) {
      ventas = []
      cargandoLista = false
      error = 'Completá las dos fechas.'
      return
    }
    cargandoLista = true
    error = null
    try {
      ventas = await listar(numeroTicket)
    } catch (e) {
      audio.error()
      error = mensajeError(e)
    } finally {
      cargandoLista = false
    }
  }

  async function buscar(): Promise<void> {
    if (cargandoLista || enviando) return
    mensajeExito = null
    const limpio = filtroTicket.trim()
    if (limpio === '') {
      await cargarLista(null)
      return
    }
    if (!/^[0-9]+$/.test(limpio)) {
      audio.error()
      error = 'Ingresá un número de ticket válido.'
      campoBuscar?.focus()
      return
    }
    const n = Number(limpio)
    if (!Number.isSafeInteger(n) || n <= 0) {
      audio.error()
      error = 'Ingresá un número de ticket válido.'
      campoBuscar?.focus()
      return
    }
    await cargarLista(n)
  }

  function reiniciarFormularioDevolucion(det: DetalleVenta): void {
    devolucionTotal = false
    const cants: Record<number, string> = {}
    for (const it of det.itemsDevolvibles) {
      cants[it.itemId] = ''
    }
    cantidadesTexto = cants
    const trs: Record<string, string> = {}
    for (const [medio, disp] of Object.entries(det.mediosRemanentes)) {
      if (disp > 0) trs[medio] = ''
    }
    tramosTexto = trs
    motivo = ''
    pin = ''
    eleccionNC = {}
  }

  function elegirFactura(medio: string, comprobanteId: number): void {
    const actual = eleccionNC[medio]
    eleccionNC = { ...eleccionNC, [medio]: actual?.comprobanteId === comprobanteId ? { comprobanteId: null, sin: false } : { comprobanteId, sin: false } }
    error = null
  }

  function elegirSinNC(medio: string): void {
    const actual = eleccionNC[medio]
    eleccionNC = { ...eleccionNC, [medio]: actual?.sin ? { comprobanteId: null, sin: false } : { comprobanteId: null, sin: true } }
    error = null
  }

  // "Hacer nota de crédito" en una factura: abre el panel con esa factura elegida para su medio.
  function hacerNotaCredito(cid: number): void {
    const c = comprobantes.find((x) => x.id === cid)
    if (!c || !puedeDevolver || enviando) return
    devolucionTotal = false
    error = null
    mensajeExito = null
    resumenNC = null
    avisoDevolucion = null
    if (c.medio !== null) {
      eleccionNC = { ...eleccionNC, [c.medio]: { comprobanteId: c.id, sin: false } }
      const disp = mediosActivos.find((m) => m.medio === c.medio)?.disponible ?? 0
      if (disp > 0) tramosTexto = { ...tramosTexto, [c.medio]: centavosAEntrada(Math.min(c.saldoCentavos ?? 0, disp)) }
    }
    const panel = dialogo?.querySelector<HTMLElement>('[data-testid="panel-devolucion"]')
    panel?.scrollIntoView?.({ block: 'nearest' })
  }

  async function cargarComprobantes(
    ventaId: number,
    token: number = vigenciaVenta.nueva(),
    silenciosa = false,
  ): Promise<void> {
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

  const estadoFacturas = $derived<EstadoFacturas>(cargandoFacturas ? 'cargando' : errorFacturas ? 'error' : 'listo')
  const textoAvisoFacturas = $derived(avisoFacturas(estadoFacturas))

  // Si el backend pide elegir factura y no hay tarjetas en pantalla, se recarga el listado para que aparezcan.
  function recargarSiHaceFalta(e: unknown): void {
    if (e instanceof ErrorApi && detalle && debeRecargarFacturas(e.codigo, comprobantes.length)) {
      void cargarComprobantes(detalle.venta.id)
    }
  }

  function limpiarTemporizadorFacturas(): void {
    if (temporizadorFacturas !== null) clearTimeout(temporizadorFacturas)
    temporizadorFacturas = null
  }

  onDestroy(() => {
    limpiarTemporizadorFacturas()
    vigenciaVenta.invalidar()
  })

  // Imprimir y "No la quiere" son acciones explícitas del cajero (RF-55, ADR 0028).
  async function imprimirFactura(cid: number): Promise<void> {
    if (!detalle || pidiendoFactura || registrandoEntrega || enviando) return
    pidiendoFactura = true
    error = null
    mensajeExito = null
    resumenNC = null
    avisoDevolucion = null
    try {
      const r = await comprobantesApi.imprimir(detalle.venta.id, cid)
      mensajeExito = `Factura del ticket Nº ${r.numeroTicket} enviada a imprimir.`
      const ventaId = detalle.venta.id
      limpiarTemporizadorFacturas()
      temporizadorFacturas = setTimeout(() => {
        temporizadorFacturas = null
        if (detalle && detalle.venta.id === ventaId) void cargarComprobantes(ventaId)
      }, 1500)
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
    if (enviando || pidiendoFactura || registrandoEntrega) return
    ventaSeleccionadaId = id
    const token = vigenciaVenta.nueva()
    limpiarTemporizadorFacturas()
    comprobantes = []
    telefono = ''
    errorFacturas = false
    detalle = null
    cargandoDetalle = true
    error = null
    mensajeExito = null
    resumenNC = null
    avisoDevolucion = null
    try {
      const det = await devolucionesApi.detalleVenta(id)
      if (!vigenciaVenta.esVigente(token)) return
      detalle = det
      reiniciarFormularioDevolucion(det)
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

  async function confirmarDevolucion(): Promise<void> {
    if (!detalle || enviando || !puedeDevolver) return
    if (bloqueo !== null) {
      audio.error()
      error = bloqueo.mensaje
      return
    }

    const itemsPedido: Array<{ itemId: number; cantidadMilesimas: number }> = []
    if (!devolucionTotal) {
      for (const it of detalle.itemsDevolvibles) {
        if (it.disponibleMilesimas <= 0) continue
        const raw = cantidadesTexto[it.itemId] ?? ''
        const mil = parsearCantidadMilesimas(raw, it.tipo === 'PESABLE')
        if (mil === null) {
          audio.error()
          error = `Cantidad inválida para "${it.descripcion}".`
          return
        }
        if (mil > it.disponibleMilesimas) {
          audio.error()
          error = `La cantidad a devolver de "${it.descripcion}" supera lo disponible.`
          return
        }
        if (mil > 0) {
          itemsPedido.push({ itemId: it.itemId, cantidadMilesimas: mil })
        }
      }
      if (itemsPedido.length === 0) {
        audio.error()
        error = 'Ingresá al menos una cantidad a devolver o marcá devolución total.'
        return
      }
    }

    const tramosPedido: Array<{ medio: string; montoCentavos: number; comprobanteId?: number | null; sinNotaCredito?: boolean }> = []
    if (!devolucionTotal && mostrarReparto) {
      for (const m of mediosActivos) {
        const raw = (tramosTexto[m.medio] ?? '').trim()
        if (raw === '') continue
        const c = parsearCentavos(raw)
        if (c === null) {
          audio.error()
          error = `Monto inválido para ${nombreMedio(m.medio)}.`
          return
        }
        if (c === 0) continue
        const el = elecciones[m.medio]
        const sel = eleccionNC[m.medio]
        if (el?.modo === 'elegir') {
          const elegida = sel?.comprobanteId ?? null
          const factura = elegida !== null && el.candidatos.some((k) => k.comprobanteId === elegida)
          const sinNC = sel?.sin === true && el.puedeSinNotaCredito
          if (!factura && !sinNC) {
            audio.error()
            error = `Elegí la factura de ${nombreMedio(m.medio)} que anula la devolución.`
            return
          }
          tramosPedido.push({ medio: m.medio, montoCentavos: c, comprobanteId: factura ? elegida : null, sinNotaCredito: sinNC })
        } else {
          tramosPedido.push({ medio: m.medio, montoCentavos: c })
        }
      }
      if (tramosPedido.length === 0) {
        audio.error()
        error = 'Indicá cuánto devolver por cada medio de pago.'
        return
      }
    }

    const motivoLimpio = motivo.trim()
    if (motivoLimpio === '' || [...motivoLimpio].length > 500) {
      audio.error()
      error = 'Ingresá un motivo de hasta 500 caracteres para registrar la devolución.'
      campoMotivo?.focus()
      return
    }
    const pinLimpio = pin.trim()
    if (pinLimpio === '') {
      audio.error()
      error = 'Ingresá el PIN del Dueño para registrar la devolución.'
      campoPin?.focus()
      return
    }

    enviando = true
    onEnviandoChange?.(true)
    error = null
    mensajeExito = null
    try {
      const res = await devolucionesApi.registrarDevolucion(detalle.venta.id, {
        motivo: motivoLimpio,
        total: devolucionTotal,
        items: itemsPedido,
        tramos: armarTramos(tramosPedido),
        pin: pinLimpio,
      })
      const detActualizado = await devolucionesApi.detalleVenta(detalle.venta.id)
      detalle = detActualizado
      reiniciarFormularioDevolucion(detActualizado)
      const nTicket = filtroTicket.trim() !== '' && /^[0-9]+$/.test(filtroTicket.trim()) ? Number(filtroTicket.trim()) : null
      if (nTicket !== null || periodoCompleto(desde, hasta)) ventas = await listar(nTicket)
      mensajeExito = `Devolución registrada por ${formatearPantalla(res.devolucion.montoCentavos)}.`
      resumenNC = resumenNotasCredito(res.notasCredito)
      avisoDevolucion = res.aviso
      if (res.notasCredito.length > 0) {
        const ventaId = detalle.venta.id
        await cargarComprobantes(ventaId)
        limpiarTemporizadorFacturas()
        temporizadorFacturas = setTimeout(() => {
          temporizadorFacturas = null
          if (detalle && detalle.venta.id === ventaId) void cargarComprobantes(ventaId, undefined, true)
        }, 1500)
      }
      onDevolucionRegistrada?.(res)
    } catch (e) {
      audio.error()
      error = mensajeError(e)
      recargarSiHaceFalta(e)
    } finally {
      enviando = false
      onEnviandoChange?.(false)
    }
  }

  export async function confirmar(): Promise<void> {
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
    if (detalle !== null && puedeDevolver) {
      await confirmarDevolucion()
      return
    }
    if (detalle === null && ventas.length > 0) {
      await seleccionarVenta(ventas[0].id)
    }
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    dialogo?.focus()
    void cargarLista(null)
    return () => {
      onEnviandoChange?.(false)
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  function nombreMedio(medio: string): string {
    if (medio === 'EFECTIVO') return 'Efectivo'
    if (medio === 'TRANSFERENCIA') return 'Transferencia'
    if (medio === 'QR') return 'QR'
    if (medio === 'TARJETA') return 'Tarjeta'
    if (medio === 'FIADO') return 'Fiado'
    return medio
  }
</script>

{#snippet eleccionFactura(medio: string)}
  {@const el = elecciones[medio]}
  {@const sel = eleccionNC[medio]}
  {#if el && el.modo === 'elegir'}
    <div data-testid="nc-eleccion-{medio}" class="mt-2 space-y-2">
      <p class="text-xs font-semibold text-slate-700">¿Qué factura anula?</p>
      {#each el.candidatos as k (k.comprobanteId)}
        {@const f = comprobantes.find((x) => x.id === k.comprobanteId)}
        <button
          type="button"
          data-testid="nc-factura-{medio}-{k.comprobanteId}"
          aria-pressed={sel?.comprobanteId === k.comprobanteId}
          class="min-h-11 w-full rounded-lg border-2 px-3 py-2 text-left text-sm font-semibold {sel?.comprobanteId === k.comprobanteId
            ? 'border-slate-900 bg-amber-100'
            : 'border-slate-300 bg-white'}"
          tabindex="-1"
          disabled={enviando}
          onclick={() => elegirFactura(medio, k.comprobanteId)}
        >
          Factura C {f?.numero != null ? `${String(f.puntoVenta).padStart(5, '0')}-${String(f.numero).padStart(8, '0')}` : ''}
          <span class="block font-normal text-slate-700">
            Pago {formatearPantalla(k.montoCentavos)} · Saldo {formatearPantalla(k.saldoCentavos)}
          </span>
        </button>
      {/each}
      {#if el.puedeSinNotaCredito}
        <button
          type="button"
          data-testid="nc-sin-{medio}"
          aria-pressed={sel?.sin === true}
          class="min-h-11 w-full rounded-lg border-2 px-3 py-2 text-left text-sm font-semibold {sel?.sin
            ? 'border-slate-900 bg-amber-100'
            : 'border-slate-300 bg-white'}"
          tabindex="-1"
          disabled={enviando}
          onclick={() => elegirSinNC(medio)}
        >
          Sin nota de crédito
          <span class="block font-normal text-slate-700">Para el pago que no se facturó (hasta {formatearPantalla(el.maxSinNotaCreditoCentavos)})</span>
        </button>
      {/if}
    </div>
  {:else if el && el.modo === 'automatica'}
    <p data-testid="nc-auto-{medio}" class="mt-1 text-xs text-slate-600">Se anula con su factura.</p>
  {/if}
{/snippet}

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    class="flex max-h-[92vh] w-full max-w-5xl flex-col rounded-xl bg-white p-6 shadow-xl outline-none"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-consultar-ventas"
    tabindex="-1"
    bind:this={dialogo}
    onkeydown={alTeclearModal}
  >
    <div class="flex items-baseline justify-between gap-2">
      <h2 id="titulo-consultar-ventas" class="text-2xl font-bold text-slate-900">Consultar ventas</h2>
      <span class="text-sm text-slate-500">Esc cerrar</span>
    </div>

    {#if error}
      <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
    {/if}
    {#if resumenNC}
      <p data-testid="resumen-nc" class="mt-3 rounded-lg bg-emerald-50 px-4 py-2 font-medium text-emerald-800" role="status">{resumenNC}</p>
    {/if}
    {#if avisoDevolucion}
      <p data-testid="aviso-devolucion" class="mt-3 rounded-lg bg-amber-50 px-4 py-2 font-medium text-amber-900" role="status">{avisoDevolucion}</p>
    {/if}
    {#if mensajeExito}
      <p class="mt-3 rounded-lg bg-emerald-50 px-4 py-2 font-medium text-emerald-800" role="status">{mensajeExito}</p>
    {/if}

    <div class="mt-4 flex flex-wrap items-end gap-3">
      <FiltroPeriodo id="ventas" bind:desde bind:hasta />
      <div class="w-56">
        <label class="block text-sm font-medium text-slate-700" for="ventas-buscar-ticket">Buscar Nº de ticket</label>
        <input
          id="ventas-buscar-ticket"
          bind:this={campoBuscar}
          value={filtroTicket}
          oninput={(ev) => {
            const v = (ev.currentTarget as HTMLInputElement).value
            if (restaurarSiRafaga(ev, (s) => v === s.filtroTicket)) return
            filtroTicket = v
            error = null
          }}
          class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-lg"
          type="text"
          inputmode="numeric"
          autocomplete="off"
          placeholder="Ej: 15"
        />
      </div>
      <button
        type="button"
        class="rounded-lg bg-slate-900 px-4 py-2.5 text-base font-semibold text-white disabled:opacity-60"
        tabindex="-1"
        disabled={cargandoLista || enviando}
        onclick={() => void buscar()}
      >
        Buscar
      </button>
      {#if filtroTicket.trim() !== ''}
        <button
          type="button"
          class="rounded-lg border border-slate-300 px-3 py-2.5 text-base text-slate-700"
          tabindex="-1"
          disabled={cargandoLista || enviando}
          onclick={() => {
            filtroTicket = ''
            void cargarLista(null)
          }}
        >
          Quitar número
        </button>
      {/if}
    </div>

    <div class="mt-4 grid min-h-0 flex-1 grid-cols-1 gap-4 overflow-hidden md:grid-cols-[20rem_minmax(0,1fr)]">
      <div class="flex min-h-0 flex-col overflow-hidden rounded-lg border border-slate-200">
        <div class="border-b bg-slate-50 px-3 py-2 text-sm font-semibold text-slate-600">Ventas</div>
        <div class="min-h-0 flex-1 overflow-y-auto">
          {#if cargandoLista}
            <p class="px-4 py-6 text-center text-slate-500">Cargando ventas…</p>
          {:else if ventas.length === 0}
            <p class="px-4 py-6 text-center text-slate-600">No hay ventas para mostrar.</p>
          {:else}
            <ul class="divide-y divide-slate-100">
              {#each ventas as v (v.id)}
                {@const seleccionada = v.id === ventaSeleccionadaId}
                <li>
                  <button
                    type="button"
                    data-testid="venta-fila"
                    data-estado={v.estado}
                    data-venta-id={v.id}
                    class="w-full px-3 py-2.5 text-left transition {seleccionada ? 'bg-amber-100' : 'hover:bg-slate-50'}"
                    onclick={() => void seleccionarVenta(v.id)}
                  >
                    <div class="flex items-baseline justify-between gap-2">
                      <span class="font-bold text-slate-900">Ticket #{v.numeroTicket}</span>
                      <span class="font-bold text-slate-900">{formatearPantalla(v.totalFinalCentavos)}</span>
                    </div>
                    <div class="mt-0.5 flex items-center justify-between gap-2 text-xs text-slate-600">
                      <span>{fechaHora.format(new Date(v.fechaHora))}</span>
                      <span class="rounded bg-slate-200 px-1.5 py-0.5 font-medium text-slate-800">{textoEstadoVenta(v.estado)}</span>
                    </div>
                    {#if v.clienteNombre}
                      <p class="mt-0.5 truncate text-xs text-slate-600">Cliente: {v.clienteNombre}</p>
                    {/if}
                  </button>
                </li>
              {/each}
            </ul>
            {#if ventas.length >= TOPE}
              <p class="border-t bg-amber-50 px-3 py-2 text-sm text-amber-900">
                Se ven las {TOPE} más recientes. Buscá por número o achicá las fechas.
              </p>
            {/if}
          {/if}
        </div>
      </div>

      <div class="flex min-h-0 flex-col overflow-y-auto rounded-lg border border-slate-200 p-4">
        {#if cargandoDetalle}
          <p class="py-10 text-center text-slate-500">Cargando detalle de la venta…</p>
        {:else if !detalle}
          <p class="py-10 text-center text-slate-500">Elegí una venta de la lista para ver su detalle o registrar una devolución.</p>
        {:else}
          <div data-testid="venta-detalle" class="space-y-4">
            <div class="flex flex-wrap items-center justify-between gap-3 border-b pb-3">
              <div>
                <h3 class="text-xl font-bold text-slate-900">Ticket #{detalle.venta.numeroTicket}</h3>
                <p class="text-sm text-slate-600">
                  {fechaHora.format(new Date(detalle.venta.fechaHora))}
                  {#if detalle.venta.cliente}
                    · Cliente: <span class="font-semibold text-slate-800">{detalle.venta.cliente.nombre}</span>
                  {/if}
                </p>
              </div>
              <span
                data-testid="venta-detalle-estado"
                class="rounded-full px-3 py-1 text-sm font-bold {detalle.venta.estado === 'Anulada'
                  ? 'bg-red-100 text-red-800'
                  : detalle.venta.estado === 'DevueltaParcial'
                    ? 'bg-amber-100 text-amber-900'
                    : 'bg-emerald-100 text-emerald-800'}"
              >
                {textoEstadoVenta(detalle.venta.estado)}
              </span>
              <button
                type="button"
                data-testid="btn-reimprimir"
                class="rounded-lg border border-slate-300 px-3 py-2 text-base font-semibold text-slate-800 disabled:opacity-60"
                tabindex="-1"
                disabled={enviando}
                onclick={() => detalle && reimprimirDesdeBoton(detalle.venta.id)}
              >
                Reimprimir ({teclaReimprimir})
              </button>
            </div>

            <dl class="grid grid-cols-3 gap-3 rounded-lg bg-slate-50 p-3 text-sm">
              <div>
                <dt class="text-slate-500">Total venta</dt>
                <dd class="text-lg font-bold text-slate-900">{formatearPantalla(detalle.venta.totalFinalCentavos)}</dd>
              </div>
              <div>
                <dt class="text-slate-500">Remanente</dt>
                <dd class="text-lg font-bold text-slate-900">{formatearPantalla(detalle.remanenteCentavos)}</dd>
              </div>
              <div>
                <dt class="text-slate-500">Pagos</dt>
                <dd class="font-medium text-slate-800">
                  {detalle.pagos.map((p) => `${nombreMedio(p.medio)} ${formatearPantalla(p.montoCentavos)}`).join(' · ')}
                </dd>
              </div>
            </dl>

            {#if comprobantes.length > 0 || errorFacturas}
              <div class="space-y-2">
                <div class="max-w-xs">
                  <label class="block text-sm font-medium text-slate-700" for="factura-telefono">Teléfono</label>
                  <input
                    id="factura-telefono"
                    value={telefono}
                    oninput={(ev) => {
                      const v = (ev.currentTarget as HTMLInputElement).value
                      if (restaurarSiRafaga(ev, (s) => v === s.telefono)) return
                      telefono = v
                    }}
                    class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-base"
                    type="tel"
                    maxlength="30"
                    autocomplete="off"
                  />
                </div>
                <ComprobantesVenta
                  {comprobantes}
                  errorCarga={errorFacturas}
                  botonReintentar={!puedeDevolver}
                  alReintentar={() => detalle && void cargarComprobantes(detalle.venta.id)}
                  telefono={telefono}
                  ocupado={pidiendoFactura || enviando || registrandoEntrega}
                  alImprimir={(cid) => void imprimirFactura(cid)}
                  alWhatsApp={(cid) => void registrarEntrega(cid, 'DIGITAL')}
                  alRechazar={(cid) => void registrarEntrega(cid, 'RECHAZADO')}
                  alHacerNotaCredito={puedeDevolver ? hacerNotaCredito : undefined}
                />
              </div>
            {/if}

            {#if detalle.devoluciones.length > 0}
              <div class="rounded-lg border border-slate-200 p-3">
                <p class="text-sm font-semibold text-slate-700">Devoluciones registradas</p>
                <ul class="mt-1 space-y-1 text-sm text-slate-600">
                  {#each detalle.devoluciones as dev (dev.id)}
                    <li>
                      {fechaHora.format(new Date(dev.fechaHora))} · {formatearPantalla(dev.montoCentavos)} — {dev.motivo}
                    </li>
                  {/each}
                </ul>
              </div>
            {/if}

            {#if puedeDevolver}
              <div data-testid="panel-devolucion" class="space-y-4 rounded-lg border border-slate-200 p-4">
                <h4 class="text-lg font-semibold text-slate-900">Registrar devolución</h4>
                {#if textoAvisoFacturas}
                  <div data-testid="aviso-facturas" class="flex flex-wrap items-center gap-3 rounded-lg bg-amber-50 px-4 py-3 font-semibold text-amber-900" role="status">
                    <span>{textoAvisoFacturas}</span>
                    {#if estadoFacturas === 'error'}
                      <button
                        type="button"
                        data-testid="btn-reintentar-facturas"
                        tabindex="-1"
                        class="min-h-[44px] rounded-lg border border-amber-700 bg-white px-4 py-2 text-base font-semibold text-amber-900"
                        onclick={() => detalle && void cargarComprobantes(detalle.venta.id)}
                      >
                        Reintentar
                      </button>
                    {/if}
                  </div>
                {/if}
                {#if bloqueo}
                  <p data-testid="nc-bloqueo" class="rounded-lg bg-amber-50 px-4 py-3 font-semibold text-amber-900" role="alert">{bloqueo.mensaje}</p>
                {/if}

                <div class="flex items-center gap-2">
                  <input
                    id="devolucion-total"
                    type="checkbox"
                    data-testid="devolucion-total"
                    class="h-5 w-5"
                    checked={devolucionTotal}
                    onchange={(ev) => {
                      devolucionTotal = (ev.currentTarget as HTMLInputElement).checked
                      error = null
                    }}
                  />
                  <label class="text-base font-medium text-slate-800" for="devolucion-total">
                    Devolución total (anular venta)
                  </label>
                </div>

                <div class="overflow-x-auto">
                  <table class="w-full border-collapse text-sm">
                    <thead>
                      <tr class="border-b bg-slate-50 text-left text-slate-600">
                        <th class="px-2 py-2">Ítem</th>
                        <th class="px-2 py-2 text-right">Disp.</th>
                        <th class="px-2 py-2 text-right">Valor</th>
                        <th class="px-2 py-2 text-right">Devolver</th>
                      </tr>
                    </thead>
                    <tbody>
                      {#each detalle.itemsDevolvibles as it (it.itemId)}
                        <tr data-testid="devolucion-item" class="border-b last:border-b-0">
                          <td class="px-2 py-2 font-medium text-slate-900">{it.descripcion}</td>
                          <td class="px-2 py-2 text-right text-slate-600">
                            {it.tipo === 'PESABLE' ? formatearKg(it.disponibleMilesimas) : formatearCantidadEntera(it.disponibleMilesimas)}
                          </td>
                          <td class="px-2 py-2 text-right text-slate-800">{formatearPantalla(it.valorTotalCentavos)}</td>
                          <td class="px-2 py-2 text-right">
                            <input
                              type="text"
                              inputmode="decimal"
                              data-testid="devolucion-item-cantidad"
                              disabled={devolucionTotal || it.disponibleMilesimas <= 0 || enviando}
                              value={cantidadesTexto[it.itemId] ?? ''}
                              oninput={(ev) => {
                                const v = (ev.currentTarget as HTMLInputElement).value
                                if (restaurarSiRafaga(ev, (s) => v === (s.cantidadesTexto[it.itemId] ?? ''))) return
                                cantidadesTexto = { ...cantidadesTexto, [it.itemId]: v }
                                error = null
                              }}
                              class="w-24 rounded border border-slate-400 px-2 py-1 text-right text-base disabled:bg-slate-100"
                              placeholder="0"
                              aria-label="Cantidad a devolver de {it.descripcion}"
                            />
                          </td>
                        </tr>
                      {/each}
                    </tbody>
                  </table>
                </div>

                {#if !devolucionTotal && mostrarReparto}
                  <div class="rounded-lg bg-slate-50 p-3">
                    <p class="text-sm font-medium text-slate-700">Reparto por medio de pago</p>
                    <div class="mt-2 grid grid-cols-2 gap-3">
                      {#each mediosActivos as m (m.medio)}
                        <div>
                          <label class="block text-xs font-medium text-slate-600" for="tramo-{m.medio}">
                            {nombreMedio(m.medio)} (máx. {formatearPantalla(m.disponible)})
                          </label>
                          <input
                            id="tramo-{m.medio}"
                            type="text"
                            inputmode="decimal"
                            value={tramosTexto[m.medio] ?? ''}
                            oninput={(ev) => {
                              const v = (ev.currentTarget as HTMLInputElement).value
                              if (restaurarSiRafaga(ev, (s) => v === (s.tramosTexto[m.medio] ?? ''))) return
                              tramosTexto = { ...tramosTexto, [m.medio]: v }
                              error = null
                            }}
                            class="mt-1 w-full rounded border border-slate-400 px-2 py-1.5 text-right text-base"
                            placeholder="0"
                          />
                          {@render eleccionFactura(m.medio)}
                        </div>
                      {/each}
                    </div>
                  </div>
                {/if}

                <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                  <div>
                    <label class="block text-sm font-medium text-slate-700" for="devolucion-motivo">Motivo</label>
                    <input
                      id="devolucion-motivo"
                      bind:this={campoMotivo}
                      value={motivo}
                      oninput={(ev) => {
                        const v = (ev.currentTarget as HTMLInputElement).value
                        if (restaurarSiRafaga(ev, (s) => v === s.motivo)) return
                        motivo = v
                        error = null
                      }}
                      class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-base"
                      type="text"
                      maxlength="500"
                      autocomplete="off"
                    />
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-slate-700" for="devolucion-pin">PIN del Dueño</label>
                    <input
                      id="devolucion-pin"
                      bind:this={campoPin}
                      value={pin}
                      oninput={(ev) => {
                        const v = (ev.currentTarget as HTMLInputElement).value
                        if (restaurarSiRafaga(ev, (s) => v === s.pin)) return
                        pin = v
                        error = null
                      }}
                      class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-base"
                      type="password"
                      inputmode="numeric"
                      autocomplete="off"
                    />
                  </div>
                </div>

                <div class="flex justify-end">
                  <button
                    type="button"
                    data-testid="btn-confirmar-devolucion"
                    class="rounded-lg bg-slate-900 px-4 py-2.5 text-base font-semibold text-white hover:bg-slate-800 disabled:opacity-60"
                    tabindex="-1"
                    disabled={enviando || bloqueo !== null}
                    onclick={() => void confirmarDevolucion()}
                  >
                    {enviando ? 'Registrando…' : 'Confirmar devolución'}
                  </button>
                </div>
              </div>
            {/if}
          </div>
        {/if}
      </div>
    </div>

    <div class="mt-4 flex justify-end gap-3">
      <a
        class="inline-flex min-h-11 items-center rounded-lg border border-slate-300 px-4 py-2 text-lg font-medium text-slate-800 hover:bg-slate-50"
        href="#/facturacion-pendiente"
        tabindex="-1"
        aria-disabled={enviando}
        onclick={(ev) => {
          if (enviando) ev.preventDefault()
        }}
        data-testid="ir-facturacion-pendiente"
      >
        Facturación pendiente
      </a>
      <button
        type="button"
        class="rounded-lg px-4 py-2 text-lg disabled:opacity-60"
        tabindex="-1"
        disabled={enviando}
        onclick={onCerrar}
      >
        Cerrar (Esc)
      </button>
    </div>
  </div>
</div>
