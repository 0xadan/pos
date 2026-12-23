<script lang="ts">
  // Modal de cobro de cuenta corriente (Alt+W; RF-21, RF-44, RN-15, RN-22, CP-29). Modo MODAL (el lector se
  // ignora). Enter confirma el cobro (o elige el primero del buscador), Esc / Alt+V cierran. Plan T-PC1-15.
  // Diseño L-Cobrar-efectivo, L-Cobrar-transferencia y L-Cobro-registrado. Los medios digitales se anotan a mano (RF-77):
  // no hay espera ni consulta a Mercado Pago, ni comprobante impreso; el cobro nunca supera la deuda.
  // T-DIS-12 (propuesta 0058): es el único modal de cobro de cuenta. La ficha del cliente (Gestión) lo abre con el cliente
  // fijo (`clienteFijo`: sin «Cambiar») y le pone las teclas y la ventanita del PIN (components/clientes/ModalCobroCuenta).
  import { parsearCuotas } from '../lib/tramosCobro'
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
  import { esEstadoPanelCC, type PedidoGuardado } from '../lib/cobroCuentaPendiente'
  import { crearFlujoCobroCC, mensajeErrorCC } from '../stores/flujoCobroCC.svelte'
  import { operador } from '../stores/operador.svelte'
  import { irA } from '../stores/ruta.svelte'
  import { api } from '../stores/sesion.svelte'
  import { ventanaPin } from '../stores/ventanaPin.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import Aviso from './base/Aviso.svelte'
  import Boton from './base/Boton.svelte'
  import Campo from './base/Campo.svelte'
  import FilaBotones from './base/FilaBotones.svelte'
  import ListaElegir from './base/ListaElegir.svelte'
  import Ventana from './base/Ventana.svelte'
  import BuscadorClienteCC from './cobrocc/BuscadorClienteCC.svelte'
  import PanelCobroCC from './cobrocc/PanelCobroCC.svelte'
  import PiePanelCobroCC from './cobrocc/PiePanelCobroCC.svelte'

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
  const totalTexto = $derived(montoCentavos !== null && montoCentavos > 0 ? formatearPantalla(montoCentavos) : '$0')

  const vueltoTexto = $derived(vueltoTextoCC(montoCentavos, recibidoCentavos))

  /** El importe con separadores, sin el «$» (va como unidad del campo). */
  const sinSigno = (e: string): string => formatearEntrada(e).replace('$', '')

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
      ev.currentTarget.value = sinSigno(campo === 'monto' ? entradaMonto : entradaRecibido)
      return
    }
    const e = entradaDesdeTexto(ev.currentTarget.value)
    if (campo === 'monto') entradaMonto = e
    else entradaRecibido = e
    ev.currentTarget.value = sinSigno(e)
    error = null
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

  // El nombre y el título de la ventana según lo que se muestra.
  const nombreCliente = $derived(flujo.pendiente?.nombre ?? deudorSeleccionado?.cliente.nombre ?? null)
  const enPanel = $derived(esEstadoPanelCC(flujo.estado) && flujo.pendiente !== null)
  const hecho = $derived(flujo.estado === 'registrado' || flujo.estado === 'yaRegistrado')
  const titulo = $derived(hecho ? 'Cobro registrado' : nombreCliente ? `Cobrar a ${nombreCliente}` : 'Cobrar deuda')
  const formulario = $derived(!enPanel && !cargando && deudores.length > 0)
  const facturableCentavos = $derived(aptitud?.facturableCentavos ?? null)

  function pagarTodo(): void {
    if (deudorSeleccionado === null) return
    entradaMonto = entradaDeCentavosCC(deudorSeleccionado.cliente.saldoCentavos)
    error = null
    campoMonto?.focus()
  }

  /** «Mercado Pago · Local · CUIT 27-18456789-3». */
  const nombreCuenta = (c: CuentaCobro): string => `${c.nombre} · CUIT ${c.cuit.replace(/^(\d{2})(\d{8})(\d)$/, '$1-$2-$3')}`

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

<Ventana
  {titulo}
  tituloSufijo={hecho ? '' : 'Cobro de cuenta'}
  {onCerrar}
  cerrarDeshabilitado={enviando}
  escCierra={false}
  tamano={formulario && !buscando ? 'max-w-240' : 'max-w-130'}
  testid="ventana-cobro-cc"
  testidCerrar="marco-cobro-cerrar"
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  {#snippet cabeceraExtra()}
    {#if !clienteFijo && formulario}
      <button
        type="button"
        tabindex="-1"
        data-testid="cc-cambiar"
        aria-expanded={buscando}
        disabled={enviando}
        class="h-7.5 shrink-0 cursor-pointer rounded-control border border-white/50 bg-transparent px-2.5 text-control font-semibold text-white enabled:hover:bg-azul-encima disabled:opacity-45"
        onmousedown={(ev) => ev.preventDefault()}
        onclick={abrirBuscador}>Cambiar cliente</button
      >
    {/if}
  {/snippet}

  {#if enPanel && flujo.pendiente !== null && esEstadoPanelCC(flujo.estado)}
    <PanelCobroCC
      estado={flujo.estado}
      nombre={flujo.pendiente.nombre}
      montoCentavos={flujo.pendiente.pedido.montoCentavos}
      nombreMedio={flujo.pendiente.nombreMedio}
      resultado={flujo.resultado}
      aviso={flujo.avisoCaja}
      {facturableCentavos}
    />
  {:else if cargando}
    <p class="m-0 text-control text-tinta-suave">Cargando clientes con deuda…</p>
  {:else if fallaCarga && deudores.length === 0}
    <Aviso tipo="error" rol="alert" titulo={error ?? 'No se pudo cargar los clientes con deuda.'} testid="cc-error-carga" accion={{ texto: 'Reintentar', onclick: () => void cargarDeudores().then(() => campoMonto?.focus()) }} />
  {:else if deudores.length === 0}
    <p class="m-0 text-control text-tinta-suave">No hay clientes con saldo pendiente.</p>
    {#if error}
      <Aviso tipo="error" rol="alert" titulo={error} />
    {/if}
  {:else if buscando}
    <BuscadorClienteCC
      bind:texto={textoBuscar}
      bind:campo={campoBuscar}
      lista={deudoresFiltrados}
      elegidoId={deudorSeleccionado?.cliente.id ?? null}
      onElegir={elegirDeudor}
    />
  {:else if deudorSeleccionado}
    <div class="flex gap-4 max-[1023px]:flex-col">
      <div class="flex min-w-0 flex-[1.2] flex-col gap-2.5">
        <div class="flex items-end gap-2">
          <Campo
            id="cc-monto"
            rotulo="Cuánto paga"
            unidad="$"
            class="min-w-0 flex-1"
            inputmode="decimal"
            disabled={enviando}
            data-foco-inicial
            value={sinSigno(entradaMonto)}
            oninput={(ev) => alEscribir(ev as Event & { currentTarget: HTMLInputElement }, 'monto')}
            bind:elemento={campoMonto}
          />
          <Boton class="h-8.5!" sinFoco disabled={enviando} data-testid="cc-todo" onclick={pagarTodo}>Todo: {formatearPantalla(deudorSeleccionado.cliente.saldoCentavos)}</Boton>
        </div>
        <div>
          <div class="mb-0.75 text-minimo font-semibold text-tinta-suave">Con qué paga</div>
          <FilaBotones
            etiqueta="Con qué paga"
            testid="cc-medio"
            opciones={mediosVisibles}
            elegido={medio}
            onElegir={elegirMedio}
            deshabilitado={enviando}
            estirar
            sinFoco
            class="[&>button]:h-8"
          />
        </div>
        {#if medio === 'EFECTIVO'}
          <div class="flex items-end gap-2">
            <Campo
              id="cc-recibido"
              rotulo="Recibió"
              unidad="$"
              class="min-w-0 flex-1"
              inputmode="decimal"
              placeholder="Exacto"
              disabled={enviando}
              value={sinSigno(entradaRecibido)}
              oninput={(ev) => alEscribir(ev as Event & { currentTarget: HTMLInputElement }, 'recibido')}
              bind:elemento={campoRecibido}
            />
            <div class="flex h-8.5 flex-1 items-center gap-1 text-texto font-bold">Vuelto <span data-testid="cobro-cc-vuelto">{vueltoTexto}</span></div>
          </div>
          <Aviso tipo="info" titulo="Sin factura." texto="El efectivo no se factura." testid="cc-factura" />
        {:else}
          <ListaElegir
            rotulo="Cuenta que recibe"
            value={cuentaIdStr}
            opciones={cuentasDelMedio.map((c) => ({ id: String(c.id), nombre: nombreCuenta(c) }))}
            disabled={enviando}
            data-testid="cc-cuenta"
            onchange={(id) => {
              cuentaIdStr = id
              error = null
            }}
          />
          {#if medio !== 'TARJETA'}
            <p class="m-0 text-detalle text-tinta-suave">Se anota a mano, sin consultar a Mercado Pago.</p>
          {:else}
            <div class="grid grid-cols-4 gap-2">
              <Campo id="cc-marca" rotulo="Marca" disabled={enviando} value={textoMarca} oninput={(ev) => { textoMarca = (ev.currentTarget as HTMLInputElement).value; alEscribirTexto(ev) }} />
              <Campo id="cc-cuotas" rotulo="Cuotas" inputmode="numeric" disabled={enviando} value={textoCuotas} oninput={(ev) => { textoCuotas = (ev.currentTarget as HTMLInputElement).value; alEscribirTexto(ev) }} />
              <Campo id="cc-lote" rotulo="Lote" inputmode="numeric" disabled={enviando} value={textoLote} oninput={(ev) => { textoLote = (ev.currentTarget as HTMLInputElement).value; alEscribirTexto(ev) }} />
              <Campo id="cc-cupon" rotulo="Cupón" inputmode="numeric" disabled={enviando} value={textoCupon} oninput={(ev) => { textoCupon = (ev.currentTarget as HTMLInputElement).value; alEscribirTexto(ev) }} />
            </div>
          {/if}
          {#if estadoReceptor.visible}
            <fieldset class="m-0 flex min-w-0 flex-col gap-2.5 rounded-control border border-linea bg-fondo p-3" data-testid="bloque-receptor">
              <legend class="px-1 text-detalle font-bold text-azul">Datos del cliente para la factura{estadoReceptor.obligatorio ? ' (obligatorio)' : ' (opcional)'}</legend>
              <FilaBotones
                etiqueta="Tipo de documento"
                testid="receptor-doc-tipo"
                opciones={OPCIONES_DOC}
                elegido={String(docTipo)}
                onElegir={(t) => {
                  docTipo = Number(t) as 80 | 86 | 96
                  error = null
                }}
                deshabilitado={enviando}
                estirar
                sinFoco
                class="[&>button]:h-8"
              />
              <div class="flex items-start gap-2">
                <Campo
                  rotulo="Número"
                  class="min-w-0 flex-1"
                  data-texto-libre="true"
                  inputmode="numeric"
                  aria-label="Número de documento"
                  disabled={enviando}
                  value={docNro}
                  oninput={(ev) => {
                    docNro = (ev.currentTarget as HTMLInputElement).value
                    alEscribirTexto(ev)
                  }}
                />
                <ListaElegir
                  rotulo="Condición frente al IVA"
                  class="min-w-0 flex-1"
                  value={condicionIva}
                  opciones={(condiciones.length > 0 ? condiciones : [{ id: 5, descripcion: 'Consumidor Final' }]).map((c) => ({ id: String(c.id), nombre: c.descripcion }))}
                  disabled={enviando}
                  data-testid="receptor-condicion"
                  onchange={(c) => {
                    condicionIva = c
                    error = null
                  }}
                />
              </div>
              {#if receptorEnvio.bloqueo !== undefined && docNro.trim() !== ''}
                <p class="m-0 text-detalle font-semibold text-error" role="alert">{receptorEnvio.bloqueo}</p>
              {:else if estadoReceptor.obligatorio && docNro.trim() === '' && !faltaReceptor}
                <p class="m-0 text-detalle text-tinta-suave">Pedí DNI, CUIT o CUIL del cliente.</p>
              {/if}
            </fieldset>
          {/if}
          {#if facturableCentavos !== null}
            {#if facturableCentavos > 0}
              <Aviso tipo="listo" titulo="Se factura sola:" texto="Factura C por {formatearPantalla(facturableCentavos)} a nombre de {receptorEnvio.receptor || docNro.trim() !== '' ? deudorSeleccionado.cliente.nombre : 'Consumidor Final'}." testid="cc-factura" />
            {:else}
              <Aviso tipo="info" titulo="Sin factura." texto="Lo que paga ya estaba facturado." testid="cc-factura" />
            {/if}
          {/if}
        {/if}
        {#if error}
          <Aviso tipo="error" rol="alert" titulo={error} />
        {/if}
      </div>

      <section class="flex min-w-0 flex-1 flex-col gap-2" aria-label="Cómo queda la cuenta">
        <h3 class="m-0 flex h-6 shrink-0 items-center border-b border-linea text-detalle font-bold text-azul">Cómo queda la cuenta</h3>
        <p class="m-0 text-detalle text-tinta-suave">Se paga de lo más viejo a lo más nuevo.</p>
        <dl class="m-0 rounded-control border border-linea text-control">
          <div class="flex min-h-7.5 items-center gap-2 border-b border-linea-renglon px-2.5">
            <dt class="flex-1">Debe ahora</dt>
            <dd class="m-0 font-bold" data-testid="cc-cliente-debe">{formatearPantalla(deudorSeleccionado.cliente.saldoCentavos)}</dd>
          </div>
          <div class="flex min-h-7.5 items-center gap-2 border-b border-linea-renglon px-2.5">
            <dt class="flex-1">Paga</dt>
            <dd class="m-0 font-bold">{montoCentavos !== null && montoCentavos > 0 ? `−${formatearPantalla(montoCentavos)}` : '—'}</dd>
          </div>
          <div class="flex min-h-8 items-center gap-2 px-2.5 font-bold">
            <dt class="flex-1">Va a deber</dt>
            <dd class="m-0 text-panel font-black" data-testid="cc-va-a-deber">{montoCentavos !== null && montoCentavos > 0 && montoCentavos <= deudorSeleccionado.cliente.saldoCentavos ? formatearPantalla(deudorSeleccionado.cliente.saldoCentavos - montoCentavos) : '—'}</dd>
          </div>
        </dl>
        {#if lineaSaldo}
          <p class="m-0 text-detalle font-semibold {lineaSaldo.tipo === 'al_dia' ? 'text-listo' : lineaSaldo.tipo === 'supera' ? 'text-error' : 'text-tinta-suave'}" data-testid="cc-linea-saldo">{lineaSaldo.texto}</p>
        {/if}
      </section>
    </div>
  {/if}

  {#snippet pie()}
    {#if enPanel && esEstadoPanelCC(flujo.estado)}
      <PiePanelCobroCC
        estado={flujo.estado}
        conPin={flujo.reintentaConPin}
        resultado={flujo.resultado}
        onReintentar={() => void flujo.reintentar()}
        onVerCuenta={verCuenta}
        onCerrar={onCerrar}
      />
    {:else}
      {#if formulario && !buscando}
        <Campo id="cc-nota" rotulo="Nota (opcional)" rotuloOculto placeholder="Nota (opcional)" class="min-w-0 flex-1" disabled={enviando} value={textoNota} oninput={(ev) => { textoNota = (ev.currentTarget as HTMLInputElement).value; alEscribirTexto(ev) }} />
      {/if}
      <span class="flex-1"></span>
      <Boton sinFoco disabled={enviando} onclick={onCerrar}>Volver</Boton>
      <Boton
        variante="principal"
        tamano="codigo"
        icono={conCandado ? 'candado' : 'listo'}
        sinFoco
        atajo="Enter"
        data-testid="cobro-cc-confirmar"
        aria-label={enviando ? `Cobrando ${totalTexto}…` : `Cobrar ${totalTexto}${conCandado ? ' · PIN' : ''}`}
        disabled={enviando || cargando || deudores.length === 0 || buscando || receptorEnvio.bloqueo !== undefined}
        onclick={() => void confirmar()}
      >
        {#if enviando}Cobrando…{:else}Cobrar{/if} <span data-testid="cobro-cc-total">{totalTexto}</span>
      </Boton>
    {/if}
  {/snippet}
</Ventana>
