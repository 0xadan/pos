<script lang="ts">
  // Ficha de una oferta: alta, edición, «con ventas» y terminada (láminas P-Oferta, P-Oferta-bajo-margen y
  // P-Oferta-con-ventas; T-PC5-01, T-CERO-05). HU-11, RF-14, RF-85, RN-25 (piso de margen), RN-15 (lector), CP-58, CP-60.
  // La escalera (láminas P-Oferta-escalera-*, T-NUE-158) cambia el bloque del precio por la tabla de escalones.
  // Por categoría (láminas P-Oferta-categoria-*, T-NUE-159) cambia productos y precio por categoría y descuento, y suma
  // «Quedan afuera solos» (RN-31). Por monto (láminas P-Oferta-monto-*, T-NUE-160): importe y descuento, el título que
  // se completa solo, los mismos participantes y «¿Conviene?» con un ticket de ejemplo.
  // El backend manda: acá solo se arma el cuerpo del contrato (lib/ofertasVista.cuerpoOferta) y se muestra lo que contesta.
  // Candado «en vuelo» (AD-1): mientras hay un pedido, ningún botón de guardar o terminar responde. Bajo el margen mínimo
  // se pide el PIN del Dueño en la misma ficha; cualquier edición borra el mensaje del 409 (AD-4). «Guardar y activar» de
  // un borrador son dos pedidos (PUT y /activar): si el segundo falla, se dice y el reintento hace solo /activar (AD-5).
  import { precargarOferta, tomarOfertaPrecargada } from '../../stores/ofertaPrecargada'
  import { anotarSinGuardar } from '../../stores/sinGuardar.svelte'
  import { onDestroy, onMount, tick, untrack } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { ErrorApi, mensajeError } from '../../lib/api'
  import { crearClienteCombosApi } from '../../lib/combosApi'
  import { crearClienteConfiguracion } from '../../lib/configuracionApi'
  import { formatearPantalla } from '../../lib/dinero'
  import { hrefGestion } from '../../lib/gestion'
  import type { CategoriaOferta, EvaluacionOferta, Oferta, Participantes, Ritmo, SePisa, TipoOferta, CuerpoOferta } from '../../lib/ofertasApi'
  import { campoDeErrorCategoria } from '../../lib/participantesOferta'
  import { campoDeErrorMonto, MENSAJE_FALTA_IMPORTE, MENSAJE_NINGUNO_LLEGA } from '../../lib/ofertaMonto'
  import type { EjemploMonto } from '../../lib/ofertasApi'
  import { MENSAJE_FALTA_MONTO, montoMinimoDe, porParticipantes, tituloMonto } from '../../lib/ofertasVista'
  import { parsearPb } from '../../lib/ofertasVista'
  import {
    textoArmadaPor,
    cuerpoForzado,
    cuerpoOferta,
    erroresOferta,
    esPorKilo,
    faltaParaSimular,
    type CampoError,
    estadoVisible,
    ESTADO_APAGADA,
    motivoApagada,
    formDesdeOferta,
    diaMesDeFecha,
    formNuevo,
    formRepetida,
    MAX_ESCALONES,
    forzadoBajoPiso,
    forzadoEditar,
    forzadoInicial,
    hoyBA,
    listoParaSimular,
    modoFicha, textoSinGuardar,
    nombreDias,
    OPCIONES_DIAS,
    paradaPorPerdida,
    preguntaPerdida,
    textoFechas,
    altaYaGuardada,
    yaTermino,
    TEXTO_TIPO,
    cantidadEscalon,
    erroresEscalones,
    MENSAJE_ESCALERA_PESABLE,
    MENSAJE_DESCUENTO_CATEGORIA,
    descuentoCategoria,
    sinProductos,
    conParticipantes,
    ESTADO_SIN_PRODUCTOS,
    type ErrorEscalon,
    type EscalonForm,
    type FormOferta,
    type ItemForm,
  } from '../../lib/ofertasVista'
  import { fichaSinVerificar } from '../../lib/resultadoOferta'
  import { crearClienteProductos, type Producto } from '../../lib/productosApi'
  import { MARGEN_SUGERIDO_MAX_PB, MENSAJE_MARGEN_INVALIDO, parsearMargenPb } from '../../lib/formProducto'
  import { aplicarPrecioTotal, estadoMargen, textoMargenDelForm, type DatosCosto } from '../../lib/margenOferta'
  import { ESPERA_CALCULO_MS } from '../../lib/precioProducto'
  import { clienteOfertas, ofertasAlertas } from '../../stores/ofertasAlertas.svelte'
  import { irA } from '../../stores/ruta.svelte'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { pinDesdeTexto, pinDirecto } from '../../lib/ventanaPin'
  import { pedirCartelesDeOfertas } from '../../stores/eleccionEtiquetas.svelte'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import CampoPin from '../base/CampoPin.svelte'
  import ErrorCampo from '../base/ErrorCampo.svelte'
  import ErrorCarga from '../base/ErrorCarga.svelte'
  import Estado, { type TonoEstado } from '../base/Estado.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import CampoFecha from '../base/CampoFecha.svelte'
  import Icono from '../base/Icono.svelte'
  import Panel from '../base/Panel.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import CampoOferta from './CampoOferta.svelte'
  import Escalones from './Escalones.svelte'
  import PanelResultado, { type EstadoPanel } from './PanelResultado.svelte'
  import ConfirmarTerminar from './ConfirmarTerminar.svelte'
  import ProductosOferta, { type InfoProducto } from './ProductosOferta.svelte'
  import Simulador from './Simulador.svelte'
  import ConvieneParticipantes from './ConvieneParticipantes.svelte'
  import ConvieneMonto from './ConvieneMonto.svelte'
  import ParticipantesOferta from './ParticipantesOferta.svelte'
  import Guardado from '../productos/Guardado.svelte'

  /**
   * `id`: la oferta (null = nueva). `alCambiar`: se creó, guardó o terminó algo (la lista se vuelve a pedir). `alWhatsApp`: «Mandar
   * en WhatsApp» (abre la ventana sobre Ofertas).
   */
  let { id, alCambiar, alWhatsApp }: { id: number | null; alCambiar?: () => void; alWhatsApp?: (id: number) => void } = $props()

  const productosApi = crearClienteProductos(api)
  const combosApi = crearClienteCombosApi(api)
  const audio = crearAudioWeb()
  const MSG_PIN_REQUERIDO = 'Ingresá el PIN del Dueño para guardar la oferta bajo el margen mínimo.'
  const CODIGOS_PIN = ['bajo_piso', 'pin_requerido', 'pin_incorrecto', 'pin_formato', 'pin_bloqueado']
  const TIPOS = (Object.keys(TEXTO_TIPO) as TipoOferta[]).map((t) => ({ id: t, nombre: TEXTO_TIPO[t] }))

  type Destino = 'borrador' | 'activar' | 'guardar'

  // --- Estado ---
  let idActual: number | null | undefined // la oferta que muestra la ficha (null = nueva); lo cambia `abrir` o un alta
  let cargaSeq = 0
  let margenPorDefecto: number | null = null
  let oferta = $state.raw<Oferta | null>(null)
  let cargando = $state(true)
  let errorCarga = $state<string | null>(null)
  let form = $state<FormOferta>(formNuevo(null, hoyBA(new Date())))
  let conVentas = $state(false)
  // Resultado de la oferta («Cómo le fue») (T-PC5-12). `ventasVerificadas`: una ACTIVA no se deja editar hasta
  // que el GET resultado contesta 200 (falla cerrado, condición 2); el PUT igual devuelve `oferta_con_ventas`.
  let resultado = $state.raw<EstadoPanel>({ tipo: 'cargando' })
  let ventasVerificadas = $state(true)
  let resSeq = 0
  let info = $state<Record<number, InfoProducto>>({})
  let evaluacion = $state.raw<EvaluacionOferta | null>(null)
  let ritmo = $state.raw<Ritmo | null>(null)
  let sePisa = $state.raw<SePisa[]>([])
  let enVuelo = $state(false)
  let errorSimular = $state<string | null>(null)
  let errorGuardar = $state<string | null>(null)
  let ok = $state(false)
  const esDueno = $derived(operador.estado.rol === 'DUENO')
  let forzado = $state(forzadoInicial())
  // Con el Dueño ya verificado no se pide (RN-21, propuesta 0142).
  const sinPin = $derived(pinDirecto(operador.operador))
  let pin = $state('')
  let errorPin = $state<string | null>(null)
  let campoPin = $state<HTMLInputElement>()
  /** Código del último error al guardar (el solapamiento va en ámbar). */
  let codigoError = $state<string | null>(null)
  let terminarAbierto = $state(false)
  /** U-132: la pregunta antes de activar una oferta que pierde plata, y la oferta (tal cual) a la que ya se dijo que sí. */
  let perdida = $state<{ texto: string; json: string; titulo: string; verbo: string } | null>(null)
  let perdidaAceptada = ''
  /** Venta cruzada (lienzo 00f4): un solo «Descuento» con el selector $ | %; null = el que ya trae el formulario. */
  let modoDescuentoElegido = $state<'pesos' | 'pct' | null>(null)
  let productos = $state<ReturnType<typeof ProductosOferta>>()
  // «Margen que quiero ganar» (solo Dueño): ayuda para calcular el precio; no se guarda. El que se tocó último manda.
  let margenTexto = $state('')
  let ultimoTocado = $state<'margen' | 'precio'>('precio')
  let avisoMargen = $state<string | null>(null)
  let margenSeq = 0
  // Sin reactividad: marcas para las reglas de arriba.
  /** El alta cuya respuesta se perdió: lo que se mandó. */
  let altaIncierta: CuerpoOferta | null = null
  let puestoComo = ''
  let jsonAlFallar = ''
  let jsonAlGuardar = ''
  // Cambios sin guardar (guía §9): la oferta como se cargó o se guardó por última vez.
  let jsonBase = $state.raw<string | null>(null)
  function fijarBase(): void {
    jsonBase = JSON.stringify(cuerpoOferta(form))
  }
  function conCambios(): boolean {
    try {
      return jsonBase !== null && JSON.stringify(cuerpoOferta(form)) !== jsonBase
    } catch {
      return true
    }
  }
  let destinoUltimo: Destino = 'guardar'
  const sucio = $derived.by(() => jsonBase !== null && conCambios())

  const modoDescuento = $derived(modoDescuentoElegido ?? (form.descuentoPct.trim() !== '' && form.descuentoPesos.trim() === '' ? 'pct' : 'pesos'))
  const modo = $derived(modoFicha(oferta, conVentas))
  const soloLectura = $derived(modo === 'terminada')
  /** Vencida (activa con la fecha pasada): tampoco hay nada que sacar ni que decidir, como en la terminada (U-061). */
  const terminada = $derived(soloLectura || (oferta !== null && yaTermino(oferta, new Date())))
  const sinVerificar = $derived(oferta !== null && fichaSinVerificar(oferta.estado, ventasVerificadas))
  const congelado = $derived(modo === 'terminada' || modo === 'con-ventas' || sinVerificar)
  const ahora = new Date()
  /** RN-25: apagada sola bajo el costo. Una terminada o vencida ya no tiene nada que prender. */
  const apagada = $derived(terminada ? null : (oferta?.apagada ?? null))
  /** Con ventas y apagada: «Guardar» anda sin cambios y, si sigue bajo el costo, se pide el PIN acá. */
  const prenderConVentas = $derived(modo === 'con-ventas' && apagada !== null)

  const nota = $derived(modo === 'terminada' ? 'Esta oferta ya terminó: se puede ver, no cambiar.' : sinVerificar ? (resultado.tipo === 'error' ? 'No pudimos ver si ya tuvo ventas. Probá de nuevo.' : 'Comprobando si ya tuvo ventas…') : modo === 'con-ventas' ? 'Esta oferta ya tuvo ventas. Solo se puede cambiar el título y la fecha de fin.' : null)

  // --- Apertura ---
  function precioTexto(p: Producto): string {
    if (p.tipo === 'PESABLE' && p.precioKgCentavos !== null) return `${formatearPantalla(p.precioKgCentavos)} el kilo`
    if (p.precioVentaCentavos !== null) return formatearPantalla(p.precioVentaCentavos)
    return ''
  }

  function infoDe(p: Producto): InfoProducto {
    return { nombre: p.nombre, precio: precioTexto(p), costoCentavos: p.costoCentavos, normalCentavos: p.tipo === 'PESABLE' ? p.precioKgCentavos : p.precioVentaCentavos, grupo: p.grupoPrecio ?? null }
  }

  async function cargarInfo(o: Oferta): Promise<void> {
    const mia = cargaSeq
    const base: Record<number, InfoProducto> = {}
    for (const i of o.items) base[i.productoId] = { nombre: i.nombre, precio: '' }
    info = base
    await Promise.all(
      o.items.map(async (i) => {
        try {
          const p = await productosApi.ver(i.productoId)
          if (mia === cargaSeq) info[i.productoId] = infoDe(p)
        } catch {
          // la fila va sin precio
        }
      }),
    )
  }

  /** «Armar oferta» y «Repetir» (propuestas 0143 y 0146): la oferta nueva se abre con lo que ya se sabe. */
  async function tomarPrecarga(mia: number): Promise<void> {
    const pedida = tomarOfertaPrecargada()
    if (pedida === null) return
    try {
      if ('repetirId' in pedida) {
        const o = await clienteOfertas.obtener(pedida.repetirId)
        if (mia !== cargaSeq || form.items.length > 0) return
        form = formRepetida(o, hoyBA(new Date()))
        void cargarInfo(o)
        return
      }
      const p = await productosApi.ver(pedida.productoId)
      if (mia !== cargaSeq || form.items.length > 0) return
      elegirProducto('ITEM', p)
      const g = pedida.todoElGrupo && p.grupoPrecio && p.grupoPrecio.cantidadProductos > 1 ? p.grupoPrecio : null
      if (g !== null) form.grupo = g
      if (form.titulo.trim() === '') form.titulo = g?.nombre ?? p.nombre
      if (form.hasta === '' && pedida.hasta !== undefined) form.hasta = pedida.hasta
    } catch (e) {
      if (mia === cargaSeq) errorGuardar = mensajeError(e)
    }
  }

  function repetir(): void {
    if (oferta === null) return
    precargarOferta({ repetirId: oferta.id })
    irA(hrefGestion('ofertas', 'nueva'))
  }

  function limpiar(): void {
    errorCarga = null
    errorGuardar = null
    ok = false
    forzado = forzadoInicial()
    pin = ''
    errorPin = null
    codigoError = null
    terminarAbierto = false
    perdida = null
    perdidaAceptada = ''
    conVentas = false
    altaIncierta = null
    puestoComo = ''
    evaluacion = null
    ritmo = null
    sePisa = []
    simulados = null
    ejemploSimulado = null
    tituloAuto = ''
    errorCategoria = null
    descuentoDejado = false
    montoDejado = false
    info = {}
    modoDescuentoElegido = null
    errorServidor = null
    intentoInvalido = false
    margenTexto = ''
    ultimoTocado = 'precio'
    avisoMargen = null
  }

  /** Un solo GET resultado: alimenta el panel y, en una ACTIVA, `conVentas` (condición 2). Respuestas viejas descartadas. */
  async function cargarResultado(): Promise<void> {
    const o = oferta
    if (o === null) return
    const mia = ++resSeq
    resultado = { tipo: 'cargando' }
    try {
      const r = await combosApi.resultado(o.id)
      if (mia !== resSeq) return
      resultado = { tipo: 'listo', resultado: r }
      if (oferta?.estado === 'ACTIVA') {
        conVentas = conVentas || r.ventasAsociadas > 0
        ventasVerificadas = true
      }
    } catch (e) {
      if (mia !== resSeq) return
      resultado = { tipo: 'error', error: e }
    }
  }

  async function abrir(nuevoId: number | null): Promise<void> {
    const mia = ++cargaSeq
    resSeq++
    limpiar()
    ventasVerificadas = true
    resultado = { tipo: 'cargando' }
    if (nuevoId === null) {
      oferta = null
      form = formNuevo(margenPorDefecto, hoyBA(new Date()))
      fijarBase()
      cargando = false
      void enfocarTitulo(mia)
      await tomarPrecarga(mia)
      return
    }
    cargando = true
    try {
      const o = await clienteOfertas.obtener(nuevoId)
      if (mia !== cargaSeq) return
      oferta = o
      form = formDesdeOferta(o)
      jsonAlGuardar = JSON.stringify(cuerpoOferta(form))
      fijarBase()
      evaluacion = o.evaluacion
      ritmo = o.ritmo ?? null
      sePisa = o.sePisaCon ?? []
      void cargarInfo(o)
      cargando = false
      ventasVerificadas = o.estado !== 'ACTIVA'
      if (o.estado !== 'BORRADOR') void cargarResultado()
      marcarSalidasVistas(o)
    } catch (e) {
      if (mia !== cargaSeq) return
      errorCarga = mensajeError(e)
      cargando = false
    }
  }

  let ficha = $state<HTMLElement>()
  /** El foco sigue donde lo dejó la apertura: una lectura con el título vacío va al producto. */
  let focoInicial = false
  const enFicha = (testid: string) => ficha?.querySelector<HTMLInputElement>(`[data-testid="${testid}"]`)

  async function enfocarTitulo(mia: number): Promise<void> {
    await tick()
    const titulo = enFicha('oferta-titulo')
    if (mia !== cargaSeq || !titulo) return
    titulo.focus()
    focoInicial = true
    titulo.addEventListener('blur', () => (focoInicial = false), { once: true })
  }

  // Cambia la oferta pedida por la ruta (no cuando la ficha misma acaba de crearla: `idActual` ya vale ese id).
  $effect(() => {
    const nuevo = id
    untrack(() => {
      if (nuevo === idActual) return
      idActual = nuevo
      void abrir(nuevo)
    })
  })

  onMount(() => anotarSinGuardar(conCambios))

  let errorCategorias = $state(false)
  let leyendoCategorias = $state(false)
  async function cargarCategorias(): Promise<void> {
    leyendoCategorias = true
    try {
      categorias = (await productosApi.listarCategorias()).map(({ id, nombre }) => ({ id, nombre }))
      errorCategorias = false
    } catch {
      errorCategorias = true
    }
    leyendoCategorias = false
  }

  onMount(() => void cargarCategorias())

  onDestroy(() => {
    cargaSeq++
  })

  onMount(() => {
    // H5: el margen mínimo por defecto sale de la configuración (flags.oferta_margen_minimo_pb); si no viene, queda vacío.
    void crearClienteConfiguracion(api)
      .obtener()
      .then((c) => {
        const v = c.flags.valores.oferta_margen_minimo_pb
        if (typeof v !== 'number' || !Number.isSafeInteger(v)) return
        margenPorDefecto = v
        if (idActual === null && form.margenMinimo === '') {
          const limpia = !conCambios()
          form.margenMinimo = formNuevo(v, '').margenMinimo
          if (limpia) fijarBase()
        }
      })
      .catch(() => {})
  })

  // --- Simulador: 300 ms después del último cambio, solo con datos completos; respuestas viejas descartadas ---
  let simSeq = 0
  $effect(() => {
    if (cargando || modo === 'terminada') return
    // En una escalera se simula con los escalones que están bien, así cada renglón correcto muestra lo que deja.
    const buenos = esEscalera ? escalonesBuenos : null
    const simulado = buenos === null ? form : { ...form, escalones: buenos.map((b) => b.escalon) }
    // `noAdmitido` no se mira acá: depende de `errorSimular`, que este efecto escribe, y volvería a pedir sin fin.
    const cuerpo = listoParaSimular(simulado) && !(buenos !== null && simulado.items[0]?.tipoProducto === 'PESABLE') ? cuerpoOferta(simulado) : null
    const mia = ++simSeq
    errorSimular = null
    if (cuerpo === null) {
      evaluacion = null
      simulados = null
      ejemploSimulado = null
      return
    }
    const t = setTimeout(() => {
      const propia = typeof idActual === 'number' ? { oferta_id: idActual } : {}
      clienteOfertas.simularCompleto({ ...cuerpo, ...propia }).then(
        (s) => {
          if (mia !== simSeq) return
          evaluacion = s.evaluacion
          ritmo = s.ritmo
          sePisa = s.sePisaCon
          simulados = s.participantes ?? null
          ejemploSimulado = s.ejemplo ?? null
        },
        (e) => {
          if (mia !== simSeq) return
          evaluacion = null
          simulados = null
          ejemploSimulado = null
          errorSimular = mensajeError(e)
          // El índice es el de lo que se mandó: vuelve al renglón de la ficha.
          anotarErrorEscalon(e, (k) => buenos?.[k]?.indice)
        },
      )
    }, 300)
    return () => clearTimeout(t)
  })

  // --- Margen ↔ precio (solo Dueño) ---
  const datosCosto = $derived.by(() => {
    const m: Record<number, DatosCosto | undefined> = {}
    for (const [k, v] of Object.entries(info)) {
      if (v.costoCentavos !== undefined) m[Number(k)] = { nombre: v.nombre, costoCentavos: v.costoCentavos, normalCentavos: v.normalCentavos ?? null }
    }
    return m
  })
  const estadoM = $derived(esDueno ? estadoMargen(form, datosCosto) : ({ ok: false, motivo: 'incompleto' } as const))
  const margenActivo = $derived(estadoM.ok && !congelado)
  /** Por qué el Margen está apagado, si no se ve solo (sin productos cargados, se ve). */
  const notaMargen = $derived.by(() => {
    if (!esDueno || congelado || estadoM.ok) return null
    if (estadoM.motivo === 'sin-productos') return null
    if (estadoM.motivo === 'falta-costo') return `A «${estadoM.nombre}» le falta el costo.`
    if (estadoM.motivo === 'falta-precio') return `A «${estadoM.nombre}» le falta el precio.`
    if (form.items.some((i) => datosCosto[i.productoId] === undefined)) return 'Buscando el costo…'
    return 'Completá las cantidades para calcular por margen.'
  })
  /** Oferta por kilo (propuesta 0130): el precio, el margen y el ritmo son del kilo. */
  const porKilo = $derived(esPorKilo(form))
  const normalKilo = $derived(porKilo ? (info[form.items[0].productoId]?.normalCentavos ?? null) : null)
  const unidadCantidad = $derived(form.items[0]?.tipoProducto === 'PESABLE' ? 'kg' : 'unid.')
  const rotuloImporte = $derived.by(() => {
    if (form.tipo === 'CRUZADA') return 'Descuento en el producto ofrecido'
    if (form.tipo === 'COMBO') return 'Precio del combo'
    if (form.tipo === 'CANTIDAD') {
      const n = form.cantidadMinima.trim()
      if (!/^\d+$/.test(n)) return 'Precio por el lote'
      return unidadCantidad === 'kg' ? `Precio por los ${n} kg` : `Precio por las ${n}`
    }
    return 'Precio de la oferta'
  })
  $effect(() => {
    const e = estadoM
    const ultimo = ultimoTocado
    if (cargando || !esDueno) return
    if (ultimo === 'precio') {
      // El precio manda: el margen que resulta (vacío si no hay o es negativo).
      margenTexto = e.ok ? textoMargenDelForm(untrack(() => form), e.resumen, untrack(() => modoDescuento)) : ''
      avisoMargen = null
      return
    }
    if (!e.ok) return
    const texto = margenTexto.trim()
    avisoMargen = null
    if (texto === '') return
    const pb = parsearMargenPb(texto)
    if (pb === null || pb > MARGEN_SUGERIDO_MAX_PB) {
      avisoMargen = MENSAJE_MARGEN_INVALIDO
      return
    }
    const mia = ++margenSeq
    const t = setTimeout(() => {
      productosApi.precioSugerido(e.resumen.costoTotal, null, pb).then(
        (s) => {
          if (mia !== margenSeq) return
          const r = aplicarPrecioTotal(form, e.resumen, s.precioCentavos)
          if (!r.ok) {
            avisoMargen = r.aviso
            return
          }
          avisoMargen = null
          if ('precio' in r) form.precio = r.precio
          else {
            form.descuentoPesos = r.descuentoPesos
            form.descuentoPct = ''
            modoDescuentoElegido = 'pesos'
          }
        },
        (err) => {
          if (mia === margenSeq) avisoMargen = mensajeError(err)
        },
      )
    }, ESPERA_CALCULO_MS)
    return () => {
      clearTimeout(t)
      margenSeq++
    }
  })

  // AD-4: cualquier edición borra la caja roja del piso (y el forzado pendiente) y el «guardada».
  $effect(() => {
    const j = JSON.stringify(cuerpoOferta(form))
    untrack(() => {
      if (forzado.mensaje !== null && j !== jsonAlFallar) forzado = forzadoEditar(forzado)
      if (ok && j !== jsonAlGuardar) ok = false
    })
  })

  // --- Por categoría (RF-14, RN-31, T-NUE-159) ---
  const esCategoria = $derived(form.tipo === 'CATEGORIA')
  let categorias = $state.raw<CategoriaOferta[]>([])
  /** Los participantes de lo que se está armando (del simulador). */
  let simulados = $state.raw<Participantes | null>(null)
  /** Lo que contestó el servidor: bajo un campo o (`campo` null) bajo los tres. */
  let errorCategoria = $state.raw<{ campo: 'categoria' | 'montoMinimo' | 'descuentoPct' | null; mensaje: string } | null>(null)
  let descuentoDejado = $state(false)
  const descuentoPb = $derived(descuentoCategoria(form.descuentoPct))
  /** Los de la oferta guardada (con salidas y fechas), mientras no se cambie la cuenta. */
  const mismoUniverso = $derived(
    (esCategoria && form.categoriaId === oferta?.categoria?.id) || (form.tipo === 'MONTO' && oferta?.tipo === 'MONTO' && montoMinimoDe(form.montoMinimo) === oferta.montoMinimoCentavos),
  )
  const guardados = $derived(mismoUniverso && descuentoPb === oferta?.descuentoPb && parsearPb(form.margenMinimo) === oferta?.margenMinimoPb ? (oferta?.participantes ?? null) : null)
  const completo = $derived((esCategoria && form.categoriaId !== null) || (form.tipo === 'MONTO' && montoMinimoDe(form.montoMinimo) !== null))
  const participantes = $derived(completo && descuentoPb !== null ? (guardados ?? simulados) : null)
  const opcionesCategoria = $derived.by(() => {
    const propia = oferta?.categoria
    const todas = propia && !categorias.some((c) => c.id === propia.id) ? [...categorias, propia] : categorias
    return [{ id: null as number | null, nombre: 'Elegí una categoría' }, ...[...todas].sort((a, b) => a.nombre.localeCompare(b.nombre, 'es')).map((c) => ({ id: c.id as number | null, nombre: c.nombre }))]
  })
  const nombreCategoria = $derived(opcionesCategoria.find((o) => o.id !== null && o.id === form.categoriaId)?.nombre ?? '')
  const motivoCategoria = $derived.by(() => {
    if (!esCategoria) return null
    if (form.categoriaId === null || descuentoPb === null) return 'Para ver cuánto ganás, elegí la categoría y el descuento.'
    if (participantes === null) {
      const falta = congelado ? [] : faltaParaSimular(form)
      if (falta.length > 0) return `Para ver cuánto ganás, completá ${falta.join(' y ')}.`
      return errorSimular ?? 'Calculando…'
    }
    if (participantes.total === 0) return `${nombreCategoria} no tiene productos para esta oferta.`
    if (participantes.participan > 0) return null
    return oferta?.estado === 'ACTIVA' && guardados !== null ? 'Hoy no participa ningún producto.' : `Ningún producto de ${nombreCategoria} llega a tu margen con ese descuento.`
  })
  const vacia = $derived(oferta !== null && !terminada && sinProductos(oferta))
  /** El «%» no se separa de su número al partir el renglón. */
  function errorDescuento(): string | null {
    const suyo = errorCategoria?.campo === 'descuentoPct' ? errorCategoria.mensaje : descuentoDejado && form.descuentoPct.trim() !== '' && descuentoPb === null ? MENSAJE_DESCUENTO_CATEGORIA : null
    return (errorDe('descuentoPct') ?? suyo)?.replaceAll(' %', '\u00a0%') ?? null
  }
  $effect(() => {
    void [form.tipo, form.categoriaId, form.montoMinimo, form.descuentoPct, form.margenMinimo]
    untrack(() => (errorCategoria = null))
  })

  // --- Por monto (RF-14, T-NUE-160). Comparte con la categoría los participantes, «Sumarlo» y sus errores. ---
  const esMonto = $derived(form.tipo === 'MONTO')
  const montoCentavos = $derived(montoMinimoDe(form.montoMinimo))
  let ejemploSimulado = $state.raw<EjemploMonto | null>(null)
  const ejemplo = $derived(guardados !== null && oferta?.ejemplo !== undefined ? oferta.ejemplo : ejemploSimulado)
  let montoDejado = $state(false)
  const errorMonto = $derived(errorCategoria?.campo === 'montoMinimo' ? errorCategoria.mensaje : montoDejado && form.montoMinimo.trim() !== '' && montoCentavos === null ? MENSAJE_FALTA_MONTO : null)
  const motivoMonto = $derived.by(() => {
    if (!esMonto) return null
    if (montoCentavos === null || descuentoPb === null) return MENSAJE_FALTA_IMPORTE
    if (participantes === null) {
      const falta = congelado ? [] : faltaParaSimular(form)
      if (falta.length > 0) return `Para ver cuánto ganás, completá ${falta.join(' y ')}.`
      return errorSimular ?? 'Calculando…'
    }
    if (participantes.participan > 0) return null
    return oferta?.estado === 'ACTIVA' && guardados !== null ? 'Hoy no participa ningún producto.' : MENSAJE_NINGUNO_LLEGA
  })
  /** El título se completa solo mientras no se haya escrito otro. */
  let tituloAuto = ''
  $effect(() => {
    if (form.tipo !== 'MONTO') return
    const t = tituloMonto(form)
    untrack(() => {
      if (form.titulo.trim() === '' || form.titulo === tituloAuto) form.titulo = t
      tituloAuto = t
    })
  })

  /** Abrir la ficha apaga la franja de los que salieron solos. Si falla, la franja queda: no hay nada que avisar. */
  function marcarSalidasVistas(o: Oferta): void {
    const hasta = o.participantes?.ultimaSalidaId ?? 0
    if (o.estado === 'ACTIVA' && hasta > 0) void clienteOfertas.salidasVistas(o.id, hasta).catch(() => {})
  }

  /** «Sumarlo»: si ya no cumple, se vuelve a leer la ficha para que muestre su motivo; el error lo dice su renglón. */
  async function sumar(productoId: number): Promise<void> {
    const o = oferta
    if (o === null) return
    const mia = cargaSeq
    try {
      const p = await clienteOfertas.aceptarParticipante(o.id, productoId)
      if (mia === cargaSeq && oferta !== null) oferta = conParticipantes(oferta, p)
      alCambiar?.()
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'no_cumple') {
        const nueva = await clienteOfertas.obtener(o.id).catch(() => null)
        if (nueva !== null && mia === cargaSeq) oferta = nueva
      }
      throw e
    }
  }

  // --- Edición ---
  function cambiarTipo(t: TipoOferta): void {
    if (t === form.tipo) return
    let items: ItemForm[] = form.items
    if (porParticipantes(t) || (form.tipo === 'CRUZADA') !== (t === 'CRUZADA')) items = []
    else if (t !== 'COMBO' && t !== 'CRUZADA') items = items.slice(0, 1)
    form.items = items
    if (t === 'COMBO' || t === 'CRUZADA' || porParticipantes(t)) form.grupo = undefined
    // El título que puso «Por monto» no le sirve a otro tipo.
    if (form.tipo === 'MONTO' && form.titulo === tituloAuto) form.titulo = ''
    form.tipo = t
  }

  function elegirProducto(rol: string, p: Producto): void {
    info[p.id] = infoDe(p)
    form.grupo = undefined // el grupo era del producto anterior
    const pesable = p.tipo === 'PESABLE'
    const nuevo: ItemForm = { productoId: p.id, tipoProducto: pesable ? 'PESABLE' : 'NORMAL', cantidad: pesable ? '100' : '1', rol, nombre: p.nombre }
    const suma = rol === 'DISPARADOR' || (rol === 'ITEM' && form.tipo === 'COMBO')
    const i = form.items.findIndex((x) => x.rol === rol)
    if (suma || i < 0) form.items = [...form.items, nuevo]
    else form.items[i] = nuevo
  }

  function quitarProducto(i: number): void {
    form.items = form.items.filter((_, k) => k !== i)
    form.grupo = undefined
  }

  // --- Escalera (RF-14, RN-31) ---
  const esEscalera = $derived(form.tipo === 'ESCALERA')
  /** «Menor al normal» depende del precio de hoy: con ventas o terminada ya no se mira. */
  const normalEscalera = $derived(esEscalera && !congelado && form.items[0] ? (info[form.items[0].productoId]?.normalCentavos ?? null) : null)
  /** Lo que contestó el servidor sobre una celda; se va al editar. */
  let errorServidor = $state.raw<ErrorEscalon | null>(null)
  let tabla = $state<ReturnType<typeof Escalones>>()
  const erroresEsc = $derived(esEscalera && !congelado ? erroresEscalones(form.escalones, normalEscalera) : [])
  /** Los que se muestran: lo vacío recién al querer guardar; por renglón, primero el de la cantidad. */
  const erroresVisibles = $derived.by(() => {
    const vacio = (e: ErrorEscalon): boolean =>
      e.escalon === null || (e.campo === 'cantidad_desde' ? form.escalones[e.escalon].cantidad : form.escalones[e.escalon].precio).trim() === ''
    const r = erroresEsc.filter((e) => intentoInvalido || !vacio(e))
    const s = errorServidor
    return s !== null && !r.some((e) => e.escalon === s.escalon) ? [...r, s] : r
  })
  const escalonesBuenos = $derived.by(() => {
    const r: { escalon: EscalonForm; indice: number }[] = []
    form.escalones.forEach((escalon, indice) => {
      if (erroresEscalones([...r.map((x) => x.escalon), escalon], normalEscalera).length === 0) r.push({ escalon, indice })
    })
    return r
  })
  /** El producto elegido no puede ir en una escalera (la frase va bajo los productos y en «¿Conviene?»). */
  const NO_ADMITIDOS = [MENSAJE_ESCALERA_PESABLE, 'Un producto de precio libre no puede ir en una oferta.', 'Una escalera lleva un solo producto o un grupo.']
  const noAdmitido = $derived(
    !esEscalera || congelado ? null : form.items[0]?.tipoProducto === 'PESABLE' ? MENSAJE_ESCALERA_PESABLE : errorSimular !== null && NO_ADMITIDOS.includes(errorSimular) ? errorSimular : null,
  )
  const motivoSinCalcular = $derived.by(() => {
    if (!esEscalera || congelado) return null
    if (noAdmitido !== null) return noAdmitido
    if (erroresVisibles.some((e) => e.escalon !== null)) return 'Para ver cuánto ganás, corregí los escalones.'
    // Falta un escalón entero: si además falta otra cosa, la frase de siempre las junta.
    return faltaParaSimular(form).every((f) => f === 'los escalones') && !form.escalones.some((e) => cantidadEscalon(e.cantidad) !== null && e.precio.trim() !== '')
      ? 'Para ver cuánto ganás, completá un escalón.'
      : null
  })
  const vendidoEscalera = $derived.by(() => {
    if (!esEscalera || resultado.tipo !== 'listo') return null
    const r = resultado.resultado
    if (r.ventasAsociadas === 0 || r.sinOfertaCentavos === undefined) return null
    return { ganadoCentavos: r.conjunto.netaCentavos, sinOfertaCentavos: r.sinOfertaCentavos, porDia: r.vendidasPorDia ?? 0 }
  })

  /** true: el error era de una celda de la tabla y quedó anotado. */
  function anotarErrorEscalon(e: unknown, indiceDe: (k: number) => number | undefined = (k) => k): boolean {
    if (!(e instanceof ErrorApi)) return false
    const { escalon, campo } = e.detalle
    const i = typeof escalon === 'number' ? indiceDe(escalon) : undefined
    if (i === undefined || (campo !== 'cantidad_desde' && campo !== 'precio_centavos')) return false
    errorServidor = { escalon: i, campo, mensaje: e.message }
    return true
  }
  // Cualquier cambio en la tabla o en los productos borra lo que había contestado el servidor.
  $effect(() => {
    void JSON.stringify([form.escalones, form.items, form.tipo])
    untrack(() => (errorServidor = null))
  })

  const diasElegidos = $derived((form.diasSemana ?? []).join(','))
  const opcionesDias = $derived(OPCIONES_DIAS.some((o) => o.id === diasElegidos) ? OPCIONES_DIAS : [...OPCIONES_DIAS, { id: diasElegidos, nombre: nombreDias(form.diasSemana ?? []) }])
  function elegirDias(v: string): void {
    form.diasSemana = v === '' ? undefined : v.split(',').map(Number)
  }

  // --- Guardado ---
  function aplicar(o: Oferta): void {
    const eraBorrador = oferta?.estado === 'BORRADOR'
    oferta = o
    if (eraBorrador && o.estado === 'ACTIVA') {
      // recién activada: todavía no pudo tener ventas
      conVentas = false
      ventasVerificadas = true
    }
    form = formDesdeOferta(o)
    ultimoTocado = 'precio' // el precio guardado no se recalcula solo
    jsonAlGuardar = JSON.stringify(cuerpoOferta(form))
    fijarBase()
    evaluacion = o.evaluacion
    if (o.sePisaCon) sePisa = o.sePisaCon
    ok = true
    errorGuardar = null
    forzado = forzadoInicial()
    puestoComo = ''
    altaIncierta = null
    void ofertasAlertas.cargar()
    alCambiar?.()
    if (idActual !== o.id) idActual = o.id
    if (id !== o.id) irA(hrefGestion('ofertas', o.id))
    if (o.estado !== 'BORRADOR') void cargarResultado()
  }

  /** `mia`: la ficha desde la que se guardó. Si ya se dejó, la respuesta no la toca (se guardó igual). */
  async function correr(destino: Destino, mia: number, pin?: string): Promise<void> {
    const cuerpo = pin !== undefined ? cuerpoForzado(form, pin) : cuerpoOferta(form)
    const json = JSON.stringify(cuerpoOferta(form))
    // AD-1: si se perdió la respuesta de un alta, antes de reintentar se mira si el borrador quedó creado.
    if (idActual === null && altaIncierta !== null) {
      const hallada = altaYaGuardada(await clienteOfertas.listar(), altaIncierta, new Date())
      altaIncierta = null
      if (mia !== cargaSeq) return
      if (hallada !== undefined) {
        idActual = hallada.id
        oferta = hallada
      }
    }
    const actual = idActual
    const eraBorrador = oferta?.estado === 'BORRADOR'
    let o: Oferta
    if (actual === null || actual === undefined) {
      try {
        o = await clienteOfertas.crear({ ...cuerpo, estado: destino === 'activar' ? 'ACTIVA' : 'BORRADOR' })
      } catch (e) {
        if (e instanceof ErrorApi && e.codigo === 'sin_conexion') altaIncierta = cuerpo
        throw e
      }
    } else if (destino === 'activar' && eraBorrador) {
      if (puestoComo !== json) {
        const puesta = await clienteOfertas.modificar(actual, cuerpo)
        if (mia === cargaSeq) {
          oferta = puesta
          puestoComo = json
        }
      }
      try {
        o = await clienteOfertas.activar(actual, pin !== undefined ? { pin } : undefined)
      } catch (e) {
        // «Ningún producto llega…» va tal cual bajo los campos.
        if (e instanceof ErrorApi && !CODIGOS_PIN.includes(e.codigo) && e.codigo !== 'sin_participantes') throw new ErrorApi(e.codigo, `Se guardó como borrador; no se activó. ${e.message}`, e.estado, e.detalle)
        throw e
      }
    } else {
      o = await clienteOfertas.modificar(actual, cuerpo)
    }
    if (mia !== cargaSeq) return alCambiar?.()
    aplicar(o)
  }

  function manejar(e: unknown): void {
    if (e instanceof ErrorApi && porParticipantes(form.tipo)) {
      const suyo = form.tipo === 'MONTO' ? campoDeErrorMonto(e) : campoDeErrorCategoria(e)
      const campo = suyo === 'participantes' ? null : suyo
      if (campo !== null || e.codigo === 'sin_participantes') {
        errorCategoria = { campo, mensaje: e.message }
        return
      }
    }
    if (e instanceof ErrorApi) {
      if (e.codigo === 'bajo_piso') {
        forzado = forzadoBajoPiso(forzado, e.message)
        jsonAlFallar = JSON.stringify(cuerpoOferta(form))
        // Apagada con ventas: el PIN aparece recién acá y queda con el foco.
        if (prenderConVentas || esEscalera) void tick().then(() => campoPin?.focus())
        return
      }
      if (e.codigo === 'oferta_con_ventas') conVentas = true
      if (e.codigo === 'oferta_finalizada' && idActual !== null && idActual !== undefined) {
        void clienteOfertas.obtener(idActual).then((o) => (oferta = o), () => {})
      }
    }
    if (e instanceof ErrorApi && CODIGOS_PIN.includes(e.codigo)) {
      errorPin = e.message
      pin = ''
      campoPin?.focus()
      return
    }
    if (anotarErrorEscalon(e)) {
      const s = errorServidor
      void tick().then(() => tabla?.enfocar(s?.escalon ?? null, s?.campo ?? null))
      return
    }
    codigoError = e instanceof ErrorApi ? e.codigo : null
    errorGuardar = mensajeError(e)
  }

  // Un campo escrito que el backend no entendería no se omite en silencio: no se envía nada y se marca el campo.
  let intentoInvalido = $state(false)
  const invalidos = $derived(intentoInvalido ? erroresOferta(form, modoDescuento, normalEscalera) : [])
  const errorDe = (c: CampoError): string | null => invalidos.find((x) => x.campo === c)?.mensaje ?? null
  $effect(() => {
    if (intentoInvalido && erroresOferta(form, modoDescuento, normalEscalera).length === 0) intentoInvalido = false
  })

  /** Dónde se arregla cada error. */
  const TESTID_DE: Record<CampoError, string> = {
    titulo: 'oferta-titulo',
    categoria: 'oferta-categoria',
    productos: 'buscar-producto-oferta',
    complemento: 'buscar-producto-complemento',
    cantidadItem: 'oferta-producto-cantidad',
    montoMinimo: 'oferta-monto-minimo',
    cantidadMinima: 'oferta-cantidad-minima',
    escalones: 'escalon-agregar',
    precio: 'oferta-precio',
    descuentoPesos: 'oferta-descuento-pesos',
    descuentoPct: 'oferta-descuento-pct',
    margenMinimo: 'oferta-margen-minimo',
    desde: 'oferta-desde',
    hasta: 'oferta-hasta',
  }

  /** Queda menos que el margen mínimo: se muestra el aviso y el campo del PIN. */
  const bajoMargen = $derived(
    prenderConVentas
      ? forzado.mensaje !== null || (esEscalera && (evaluacion?.escalones?.some((e) => e.margenCentavos < 0) ?? false))
      : !porParticipantes(form.tipo) && !congelado &&(forzado.mensaje !== null || (evaluacion !== null && !evaluacion.cumplePiso && erroresEsc.length === 0 && (sucio || modo === 'nueva' || modo === 'borrador' || apagada !== null))),
  )
  /** El pedido de PIN de la escalera es un solo renglón, con su frase. */
  const textoPinEscalera = $derived(
    `${prenderConVentas ? 'Sigue por debajo del costo' : 'No llega a tu margen mínimo'}: ${sinPin ? 'se puede activar igual' : 'se activa con el PIN del Dueño'} y queda registrado.`,
  )

  async function guardar(destino: Destino): Promise<void> {
    if (enVuelo) return
    // Con ventas los escalones ya no se cambian: no se vuelven a mirar.
    const malos = erroresOferta(form, modoDescuento, normalEscalera).filter((x) => !(congelado && x.campo === 'escalones'))
    if (malos.length > 0) {
      intentoInvalido = true
      ok = false
      codigoError = null
      errorGuardar = null
      await tick()
      if (malos[0].campo === 'escalones') tabla?.enfocar(erroresEsc[0]?.escalon ?? null, erroresEsc[0]?.campo ?? null)
      else enFicha(TESTID_DE[malos[0].campo])?.focus()
      return
    }
    // Un borrador se guarda sin PIN; activar o guardar una activa bajo el margen lo manda si está escrito (AD-4).
    const conPin = (sinPin || pin !== '') && bajoMargen && (destino !== 'borrador' || forzado.mensaje !== null)
    if (!conPin && forzado.mensaje !== null) {
      errorPin = MSG_PIN_REQUERIDO
      campoPin?.focus()
      return
    }
    const mia = cargaSeq
    enVuelo = true
    errorGuardar = null
    errorPin = null
    ok = false
    destinoUltimo = destino
    try {
      const parada = paradaPorPerdida(destino, oferta?.estado === 'ACTIVA')
      // Con ventas y apagada no se pregunta antes: el backend contesta bajo el costo y la ficha pide el PIN.
      // Por categoría ninguno que pierda participa: no hay nada que preguntar.
      if (parada !== null && !prenderConVentas && !porParticipantes(form.tipo) &&(await preguntarSiPierde(parada))) return
      if (mia !== cargaSeq) return
      await correr(destino, mia, conPin ? pin : undefined)
      pin = ''
    } catch (e) {
      if (mia === cargaSeq) manejar(e)
    } finally {
      enVuelo = false
    }
  }

  /**
   * U-132: con lo que calcula el backend para lo que se va a activar (la vista puede estar atrasada). true = quedó la
   * pregunta abierta. Si no se puede calcular, sigue: el backend valida igual al activar.
   */
  async function preguntarSiPierde(parada: { titulo: string; verbo: string }): Promise<boolean> {
    if (!listoParaSimular(form)) return false
    const cuerpo = cuerpoOferta(form)
    const json = JSON.stringify(cuerpo)
    if (json === perdidaAceptada) return false
    const mia = cargaSeq
    let texto: string | null
    try {
      const s = await clienteOfertas.simularCompleto({ ...cuerpo, ...(typeof idActual === 'number' ? { oferta_id: idActual } : {}) })
      texto = preguntaPerdida(s.evaluacion, form.tipo, form.items[0]?.tipoProducto === 'PESABLE')
    } catch {
      return false
    }
    if (texto === null || mia !== cargaSeq) return false
    perdida = { texto, json, ...parada }
    return true
  }

  function activarIgual(): void {
    if (perdida === null) return
    perdidaAceptada = perdida.json
    perdida = null
    void guardar(destinoUltimo)
  }

  /** Enter en el PIN repite lo último que se intentó (o lo principal de la ficha). */
  function alTeclearPin(ev: KeyboardEvent): void {
    if (ev.key !== 'Enter' || ev.defaultPrevented) return
    ev.preventDefault()
    void guardar(forzado.mensaje !== null ? destinoUltimo : modo === 'nueva' || modo === 'borrador' ? 'activar' : 'guardar')
  }

  async function terminar(): Promise<void> {
    const actual = oferta
    if (enVuelo || actual === null) return
    enVuelo = true
    errorGuardar = null
    try {
      const o = await clienteOfertas.finalizar(actual.id)
      terminarAbierto = false
      oferta = o
      form = formDesdeOferta(o)
      fijarBase()
      evaluacion = o.evaluacion
      conVentas = false
      ok = false
      forzado = forzadoInicial()
      void ofertasAlertas.cargar()
      alCambiar?.()
      void cargarResultado()
    } catch (e) {
      terminarAbierto = false
      manejar(e)
    } finally {
      enVuelo = false
    }
  }

  /**
   * Lectura del lector (RN-15): solo llena el buscador de productos. Con el foco en otro campo (precio, título, fechas),
   * con la ficha congelada o la confirmación abierta se ignora con sonido de error; si cayó en el PIN, además se borra lo
   * que escribió.
   */
  export function leer(codigo: string): void {
    const enTituloRecienAbierto = focoInicial && form.titulo === '' && document.activeElement === enFicha('oferta-titulo')
    if (campoPin !== undefined && document.activeElement === campoPin) pin = ''
    else if ((enTituloRecienAbierto || !enOtroCampo()) && !congelado && !terminarAbierto && perdida === null && !cargando && productos) {
      productos.recibirLectura(codigo)
      return
    }
    audio.error()
  }

  /** El foco está en un campo de la ficha que no es un buscador de productos. */
  function enOtroCampo(): boolean {
    const el = document.activeElement
    if (!(el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement || el instanceof HTMLSelectElement)) return false
    if (el instanceof HTMLInputElement && (el.type === 'radio' || el.type === 'checkbox')) return false
    return !(el.dataset.testid ?? '').startsWith('buscar-producto-')
  }

  const estadoCabecera = $derived.by<{ tono: TonoEstado; texto: string } | null>(() => {
    if (oferta === null) return null
    const t = modo === 'terminada' ? 'Terminada' : estadoVisible(oferta, ahora)
    if (t === 'Terminada' || t === 'Vencida') return { tono: 'apagado', texto: t }
    if (t === 'Borrador') return { tono: 'info', texto: t }
    if (t === ESTADO_APAGADA) return { tono: 'error', texto: t }
    if (t === ESTADO_SIN_PRODUCTOS) return { tono: 'atencion', texto: t }
    if (t.startsWith('Empieza')) return { tono: 'espera', texto: t }
    return { tono: 'listo', texto: 'Vigente' }
  })
  // El nombre va en el campo «Título», justo abajo: acá no se repite.
  const armo = $derived(oferta === null ? null : textoArmadaPor(oferta, operador.operador?.nombre))
  const titulo = $derived(modo === 'nueva' ? 'Oferta nueva' : 'Oferta')
  const activa = $derived(modo === 'activa' || modo === 'con-ventas')
  const sinGuardar = $derived(textoSinGuardar(modo, sucio))
  const SECCION = 'm-0 flex h-6 shrink-0 items-end border-b border-linea pb-1 text-detalle font-bold text-azul'
</script>

{#snippet margenMinimo()}
  <CampoOferta class={esEscalera ? 'w-59' : 'w-32'} rotulo="Margen mínimo" unidad="%" inputmode="decimal" testid="oferta-margen-minimo" bind:valor={form.margenMinimo} error={errorDe('margenMinimo')} disabled={congelado} />
{/snippet}

{#snippet escalera()}
  <h3 class="{SECCION} justify-between gap-3">
    Precio de la oferta<span class="min-w-0 truncate text-right font-medium text-tinta-suave" title="Llevando 1 paga el precio normal · todas las unidades llevan el precio del escalón">Llevando 1 paga el precio normal · todas las unidades llevan el precio del escalón</span>
  </h3>
  <Escalones bind:this={tabla} bind:escalones={form.escalones} evaluados={evaluacion?.escalones ?? []} errores={erroresVisibles} deshabilitado={congelado} {terminada} />
  <div class="flex shrink-0 flex-wrap items-start gap-2.5">
    {@render margenMinimo()}
    {#if !terminada}
      <span class="mt-4.5 flex items-center gap-2">
        <Boton variante="agregar" icono="mas" disabled={congelado || form.escalones.length >= MAX_ESCALONES} data-testid="escalon-agregar" onclick={() => ((intentoInvalido = false), void tabla?.agregar())}>Agregar un escalón</Boton>
        <span class="whitespace-nowrap text-detalle font-medium text-tinta-suave" data-testid="escalones-contador">{form.escalones.length} de {MAX_ESCALONES}</span>
      </span>
    {/if}
  </div>
{/snippet}

{#snippet pedirPinEscalera()}
  <div class="flex shrink-0 flex-wrap items-center gap-x-2.5 gap-y-1 rounded-control border border-linea bg-fondo px-2.5 py-2" data-testid="sim-bajo-piso">
    <Icono nombre="candado" class="text-tinta-suave" />
    <span class="min-w-0 flex-1 text-detalle text-tinta-suave">{textoPinEscalera}</span>
    {#if !sinPin}
      <CampoPin bind:elemento={campoPin} value={pin} data-testid="oferta-pin" oninput={(ev) => ((pin = pinDesdeTexto(ev.currentTarget.value)), (ev.currentTarget.value = pin), (errorPin = null))} onkeydown={alTeclearPin} />
    {/if}
    <!-- Sin PIN escrito, «Guardar y activar» contesta qué escalón pide más: va en el mismo lugar que el error del PIN. -->
    {#if errorPin ?? forzado.mensaje}<ErrorCampo class="w-full justify-end" data-testid="oferta-pin-error">{errorPin ?? forzado.mensaje}</ErrorCampo>{/if}
  </div>
{/snippet}

{#snippet precios()}
  <h3 class={SECCION}>Precio de la oferta</h3>
  <div class="flex shrink-0 flex-wrap items-start gap-2.5" data-testid={esDueno ? 'oferta-margen-bloque' : undefined}>
    {#if form.tipo === 'CANTIDAD'}
      <CampoOferta class="w-24" rotulo="Llevando" unidad={unidadCantidad} inputmode="numeric" testid="oferta-cantidad-minima" obligatorio={!soloLectura} bind:valor={form.cantidadMinima} error={errorDe('cantidadMinima')} disabled={congelado} />
    {/if}
    {#if form.tipo === 'CRUZADA'}
      {#if modoDescuento === 'pesos'}
        <CampoOferta class="min-w-44 flex-1" rotulo={rotuloImporte} unidad="$" importe inputmode="decimal" testid="oferta-descuento-pesos" obligatorio={!soloLectura} bind:valor={form.descuentoPesos} error={errorDe('descuentoPesos')} disabled={congelado} alEscribir={() => (ultimoTocado = 'precio')} />
      {:else}
        <CampoOferta class="min-w-44 flex-1" rotulo={rotuloImporte} unidad="%" inputmode="decimal" testid="oferta-descuento-pct" obligatorio={!soloLectura} bind:valor={form.descuentoPct} error={errorDe('descuentoPct')} disabled={congelado} alEscribir={() => (ultimoTocado = 'precio')} />
      {/if}
      <FilaBotones
        class="mt-4.5"
        opciones={[{ id: 'pesos', nombre: '$' }, { id: 'pct', nombre: '%' }]}
        elegido={modoDescuento}
        etiqueta="Descuento en pesos o en porcentaje"
        testid="oferta-descuento-modo"
        deshabilitado={congelado}
        onElegir={(m) => {
          if (modoDescuento === m) return
          modoDescuentoElegido = m
          ultimoTocado = 'precio'
          if (m === 'pesos') form.descuentoPct = ''
          else form.descuentoPesos = ''
        }}
      />
    {:else}
      <CampoOferta class="min-w-36 flex-1" rotulo={porKilo ? 'Precio por kilo' : form.tipo === 'PRECIO' ? 'Precio en oferta' : rotuloImporte} unidad="$" importe inputmode="decimal" testid="oferta-precio" obligatorio={!soloLectura} bind:valor={form.precio} error={errorDe('precio')} disabled={congelado} alEscribir={() => (ultimoTocado = 'precio')} />
    {/if}
    {#if normalKilo !== null}
      <span class="mt-6 shrink-0 text-control text-tinta-suave" data-testid="oferta-normal-kilo">Normal: <b class="num text-tinta">{formatearPantalla(normalKilo)} el kilo</b></span>
    {/if}
    {#if esDueno}
      <span class="mt-6 text-tinta-suave" aria-hidden="true"><Icono nombre="transferencia" /></span>
      <CampoOferta class="min-w-32 flex-1" rotulo="Margen que queda" unidad="%" inputmode="decimal" testid="oferta-margen" bind:valor={margenTexto} disabled={!margenActivo} alEscribir={() => (ultimoTocado = 'margen')} />
    {/if}
    {@render margenMinimo()}
  </div>
  {#if esDueno}
    {#if evaluacion !== null}
      <p class="m-0 shrink-0 text-detalle text-tinta-suave" data-testid="oferta-costo-usado">
        {evaluacion.costoEstimado ? 'Con el costo estimado' : 'Con el costo real'}{porKilo ? ' del kilo' : ''}{!evaluacion.costoEstimado && evaluacion.costoCompraFecha ? ` (compra del ${diaMesDeFecha(evaluacion.costoCompraFecha)})` : ''}.
      </p>
    {/if}
    {#if notaMargen !== null}<p class="m-0 text-detalle text-tinta-suave" data-testid="oferta-margen-nota">{notaMargen}</p>{/if}
    {#if avisoMargen !== null}<p class="m-0 text-detalle font-semibold text-atencion" data-testid="oferta-margen-aviso" role="status">{avisoMargen}</p>{/if}
  {/if}
{/snippet}

{#snippet porCategoria()}
  <div class="grid shrink-0 grid-cols-3 items-start gap-2.5">
    <ListaElegir rotulo="Categoría" data-testid="oferta-categoria" bind:value={form.categoriaId} opciones={opcionesCategoria} error={errorDe('categoria') ?? (errorCategoria?.campo === 'categoria' ? errorCategoria.mensaje : null)} disabled={congelado} />
    <CampoOferta rotulo="Descuento" unidad="%" inputmode="decimal" testid="oferta-descuento-pct" bind:valor={form.descuentoPct} error={errorDescuento()} disabled={congelado} alDejar={() => (descuentoDejado = true)} />
    <CampoOferta rotulo="Margen mínimo" unidad="%" inputmode="decimal" testid="oferta-margen-minimo" bind:valor={form.margenMinimo} error={errorDe('margenMinimo')} disabled={congelado} />
  </div>
  {#if errorCategorias}
    <ErrorCarga mensaje="No se pudieron leer las categorías." testid="oferta-categorias-error" ocupado={leyendoCategorias} onReintentar={cargarCategorias} />
  {/if}
  {#if errorCategoria !== null && errorCategoria.campo === null}<ErrorCampo class="shrink-0">{errorCategoria.mensaje}</ErrorCampo>{/if}
{/snippet}

{#snippet porMonto()}
  <div class="grid shrink-0 grid-cols-3 items-start gap-2.5">
    <CampoOferta rotulo="Llevando desde" unidad="$" importe inputmode="decimal" testid="oferta-monto-minimo" bind:valor={form.montoMinimo} error={errorDe('montoMinimo') ?? errorMonto} disabled={congelado} alDejar={() => (montoDejado = true)} />
    <CampoOferta rotulo="Descuento" unidad="%" inputmode="decimal" testid="oferta-descuento-pct" bind:valor={form.descuentoPct} error={errorDescuento()} disabled={congelado} alDejar={() => (descuentoDejado = true)} />
    <CampoOferta rotulo="Margen mínimo" unidad="%" inputmode="decimal" testid="oferta-margen-minimo" bind:valor={form.margenMinimo} error={errorDe('margenMinimo')} disabled={congelado} />
  </div>
  {#if errorCategoria !== null && errorCategoria.campo === null}<ErrorCampo class="shrink-0">{errorCategoria.mensaje}</ErrorCampo>{/if}
{/snippet}

{#snippet tipoYProductos()}
  <div class="flex shrink-0 flex-col gap-0.75">
    <span class="text-minimo font-semibold text-tinta-suave">Tipo de oferta</span>
    <FilaBotones opciones={TIPOS} elegido={form.tipo} onElegir={cambiarTipo} etiqueta="Tipo de oferta" testid="oferta-tipo" estirar deshabilitado={congelado} />
  </div>
  {#if esCategoria}
    {@render porCategoria()}
  {:else if esMonto}
    {@render porMonto()}
  {:else}
    <h3 class="{SECCION} gap-1">Productos{#if !soloLectura}<span class="text-error" title="Obligatorio" aria-hidden="true">*</span>{/if}</h3>
    <ProductosOferta bind:this={productos} bind:form tipo={form.tipo} {info} deshabilitado={congelado} {productosApi} onElegir={elegirProducto} onQuitar={quitarProducto} verCostos={esDueno} soloLectura={terminada} errorProductos={noAdmitido ?? errorDe('productos') ?? errorDe('cantidadItem')} errorComplemento={errorDe('complemento')} />
    {#if esEscalera}{@render escalera()}{:else}{@render precios()}{/if}
  {/if}
{/snippet}

{#snippet marcaObligatorio()}<span class="text-minimo font-bold text-error" title="Obligatorio" aria-hidden="true">*</span>{/snippet}

{#snippet cartelYWhatsApp()}
  <Boton icono="impresora" data-testid="oferta-publicar-ficha" onclick={() => oferta !== null && pedirCartelesDeOfertas([oferta.id])}>Hacer el cartel</Boton>
  <Boton data-testid="oferta-whatsapp" onclick={() => oferta !== null && alWhatsApp?.(oferta.id)}>Publicar</Boton>
{/snippet}

{#if errorCarga !== null}
  <Aviso tipo="error" titulo={errorCarga} rol="alert" testid="oferta-error" accion={{ texto: 'Volver a la lista', href: hrefGestion('ofertas') }} />
{:else if !cargando}
  <div bind:this={ficha} class="grid shrink-0 grid-cols-1 gap-3 min-[68.75rem]:min-h-0 min-[68.75rem]:flex-1 min-[68.75rem]:shrink min-[68.75rem]:grid-cols-[minmax(0,1.25fr)_minmax(0,1fr)]" data-testid="ficha-oferta">
    <Panel etiqueta="Ficha de la oferta" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3" class="min-h-0">
      <div class="-mx-3 -mt-3 flex min-h-11 shrink-0 flex-wrap items-center gap-2 border-b border-linea px-3 py-1.5">
        <h2 class="m-0 min-w-0 flex-1 truncate text-panel font-extrabold" id="titulo-oferta">{titulo}</h2>
        {#if estadoCabecera}<Estado tono={estadoCabecera.tono} texto={estadoCabecera.texto} testid="oferta-estado-ficha" />{/if}
        {#if oferta?.origen === 'ASISTENTE'}<span class="text-detalle text-tinta-suave" data-testid="oferta-armada-asistente">La armó el asistente</span>{/if}
        {#if armo !== null}<span class="text-detalle text-tinta-suave" data-testid="oferta-armada-por">{armo}</span>{/if}
        <Guardado visible={ok} testid="oferta-ok" />
        {#if sinGuardar !== null}
          <span class="text-detalle font-semibold text-atencion" data-testid="oferta-sin-guardar">● {sinGuardar}</span>
        {/if}
        {#if modo === 'nueva' || modo === 'borrador'}
          <Boton tamano="encabezado" disabled={enVuelo} data-testid="oferta-guardar-borrador" onclick={() => void guardar('borrador')}>Guardar borrador</Boton>
          <Boton variante="principal" tamano="encabezado" icono="listo" disabled={enVuelo} data-testid="oferta-guardar-activar" onclick={() => void guardar('activar')}>Guardar y activar</Boton>
        {:else if oferta !== null && yaTermino(oferta, ahora)}
          <Boton variante="principal" tamano="encabezado" icono="mas" data-testid="oferta-repetir" onclick={repetir}>Repetir la oferta</Boton>
        {:else if activa}
          <Boton variante="principal" tamano="encabezado" icono="listo" disabled={enVuelo || sinVerificar || ((modo === 'con-ventas' || porParticipantes(form.tipo)) && !sucio && apagada === null)} data-testid="oferta-guardar" onclick={() => void guardar('guardar')}>Guardar</Boton>
        {/if}
      </div>

      {#if errorGuardar !== null}
        <Aviso tipo={codigoError === 'oferta_solapada' ? 'atencion' : 'error'} titulo={errorGuardar} rol="alert" testid="oferta-error" onCerrar={() => (errorGuardar = null)} />
      {/if}
      {#if apagada !== null}
        <Aviso tipo="error" titulo="Se apagó sola: la caja cobra el precio normal." texto="{motivoApagada(apagada)}. Vuelve cuando la guardes." testid="oferta-apagada" class="shrink-0" />
      {/if}
      {#if vacia}
        <Aviso tipo="atencion" titulo="Se quedó sin productos: la caja cobra el precio normal." texto="Vuelve al sumar uno." testid="oferta-sin-productos" class="shrink-0" />
      {/if}
      {#if prenderConVentas}
        <!-- El aviso de arriba va en lugar del de las ventas. -->
      {:else if modo === 'con-ventas'}
        <Aviso tipo="info" titulo="Esta oferta ya tuvo ventas." texto="Solo se puede cambiar el título y la fecha de fin." testid="oferta-nota" />
      {:else if nota !== null}<Aviso tipo="info" texto={nota} testid="oferta-nota" />{/if}

      <CampoOferta rotulo="Título" inputmode="text" testid="oferta-titulo" obligatorio={!soloLectura} bind:valor={form.titulo} error={errorDe('titulo')} disabled={soloLectura || sinVerificar} />

      {#if modo === 'con-ventas'}
        <!-- Como en el lienzo: los controles se ven como siempre; el recuadro dice que no se pueden cambiar. -->
        <div class="flex shrink-0 flex-col gap-2.5 rounded-bloque border border-linea bg-fondo p-2.5 [&_[role=radio]:disabled]:opacity-100 [&_input:disabled]:bg-superficie! [&_input:disabled]:text-tinta [&_span:not([role=cell]):has(>input:disabled)]:bg-superficie [&_select:disabled]:bg-superficie! [&_select:disabled]:text-tinta!">
          {#if prenderConVentas || porParticipantes(form.tipo)}
            <span class="flex items-center gap-1.5 text-detalle font-bold text-tinta-suave"><Icono nombre="candado" tamano={14} />Solo lectura: ya tuvo ventas</span>
          {/if}
          {@render tipoYProductos()}
        </div>
      {:else}
        {@render tipoYProductos()}
      {/if}

      {#if bajoMargen && esEscalera}
        {@render pedirPinEscalera()}
      {:else if bajoMargen}
        <Aviso
          tipo="error"
          titulo={forzado.mensaje ?? `Queda por debajo de tu margen mínimo (${form.margenMinimo.trim() === '' ? 'el de la configuración' : `${form.margenMinimo.trim()} %`}).`}
          texto={sinPin ? 'Se puede activar igual y queda registrado.' : 'Se puede activar igual con el PIN del Dueño.'}
          rol="alert"
          testid="sim-bajo-piso"
        />
        {#if !sinPin}
        <div class="flex shrink-0 flex-wrap items-center gap-2.5 rounded-control border border-linea bg-fondo px-2.5 py-2">
          <Icono nombre="candado" class="text-tinta-suave" />
          <span class="min-w-0 flex-1 text-detalle text-tinta-suave">Activar una oferta bajo {prenderConVentas ? 'el costo' : 'el margen mínimo'} queda registrado.</span>
          <CampoPin bind:elemento={campoPin} value={pin} data-testid="oferta-pin" oninput={(ev) => ((pin = pinDesdeTexto(ev.currentTarget.value)), (ev.currentTarget.value = pin), (errorPin = null))} onkeydown={alTeclearPin} />
          {#if errorPin}<span class="w-full text-right text-minimo font-semibold text-error" role="alert" data-testid="oferta-pin-error">{errorPin}</span>{/if}
        </div>
        {/if}
      {/if}

      <h3 class={SECCION}>Cuándo</h3>
      <div class="flex shrink-0 flex-wrap items-start gap-2.5">
        <CampoFecha class="min-w-36 flex-1" rotulo="Desde" data-testid="oferta-desde" junto={soloLectura ? undefined : marcaObligatorio} aria-required={soloLectura ? undefined : 'true'} bind:value={form.desde} error={errorDe('desde')} disabled={congelado} />
        <CampoFecha class="min-w-36 flex-1" rotulo="Hasta" data-testid="oferta-hasta" junto={soloLectura ? undefined : marcaObligatorio} aria-required={soloLectura ? undefined : 'true'} bind:value={form.hasta} error={errorDe('hasta')} disabled={soloLectura || sinVerificar} />
        <ListaElegir class="min-w-36 flex-1" rotulo="Días" data-testid="oferta-dias" value={diasElegidos} opciones={opcionesDias} disabled={congelado} onchange={elegirDias} />
      </div>
      {#if porKilo && modo !== 'terminada'}
        <Aviso tipo="info" testid="oferta-aviso-balanza" titulo="Si usás la balanza que imprime etiquetas," texto=" mandale los precios al empezar y al terminar. Las etiquetas ya impresas se cobran por lo que dicen." />
      {/if}
      {#if sePisa.length > 0 && modo !== 'terminada'}
        <Aviso tipo="atencion" testid="oferta-se-pisa" titulo="Se pisa con {sePisa.map((p) => `«${p.titulo}» del ${textoFechas(p)}`).join(' y ')}." texto="En la caja se aplica la que más le conviene al cliente." />
      {/if}

      {#if participantes !== null && participantes.total > 0}
        <ParticipantesOferta {participantes} monto={esMonto} descuentoPb={descuentoPb ?? 0} sumable={activa && !terminada && guardados !== null} conFechas={guardados !== null && oferta?.estado !== 'BORRADOR'} alSumar={sumar} />
      {/if}

      {#if activa}
        <div class="mt-auto flex shrink-0 items-center justify-between gap-3 border-t border-linea pt-2.5">
          <span class="text-detalle text-tinta-suave">Terminarla la saca de la caja hoy. No se borra.</span>
          <Boton variante="peligro" disabled={enVuelo} data-testid="oferta-terminar" onclick={() => (terminarAbierto = true)}>Terminar la oferta</Boton>
        </div>
      {/if}
    </Panel>

    <div class="flex flex-col gap-3 min-[68.75rem]:min-h-0 min-[68.75rem]:overflow-y-auto">
      {#if esCategoria}
        <ConvieneParticipantes {participantes} descuentoPb={descuentoPb ?? 0} motivo={motivoCategoria} />
      {:else if esMonto}
        <ConvieneMonto {participantes} {ejemplo} descuentoPb={descuentoPb ?? 0} montoCentavos={montoCentavos ?? 0} motivo={motivoMonto} />
      {:else}
        <Simulador {evaluacion} {terminada} motivo={motivoSinCalcular} vendido={vendidoEscalera} falta={congelado ? [] : faltaParaSimular(form)} {errorSimular} calculando={modo !== 'terminada' && listoParaSimular(form)} tipo={form.tipo} {ritmo} pesable={form.items[0]?.tipoProducto === 'PESABLE'} vendePorDia={resultado.tipo === 'listo' && resultado.resultado.ventasAsociadas > 0 ? (resultado.resultado.vendidasPorDia ?? null) : null} />
      {/if}
      {#if oferta !== null && oferta.estado !== 'BORRADOR'}
        <PanelResultado estado={resultado} necesitaPorDia={esEscalera || porParticipantes(form.tipo) ? null : (ritmo?.necesitaPorDia ?? null)} montoCentavos={oferta.tipo === 'MONTO' ? (oferta.montoMinimoCentavos ?? 0) : null} pesable={!porParticipantes(form.tipo) &&form.items[0]?.tipoProducto === 'PESABLE'} onReintentar={() => void cargarResultado()} acciones={activa && esDueno && apagada === null && !vacia ? cartelYWhatsApp : undefined} />
      {:else if porParticipantes(form.tipo)}
        <Panel titulo="Cómo le fue" class="min-h-48 flex-1">
          <p class="m-0 text-control text-tinta-suave">Todavía no tuvo ventas.</p>
        </Panel>
      {/if}
    </div>
  </div>
{/if}

{#if perdida !== null}
  <ModalConfirmarSimple titulo={perdida.titulo} texto={perdida.texto} verbo={perdida.verbo} ocupado={enVuelo} alConfirmar={activarIgual} alCerrar={() => (perdida = null)} testid="oferta-perdida" />
{/if}

{#if terminarAbierto}
  <ConfirmarTerminar ocupado={enVuelo} conCartel={oferta?.cartelColgado === true} onConfirmar={() => void terminar()} onCancelar={() => (terminarAbierto = false)} />
{/if}
