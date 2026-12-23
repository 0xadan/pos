<script lang="ts">
  // Ficha de una oferta: alta, edición, «con ventas» y terminada (T-PC5-01 tanda 2; lienzos OfertaCantidad, OfertaCruzada,
  // OfertaPrecioAlerta, OfertaBajoPiso, OfertaPin, OfertaConVentas, OfertaTerminada, OfertaSolapada, OfertaTerminar).
  // HU-11, RF-14, RF-85, RN-25 (piso de margen), RN-15 (lector), CP-58, CP-60. El backend manda: acá solo se arma el cuerpo
  // del contrato (lib/ofertasVista.cuerpoOferta) y se muestra lo que contesta (simulador, errores tal cual). Candado
  // «en vuelo» (AD-1): mientras hay un pedido, ningún botón de guardar o terminar responde. Un 409 `bajo_piso` deja el
  // mensaje en el simulador y «Guardar igual · PIN»; cualquier edición lo borra (AD-4). «Guardar y activar» de un
  // borrador son dos pedidos (PUT y /activar): si el segundo falla, se dice y el reintento hace solo /activar (AD-5).
  import { anotarSinGuardar } from '../../stores/sinGuardar.svelte'
  import { onMount, untrack } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { crearClienteCombosApi } from '../../lib/combosApi'
  import { crearClienteConfiguracion } from '../../lib/configuracionApi'
  import { formatearPantalla } from '../../lib/dinero'
  import { hrefGestion } from '../../lib/gestion'
  import type { EvaluacionOferta, Oferta, TipoOferta } from '../../lib/ofertasApi'
  import {
    camposInvalidos,
    cuerpoForzado,
    cuerpoOferta,
    estadoVisible,
    ATAJOS_CUANDO,
    formDesdeOferta,
    formNuevo,
    hastaDeAtajo,
    forzadoBajoPiso,
    forzadoEditar,
    forzadoInicial,
    forzadoPedir,
    hoyBA,
    listoParaSimular,
    modoFicha,
    TEXTO_TIPO,
    type FormOferta,
    type ItemForm,
  } from '../../lib/ofertasVista'
  import { fichaSinVerificar } from '../../lib/resultadoOferta'
  import { crearClienteProductos, type Producto } from '../../lib/productosApi'
  import { MARGEN_SUGERIDO_MAX_PB, MENSAJE_MARGEN_INVALIDO, parsearMargenPb } from '../../lib/formProducto'
  import { aplicarPrecioTotal, estadoMargen, precioDelForm, textoMargenDelForm, type DatosCosto } from '../../lib/margenOferta'
  import { ESPERA_CALCULO_MS } from '../../lib/precioProducto'
  import { clienteOfertas, ofertasAlertas } from '../../stores/ofertasAlertas.svelte'
  import { irA } from '../../stores/ruta.svelte'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import PanelFicha from '../gestion/PanelFicha.svelte'
  import ModalPIN from '../configuracion/ModalPIN.svelte'
  import BuscarProductoOferta from './BuscarProductoOferta.svelte'
  import CampoOferta from './CampoOferta.svelte'
  import { pedirCartelesDeOfertas } from '../../stores/eleccionEtiquetas.svelte'
  import Segmentado from '../marco/Segmentado.svelte'
  import PanelResultado, { type EstadoPanel } from './PanelResultado.svelte'
  import ConfirmarTerminar from './ConfirmarTerminar.svelte'
  import ProductosOferta, { type InfoProducto } from './ProductosOferta.svelte'
  import Simulador from './Simulador.svelte'

  /**
   * `id`: la oferta (null = nueva). `alCambiar`: se creó, guardó o terminó algo (la lista se vuelve a pedir). `alWhatsApp`: «Mandar
   * por WhatsApp» del menú «⋯» (abre la ventana sobre Ofertas). Vive en el panel de «lista + panel» (lienzo 00f4, OfeFichaPanel).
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
  let enVuelo = $state(false)
  let errorGuardar = $state<string | null>(null)
  let ok = $state(false)
  const esDueno = $derived(operador.estado.rol === 'DUENO')
  let forzado = $state(forzadoInicial())
  let pinAbierto = $state(false)
  let terminarAbierto = $state(false)
  let buscandoRol = $state<string | null>(null)
  /** Venta cruzada (lienzo 00f4): un solo «Descuento» con el selector $ | %; null = el que ya trae el formulario. */
  let modoDescuentoElegido = $state<'pesos' | 'pct' | null>(null)
  let buscar = $state<ReturnType<typeof BuscarProductoOferta>>()
  // «Margen que quiero ganar» (solo Dueño): ayuda para calcular el precio; no se guarda. El que se tocó último manda.
  let margenTexto = $state('')
  let ultimoTocado = $state<'margen' | 'precio'>('precio')
  let avisoMargen = $state<string | null>(null)
  let margenSeq = 0
  // Sin reactividad: marcas para las reglas de arriba.
  let altaIncierta = false
  let puestoComo = ''
  let jsonAlFallar = ''
  let jsonAlGuardar = ''
  // Cambios sin guardar (guía §9): la oferta como se cargó o se guardó por última vez.
  let jsonBase: string | null = null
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

  const modoDescuento = $derived(modoDescuentoElegido ?? (form.descuentoPct.trim() !== '' && form.descuentoPesos.trim() === '' ? 'pct' : 'pesos'))
  const modo = $derived(modoFicha(oferta, conVentas))
  const soloLectura = $derived(modo === 'terminada')
  const sinVerificar = $derived(oferta !== null && fichaSinVerificar(oferta.estado, ventasVerificadas))
  const congelado = $derived(modo === 'terminada' || modo === 'con-ventas' || sinVerificar)
  const ahora = new Date()

  const nota = $derived(modo === 'terminada' ? 'Esta oferta ya terminó: se puede ver, no cambiar.' : sinVerificar ? (resultado.tipo === 'error' ? 'No pudimos ver si ya tuvo ventas. Probá de nuevo.' : 'Comprobando si ya tuvo ventas…') : modo === 'con-ventas' ? 'Ya tuvo ventas: solo cambian el título y el fin.' : null)

  function mensajeDe(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  // --- Apertura ---
  function precioTexto(p: Producto): string {
    if (p.tipo === 'PESABLE' && p.precioKgCentavos !== null) return `${formatearPantalla(p.precioKgCentavos)}/kg`
    if (p.precioVentaCentavos !== null) return `${formatearPantalla(p.precioVentaCentavos)} c/u`
    return ''
  }

  function infoDe(p: Producto): InfoProducto {
    return { nombre: p.nombre, precio: precioTexto(p), costoCentavos: p.costoCentavos, normalCentavos: p.tipo === 'PESABLE' ? p.precioKgCentavos : p.precioVentaCentavos }
  }

  async function cargarInfo(o: Oferta): Promise<void> {
    const base: Record<number, InfoProducto> = {}
    for (const i of o.items) base[i.productoId] = { nombre: i.nombre, precio: '' }
    info = base
    await Promise.all(
      o.items.map(async (i) => {
        try {
          const p = await productosApi.ver(i.productoId)
          if (oferta?.id === o.id) info[i.productoId] = infoDe(p)
        } catch {
          // la fila va sin precio
        }
      }),
    )
  }

  function limpiar(): void {
    errorCarga = null
    errorGuardar = null
    ok = false
    forzado = forzadoInicial()
    pinAbierto = false
    terminarAbierto = false
    buscandoRol = null
    conVentas = false
    altaIncierta = false
    puestoComo = ''
    evaluacion = null
    info = {}
    modoDescuentoElegido = null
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
      void cargarInfo(o)
      cargando = false
      ventasVerificadas = o.estado !== 'ACTIVA'
      if (o.estado !== 'BORRADOR') void cargarResultado()
    } catch (e) {
      if (mia !== cargaSeq) return
      errorCarga = mensajeDe(e)
      cargando = false
    }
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
    const cuerpo = listoParaSimular(form) ? cuerpoOferta(form) : null
    const mia = ++simSeq
    if (cuerpo === null) {
      evaluacion = null
      return
    }
    const t = setTimeout(() => {
      clienteOfertas.simular(cuerpo).then(
        (ev) => {
          if (mia === simSeq) evaluacion = ev
        },
        () => {
          if (mia === simSeq) evaluacion = null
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
  /** Por qué el Margen está apagado (siempre se dice, en gris, debajo del renglón). */
  const notaMargen = $derived.by(() => {
    if (!esDueno || congelado || estadoM.ok) return null
    if (estadoM.motivo === 'sin-productos') return 'Agregá un producto para calcular por margen.'
    if (estadoM.motivo === 'falta-costo') return `A «${estadoM.nombre}» le falta el costo.`
    if (estadoM.motivo === 'falta-precio') return `A «${estadoM.nombre}» le falta el precio.`
    if (form.items.some((i) => datosCosto[i.productoId] === undefined)) return 'Buscando el costo…'
    return 'Completá las cantidades para calcular por margen.'
  })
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
  /** Precio total de la oferta que dice el formulario (en una venta cruzada, los productos juntos). */
  const totalForm = $derived(estadoM.ok ? precioDelForm(form, estadoM.resumen, modoDescuento) : null)
  const gananciaForm = $derived(estadoM.ok && totalForm !== null ? totalForm - estadoM.resumen.costoTotal : null)
  const rebajadoCruzada = $derived(estadoM.ok && form.tipo === 'CRUZADA' && totalForm !== null ? totalForm - estadoM.resumen.normalDisparadores : null)
  const complemento = $derived(form.items.find((i) => i.rol === 'COMPLEMENTO'))
  const porVenta = $derived(form.tipo === 'CRUZADA' ? 'por la venta completa' : form.tipo === 'COMBO' ? 'por combo' : form.tipo === 'CANTIDAD' ? 'por lote' : 'por unidad')

  $effect(() => {
    const e = estadoM
    const ultimo = ultimoTocado
    if (cargando || congelado || !esDueno) return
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
          if (mia === margenSeq) avisoMargen = mensajeDe(err)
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

  // --- Edición ---
  function cambiarTipo(t: TipoOferta): void {
    if (t === form.tipo) return
    let items: ItemForm[] = form.items
    if ((form.tipo === 'CRUZADA') !== (t === 'CRUZADA')) items = []
    else if (t === 'PRECIO' || t === 'CANTIDAD') items = items.slice(0, 1)
    form.items = items
    form.tipo = t
    buscandoRol = null
  }

  function abrirBuscador(rol: string): void {
    buscandoRol = rol
  }

  function elegirProducto(p: Producto): void {
    const rol = buscandoRol
    if (rol === null) return
    info[p.id] = infoDe(p)
    const pesable = p.tipo === 'PESABLE'
    const nuevo: ItemForm = { productoId: p.id, tipoProducto: pesable ? 'PESABLE' : 'NORMAL', cantidad: pesable ? '100' : '1', rol, nombre: p.nombre }
    const suma = rol === 'DISPARADOR' || (rol === 'ITEM' && form.tipo === 'COMBO')
    const i = form.items.findIndex((x) => x.rol === rol)
    if (suma || i < 0) form.items = [...form.items, nuevo]
    else form.items[i] = nuevo
    buscandoRol = null
  }

  function quitarProducto(i: number): void {
    form.items = form.items.filter((_, k) => k !== i)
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
    ok = true
    errorGuardar = null
    forzado = forzadoInicial()
    puestoComo = ''
    altaIncierta = false
    void ofertasAlertas.cargar()
    alCambiar?.()
    if (idActual !== o.id) idActual = o.id
    if (id !== o.id) irA(hrefGestion('ofertas', o.id))
    if (o.estado !== 'BORRADOR') void cargarResultado()
  }

  async function correr(destino: Destino, pin?: string): Promise<void> {
    const cuerpo = pin !== undefined ? cuerpoForzado(form, pin) : cuerpoOferta(form)
    const json = JSON.stringify(cuerpoOferta(form))
    // AD-1: si se perdió la respuesta de un alta, antes de reintentar se mira si el borrador quedó creado.
    if (idActual === null && altaIncierta) {
      const l = await clienteOfertas.listar()
      altaIncierta = false
      const t = form.titulo.trim()
      const hallada = l.find((o) => o.titulo === t && o.tipo === form.tipo)
      if (hallada !== undefined) {
        idActual = hallada.id
        oferta = hallada
      }
    }
    const actual = idActual
    let o: Oferta
    if (actual === null || actual === undefined) {
      try {
        o = await clienteOfertas.crear({ ...cuerpo, estado: destino === 'activar' ? 'ACTIVA' : 'BORRADOR' })
      } catch (e) {
        if (e instanceof ErrorApi && e.codigo === 'sin_conexion') altaIncierta = true
        throw e
      }
    } else if (destino === 'activar' && oferta?.estado === 'BORRADOR') {
      if (puestoComo !== json) {
        oferta = await clienteOfertas.modificar(actual, cuerpo)
        puestoComo = json
      }
      try {
        o = await clienteOfertas.activar(actual, pin !== undefined ? { pin } : undefined)
      } catch (e) {
        if (e instanceof ErrorApi && !CODIGOS_PIN.includes(e.codigo)) throw new ErrorApi(e.codigo, `Se guardó como borrador; no se activó. ${e.message}`, e.estado, e.detalle)
        throw e
      }
    } else {
      o = await clienteOfertas.modificar(actual, cuerpo)
    }
    aplicar(o)
  }

  function manejar(e: unknown): void {
    if (e instanceof ErrorApi) {
      if (e.codigo === 'bajo_piso') {
        forzado = forzadoBajoPiso(forzado, e.message)
        jsonAlFallar = JSON.stringify(cuerpoOferta(form))
        return
      }
      if (e.codigo === 'oferta_con_ventas') conVentas = true
      if (e.codigo === 'oferta_finalizada' && idActual !== null && idActual !== undefined) {
        void clienteOfertas.obtener(idActual).then((o) => (oferta = o), () => {})
      }
    }
    errorGuardar = mensajeDe(e)
  }

  // Un campo escrito que el backend no entendería no se omite en silencio: no se envía nada y se marca el campo.
  let intentoInvalido = $state(false)
  const invalidos = $derived(intentoInvalido ? camposInvalidos(form) : [])
  const errorDe = (c: string): string | null => invalidos.find((x) => x.campo === c)?.mensaje ?? null
  $effect(() => {
    if (intentoInvalido && camposInvalidos(form).length === 0) intentoInvalido = false
  })

  async function guardar(destino: Destino): Promise<void> {
    if (enVuelo) return
    const malos = camposInvalidos(form)
    if (malos.length > 0) {
      intentoInvalido = true
      ok = false
      errorGuardar = malos[0].mensaje
      return
    }
    enVuelo = true
    errorGuardar = null
    ok = false
    destinoUltimo = destino
    try {
      await correr(destino)
    } catch (e) {
      manejar(e)
    } finally {
      enVuelo = false
    }
  }

  // «Guardar igual · PIN»: el mismo pedido con `forzar_bajo_piso` y el PIN, armado del formulario vigente (AD-4).
  function pedirPin(): void {
    if (enVuelo) return
    // Igual que guardar: un campo escrito que no se entiende frena antes de pedir el PIN (no se omite en silencio).
    const malos = camposInvalidos(form)
    if (malos.length > 0) {
      intentoInvalido = true
      errorGuardar = malos[0].mensaje
      return
    }
    forzado = forzadoPedir(forzado)
    pinAbierto = true
  }

  async function accionForzada(pin: string): Promise<void> {
    // Sin PIN no hay pedido: la ventanita se abre sin gastar uno (el PIN de una oferta bajo el piso se pide siempre).
    if (pin === '') throw new ErrorApi('pin_requerido', MSG_PIN_REQUERIDO, 409)
    enVuelo = true
    try {
      await correr(destinoUltimo, pin)
    } finally {
      enVuelo = false
    }
  }

  function finPin(r: { hecho: boolean; error?: unknown }): void {
    pinAbierto = false
    if (r.hecho) return
    if (r.error !== undefined) manejar(r.error)
    else forzado = forzadoBajoPiso(forzado, forzado.mensaje ?? '')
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

  /** Lectura del lector (RN-15). Con el buscador abierto llena su campo; en cualquier otro lado se ignora con sonido de error. */
  export function leer(codigo: string): void {
    if (pinAbierto) return // la ventanita del PIN la deshace y avisa ella
    if (buscandoRol !== null && !terminarAbierto && buscar) {
      buscar.recibirLectura(codigo)
      return
    }
    audio.error()
  }
</script>

{#snippet notasMargen()}
  {#if notaMargen !== null}<p class="mt-[0.5em] mb-0 text-[0.875em] text-tinta-3" data-testid="oferta-margen-nota">{notaMargen}</p>{/if}
            {#if avisoMargen !== null}<p class="mt-[0.25em] mb-0 text-[0.875em] font-semibold text-aviso-texto" data-testid="oferta-margen-aviso" role="status">{avisoMargen}</p>{/if}
            {#if margenActivo && gananciaForm !== null && avisoMargen === null}
              <p class="mt-[0.25em] mb-0 text-[0.875em] text-tinta-2" data-testid="oferta-margen-resumen">
                {#if rebajadoCruzada !== null && rebajadoCruzada > 0 && complemento !== undefined && estadoM.ok}{info[complemento.productoId]?.nombre ?? 'El complemento'} a <b class="text-tinta tabular-nums">{formatearPantalla(rebajadoCruzada)}</b> (antes {formatearPantalla(estadoM.resumen.normalComplemento)}) · {/if}Ganás <b class="text-tinta tabular-nums">{formatearPantalla(gananciaForm)}</b> {porVenta}{#if ultimoTocado === 'margen'} · El precio calculado se redondea hacia arriba.{/if}
              </p>
            {/if}
{/snippet}

{#snippet buscadorEnLinea()}
  <BuscarProductoOferta bind:this={buscar} {productosApi} onElegir={elegirProducto} onCerrar={() => (buscandoRol = null)} />
{/snippet}

{#if errorCarga !== null}
  <AvisoGestion tono="error" texto={errorCarga} testidTexto="oferta-error">
    {#snippet accion()}
      <a class="boton-fila border-current bg-superficie font-bold text-current" href={hrefGestion('ofertas')}>Volver a la lista</a>
    {/snippet}
  </AvisoGestion>
{:else if !cargando}
  <div class="@container h-full min-h-0">
  <PanelFicha etiqueta="Ficha de la oferta" titulo={form.titulo.trim() === '' ? (modo === 'nueva' ? 'Oferta nueva' : 'Oferta') : form.titulo} idTitulo="titulo-oferta" testid="ficha-oferta">
    {#snippet tituloExtra()}
      {#if oferta !== null}
        <span class="h-[1.5em] flex-none rounded-full px-[0.625em] text-[0.75em] leading-[1.8333] font-bold {modo === 'terminada' || oferta.estado === 'BORRADOR' ? 'bg-superficie-2 text-tinta-2' : 'bg-exito-fondo text-exito-texto'}" data-testid="oferta-estado-ficha">{modo === 'terminada' ? 'Terminada' : estadoVisible(oferta, ahora)}</span>
        {#if oferta.origen === 'ASISTENTE'}<span class="h-[1.5em] flex-none rounded-full bg-superficie-2 px-[0.625em] text-[0.75em] leading-[1.8333] font-bold text-tinta-2" data-testid="oferta-armada-asistente">La armó el asistente</span>{/if}
      {:else}
        <span class="h-[1.5em] flex-none rounded-full bg-aviso-fondo px-[0.625em] text-[0.75em] leading-[1.8333] font-bold text-aviso-texto" data-testid="oferta-sin-guardar">Sin guardar</span>
      {/if}
    {/snippet}
    {#snippet acciones()}
      {#if modo === 'nueva' || modo === 'borrador'}
        <button type="button" class="boton-gestion !h-[2.75em]" disabled={enVuelo} data-testid="oferta-guardar-borrador" onclick={() => void guardar('borrador')}>Guardar borrador</button>
        <button type="button" class="boton-gestion-primario !h-[2.75em]" disabled={enVuelo} data-testid="oferta-guardar-activar" onclick={() => void guardar('activar')}>Guardar y activar</button>
      {:else if modo === 'activa' || modo === 'con-ventas'}
        {#if oferta !== null && esDueno}
          <button type="button" class="boton-gestion !h-[2.75em]" aria-label="Imprimir cartel" title="Imprimir cartel" data-testid="oferta-publicar-ficha" onclick={() => pedirCartelesDeOfertas([oferta?.id ?? 0])}>
            <svg class="size-[1.25em] flex-none" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 9V3h12v6M6 18H4a1 1 0 0 1-1-1v-6a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v6a1 1 0 0 1-1 1h-2M6 14h12v7H6z" /></svg>
            <span class="hidden @[46em]:inline">Imprimir cartel</span>
          </button>
          <button type="button" class="boton-gestion !h-[2.75em]" aria-label="WhatsApp" title="WhatsApp" data-testid="oferta-whatsapp" onclick={() => alWhatsApp?.(oferta?.id ?? 0)}>
            <svg class="size-[1.25em] flex-none" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a8 8 0 0 1-11.9 7L3 21l2-5.9A8 8 0 1 1 21 12z" /></svg>
            <span class="hidden @[46em]:inline">WhatsApp</span>
          </button>
        {/if}
        <button type="button" class="boton-gestion !h-[2.75em] !border-error !text-error" disabled={enVuelo} data-testid="oferta-terminar" onclick={() => (terminarAbierto = true)}>Terminar</button>
        <button type="button" class="boton-gestion-primario !h-[2.75em]" disabled={enVuelo || sinVerificar} data-testid="oferta-guardar" onclick={() => void guardar('guardar')}>Guardar</button>
      {/if}
      <a class="boton-gestion order-last flex !h-[2.75em] !w-[2.75em] items-center justify-center !px-0" href={hrefGestion('ofertas')} aria-label="Cerrar la oferta y volver al resumen" title="Volver al resumen" data-testid="oferta-cerrar">
        <svg aria-hidden="true" class="size-[1.125em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18" /></svg>
      </a>
    {/snippet}
    <div class="flex min-h-0 flex-1 flex-col gap-[0.75em] overflow-y-auto p-[1em]">

  {#if errorGuardar !== null}
    <AvisoGestion tono="error" texto={errorGuardar} testid="oferta-error-caja" testidTexto="oferta-error" onCerrar={() => (errorGuardar = null)} />
  {/if}
  {#if ok}
    <AvisoGestion tono="exito" texto="✓ Oferta guardada." testidTexto="oferta-ok" onCerrar={() => (ok = false)}>
      {#snippet accion()}
        {#if esDueno && oferta !== null && modo !== 'terminada' && oferta.estado === 'ACTIVA'}
          <button type="button" class="boton-fila border-current bg-superficie font-bold text-current" data-testid="oferta-imprimir-cartel" onclick={() => oferta !== null && pedirCartelesDeOfertas([oferta.id])}>Imprimir cartel</button>
        {/if}
      {/snippet}
    </AvisoGestion>
  {/if}

  <div class="flex flex-none flex-wrap items-start gap-[1em] [&>aside]:w-[16.875em] [&>aside]:flex-none [&>section]:min-w-[22em] [&>section]:flex-1">
    <section class="flex flex-col gap-[0.875em] leading-[normal]" aria-label="Datos de la oferta">
      {#if nota !== null}
        <div class="shrink-0 rounded-[0.75em] bg-suave px-[1em] py-[0.8em]" data-testid="oferta-nota">{nota}</div>
      {/if}

      <CampoOferta id="oferta-titulo" etiqueta="Título" bind:valor={form.titulo} testid="oferta-titulo" inputmode="text" disabled={soloLectura || sinVerificar} />

      <Segmentado opciones={TIPOS} elegido={form.tipo} onElegir={cambiarTipo} etiqueta="Tipo de oferta" testid="oferta-tipo" deshabilitado={congelado} />

      <ProductosOferta bind:form tipo={form.tipo} {info} deshabilitado={congelado} {buscandoRol} buscador={buscadorEnLinea} onAgregar={abrirBuscador} onQuitar={quitarProducto} verCostos={esDueno} />
      {#if esDueno && estadoM.ok}
        <p class="m-0 text-right text-[0.875em] text-tinta-2" data-testid="oferta-costo-total">Costo total <b class="text-tinta tabular-nums">{formatearPantalla(estadoM.resumen.costoTotal)}</b> · Normal <b class="text-tinta tabular-nums">{formatearPantalla(estadoM.resumen.normalTotal)}</b></p>
      {/if}

      <!-- Tres bloques siempre en el mismo orden: productos → cuánto → cuándo. -->
      <div class="grid grid-cols-1 items-start gap-[0.875em]">
        <div class="min-w-0" data-testid={esDueno ? 'oferta-margen-bloque' : undefined}>
          <div class="flex flex-wrap items-start gap-x-[0.5em] gap-y-[0.5em]">
            {#if form.tipo === 'CANTIDAD'}
              <div class="w-[6.5em] flex-none">
                <CampoOferta id="oferta-cantidad-minima" etiqueta="Llevando" bind:valor={form.cantidadMinima} testid="oferta-cantidad-minima" error={errorDe('cantidadMinima')} sufijo={unidadCantidad} inputmode="numeric" disabled={congelado} />
              </div>
            {/if}
            {#if esDueno}
              <div class="w-[7em] flex-none">
                <CampoOferta id="oferta-margen" etiqueta="Margen" bind:valor={margenTexto} testid="oferta-margen" sufijo="%" disabled={!margenActivo} tenue alEscribir={() => (ultimoTocado = 'margen')} />
              </div>
              <div class="flex flex-none flex-col" aria-hidden="true">
                <span class="etiqueta-campo invisible">=</span>
                <span class="campo-gestion flex items-center !border-0 !bg-transparent !px-0 !shadow-none text-tinta-2">=</span>
              </div>
            {/if}
            <div class="w-[12em] flex-none [&_label]:whitespace-nowrap">
              {#if form.tipo === 'CRUZADA'}
                {#if modoDescuento === 'pesos'}
                  <CampoOferta id="oferta-descuento" etiqueta={rotuloImporte} bind:valor={form.descuentoPesos} testid="oferta-descuento-pesos" error={errorDe('descuentoPesos')} prefijo="$" importe disabled={congelado} alEscribir={() => (ultimoTocado = 'precio')} />
                {:else}
                  <CampoOferta id="oferta-descuento" etiqueta={rotuloImporte} bind:valor={form.descuentoPct} testid="oferta-descuento-pct" error={errorDe('descuentoPct')} sufijo="%" disabled={congelado} alEscribir={() => (ultimoTocado = 'precio')} />
                {/if}
              {:else}
                <CampoOferta id="oferta-precio" etiqueta={rotuloImporte} bind:valor={form.precio} testid="oferta-precio" error={errorDe('precio')} prefijo="$" importe disabled={congelado} alEscribir={() => (ultimoTocado = 'precio')} />
              {/if}
            </div>
            {#if form.tipo === 'CRUZADA'}
              <div class="flex flex-none flex-col">
              <span class="etiqueta-campo invisible" aria-hidden="true">$</span>
              <div class="campo-gestion flex flex-none !rounded-[0.625em] !border-0 !bg-superficie-2 !p-[0.1875em] !shadow-none" role="group" aria-label="Descuento en pesos o en porcentaje">
                {#each [{ id: 'pesos' as const, t: '$' }, { id: 'pct' as const, t: '%' }] as m (m.id)}
                  <button
                    type="button"
                    aria-pressed={modoDescuento === m.id}
                    disabled={congelado}
                    data-testid="oferta-descuento-modo-{m.id}"
                    class="h-full min-w-[2.5em] rounded-[0.5em] border-0 px-[0.5em] text-[0.9375em] disabled:opacity-60 {modoDescuento === m.id ? 'bg-white font-bold shadow-[0_1px_2px_rgb(27_29_31/0.15)]' : 'bg-transparent font-semibold text-tinta-suave'}"
                    onclick={() => {
                      if (modoDescuento === m.id) return
                      modoDescuentoElegido = m.id
                      ultimoTocado = 'precio'
                      if (m.id === 'pesos') form.descuentoPct = ''
                      else form.descuentoPesos = ''
                    }}>{m.t}</button
                  >
                {/each}
              </div>
              </div>
            {/if}
          </div>
          {#if esDueno}{@render notasMargen()}{/if}
        </div>
        <div class="min-w-0">
          <span class="etiqueta-campo" id="oferta-cuando">Cuándo</span>
          <div class="flex items-center gap-[0.5em] [&>*:not(span)]:min-w-0 [&>*:not(span)]:flex-1" role="group" aria-labelledby="oferta-cuando">
            <CampoOferta id="oferta-desde" bind:valor={form.desde} testid="oferta-desde" tipo="fecha" disabled={congelado} etiquetaAria="Desde" />
            <span aria-hidden="true" class="flex-none text-tinta-2">al</span>
            <CampoOferta id="oferta-hasta" bind:valor={form.hasta} testid="oferta-hasta" tipo="fecha" disabled={soloLectura || sinVerificar} etiquetaAria="Hasta" />
          </div>
        </div>
      </div>
      {#if !soloLectura && !sinVerificar}
        <div class="flex flex-wrap gap-[0.5em]" role="group" aria-label="Hasta cuándo" data-testid="oferta-atajos">
          {#each ATAJOS_CUANDO as a (a.id)}
            {@const hasta = hastaDeAtajo(a.id, hoyBA(ahora))}
            {@const puesto = form.hasta === hasta}
            <button
              type="button"
              aria-pressed={puesto}
              data-testid="oferta-atajo-{a.id}"
              class="h-[2.75em] rounded-full px-[0.875em] text-[0.875em] font-semibold {puesto ? 'border-2 border-marca bg-marca-tinte text-marca' : 'border border-borde bg-white text-tinta'}"
              onclick={() => (form.hasta = hasta)}>{a.nombre}</button
            >
          {/each}
        </div>
      {/if}
    </section>

    <Simulador {evaluacion} tipo={form.tipo} mensajeBajoPiso={forzado.mensaje} puedeForzar={!soloLectura} ocupado={enVuelo} onGuardarIgual={pedirPin} bind:margenMinimo={form.margenMinimo} errorMargen={errorDe('margenMinimo')} margenCongelado={congelado} pie={oferta !== null && oferta.estado !== 'BORRADOR' ? pieResultado : undefined} />
    {#snippet pieResultado()}
      <PanelResultado estado={resultado} onReintentar={() => void cargarResultado()} />
    {/snippet}
  </div>
    </div>
  </PanelFicha>
  </div>
{/if}

{#if terminarAbierto}
  <ConfirmarTerminar ocupado={enVuelo} onConfirmar={() => void terminar()} onCancelar={() => (terminarAbierto = false)} />
{/if}

{#if pinAbierto}
  <ModalPIN motivo={{ para: '', que: 'Oferta bajo el margen mínimo' }} accion={accionForzada} alTerminar={finPin} />
{/if}
