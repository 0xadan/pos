<script lang="ts">
  // Modal de cobro de cuenta corriente (Alt+W; RF-21, RF-44, RN-15, RN-22, CP-29). Modo MODAL (el lector se
  // ignora). Enter confirma el cobro (o elige el primero del buscador), Esc / Alt+V cierran. Plan T-PC1-15.
  // T-DIS-05, tanda 6: como el lienzo CobroCuenta (tarjeta con «Cambiar», «Paga ahora» con formato, chips «Con»,
  // teclado numérico, «✓ Queda al día.», botón «$X ✓»); lo que el lienzo no dibuja (efectivo recibido y vuelto,
  // cuenta de cobro, tarjeta Manual, receptor, nota, resumen con WhatsApp) sigue con el mismo estilo.
  // T-DIS-12 (propuesta 0058): es el único modal de cobro de cuenta. La ficha del cliente (Gestión) lo abre con el cliente
  // fijo (`clienteFijo`: sin «Cambiar») y le pone las teclas y la ventanita del PIN (components/clientes/ModalCobroCuenta).
  import { parsearCuotas } from '../lib/tramosCobro'
  import Candado from './configuracion/Candado.svelte'
  import ErrorCarga from './caja/ErrorCarga.svelte'
  import Segmentado from './marco/Segmentado.svelte'
  import CondicionIva from './cobro/CondicionIva.svelte'
  import { onMount } from 'svelte'
  import { ErrorApi } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteClientesApi, type AptitudCobroCC, type Deudor, type ResultadoCobroCC } from '../lib/clientesApi'
  import { crearConsultorAptitudCC, estadoReceptorCC, precargarReceptorCC, receptorAEnviarCC } from '../lib/receptorCobroCC'
  import { CODIGO_FALTA_RECEPTOR, TIPOS_DOCUMENTO, cuentasParaMedio, type CondicionIvaOpcion } from '../lib/cobro'
  import type { CuentaCobro } from '../lib/cuentasApi'
  import { formatearPantalla } from '../lib/dinero'
  import { centavosDeEntradaCC, entradaDeCentavosCC, filtrarDeudoresCC, lineaSaldoCC, vueltoTextoCC } from '../lib/cobroCuentaVista'
  import { entradaDesdeTexto, formatearEntrada } from '../lib/montoEntrada'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { aplicarTeclaNumerica, type TeclaNumerica } from '../lib/tecladoNumerico'
  import { esEstadoPanelCC, type PedidoGuardado } from '../lib/cobroCuentaPendiente'
  import { crearFlujoCobroCC, mensajeErrorCC } from '../stores/flujoCobroCC.svelte'
  import { operador } from '../stores/operador.svelte'
  import { irA } from '../stores/ruta.svelte'
  import { api } from '../stores/sesion.svelte'
  import { ventanaPin } from '../stores/ventanaPin.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import MarcoCobro from './cobro/MarcoCobro.svelte'
  import BuscadorClienteCC from './cobrocc/BuscadorClienteCC.svelte'
  import ChipsCC from './cobrocc/ChipsCC.svelte'
  import RecibidoVueltoCC from './cobrocc/RecibidoVueltoCC.svelte'
  import PanelCobroCC from './cobrocc/PanelCobroCC.svelte'
  import PiePanelCobroCC from './cobrocc/PiePanelCobroCC.svelte'
  import TarjetaClienteCC from './cobrocc/TarjetaClienteCC.svelte'
  import TecladoNumerico from './marco/TecladoNumerico.svelte'

  let {
    clientePreseleccionadoId = null,
    cuentas = [],
    onCobrado,
    onEnviandoChange,
    onCerrar,
    clienteFijo = false,
    onVerCuenta,
  }: {
    clientePreseleccionadoId?: number | null
    /** Cuentas de cobro activas (T-PC3-04: Alt+W con medio digital en modo Manual, RF-77). */
    cuentas?: CuentaCobro[]
    onCobrado: (res: ResultadoCobroCC) => Promise<void> | void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
    /** Cobro desde la ficha de un cliente: se cobra solo a `clientePreseleccionadoId` y no se puede cambiar. */
    clienteFijo?: boolean
    /** «Ver cuenta» tras el 409: en la ficha ya está abierta, así que la relee en vez de navegar. */
    onVerCuenta?: (clienteId: number | null) => void
  } = $props()

  const OPCIONES_DOC = TIPOS_DOCUMENTO.map((d) => ({ id: String(d.tipo), nombre: d.nombre }))
  const clientesApi = crearClienteClientesApi(api)
  const audio = crearAudioWeb()
  // Cobro sin pagos dobles (T-PC6-15): clave en memoria, pendiente guardado antes de cada envío, estados del panel.
  const flujo = crearFlujoCobroCC({
    registrarPago: (id, p) => clientesApi.registrarPago(id, p),
    alCobrar: (res) => onCobrado(res),
    pedirPin: (p) => ventanaPin.pedir(p),
    exigePin: (m) => m !== 'EFECTIVO' && operador.estado.rol === 'CAJERO',
  })
  /** Mientras se envía, todo apagado (la ✕ y Esc también). */
  const enviando = $derived(flujo.cobrando)

  let campoMonto: HTMLInputElement | undefined = $state()
  let campoRecibido: HTMLInputElement | undefined = $state()
  let campoBuscar: HTMLInputElement | undefined = $state()
  /** Campo al que escribe el teclado en pantalla (el último de los dos montos que tuvo el foco). */
  let campoTeclado = $state<'monto' | 'recibido'>('monto')
  let buscando = $state(false)
  let textoBuscar = $state('')

  let deudores = $state<Deudor[]>([])
  let cargando = $state(true)
  let clienteIdStr = $state('')
  /** Montos como «entrada» canónica en pesos ("12500", "1234,5"); se muestran con formato y se mandan en centavos. */
  let entradaMonto = $state('')
  let entradaRecibido = $state('')
  let textoNota = $state('')
  type MedioCC = 'EFECTIVO' | 'TRANSFERENCIA' | 'QR' | 'TARJETA'
  let medio = $state<MedioCC>('EFECTIVO')
  // Un medio digital a mano con el Cajero pide el PIN del Dueño (RN-21): solo entonces va el candado.
  const conCandado = $derived(medio !== 'EFECTIVO' && operador.estado.rol === 'CAJERO')
  let cuentaIdStr = $state('')
  let textoMarca = $state('')
  let textoCuotas = $state('1')
  let textoLote = $state('')
  let textoCupon = $state('')
  const MEDIOS: Array<{ id: MedioCC; nombre: string }> = [
    { id: 'EFECTIVO', nombre: 'Efectivo' },
    { id: 'TRANSFERENCIA', nombre: 'Transferencia' },
    { id: 'QR', nombre: 'QR' },
    { id: 'TARJETA', nombre: 'Tarjeta' },
  ]
  // Receptor de la factura (T-PC3-12, RN-09, RN-11): el bloque aparece según la aptitud o ante falta_receptor.
  let aptitud = $state<AptitudCobroCC | null>(null)
  let faltaReceptor = $state(false)
  let docTipo = $state<80 | 86 | 96>(96)
  let docNro = $state('')
  let condicionIva = $state('5')
  let condiciones = $state<CondicionIvaOpcion[]>([])
  let condicionesPedidas = false
  const consultor = crearConsultorAptitudCC(clientesApi)
  const estadoReceptor = $derived(estadoReceptorCC({ medio, aptitud, faltaReceptor }))
  const receptorEnvio = $derived(
    receptorAEnviarCC(estadoReceptor, { docTipo, docNro, condicionIva: Number(condicionIva) || 5 }),
  )
  const cuentasDelMedio = $derived(medio === 'EFECTIVO' ? [] : cuentasParaMedio(cuentas, medio))
  const mediosVisibles = $derived(
    MEDIOS.filter((m) => m.id === 'EFECTIVO' || cuentasParaMedio(cuentas, m.id).length > 0),
  )

  function elegirMedio(m: MedioCC): void {
    medio = m
    error = null
    faltaReceptor = false
    const lista = m === 'EFECTIVO' ? [] : cuentasParaMedio(cuentas, m)
    cuentaIdStr = lista.length > 0 ? String(lista[0].id) : ''
  }
  let error = $state<string | null>(null)

  const deudorSeleccionado = $derived(deudores.find((d) => String(d.cliente.id) === clienteIdStr) ?? null)
  const deudoresFiltrados = $derived(filtrarDeudoresCC(deudores, textoBuscar))
  const montoCentavos = $derived(centavosDeEntradaCC(entradaMonto))
  const recibidoCentavos = $derived(centavosDeEntradaCC(entradaRecibido))
  const lineaSaldo = $derived(
    deudorSeleccionado === null ? null : lineaSaldoCC(deudorSeleccionado.cliente.saldoCentavos, montoCentavos),
  )
  // Cabecera de la derecha (lienzo CobroCuenta): el medio elegido o «Cambiar cliente» con el buscador abierto.
  const subtitulo = $derived(
    esEstadoPanelCC(flujo.estado) && flujo.pendiente !== null
      ? flujo.pendiente.nombreMedio
      : cargando || deudores.length === 0
        ? ''
        : buscando
          ? 'Cambiar cliente'
          : (MEDIOS.find((m) => m.id === medio)?.nombre ?? ''),
  )
  const totalTexto = $derived(montoCentavos !== null && montoCentavos > 0 ? formatearPantalla(montoCentavos) : '$0')

  const vueltoTexto = $derived(vueltoTextoCC(montoCentavos, recibidoCentavos))

  /** Escribe en un campo de monto con formato (el cursor queda al final). */
  // RN-15: una ráfaga del lector en cualquier campo (monto, recibido, tarjeta, documento, nota) se deshace con el
  // error que había, como en el cobro.
  type CamposCC = { monto: string; recibido: string; nota: string; marca: string; cuotas: string; lote: string; cupon: string; doc: string; error: string | null }
  const guarda = crearGuardaRafaga<CamposCC>({
    capturar: () => ({
      monto: entradaMonto,
      recibido: entradaRecibido,
      nota: textoNota,
      marca: textoMarca,
      cuotas: textoCuotas,
      lote: textoLote,
      cupon: textoCupon,
      doc: docNro,
      error,
    }),
    aplicar: (p) => {
      entradaMonto = p.monto
      entradaRecibido = p.recibido
      textoNota = p.nota
      textoMarca = p.marca
      textoCuotas = p.cuotas
      textoLote = p.lote
      textoCupon = p.cupon
      docNro = p.doc
      error = p.error
    },
    esDeRafaga,
  })

  /** Campos de texto con bind:value: si el input es la vuelta atrás de una ráfaga, se restaura todo. */
  function alEscribirTexto(ev: Event): void {
    if (guarda.restaurarSi(ev, () => true)) return
    error = null
  }

  function alEscribir(ev: Event & { currentTarget: HTMLInputElement }, campo: 'monto' | 'recibido'): void {
    if (guarda.restaurarSi(ev, () => true)) {
      ev.currentTarget.value = formatearEntrada(campo === 'monto' ? entradaMonto : entradaRecibido)
      return
    }
    const e = entradaDesdeTexto(ev.currentTarget.value)
    if (campo === 'monto') entradaMonto = e
    else entradaRecibido = e
    ev.currentTarget.value = formatearEntrada(e)
    error = null
  }

  function alTecla(t: TeclaNumerica): void {
    error = null
    if (campoTeclado === 'recibido' && medio === 'EFECTIVO') entradaRecibido = aplicarTeclaNumerica(entradaRecibido, t)
    else entradaMonto = aplicarTeclaNumerica(entradaMonto, t)
  }

  function abrirBuscador(): void {
    if (buscando) {
      cerrarBuscador()
      return
    }
    textoBuscar = ''
    buscando = true
    queueMicrotask(() => campoBuscar?.focus())
  }

  function cerrarBuscador(): void {
    buscando = false
    textoBuscar = ''
    queueMicrotask(() => campoMonto?.focus())
  }

  /** Esc / Alt+V con el buscador abierto: cierra solo el buscador (true); sin buscador, false y la caja cierra el cobro. */
  export function volverDelBuscador(): boolean {
    if (!buscando) return false
    cerrarBuscador()
    return true
  }

  function elegirDeudor(id: number): void {
    seleccionarDeudor(String(id))
    cerrarBuscador()
  }

  function seleccionarDeudor(idStr: string): void {
    clienteIdStr = idStr
    error = null
    faltaReceptor = false
    const d = deudores.find((x) => String(x.cliente.id) === idStr)
    if (d) entradaMonto = entradaDeCentavosCC(d.cliente.saldoCentavos)
    const pre = precargarReceptorCC(d?.cliente.docNro ?? null)
    docTipo = pre?.docTipo ?? 96
    docNro = pre?.docNro ?? ''
    condicionIva = '5'
    // Lo cargado era de otro cliente: no pasa al nuevo.
    entradaRecibido = ''
    textoNota = ''
    textoMarca = ''
    textoCuotas = '1'
    textoLote = ''
    textoCupon = ''
    // Otra pestaña o la ficha pudieron dejar un cobro sin resolver de este cliente: se revisa, no se pisa.
    if (d && flujo.estado === 'formulario' && flujo.hayPendiente(d.cliente.id)) void flujo.revisar(d.cliente.id)
  }

  let fallaCarga = $state(false)

  async function cargarDeudores(): Promise<void> {
    cargando = true
    fallaCarga = false
    error = null
    try {
      const lista = await clientesApi.listarDeudores(0)
      // Con el cliente fijo (ficha) solo cuenta ese cliente: si ya no debe, no se cae en otro por defecto.
      deudores = clienteFijo ? lista.filter((d) => d.cliente.id === clientePreseleccionadoId) : lista
      if (deudores.length > 0) {
        const pre =
          clientePreseleccionadoId !== null
            ? deudores.find((d) => d.cliente.id === clientePreseleccionadoId)
            : undefined
        const inicial = pre ?? deudores[0]
        seleccionarDeudor(String(inicial.cliente.id))
      } else {
        clienteIdStr = ''
      }
    } catch (e) {
      error = mensajeErrorCC(e)
      fallaCarga = true
    } finally {
      cargando = false
    }
  }

  // Consulta de aptitud al cambiar cliente, medio o monto (respuestas viejas descartadas); sin ella manda el backend.
  $effect(() => {
    const id = deudorSeleccionado?.cliente.id ?? 0
    const m = medio
    const monto = montoCentavos ?? 0
    if (id === 0 || m === 'EFECTIVO' || monto <= 0) {
      void consultor.consultar(id, 'EFECTIVO', 0)
      aptitud = null
      return
    }
    aptitud = null
    faltaReceptor = false
    void consultor.consultar(id, m, monto).then((a) => {
      if (a !== null) {
        aptitud = a
        faltaReceptor = false
      }
    })
  })

  // Condiciones frente al IVA: una sola vez, al mostrarse el bloque; sin ellas queda Consumidor Final.
  $effect(() => {
    if (!estadoReceptor.visible || condicionesPedidas) return
    condicionesPedidas = true
    api
      .pedir<{ condiciones: CondicionIvaOpcion[] | null }>('GET', '/api/fiscal/condiciones-iva')
      .then((r) => (condiciones = r.condiciones ?? []))
      .catch(() => {
        condicionesPedidas = false
      })
  })

  $effect(() => {
    onEnviandoChange?.(flujo.enviandoRed)
  })

  // El rechazo vuelve al formulario con su mensaje; la duda y la clave repetida suenan como error.
  $effect(() => {
    const m = flujo.mensaje
    if (flujo.estado !== 'formulario' || m === null) return
    const e = flujo.ultimoError
    audio.error()
    if (e instanceof ErrorApi && e.codigo === CODIGO_FALTA_RECEPTOR && medio !== 'EFECTIVO') {
      faltaReceptor = true
      error = 'Pedí DNI, CUIT o CUIL del cliente.'
    } else {
      error = m
    }
    flujo.limpiarMensaje()
  })
  $effect(() => {
    if (flujo.estado === 'incierto' || flujo.estado === 'otrosDatos') audio.error()
  })

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    // Con un cobro sin resolver (del cliente elegido, o de cualquiera si no hay): «Revisando» antes de dejar cobrar.
    const pendienteDe = clientePreseleccionadoId !== null
      ? (flujo.hayPendiente(clientePreseleccionadoId) ? clientePreseleccionadoId : null)
      : flujo.primerClienteConPendiente()
    if (pendienteDe !== null) void flujo.revisar(pendienteDe)
    void cargarDeudores().then(() => campoMonto?.focus())
    return () => {
      onEnviandoChange?.(false)
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  /** «Ver cuenta» tras el 409: abre la ficha del cliente y deja el ticket como está (el pendiente se borra recién acá). */
  function verCuenta(): void {
    const id = flujo.verCuenta()
    onCerrar()
    if (onVerCuenta) onVerCuenta(id)
    else if (id !== null) irA(`#/clientes/${id}`)
  }

  export async function confirmar(): Promise<void> {
    switch (flujo.estado) {
      case 'registrado':
      case 'yaRegistrado':
        onCerrar()
        return
      case 'incierto':
        await flujo.reintentar()
        return
      case 'otrosDatos':
        verCuenta()
        return
      case 'revisando':
        return
    }
    if (cargando) return
    if (enviando) return
    if (buscando) {
      const primero = deudoresFiltrados[0]
      if (primero === undefined) {
        audio.error()
        return
      }
      elegirDeudor(primero.cliente.id)
      return
    }
    if (deudorSeleccionado === null) {
      audio.error()
      error = 'Elegí un cliente con deuda.'
      return
    }
    if (montoCentavos === null || montoCentavos <= 0) {
      audio.error()
      error = 'Ingresá un monto mayor a $0.'
      return
    }
    if (montoCentavos > deudorSeleccionado.cliente.saldoCentavos) {
      audio.error()
      error = 'El monto a cobrar no puede superar la deuda actual.'
      return
    }
    const conRecibido = medio === 'EFECTIVO' && entradaRecibido !== ''
    if (medio !== 'EFECTIVO' && cuentaIdStr === '') {
      audio.error()
      error = 'Elegí una cuenta de cobro.'
      return
    }
    const cuotas = parsearCuotas(textoCuotas)
    if (medio === 'TARJETA') {
      if (textoMarca.trim() === '' || textoLote.trim() === '' || textoCupon.trim() === '') {
        audio.error()
        error = 'Completá marca, lote y cupón de la tarjeta.'
        return
      }
      if (cuotas === null) {
        audio.error()
        error = 'Indicá la cantidad de cuotas (1 o más).'
        return
      }
    }
    if (conRecibido && (recibidoCentavos === null || recibidoCentavos < montoCentavos)) {
      audio.error()
      error = 'El efectivo recibido tiene que cubrir el monto a cobrar.'
      return
    }

    if (receptorEnvio.bloqueo !== undefined) {
      audio.error()
      error = receptorEnvio.bloqueo
      return
    }

    error = null
    const pedido: PedidoGuardado = {
      montoCentavos,
      efectivoRecibidoCentavos: conRecibido ? recibidoCentavos : null,
      nota: textoNota.trim() === '' ? null : textoNota.trim(),
      medio,
      cuentaCobroId: medio === 'EFECTIVO' ? null : Number(cuentaIdStr),
      marcaTarjeta: medio === 'TARJETA' ? textoMarca.trim() : null,
      cuotas: medio === 'TARJETA' ? cuotas : null,
      lote: medio === 'TARJETA' ? textoLote.trim() : null,
      cupon: medio === 'TARJETA' ? textoCupon.trim() : null,
      receptor: receptorEnvio.receptor ?? null,
    }
    const nombreMedioCobro = MEDIOS.find((m) => m.id === medio)?.nombre ?? medio
    const cuentaNombre = medio === 'EFECTIVO' ? undefined : cuentasDelMedio.find((c) => String(c.id) === cuentaIdStr)?.nombre
    // La clave y el pendiente se guardan antes de enviar; un segundo toque con el cobro en curso no hace nada.
    await flujo.cobrar(
      deudorSeleccionado.cliente.id,
      pedido,
      deudorSeleccionado.cliente.nombre,
      cuentaNombre === undefined ? nombreMedioCobro : `${nombreMedioCobro} · ${cuentaNombre}`,
    )
  }
</script>

<MarcoCobro
  titulo="Cobrar deuda"
  idTitulo="titulo-cobro-cc"
  tamano="h-[43em] max-w-[65em]"
  etiquetaAside="Cliente y medio de pago"
  {subtitulo}
  cuerpoLibre
  cerrarDeshabilitado={enviando}
  {onCerrar}
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  {#snippet aside()}
    <!-- Lienzo «Todas las pantallas y flujos» (CobroCuenta): el cliente y los medios en la franja verde. -->
    {#if !(esEstadoPanelCC(flujo.estado) && flujo.pendiente !== null) && !cargando && deudores.length > 0}
      {#if deudorSeleccionado}
        <TarjetaClienteCC
          oscura
          nombre={deudorSeleccionado.cliente.nombre}
          deudaCentavos={deudorSeleccionado.cliente.saldoCentavos}
          {buscando}
          deshabilitado={enviando}
          onCambiar={clienteFijo ? undefined : abrirBuscador}
        />
      {/if}
      <span class="mt-[0.4615em] text-[0.8125em] font-bold uppercase leading-[normal] tracking-[0.06em] text-marca-claro" aria-hidden="true">Medio de pago</span>
      <ChipsCC
        franja
        etiqueta="Con"
        testid="cc-medio"
        opciones={mediosVisibles}
        elegido={medio}
        deshabilitado={enviando}
        onElegir={(id) => elegirMedio(id as MedioCC)}
      />
    {/if}
  {/snippet}
  {#if esEstadoPanelCC(flujo.estado) && flujo.pendiente !== null}
    <PanelCobroCC
      estado={flujo.estado}
      nombre={flujo.pendiente.nombre}
      montoCentavos={flujo.pendiente.pedido.montoCentavos}
      nombreMedio={flujo.pendiente.nombreMedio}
      resultado={flujo.resultado}
      aviso={flujo.avisoCaja}
    />
  {:else if cargando}
    <p class="text-[1.125em] text-tinta-2">Cargando clientes con deuda…</p>
  {:else if fallaCarga && deudores.length === 0}
    <ErrorCarga mensaje={error ?? 'No se pudo cargar los clientes con deuda.'} testid="cc-error-carga" onReintentar={() => void cargarDeudores().then(() => campoMonto?.focus())} />
  {:else if deudores.length === 0}
    <div class="flex flex-col gap-[0.75em]">
      <p class="text-[1.125em] text-tinta-2">No hay clientes con saldo pendiente.</p>
      {#if error}
        <p class="font-semibold text-error-texto" role="alert">{error}</p>
      {/if}
    </div>
  {:else}
    <div class="flex min-h-0 min-w-0 flex-1 gap-[1em]">
    <div class="-mx-[0.25em] flex min-h-0 min-w-0 flex-1 flex-col gap-[0.75em] leading-[normal] overflow-y-auto px-[0.25em] pb-[0.25em]">
      {#if buscando}
        <BuscadorClienteCC
          bind:texto={textoBuscar}
          bind:campo={campoBuscar}
          lista={deudoresFiltrados}
          elegidoId={deudorSeleccionado?.cliente.id ?? null}
          onElegir={elegirDeudor}
        />
      {:else}
        <label class="flex shrink-0 flex-col gap-[0.375em]">
          <span class="text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">Paga ahora</span>
          <span
            class="flex h-[4.75em] items-center rounded-[0.75em] border-[0.15625em] px-[1.125em] {campoTeclado === 'monto'
              ? 'border-foco shadow-[0_0_0_0.25em_var(--color-foco-halo)]'
              : 'border-borde'}"
          >
            <input
              id="cc-monto"
              bind:this={campoMonto}
              value={formatearEntrada(entradaMonto)}
              oninput={(ev) => alEscribir(ev, 'monto')}
              onfocus={() => (campoTeclado = 'monto')}
              aria-label="Paga ahora"
              disabled={enviando}
              class="sin-aro h-full w-full min-w-0 border-0 bg-transparent px-[0.05em] text-right text-[2.5em] font-extrabold tabular-nums text-tinta outline-none"
              type="text"
              inputmode="decimal"
              autocomplete="off"
              spellcheck="false"
            />
          </span>
        </label>

        {#snippet lineaDeSaldo()}
          {#if error}
            <p class="min-w-0 flex-1 text-[0.9375em] font-semibold text-error-texto" role="alert">{error}</p>
          {:else if lineaSaldo}
            <p
              class="min-w-0 flex-1 text-[0.9375em] font-semibold tabular-nums {lineaSaldo.tipo === 'al_dia'
                ? 'text-exito-texto'
                : lineaSaldo.tipo === 'supera'
                  ? 'text-error-texto'
                  : 'text-tinta-2'}"
              data-testid="cc-linea-saldo"
            >
              {lineaSaldo.texto}
            </p>
          {:else}
            <span class="flex-1"></span>
          {/if}
        {/snippet}

        {#if medio === 'EFECTIVO'}
          <div class="flex shrink-0">{@render lineaDeSaldo()}</div>
          <RecibidoVueltoCC
            id="cc-recibido"
            bind:campo={campoRecibido}
            valor={formatearEntrada(entradaRecibido)}
            activo={campoTeclado === 'recibido'}
            {vueltoTexto}
            onInput={(ev) => alEscribir(ev, 'recibido')}
            onFocus={() => (campoTeclado = 'recibido')}
          />
        {:else}
          <!-- Medio digital (Manual): la cuenta de cobro va en la fila de la línea de saldo para que la tarjeta entre sin scroll. -->
          <div class="flex shrink-0 flex-wrap items-center gap-x-[0.75em] gap-y-[0.5em]">
            {@render lineaDeSaldo()}
            <span class="text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2" aria-hidden="true">Cuenta</span>
            <ChipsCC
              etiqueta="Cuenta de cobro"
              testid="cc-cuenta"
              opciones={cuentasDelMedio.map((c) => ({ id: String(c.id), nombre: c.nombre }))}
              elegido={cuentaIdStr}
              deshabilitado={enviando}
              onElegir={(id) => {
                cuentaIdStr = id
                error = null
              }}
            />
          </div>
          {#if medio !== 'TARJETA'}
            <p class="shrink-0 text-[0.875em] text-tinta-3">Se anota a mano, sin consultar a Mercado Pago.</p>
          {/if}
        {/if}

        {#if medio === 'TARJETA'}
          <div class="grid shrink-0 grid-cols-4 gap-[0.5em]">
            {#each [{ et: 'Marca', id: 'cc-marca' }, { et: 'Cuotas', id: 'cc-cuotas' }, { et: 'Lote', id: 'cc-lote' }, { et: 'Cupón', id: 'cc-cupon' }] as c (c.id)}
              <label class="flex h-[3em] min-w-0 items-center gap-[0.5em] rounded-[0.625em] border border-borde bg-white px-[0.75em] focus-within:border-2 focus-within:border-foco">
                <span class="shrink-0 text-[0.75em] font-bold uppercase tracking-[0.05em] text-tinta-2">{c.et}</span>
                {#if c.id === 'cc-marca'}
                  <input id={c.id} class="sin-aro h-full w-full min-w-0 border-0 bg-transparent text-tinta outline-none" bind:value={textoMarca} oninput={alEscribirTexto} autocomplete="off" />
                {:else if c.id === 'cc-cuotas'}
                  <input id={c.id} class="sin-aro h-full w-full min-w-0 border-0 bg-transparent text-tinta outline-none" bind:value={textoCuotas} oninput={alEscribirTexto} inputmode="numeric" autocomplete="off" />
                {:else if c.id === 'cc-lote'}
                  <input id={c.id} class="sin-aro h-full w-full min-w-0 border-0 bg-transparent text-tinta outline-none" bind:value={textoLote} oninput={alEscribirTexto} inputmode="numeric" autocomplete="off" />
                {:else}
                  <input id={c.id} class="sin-aro h-full w-full min-w-0 border-0 bg-transparent text-tinta outline-none" bind:value={textoCupon} oninput={alEscribirTexto} inputmode="numeric" autocomplete="off" />
                {/if}
              </label>
            {/each}
          </div>
        {/if}

        {#if estadoReceptor.visible}
          <fieldset class="shrink-0 space-y-[0.75em] rounded-[0.75em] border border-borde bg-suave p-[1em]" data-testid="bloque-receptor">
            <legend class="px-[0.25em] text-[1em] font-semibold text-tinta">
              Datos del cliente para la factura{estadoReceptor.obligatorio ? ' (obligatorio)' : ' (opcional)'}
            </legend>
            <div class="grid grid-cols-[11.5em_minmax(0,1fr)] items-start gap-[0.75em]">
              <div>
                <span class="block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">Documento</span>
                <div class="mt-[0.375em]">
                  <Segmentado opciones={OPCIONES_DOC} elegido={String(docTipo)} onElegir={(t) => {
                    docTipo = Number(t) as 80 | 86 | 96
                    error = null
                  }} etiqueta="Tipo de documento" testid="receptor-doc-tipo" deshabilitado={enviando} compacto />
                </div>
              </div>
              <label class="block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">
                Número
                <input
                  class="mt-[0.375em] h-[3em] w-full rounded-[0.625em] border border-borde bg-white px-[0.75em] text-[1.0625em] font-normal normal-case tracking-normal text-tinta"
                  type="text"
                  inputmode="numeric"
                  autocomplete="off"
                  spellcheck="false"
                  data-texto-libre="true"
                  aria-label="Número de documento"
                  disabled={enviando}
                  bind:value={docNro}
                  oninput={alEscribirTexto}
                />
              </label>
            </div>
            <div>
              <span class="block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">¿Cómo factura él?</span>
              <div class="mt-[0.375em]">
                <CondicionIva condiciones={condiciones.length > 0 ? condiciones : [{ id: 5, descripcion: 'Consumidor Final' }]} valor={condicionIva} onElegir={(c) => {
                  condicionIva = c
                  error = null
                }} deshabilitado={enviando} />
              </div>
            </div>
            {#if receptorEnvio.bloqueo !== undefined && docNro.trim() !== ''}
              <p class="text-[0.875em] font-semibold text-error-texto" role="alert">{receptorEnvio.bloqueo}</p>
            {:else if estadoReceptor.obligatorio && docNro.trim() === '' && !faltaReceptor}
              <p class="text-[0.875em] text-tinta-2">Pedí DNI, CUIT o CUIL del cliente.</p>
            {/if}
          </fieldset>
        {/if}
      {/if}
    </div>
    <TecladoNumerico onTecla={alTecla} deshabilitado={enviando || buscando} testid="cc-teclado" variante="cuenta" />
    </div>
  {/if}

  {#snippet pie()}
    {#if esEstadoPanelCC(flujo.estado) && flujo.pendiente !== null}
      <PiePanelCobroCC
        estado={flujo.estado}
        conPin={flujo.reintentaConPin}
        resultado={flujo.resultado}
        onReintentar={() => void flujo.reintentar()}
        onVerCuenta={verCuenta}
        onCerrar={onCerrar}
      />
    {:else}
      {#if !cargando && deudores.length > 0}
        <input
          id="cc-nota"
          bind:value={textoNota}
          oninput={alEscribirTexto}
          aria-label="Nota (opcional)"
          class="h-[3em] w-[18.75em] min-w-0 rounded-[0.625em] border border-borde bg-white px-[0.875em] text-tinta"
          disabled={enviando}
          type="text"
          autocomplete="off"
          placeholder="Nota (opcional): ej. abono parcial"
        />
      {/if}
      <div class="flex-1"></div>
      <button
        type="button"
        class="flex h-[2.5em] items-center gap-[0.4167em] rounded-[0.5em] bg-marca px-[1.0833em] text-[1.5em] font-extrabold text-white hover:bg-marca-oscuro disabled:opacity-60"
        tabindex="-1"
        data-testid="cobro-cc-confirmar"
        aria-label={enviando ? `Cobrando ${totalTexto}…` : `Cobrar ${totalTexto}${conCandado ? ' · PIN' : ''}`}
        disabled={enviando || cargando || deudores.length === 0 || buscando || receptorEnvio.bloqueo !== undefined}
        onmousedown={(ev) => ev.preventDefault()}
        onclick={() => void confirmar()}
      >
        {#if enviando}
          <span class="h-[0.8em] w-[0.8em] animate-spin rounded-full border-[0.12em] border-white/40 border-t-white" aria-hidden="true"></span>
          <span>Cobrando…</span><span data-testid="cobro-cc-total" class="sr-only">{totalTexto}</span>
        {:else}
          <!-- Como el lienzo: «Cobrar ✓»; el monto está grande en «Paga ahora» y va en el nombre del botón. -->
          {#if conCandado}<Candado />{/if}<span>Cobrar</span><span data-testid="cobro-cc-total" class="sr-only">{totalTexto}</span>
          <svg class="h-[1em] w-[1em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12l5 5L20 7" /></svg>
          <kbd class="text-[0.6em]">Enter</kbd>
        {/if}
      </button>
    {/if}
  {/snippet}
</MarcoCobro>
