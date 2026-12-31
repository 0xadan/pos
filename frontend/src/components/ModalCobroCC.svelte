<script lang="ts">
  // Modal de cobro de cuenta corriente (Alt+W; RF-21, RF-44, RN-15, RN-22, CP-29). Modo MODAL (el lector se
  // ignora). Enter confirma el cobro (o elige el primero del buscador), Esc / Alt+V cierran. Plan T-PC1-15.
  // Diseño L-Cobrar-efectivo, L-Cobrar-transferencia y L-Cobro-registrado. La transferencia a una cuenta de Mercado Pago
  // se espera sola (T-NUE-45) y el QR de la caja manda el monto y se registra solo (T-NUE-124, láminas 0131-1, -2 y -5);
  // la Tarjeta, y el QR sin integrar o sin internet, se anotan a mano (RF-77). «Qué se paga» sale de cobro-previa; el efectivo se
  // factura solo si se pide, y lo que se paga de más queda a favor (ADR 0096, 0097).
  // T-DIS-12 (propuesta 0058): es el único modal de cobro de cuenta. La ficha del cliente (Gestión) lo abre con el cliente
  // fijo (`clienteFijo`: sin «Cambiar») y le pone las teclas y la ventanita del PIN (components/clientes/ModalCobroCuenta).
  import { parsearCuotas } from '../lib/tramosCobro'
  import { onMount, tick } from 'svelte'
  import { ErrorApi, mensajeError } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteClientesApi, type AptitudCobroCC, type Deudor, type EsperaCC, type PreviaCobroCC, type ResultadoCobroCC, type ImpresionDefault, type ImpresionModo } from '../lib/clientesApi'
  import { crearConsultorAptitudCC, estadoReceptorCC, precargarReceptorCC, receptorAEnviarCC } from '../lib/receptorCobroCC'
  import { recordarTerminalAMano, terminalAMano } from '../lib/terminalTarjeta'
  import { CODIGO_FALTA_RECEPTOR, TIPOS_DOCUMENTO, cuentasParaMedio, cuentasTarjetaAMano, type CondicionIvaOpcion } from '../lib/cobro'
  import type { CuentaCobro } from '../lib/cuentasApi'
  import { cierreSinCobro, crearClienteCobroIntegradoCC, type CobroIntegradoCC } from '../lib/cobroIntegradoCC'
  import { crearClienteCobroQR, usaPointIntegrado, usaQRIntegrado, type BotonQR } from '../lib/cobroQR'
  import { formatearPantalla } from '../lib/dinero'
  import { centavosDeEntradaCC, entradaDeCentavosCC, filtrarDeudoresCC, imprimirCC, vueltoTextoCC, crearLecturaOpciones, AVISO_CANCELAR_ESPERA_CC } from '../lib/cobroCuentaVista'
  import { PLAZO_SEGUNDO_ESC_MS } from '../lib/cobroCajaPuro'
  import { textoDocumento } from '../lib/clientesVista'
  import { entradaDesdeTexto, formatearEntrada } from '../lib/montoEntrada'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { esEstadoPanelCC, type PedidoGuardado } from '../lib/cobroCuentaPendiente'
  import { crearFlujoCobroCC } from '../stores/flujoCobroCC.svelte'
  import { crearCobroIntegradoCC } from '../stores/cobroIntegradoCC.svelte'
  import { crearEsperaCC } from '../stores/esperaCC.svelte'
  import { transferenciaRepetida } from '../stores/transferenciaRepetida.svelte'
  import { operador } from '../stores/operador.svelte'
  import { irA } from '../stores/ruta.svelte'
  import { api } from '../stores/sesion.svelte'
  import { ventanaPin } from '../stores/ventanaPin.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { errorTarjetaCC, MENSAJE_SIN_MARCA } from '../lib/cobro'
  import Aviso from './base/Aviso.svelte'
  import Boton from './base/Boton.svelte'
  import Campo from './base/Campo.svelte'
  import Casilla from './base/Casilla.svelte'
  import FilaBotones from './base/FilaBotones.svelte'
  import ListaElegir from './base/ListaElegir.svelte'
  import Ventana from './base/Ventana.svelte'
  import BuscadorClienteCC from './cobrocc/BuscadorClienteCC.svelte'
  import PanelCobroCC from './cobrocc/PanelCobroCC.svelte'
  import PiePanelCobroCC from './cobrocc/PiePanelCobroCC.svelte'
  import EsperaIntegradaCC from './cobrocc/EsperaIntegradaCC.svelte'
  import EsperaTransferenciaCC from './cobrocc/EsperaTransferenciaCC.svelte'
  import TarjetaCC from './cobrocc/TarjetaCC.svelte'
  import TablaQueSePaga from './cobrocc/TablaQueSePaga.svelte'
  import FacturaCobro from './cobro/FacturaCobro.svelte'
  import MediosCobro from './cobro/MediosCobro.svelte'
  import { listaMedios, type PasoCobro } from '../lib/listaMedios'
  import { TECLAS_SIN_MOVER } from '../lib/cobroTeclas'
  import Cargando from './base/Cargando.svelte'

  let {
    clientePreseleccionadoId = null,
    clientePreseleccionadoNombre = null,
    cuentas = [],
    onCobrado,
    onEnviandoChange,
    onCerrar,
    onSeguimosBuscando,
    clienteFijo = false,
    conEspera = false,
    onVerCuenta,
    montoInicialCentavos = null,
  }: {
    clientePreseleccionadoId?: number | null
    /** Para decir «X no debe nada» si el cliente del ticket no tiene deuda. */
    clientePreseleccionadoNombre?: string | null
    /** Cuentas de cobro activas (T-PC3-04: Alt+W con medio digital en modo Manual, RF-77). */
    cuentas?: CuentaCobro[]
    onCobrado: (res: ResultadoCobroCC) => Promise<void> | void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
    /** Se salió con una transferencia en espera: la búsqueda sigue y la caja lo dice. */
    onSeguimosBuscando?: (cliente: string) => void
    /** Cobro desde la ficha de un cliente: se cobra solo a `clientePreseleccionadoId` y no se puede cambiar. */
    clienteFijo?: boolean
    /** Se abre por una transferencia esperada, o un QR que quedó esperando, de ese cliente: se muestra aunque ya no deba nada (ADR 0102). */
    conEspera?: boolean
    /** «Ver cuenta» tras el 409: en la ficha ya está abierta, así que la relee en vez de navegar. */
    onVerCuenta?: (clienteId: number | null) => void
    /** Cuánto paga al abrir y al elegir cliente, en lugar de toda la deuda: el cobro anulado que se carga de nuevo (ADR 0126). */
    montoInicialCentavos?: number | null
  } = $props()

  const OPCIONES_DOC = TIPOS_DOCUMENTO.map((d) => ({ id: String(d.tipo), nombre: d.nombre }))
  const SIN_DATOS = { efectivoRecibidoCentavos: null, nota: null, marcaTarjeta: null, cuotas: null, lote: null, cupon: null, receptor: null }
  const clientesApi = crearClienteClientesApi(api)
  const audio = crearAudioWeb()
  // Cobro sin pagos dobles (T-PC6-15): clave en memoria, pendiente guardado antes de cada envío, estados del panel.
  const flujo = crearFlujoCobroCC({
    registrarPago: (id, p) => clientesApi.registrarPago(id, p),
    alCobrar: (res) => onCobrado(res),
    pedirPin: (p) => ventanaPin.pedir(p),
    preguntar: (p) => transferenciaRepetida.preguntar(p),
    exigePin: (m) => m !== 'EFECTIVO' && operador.estado.rol === 'CAJERO',
  })
  const transferencia = crearEsperaCC(clientesApi, {
    alAprobar: async (id, res, e) => {
      await flujo.registradoPorEspera(
        id,
        { ...SIN_DATOS, montoCentavos: e.montoCentavos, medio: 'TRANSFERENCIA', cuentaCobroId: e.cuentaCobroId, imprimir },
        deudores.find((d) => d.cliente.id === id)?.cliente.nombre ?? res.cliente.nombre,
        'Transferencia',
        res,
      )
    },
    preguntar: (p) => transferenciaRepetida.preguntar(p),
    pedirPin: (p) => ventanaPin.pedir(p),
  })
  // El QR de la caja: al aprobarse ya está registrado; suena como en una venta y se muestra «Cobro registrado».
  const integrado = crearCobroIntegradoCC(crearClienteCobroIntegradoCC(api), async (c, res) => {
    audio.ok()
    await flujo.registradoPorEspera(
      c.clienteId,
      { ...SIN_DATOS, montoCentavos: c.montoCentavos, medio: 'QR', cuentaCobroId: c.cuentaCobroId, imprimir: c.imprimir },
      c.clienteNombre,
      'QR',
      res,
    )
  })
  /** Llave de Mercado Pago; sin respuesta se prueba igual y el backend contesta si está apagada. */
  let mpPrendido = $state(true)
  /** Mientras se envía, todo apagado (la ✕ y Esc también). */
  const enviando = $derived(flujo.cobrando || transferencia.enviando || integrado.enviando)

  // «Imprimir el comprobante» (propuesta 0161-13): la misma configuración que el ticket.
  let impresion = $state.raw<{ impresionModo: ImpresionModo; impresionDefault: ImpresionDefault } | null>(null)
  let imprimirElegido = $state<boolean | null>(null)
  const imprimir = $derived(imprimirCC(impresion, imprimirElegido))
  let facturar = $state(false)
  let sinNadaParaFacturar = $state(false)
  let cuitFactura = $state('')
  let pedirCuit = $state(false)
  let notaVisible = $state(false)
  let aMano = $state(false)
  let previa = $state.raw<PreviaCobroCC | null>(null)
  let imprimiendo = $state(false)
  let impresoDespues = $state(false)
  let enLinea = $state(navigator.onLine)

  let campoMonto: HTMLInputElement | undefined = $state()
  let campoRecibido: HTMLInputElement | undefined = $state()
  let campoBuscar: HTMLInputElement | undefined = $state()
  let buscando = $state(false)
  let textoBuscar = $state('')
  /** Enter en el buscador sin escribir nada: no se elige a nadie. */
  let faltaElegir = $state(false)
  let noDebeNada = $state(false)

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
  const receptorEfectivo = $derived(medio === 'EFECTIVO' && facturar)
  const receptorEnvio = $derived(
    receptorAEnviarCC(receptorEfectivo ? { visible: true, obligatorio: faltaReceptor || previa?.exigeReceptor === true } : estadoReceptor, { docTipo, docNro, condicionIva: Number(condicionIva) || 5 }),
  )
  // La tarjeta de un cobro de cuenta se carga a mano.
  const cuentasDe = (m: typeof medio) => (m === 'EFECTIVO' ? [] : m === 'TARJETA' ? cuentasTarjetaAMano(cuentas) : cuentasParaMedio(cuentas, m))
  const cuentasDelMedio = $derived(cuentasDe(medio))
  // La misma tira del cobro de un ticket, sin fiado y sin teclas Alt: sin cuenta cargada, apagado y punteado.
  const itemsMedios = $derived(
    listaMedios({
      paso: medio.toLowerCase() as PasoCobro,
      medio,
      enviando,
      fiadoEnabled: false,
      cliente: null,
      cuentas: { TRANSFERENCIA: cuentasDe('TRANSFERENCIA').length, QR: cuentasDe('QR').length, TARJETA: cuentasDe('TARJETA').length },
    })
      .filter((it) => it.medio !== 'FIADO')
      .map((it) => ({ ...it, testid: `cc-medio-${it.medio}`, atajo: '', avisaAlTocar: false })),
  )
  const cuentaElegida = $derived(cuentasDelMedio.find((c) => String(c.id) === cuentaIdStr) ?? null)
  const esperaSola = $derived(medio === 'TRANSFERENCIA' && !aMano && !transferencia.sinAuto && enLinea && cuentaElegida?.tieneToken === true)
  const conQR = $derived(
    medio === 'QR' && !aMano && !integrado.sinAuto && integrado.manual === null && enLinea && cuentaElegida !== null && usaQRIntegrado(mpPrendido, cuentaElegida),
  )
  /** CUIT con los que se puede facturar el efectivo: los de las cuentas cargadas. */
  const cuits = $derived([...new Map(cuentas.map((c) => [c.cuit, c])).values()])

  // La cuenta y el «a mano» de cada medio: volver a él no vuelve a la primera. Muere con el cobro.
  const elegidoEn: Partial<Record<MedioCC, { cuenta: string; aMano: boolean }>> = {}

  function elegirMedio(m: MedioCC): void {
    elegidoEn[medio] = { cuenta: cuentaIdStr, aMano }
    const antes = elegidoEn[m]
    medio = m
    error = null
    integrado.limpiarAviso()
    aMano = antes?.aMano ?? false
    faltaReceptor = false
    const lista = cuentasDe(m)
    const sigue = lista.some((c) => String(c.id) === antes?.cuenta)
    cuentaIdStr = sigue ? antes!.cuenta : lista.length > 0 ? String(lista[0].id) : ''
    // Tarjeta: la última terminal a mano usada, no la del Point (U-113).
    if (m === 'TARJETA') void opciones.asegurar()
    if (m === 'TARJETA' && lista.length > 0 && !sigue) {
      const terminales = lista.map((c) => ({ id: c.id, conPoint: usaPointIntegrado(true, true, c), admiteAMano: true, cuit: c.cuit }))
      cuentaIdStr = String(terminalAMano(lista[0].id, terminales))
    }
  }
  let error = $state<string | null>(null)

  /** Se ve la tira de medios y no se está cobrando: las flechas los cambian, como en el cobro del ticket. */
  export function medioCambiable(): boolean {
    return (
      !enviando && !cargando && !buscando && !enPanel && integrado.cobro === null && !(formulario && transferencia.espera !== null) && deudorSeleccionado !== null
    )
  }

  /** El medio vecino habilitado, sin dar la vuelta (igual que ModalCobro). */
  export function moverMedio(delta: -1 | 1): void {
    if (!medioCambiable()) return
    for (let j = itemsMedios.findIndex((x) => x.elegido) + delta; j >= 0 && j < itemsMedios.length; j += delta) {
      if (itemsMedios[j].deshabilitado) continue
      elegirMedio(itemsMedios[j].medio as MedioCC)
      // El campo que tenía el foco puede haber salido: el teclado sigue en la ventana.
      void tick().then(() => {
        if (document.activeElement === document.body) dialogo?.focus()
      })
      return
    }
  }

  const deudorSeleccionado = $derived(deudores.find((d) => String(d.cliente.id) === clienteIdStr) ?? null)
  const deudoresFiltrados = $derived(filtrarDeudoresCC(deudores, textoBuscar))
  const montoCentavos = $derived(centavosDeEntradaCC(entradaMonto))
  const recibidoCentavos = $derived(centavosDeEntradaCC(entradaRecibido))
  const sobranteCentavos = $derived(montoCentavos !== null && deudorSeleccionado !== null ? Math.max(0, montoCentavos - deudorSeleccionado.cliente.saldoCentavos) : 0)
  // Pagar más que la deuda pide un segundo paso; vale para ese cliente y ese monto. `desde` descarta el doble toque.
  const ESPERA_A_FAVOR_MS = 500
  let aFavorAvisado = $state.raw<{ clienteId: string; montoCentavos: number; desde: number } | null>(null)
  const avisoAFavor = $derived(sobranteCentavos > 0 && aFavorAvisado?.clienteId === clienteIdStr && aFavorAvisado.montoCentavos === montoCentavos)
  const totalTexto = $derived(montoCentavos !== null && montoCentavos > 0 ? formatearPantalla(montoCentavos) : '$0')

  const vueltoTexto = $derived(vueltoTextoCC(montoCentavos, recibidoCentavos))

  /** El importe con separadores, sin el «$» (va como unidad del campo). */
  const sinSigno = (e: string): string => formatearEntrada(e).replace('$', '')

  // RN-15: una ráfaga del lector en cualquier campo (monto, recibido, tarjeta, documento, nota) se deshace con el
  // error que había, como en el cobro.
  // Con los lotes apagados, la tarjeta a mano no pide lote ni cupón (propuesta 0140).
  let controlarLotes = $state(false)
  // Si la lectura falló al abrir, se vuelve a pedir al elegir Tarjeta: sin ella no aparecen lote y cupón.
  const opciones = crearLecturaOpciones(
    () => clientesApi.obtenerFeatures(),
    (f) => {
      impresion = f
      controlarLotes = f.controlarLotes
    },
  )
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

  /** El monto viene puesto: queda todo elegido para que lo que se teclee lo reemplace y no se le pegue atrás. */
  async function enfocarMonto(): Promise<void> {
    await tick()
    campoMonto?.focus()
    campoMonto?.select()
  }

  /** Al abrir: el monto, o el buscador si todavía no hay cliente elegido. */
  async function enfocarInicio(): Promise<void> {
    if (!buscando) return enfocarMonto()
    await tick()
    campoBuscar?.focus()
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
    faltaElegir = false
    void enfocarMonto()
  }

  // Dejar de buscar una transferencia que quizás ya salió se confirma con un segundo clic, como el segundo Esc del ticket.
  // Salir (Esc, la ✕) no cancela nada: la búsqueda sigue y la caja avisa cuando llega (ADR 0102).
  let cancelarArmado = $state(false)
  let relojCancelar: ReturnType<typeof setTimeout> | undefined
  function desarmarCancelar(): void {
    clearTimeout(relojCancelar)
    cancelarArmado = false
  }
  function cancelarEspera(): void {
    if (enviando) return
    if (cancelarArmado) {
      desarmarCancelar()
      void transferencia.cancelar()
      return
    }
    audio.error()
    cancelarArmado = true
    relojCancelar = setTimeout(desarmarCancelar, PLAZO_SEGUNDO_ESC_MS)
  }

  /** Esc / Alt+V: con el QR esperando lo cancela, como en una venta (true); con el buscador abierto cierra solo el buscador (true); si no, o sin cliente elegido al que volver, false y se cierra el cobro. */
  export function volver(): boolean {
    if (integrado.esperando) {
      void accionIntegrado('cancelar')
      return true
    }
    if (!buscando || deudorSeleccionado === null) return false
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
    facturar = false
    pedirCuit = false
    cuitFactura = ''
    aMano = false
    if (d) void transferencia.reanudar(d.cliente.id).then((e) => e !== null && clienteIdStr === idStr && ponerDatosDeEspera(e))
    if (d) entradaMonto = entradaDeCentavosCC(montoInicialCentavos ?? d.cliente.saldoCentavos)
    if (d) void integrado.reanudar(d.cliente.id).then((c) => c !== null && clienteIdStr === String(c.clienteId) && ponerDatosDe(c))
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

  /** El formulario queda con los datos del cobro retomado: valen para «Qué se paga» y para cobrar de nuevo. */
  function ponerDatosDe(c: CobroIntegradoCC): void {
    medio = c.medio === 'POINT' ? 'TARJETA' : 'QR'
    cuentaIdStr = String(c.cuentaCobroId)
    entradaMonto = entradaDeCentavosCC(c.montoCentavos)
    imprimirElegido = c.imprimir
  }

  /** Lo mismo con la transferencia retomada: «cargar a mano» sigue con su importe y su cuenta, nunca con toda la deuda en efectivo. */
  function ponerDatosDeEspera(e: EsperaCC): void {
    medio = 'TRANSFERENCIA'
    cuentaIdStr = String(e.cuentaCobroId)
    entradaMonto = entradaDeCentavosCC(e.montoCentavos)
  }

  async function accionIntegrado(b: BotonQR): Promise<void> {
    if (b === 'volver') {
      integrado.cerrar()
      return
    }
    if (b === 'otro') {
      // Otro cobro con los datos del formulario: nunca se repite el anterior. Sin el QR integrado (se cortó internet o se
      // apagó) vuelve al formulario: anotarlo a mano lo decide el cajero (RF-77).
      if (conQR) await cobrar()
      if (!conQR || error !== null || avisoAFavor) integrado.cerrar()
      return
    }
    if (b === 'cancelar') await integrado.cancelar()
    else if (b === 'verificar') await integrado.revisar()
    else await integrado.pasarAMano()
    if (integrado.error !== null) audio.error()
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
      if (conEspera && clientePreseleccionadoId !== null && !deudores.some((d) => d.cliente.id === clientePreseleccionadoId)) {
        deudores = [...deudores, { cliente: await clientesApi.obtener(clientePreseleccionadoId), ultimoMovimiento: '', diasDeuda: 0 }]
      }
      if (deudores.length > 0) {
        const pre =
          clientePreseleccionadoId !== null
            ? deudores.find((d) => d.cliente.id === clientePreseleccionadoId)
            : undefined
        // Sin cliente en el ticket, o si no debe nada, se elige en el buscador: nunca se cae en otro deudor.
        if (pre) seleccionarDeudor(String(pre.cliente.id))
        else {
          noDebeNada = clientePreseleccionadoId !== null
          buscando = true
        }
      } else {
        clienteIdStr = ''
      }
    } catch (e) {
      error = mensajeError(e)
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

  // «Qué se paga» (T-NUE-41): se pide al cambiar cliente, medio, monto o factura; las respuestas viejas se descartan.
  let pedidoPrevia = 0
  $effect(() => {
    const id = deudorSeleccionado?.cliente.id ?? 0
    const monto = montoCentavos ?? 0
    const m = medio
    const conFactura = m === 'EFECTIVO' && facturar
    const mia = ++pedidoPrevia
    if (id === 0 || monto <= 0) {
      previa = null
      return
    }
    void clientesApi
      .previaCobroCC(id, monto, m, conFactura)
      .then((p) => {
        if (mia === pedidoPrevia) previa = p
      })
      .catch(() => {
        if (mia === pedidoPrevia) previa = null
      })
  })

  // Condiciones frente al IVA: una sola vez, al mostrarse el bloque; sin ellas queda Consumidor Final.
  $effect(() => {
    if (!bloqueReceptor.visible || condicionesPedidas) return
    condicionesPedidas = true
    api
      .pedir<{ condiciones: CondicionIvaOpcion[] | null }>('GET', '/api/fiscal/condiciones-iva')
      .then((r) => (condiciones = r.condiciones ?? []))
      .catch(() => {
        condicionesPedidas = false
      })
  })

  $effect(() => {
    onEnviandoChange?.(flujo.enviandoRed || transferencia.enviandoRed || integrado.enviando)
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
    } else if (e instanceof ErrorApi && e.codigo === CODIGO_FALTA_RECEPTOR && facturar) {
      faltaReceptor = true
      error = 'Pedí DNI, CUIT o CUIL del cliente.'
    } else {
      if (e instanceof ErrorApi && e.codigo === 'cuit_factura_requerido') pedirCuit = true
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
    void cargarDeudores().then(enfocarInicio)
    void opciones.asegurar()
    void crearClienteCobroQR(api)
      .integrado()
      .then((v) => (mpPrendido = v))
      .catch(() => {})
    return () => {
      desarmarCancelar()
      if (transferenciaRepetida.abierta) transferenciaRepetida.esLaMisma() // sin la ventana del cobro no hay qué elegir
      if (transferencia.espera !== null && deudorSeleccionado !== null) onSeguimosBuscando?.(deudorSeleccionado.cliente.nombre)
      transferencia.detener()
      integrado.detener()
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
  const titulo = $derived(hecho ? 'Cobro registrado' : nombreCliente ? `Cobrar a ${nombreCliente}` : 'Cobrar una cuenta')
  const formulario = $derived(!enPanel && !cargando && deudores.length > 0)
  const facturableCentavos = $derived(medio === 'EFECTIVO' ? (facturar ? (previa?.facturableCentavos ?? null) : 0) : (previa?.facturableCentavos ?? aptitud?.facturableCentavos ?? null))
  const bloqueReceptor = $derived(receptorEfectivo ? { visible: faltaReceptor || previa?.exigeReceptor === true, obligatorio: true } : estadoReceptor)
  // El backend guarda el receptor solo si la factura lo exige o no hay tope (ADR 0041); si no, sale a Consumidor Final.
  const nombreFactura = $derived.by(() => {
    const exige = previa?.exigeReceptor ?? aptitud?.exigeReceptor ?? false
    const tope = previa?.topeCentavos ?? aptitud?.topeCentavos ?? null
    const r = receptorEnvio.receptor
    // Sin documento escrito en la pantalla, el backend usa el de la ficha (ADR 0104).
    const ficha = previa?.receptor
    if (r === undefined || deudorSeleccionado === null || !(exige || tope === 0)) return ficha ? `${ficha.nombre} (${textoDocumento(ficha.docNro)})` : 'Consumidor Final'
    return `${deudorSeleccionado.cliente.nombre} (${textoDocumento(r.docNro)})`
  })
  // La marca que falta se dice debajo de su campo, no en la franja (U-097).
  const faltaMarca = $derived(medio === 'TARJETA' && error === MENSAJE_SIN_MARCA)
  const errorFranja = $derived((faltaMarca ? null : error) ?? transferencia.error ?? integrado.error)
  const enIntegrado = $derived(!enPanel && integrado.cobro !== null)
  // El que terminó sin cobrar suena una vez: el cajero puede no estar mirando.
  $effect(() => {
    if (enIntegrado && !integrado.esperando) audio.error()
  })
  const cuentaIntegrado = $derived(cuentas.find((c) => c.id === integrado.cobro?.cuentaCobroId)?.nombre ?? '')
  const esperando = $derived(formulario && !buscando && (transferencia.espera !== null || integrado.cobro !== null))
  // Entrar y salir de la espera cambia todo el cuerpo: el foco va a la ventana (Enter confirma, Tab no se escapa) y
  // al volver, al monto. Nunca a «Cancelar el cobro»: un Enter lo apretaría.
  let dialogo = $state<HTMLDivElement>()
  let habiaEspera = false
  $effect(() => {
    const e = esperando
    if (e === habiaEspera) return
    habiaEspera = e
    void tick().then(() => (!e && campoMonto?.isConnected ? enfocarMonto() : dialogo?.focus()))
  })
  const cuentaEspera = $derived(cuentas.find((c) => c.id === transferencia.espera?.cuentaCobroId) ?? null)

  function pagarTodo(): void {
    if (deudorSeleccionado === null) return
    entradaMonto = entradaDeCentavosCC(deudorSeleccionado.cliente.saldoCentavos)
    error = null
    void enfocarMonto()
  }

  /** «Mercado Pago · Local · CUIT 27-18456789-3». */
  const nombreCuenta = (c: CuentaCobro): string => `${c.nombre} · CUIT ${c.cuit.replace(/^(\d{2})(\d{8})(\d)$/, '$1-$2-$3')}`

  async function reimprimir(): Promise<void> {
    const r = flujo.resultado
    if (r === null || imprimiendo) return
    imprimiendo = true
    try {
      await clientesApi.imprimirPago(r.cliente.id, r.pago.id)
      impresoDespues = true
      facturaError = null
    } catch (e) {
      audio.error()
      facturaError = mensajeError(e)
    } finally {
      imprimiendo = false
    }
  }

  // La factura en trámite se vuelve a consultar hasta que ARCA responda.
  let detalle = $state.raw<ResultadoCobroCC | null>(null)
  let facturaError = $state<string | null>(null)
  const resultadoVisto = $derived(flujo.resultado !== null && detalle !== null && detalle.pago.id === flujo.resultado.pago.id ? { ...flujo.resultado, factura: detalle.factura } : flujo.resultado)
  $effect(() => {
    const r = flujo.resultado
    if (r === null || resultadoVisto?.factura?.estado !== 'en_tramite') return
    const t = setTimeout(() => {
      void clientesApi
        .detallePago(r.cliente.id, r.pago.id)
        .then((d) => (detalle = d))
        .catch(() => {})
    }, 2000)
    return () => clearTimeout(t)
  })

  export async function confirmar(): Promise<void> {
    // Con el QR esperando, o recién terminado, Enter no hace nada (como en una venta).
    if (enIntegrado) return
    if (transferencia.espera !== null && flujo.estado === 'formulario') {
      await transferencia.confirmar()
      return
    }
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
    await cobrar()
  }

  async function cobrar(): Promise<void> {
    if (cargando) return
    if (enviando) return
    if (buscando) {
      if (textoBuscar.trim() === '') {
        audio.error()
        faltaElegir = true
        return
      }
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
    const conRecibido = medio === 'EFECTIVO' && entradaRecibido !== ''
    if (medio !== 'EFECTIVO' && cuentaIdStr === '') {
      audio.error()
      error = 'Elegí una cuenta de cobro.'
      return
    }
    const cuotas = parsearCuotas(textoCuotas)
    if (medio === 'TARJETA') {
      const falta = errorTarjetaCC({ marca: textoMarca, lote: textoLote, cupon: textoCupon }, controlarLotes)
      if (falta !== null) {
        audio.error()
        error = falta
        if (falta === MENSAJE_SIN_MARCA) void tick().then(() => document.getElementById('cc-marca')?.focus())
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
    const aFavor = sobranteCentavos > 0
    if (aFavor && !avisoAFavor) {
      audio.error()
      aFavorAvisado = { clienteId: clienteIdStr, montoCentavos, desde: performance.now() }
      return
    }
    if (aFavor && performance.now() - (aFavorAvisado?.desde ?? 0) < ESPERA_A_FAVOR_MS) return
    if (esperaSola) {
      await transferencia.iniciar(deudorSeleccionado.cliente.id, {
        montoCentavos,
        cuentaCobroId: Number(cuentaIdStr),
        nota: textoNota.trim() === '' ? null : textoNota.trim(),
        ...(receptorEnvio.receptor ? { receptor: receptorEnvio.receptor } : {}),
        aFavor,
        imprimir,
      })
      if (transferencia.error !== null) audio.error()
      return
    }
    if (conQR) {
      await integrado.iniciar(deudorSeleccionado.cliente.id, {
        medio: 'QR',
        montoCentavos,
        cuentaCobroId: Number(cuentaIdStr),
        nota: textoNota.trim() === '' ? null : textoNota.trim(),
        ...(receptorEnvio.receptor ? { receptor: receptorEnvio.receptor } : {}),
        aFavor,
        imprimir,
      })
      if (integrado.error !== null) audio.error()
      return
    }
    // Sin nada para facturar no se pide la factura (409 `nada_para_facturar`).
    sinNadaParaFacturar = medio === 'EFECTIVO' && facturar && previa?.facturableCentavos === 0
    const conFactura = medio === 'EFECTIVO' && facturar && previa?.facturableCentavos !== 0
    const pedido: PedidoGuardado = {
      montoCentavos,
      efectivoRecibidoCentavos: conRecibido ? recibidoCentavos : null,
      nota: textoNota.trim() === '' ? null : textoNota.trim(),
      medio,
      cuentaCobroId: medio === 'EFECTIVO' ? null : Number(cuentaIdStr),
      marcaTarjeta: medio === 'TARJETA' ? textoMarca.trim() : null,
      cuotas: medio === 'TARJETA' ? cuotas : null,
      lote: medio === 'TARJETA' && controlarLotes ? textoLote.trim() : null,
      cupon: medio === 'TARJETA' && controlarLotes ? textoCupon.trim() : null,
      receptor: receptorEnvio.receptor ?? null,
      ...(conFactura ? { facturar: true, ...(cuitFactura !== '' ? { cuitFactura } : {}) } : {}),
      ...(imprimir ? { imprimir: true } : {}),
      ...(aFavor ? { aFavor: true } : {}),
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
    if (pedido.medio === 'TARJETA' && pedido.cuentaCobroId !== null && hecho) recordarTerminalAMano(pedido.cuentaCobroId)
  }
</script>

<Ventana
  idTitulo="titulo-cobro-cc"
  bind:dialogo
  {titulo}
  claseDialogo={TECLAS_SIN_MOVER}
  onCerrar={() => (integrado.esperando ? void accionIntegrado('cancelar') : onCerrar())}
  cerrarDeshabilitado={enviando}
  escCierra={false}
  tamano={enIntegrado || esperando ? 'max-w-195' : formulario && !buscando ? 'max-w-240' : 'max-w-130'}
  testid="ventana-cobro-cc"
  testidCerrar="marco-cobro-cerrar"
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  {#snippet cabeceraExtra()}
    {#if !clienteFijo && formulario && !enIntegrado && deudorSeleccionado !== null}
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
      resultado={resultadoVisto}
      aviso={facturaError ?? flujo.avisoCaja}
      facturableCentavos={flujo.resultado?.pago.medio === 'EFECTIVO' ? null : facturableCentavos}
      {sinNadaParaFacturar}
      imprimio={flujo.pendiente.pedido.imprimir === true}
    />
  {:else if cargando}
    <Cargando texto="Cargando clientes con deuda…" class="text-control" />
  {:else if fallaCarga && deudores.length === 0}
    <Aviso tipo="error" rol="alert" titulo={error ?? 'No se pudo cargar los clientes con deuda.'} testid="cc-error-carga" accion={{ texto: 'Reintentar', onclick: () => void cargarDeudores().then(enfocarInicio) }} />
  {:else if deudores.length === 0}
    <p class="m-0 text-control text-tinta-suave">No hay clientes con saldo pendiente.</p>
    {#if error}
      <Aviso tipo="error" rol="alert" titulo={error} />
    {/if}
  {:else if integrado.cobro !== null}
    <EsperaIntegradaCC cobro={integrado.cobro} cuenta={cuentaIntegrado} {enviando} error={integrado.error} onAccion={(b) => void accionIntegrado(b)} />
  {:else if esperando && transferencia.espera !== null}
    <EsperaTransferenciaCC
      espera={transferencia.espera}
      elegida={transferencia.elegida}
      destino={cuentaEspera?.alias ?? cuentaEspera?.cvu ?? ''}
      enviando={transferencia.enviando}
      onElegir={(id) => transferencia.elegir(id)}
      onRevisar={() => void transferencia.revisar()}
      onAMano={() => {
        aMano = true
        transferencia.dejar()
      }}
    />
    {#if transferencia.error}
      <Aviso tipo="error" rol="alert" titulo={transferencia.error} />
    {:else if cancelarArmado}
      <Aviso tipo="atencion" rol="alert" titulo={AVISO_CANCELAR_ESPERA_CC} testid="cc-espera-aviso-cancelar" />
    {/if}
  {:else if buscando}
    {#if noDebeNada && deudorSeleccionado === null}
      <Aviso tipo="info" titulo="{clientePreseleccionadoNombre ?? 'El cliente del ticket'} no debe nada." testid="cc-no-debe" />
    {/if}
    <BuscadorClienteCC
      bind:texto={textoBuscar}
      bind:campo={campoBuscar}
      lista={deudoresFiltrados}
      elegidoId={deudorSeleccionado?.cliente.id ?? null}
      onElegir={elegirDeudor}
    />
    {#if faltaElegir && textoBuscar.trim() === ''}
      <Aviso tipo="error" rol="alert" titulo="Elegí un cliente." />
    {:else if error}
      <Aviso tipo="error" rol="alert" titulo={error} />
    {/if}
  {:else if deudorSeleccionado}
    <div class="flex gap-4 max-[1023px]:flex-col">
      <div class="flex min-w-0 flex-[1.2] flex-col gap-2.5">
        <div class="flex items-start gap-2">
          <Campo
            id="cc-monto"
            rotulo="Cuánto paga"
            unidad="$"
            class="min-w-0 flex-1"
            inputmode="decimal"
            disabled={enviando}
            data-foco-inicial
            importe
            value={sinSigno(entradaMonto)}
            oninput={(ev) => alEscribir(ev as Event & { currentTarget: HTMLInputElement }, 'monto')}
            bind:elemento={campoMonto}
          />
          <Boton class="mt-4.75 h-8.5!" sinFoco disabled={enviando} data-testid="cc-todo" onclick={pagarTodo}>Todo: {formatearPantalla(deudorSeleccionado.cliente.saldoCentavos)}</Boton>
        </div>
        <div>
          <div class="mb-0.75 text-minimo font-semibold text-tinta-suave">Con qué paga</div>
          <MediosCobro items={itemsMedios} testid="cc-medio" onTocar={(m) => elegirMedio(m as MedioCC)} />
        </div>
        {#if medio === 'EFECTIVO'}
          <div class="flex items-start gap-2">
            <Campo
              id="cc-recibido"
              rotulo="Recibió"
              unidad="$"
              class="min-w-0 flex-1"
              inputmode="decimal"
              placeholder="Pagó justo"
              disabled={enviando}
              importe
              value={sinSigno(entradaRecibido)}
              oninput={(ev) => alEscribir(ev as Event & { currentTarget: HTMLInputElement }, 'recibido')}
              bind:elemento={campoRecibido}
            />
            <div class="mt-4.75 flex h-8.5 flex-1 items-center gap-1 text-texto font-bold">Vuelto <span data-testid="cobro-cc-vuelto">{vueltoTexto}</span></div>
          </div>
          {@const saleFactura = facturar && facturableCentavos !== null && facturableCentavos > 0}
          <FacturaCobro
            testid="cc-factura"
            estado={saleFactura ? 'si' : 'no'}
            titulo={saleFactura ? '' : 'Sin factura.'}
            texto={saleFactura ? `Factura C por ${formatearPantalla(facturableCentavos ?? 0)} a nombre de ${nombreFactura}.` : facturar && facturableCentavos === 0 ? 'Ese pago no tiene nada para facturar.' : ''}
            pedir={{
              marcada: facturar,
              enviando,
              testid: 'cc-facturar',
              onCambiar: () => {
                facturar = !facturar
                error = null
                faltaReceptor = false
              },
            }}
          />
          {#if facturar && pedirCuit}
            <ListaElegir
              rotulo="CUIT que factura"
              value={cuitFactura}
              opciones={[{ id: '', nombre: 'Elegí el CUIT' }, ...cuits.map((c) => ({ id: c.cuit, nombre: nombreCuenta(c) }))]}
              disabled={enviando}
              data-testid="cc-cuit-factura"
              onchange={(v) => {
                cuitFactura = v
                error = null
              }}
            />
          {/if}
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
          {#if medio === 'TARJETA'}
            <TarjetaCC
              marca={textoMarca}
              cuotas={textoCuotas}
              lote={textoLote}
              cupon={textoCupon}
              {controlarLotes}
              {enviando}
              errorMarca={faltaMarca ? error : null}
              onCampo={(campo, ev) => {
                const v = (ev.currentTarget as HTMLInputElement).value
                if (campo === 'marca') textoMarca = v
                else if (campo === 'cuotas') textoCuotas = v
                else if (campo === 'lote') textoLote = v
                else textoCupon = v
                alEscribirTexto(ev)
              }}
            />
          {/if}
          {#if medio === 'QR' && integrado.manual !== null}
            <Aviso tipo="atencion" testid="aviso-qr-manual" texto={integrado.manual.mensaje} />
          {:else if conQR}
            <Aviso tipo="info" titulo="El cliente escanea el QR impreso de la caja." texto="El monto le aparece solo en el celular." testid="cc-qr-info" />
          {/if}
          {#if facturableCentavos !== null}
            {#if facturableCentavos > 0}
              <FacturaCobro testid="cc-factura" estado="auto" titulo="Se factura sola:" texto="Factura C por {formatearPantalla(facturableCentavos)} a nombre de {nombreFactura}." pedir={null} />
            {:else}
              <FacturaCobro testid="cc-factura" estado="no" titulo="Sin factura." texto="Lo que paga ya estaba facturado." pedir={null} />
            {/if}
          {/if}
        {/if}
          {#if bloqueReceptor.visible}
          <fieldset class="m-0 flex min-w-0 flex-col gap-2.5 rounded-control border border-linea bg-fondo p-3" data-testid="bloque-receptor">
            <legend class="px-1 text-detalle font-bold text-azul">Datos del cliente para la factura{bloqueReceptor.obligatorio ? ' (obligatorio)' : ' (opcional)'}</legend>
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
              conTab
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
            {:else if bloqueReceptor.obligatorio && docNro.trim() === '' && !faltaReceptor}
              <p class="m-0 text-detalle text-tinta-suave">Pedí DNI, CUIT o CUIL del cliente.</p>
            {/if}
          </fieldset>
        {/if}
        {#if avisoAFavor}
          <Aviso tipo="atencion" rol="alert" titulo="Queda a favor {formatearPantalla(sobranteCentavos)}." texto="Paga más de lo que debe. Si está bien, confirmá otra vez." testid="cc-aviso-a-favor" />
        {/if}
        {#if errorFranja}
          <Aviso tipo="error" rol="alert" titulo={errorFranja} />
        {:else if integrado.aviso}
          <Aviso tipo="info" titulo={integrado.aviso} testid="cc-integrado-cancelado" />
        {/if}
      </div>

      <div class="min-w-0 flex-1">
        <TablaQueSePaga {previa} deudaCentavos={deudorSeleccionado.cliente.saldoCentavos} {montoCentavos} />
      </div>
    </div>
  {/if}

  {#snippet pie()}
    {#if enPanel && esEstadoPanelCC(flujo.estado)}
      <PiePanelCobroCC
        estado={flujo.estado}
        conPin={flujo.reintentaConPin}
        resultado={resultadoVisto}
        onReintentar={() => void flujo.reintentar()}
        onVerCuenta={verCuenta}
        onCerrar={onCerrar}
        onReimprimir={() => void reimprimir()}
        {imprimiendo}
        impreso={impresoDespues || flujo.pendiente?.pedido.imprimir === true}
      />
    {:else if integrado.cobro !== null}
      {#if integrado.esperando}
        <Boton variante="peligro" class="h-12!" sinFoco disabled={enviando} data-testid="cc-integrado-cancelar" onclick={() => void accionIntegrado('cancelar')}>Cancelar el cobro</Boton>
        <span class="flex-1"></span>
      {:else}
        <span class="flex-1"></span>
        <Boton class="h-12!" sinFoco disabled={enviando} data-testid="cc-integrado-otro-medio" onclick={() => void accionIntegrado('volver')}>Elegir otro medio</Boton>
        {#if conQR && cierreSinCobro(integrado.cobro).deNuevo}
          <Boton variante="principal" tamano="grande" icono="qr" sinFoco disabled={enviando} data-testid="cc-integrado-de-nuevo" onclick={() => void accionIntegrado('otro')}>Cobrar de nuevo con QR</Boton>
        {/if}
      {/if}
    {:else if esperando}
      <Boton variante="peligro" class="h-12!" sinFoco disabled={enviando} data-testid="cc-espera-cancelar" onclick={cancelarEspera}>Cancelar el cobro</Boton>
      <span class="flex-1"></span>
      <Boton variante="principal" tamano="grande" sinFoco atajo="Enter" data-testid="cc-espera-confirmar" disabled={enviando || transferencia.elegida === null} onclick={() => void transferencia.confirmar()}>Confirmar esta transferencia</Boton>
    {:else}
      {#if formulario && !buscando}
        <Casilla checked={imprimir} onchange={(marcada) => (imprimirElegido = marcada)} texto="Imprimir el comprobante" disabled={enviando || (impresion !== null && impresion.impresionModo !== 'preguntar')} data-testid="cc-imprimir" />
        {#if notaVisible}
          <Campo id="cc-nota" rotulo="Nota (opcional)" rotuloOculto placeholder="Nota (opcional)" class="min-w-0 flex-1" disabled={enviando} value={textoNota} oninput={(ev) => { textoNota = (ev.currentTarget as HTMLInputElement).value; alEscribirTexto(ev) }} />
        {:else}
          <Boton variante="fantasma" tamano="chico" sinFoco disabled={enviando} data-testid="cc-agregar-nota" onclick={() => (notaVisible = true)}>Agregar nota</Boton>
        {/if}
      {/if}
      <span class="flex-1"></span>
      {#if conQR && formulario && !buscando}
        <Boton class="h-12!" icono="candado" sinFoco disabled={enviando} data-testid="cc-a-mano" onclick={() => (aMano = true)}>Ya pagó: cargar a mano</Boton>
      {/if}
      <Boton class="h-12!" sinFoco disabled={enviando} onclick={onCerrar}>Volver</Boton>
      <!-- Sin cliente elegido no hay qué cobrar: el botón aparece al elegirlo. -->
      {#if deudorSeleccionado !== null && !buscando}
      <Boton
        variante="principal"
        tamano="grande"
        icono={conQR ? 'qr' : conCandado && !esperaSola ? 'candado' : 'listo'}
        sinFoco
        atajo="Enter"
        data-testid="cobro-cc-confirmar"
        aria-label={enviando ? `Cobrando ${totalTexto}…` : esperaSola ? 'Esperar transferencia' : conQR ? 'Cobrar con QR' : `Cobrar ${totalTexto}${conCandado ? ' · PIN' : ''}`}
        disabled={enviando || cargando || deudores.length === 0 || buscando || receptorEnvio.bloqueo !== undefined}
        onclick={() => void confirmar()}
      >
        {#if enviando}Cobrando…{:else if esperaSola}Esperar transferencia{:else if conQR}Cobrar con QR{:else}<span>Cobrar <span data-testid="cobro-cc-total">{totalTexto}</span></span>{/if}
      </Boton>
      {/if}
    {/if}
  {/snippet}
</Ventana>

<svelte:window ononline={() => (enLinea = true)} onoffline={() => (enLinea = false)} />
