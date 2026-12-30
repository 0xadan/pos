// Estado de la app del celular: une la lógica de lib/ con la API y el WebSocket.
// Al abrir: primero GET /api/celular/sesion (sin llave, borra la verificación del Dueño) y después el WebSocket.
import { ErrorApi, type Api } from '../../lib/api'
import { crearEspera } from '../../lib/reconexion'
import { crearConexion, type SocketMinimo } from '../../lib/ws'
import type { Actualizacion } from '../lib/actualizacion'
import { crearApiCelular, type Persona, type Sesion } from '../lib/apiCelular'
import { tomarCodigo } from '../lib/enlace'
import { crearEstado, type Almacen, type Vista } from '../lib/estado'
import { crearInactividad } from '../lib/inactividad'
import { crearProductosCelular } from '../lib/productosCelular'
import type { AlmacenCopia } from '../lib/copia'
import type { AlmacenVentas } from '../lib/ventasIDB'
import type { VendedorCopia } from '../lib/copia'
import type { AlmacenAnotaciones } from '../lib/anotaciones'
import type { AlmacenCompras } from '../lib/comprasIDB'
import { crearAnotaciones } from './anotaciones.svelte'
import { crearCompras } from './compras.svelte'
import { crearCopia } from './copia.svelte'
import { crearSinSistema } from './sinSistema.svelte'

/** Cada cuánto se actualiza la copia con la app a la vista, y lo mínimo entre dos seguidas. */
export const CADA_COPIA_MS = 5 * 60_000
const ENTRE_COPIAS_MS = 60_000
const ENTRE_COMPRAS_MS = 20_000
/** La compra baja al mandarla (RF-78): quien las hace pregunta más seguido que la copia. */
const CADA_COMPRAS_MS = 60_000
/** La foto de una boleta con los datos del teléfono. */
const ESPERA_FOTO_MS = 75_000

/** El evento de Chrome para instalar con un botón. */
export interface PedidoInstalar extends Event {
  prompt(): Promise<unknown>
  readonly userChoice: Promise<{ outcome: string }>
}

export interface Entorno {
  fetch: typeof fetch
  almacen: Almacen
  instalada: boolean
  ubicacion: Location
  historial: History
  documento: EventTarget
  ventana: EventTarget
  urlWS: string
  crearSocket: (url: string) => SocketMinimo
  /** Dónde se guarda la copia de datos (RF-24). */
  copia: AlmacenCopia
  /** Dónde se guardan las ventas sin sistema (RF-95). */
  ventas: AlmacenVentas
  /** Dónde se guarda lo que se anotó sin conexión (RN-29). */
  anotaciones: AlmacenAnotaciones
  /** Dónde se guardan las compras encargadas (RF-78). */
  compras: AlmacenCompras
}

export function crearCelular(en: Entorno) {
  const estado = crearEstado({ almacen: en.almacen, instalada: en.instalada })
  let vista = $state.raw<Vista>(estado.vista())
  let codigo = $state<string | null>(tomarCodigo(en.ubicacion, en.historial))
  let probando = $state(false)
  let personas = $state.raw<Persona[] | null>(null)
  let errorPersonas = $state<string | null>(null)
  let pedidoInstalar = $state.raw<PedidoInstalar | null>(null)
  let instalada = $state(en.instalada)
  let verInstalar = $state(false)
  let vencido = $state(false)
  let nuevaVersion = $state(false)

  // Una respuesta que sale de un pedido anterior a un cambio de persona no vale.
  let generacion = 0
  let cambiando = false
  let vigilando = false
  let wsReintentando = false
  let reintento: ReturnType<typeof setTimeout> | null = null
  let version: string | null = null
  let actualizacion: Actualizacion | null = null
  const espera = crearEspera()

  const api = crearApiCelular({
    fetch: en.fetch,
    alNoVinculado: () => {
      desconectar()
      estado.alFallo(new ErrorApi('celular_no_vinculado', '', 401))
      // Entró por el enlace de un código nuevo: va directo a vincular.
      if (codigo !== null) estado.alVincularDeNuevo()
      personas = null
      vencido = false
      cerrarGuia()
      void copia.borrar()
      compras.salio()
      publicar()
    },
  })

  // Uno solo mientras viva la app: la clave de un pedido sin respuesta se repite aunque se cierre la pantalla.
  const productos = crearProductosCelular(api, () => crypto.randomUUID())
  const pedidos = { pedir: api.pedir } satisfies Api
  const copia = crearCopia({ api, almacen: en.copia })
  // La baja borra la copia de datos y nunca estas ventas (RN-28.10).
  const sinSistema = crearSinSistema({ api: { pedir: api.pedir }, copia, almacen: en.ventas, nuevaClave: () => crypto.randomUUID() })
  // Tampoco esto lo borra la baja: sube si se vincula de nuevo.
  const anotaciones = crearAnotaciones({
    api: { pedir: api.pedir },
    almacen: en.anotaciones,
    nuevaClave: () => crypto.randomUUID(),
    autor: () => {
      const o = vista.operador ?? estado.dueno()
      return o === null ? null : { id: o.usuarioId, nombre: o.nombre }
    },
    sube: () => (vista.franja === 'sin_red' ? null : vista.operador),
    subirFoto: (a) => api.pedir('POST', `/api/celular/compras/${a.datos.pedido_id}/fotos`, a.foto, { esperaMs: ESPERA_FOTO_MS }),
    alDescartar: (a) => compras.alDescartar(a),
    // Si la PC contesta la sesión pero el envío se corta, se espera cada vez más: si no, sería un bucle.
    alCortar: () => {
      resubir ??= setTimeout(() => {
        resubir = null
        subirAnotado()
      }, esperaSubir.siguiente())
      void consultar(false).catch(() => {})
    },
    // Con conexión se anota porque algo no contestó: se mira ya, y si contesta, sube.
    alAnotar: () => {
      if (vista.franja !== 'sin_red') void consultar().catch(() => {})
    },
  })
  const compras = crearCompras({ api: { pedir: api.pedir }, almacen: en.compras, anotaciones })
  const esperaSubir = crearEspera()
  let resubir: ReturnType<typeof setTimeout> | null = null
  let adentro: number | null = null

  const inactividad = crearInactividad({ objetivo: en.documento, alVencer: vencer })

  const conexion = crearConexion({
    url: en.urlWS,
    crearSocket: en.crearSocket,
    pedirSesion: async () => {
      await consultar()
      return { emparejado: true }
    },
    espera: crearEspera(),
    alEstado: (e) => {
      wsReintentando = e === 'sin_conexion'
      if (e === 'conectado' && vista.franja === 'sin_red') void consultar().catch(() => {})
    },
    alSaludo: (m) => {
      if (typeof m.version !== 'string') return
      version = m.version
      actualizacion?.alSaludo(version)
    },
  })

  function desconectar(): void {
    wsReintentando = false
    conexion.detener()
  }

  function publicar(): void {
    vista = estado.vista()
    avisarCopia()
    sinSistema.fijarOperador(vista.operador)
    compras.fijarOperador(vista.operador)
    const esDueno = vista.operador?.rol === 'DUENO'
    if (esDueno === vigilando) return
    vigilando = esDueno
    if (esDueno) inactividad.empezar()
    else inactividad.detener()
  }

  /** La copia es de quien está adentro. El bloqueo del Dueño (15 minutos) no cuenta como salir. */
  function avisarCopia(): void {
    const id = vista.operador?.usuarioId ?? null
    if (id !== null && id !== adentro) copia.entro(vista.operador!.rol)
    else if (id === null && adentro !== null && !estado.esDelDueno()) copia.salio()
    adentro = id
  }

  const aLaVista = () => (en.documento as Document).visibilityState === 'visible'

  /** Solo con alguien adentro, con conexión y con la app a la vista. La PC no lo cuenta para los 15 minutos del Dueño. */
  function actualizarCopia(minimo: number): void {
    if (vista.operador === null || vista.franja === 'sin_red' || !aLaVista()) return
    if (copia.cuando !== null && Date.now() - copia.cuando.getTime() < minimo) return
    void copia.actualizar()
  }
  function actualizarCompras(minimo: number): void {
    if (vista.operador !== null && vista.franja !== 'sin_red' && aLaVista()) void compras.actualizar(minimo)
  }
  function subirAnotado(): void {
    if (anotaciones.porSubir.length === 0) esperaSubir.reiniciar()
    if (vista.operador !== null && vista.franja !== 'sin_red') void anotaciones.subir()
  }
  setInterval(() => {
    actualizarCopia(ENTRE_COPIAS_MS)
    if (aLaVista()) subirAnotado()
  }, CADA_COPIA_MS)
  // Sin el permiso, `actualizar` no pide nada.
  setInterval(() => actualizarCompras(ENTRE_COMPRAS_MS), CADA_COMPRAS_MS)

  function fallo(e: unknown): void {
    if (!(e instanceof ErrorApi) || e.codigo === 'celular_no_vinculado') return
    estado.alFallo(e)
    publicar()
    if (e.codigo === 'sin_conexion') reintentarLuego()
  }

  function reintentarLuego(): void {
    if (reintento !== null || wsReintentando) return
    reintento = setTimeout(() => {
      reintento = null
      void consultar().catch(() => {})
    }, espera.siguiente())
  }

  function aplicar(s: Sesion): void {
    const eraDueno = vista.operador?.rol === 'DUENO'
    estado.alSesion(s)
    // El servidor venció al Dueño por su cuenta.
    if (eraDueno && s.operador === null) {
      api.olvidarLlave()
      vencido = true
    }
    publicar()
  }

  async function consultar(subiendo = true): Promise<void> {
    if (cambiando) return
    const mia = generacion
    try {
      const s = await api.sesion()
      if (mia !== generacion) return
      espera.reiniciar()
      aplicar(s)
      conexion.iniciar()
      actualizarCopia(ENTRE_COPIAS_MS)
      actualizarCompras(ENTRE_COMPRAS_MS)
      if (subiendo) subirAnotado()
      void sinSistema.avisar()
      if (vista.pantalla === 'quien_sos' && errorPersonas !== null) void cargarPersonas()
    } catch (e) {
      if (mia === generacion) {
        fallo(e)
        // Otro error al abrir (500): también se sigue probando.
        if (vista.pantalla === 'sin_conexion') reintentarLuego()
      }
      throw e
    }
  }

  async function cargarPersonas(): Promise<void> {
    errorPersonas = null
    try {
      personas = await api.personas()
      // Contestó: la franja no espera al próximo reintento.
      if (vista.franja === 'sin_red') void consultar().catch(() => {})
    } catch (e) {
      errorPersonas = e instanceof ErrorApi ? e.message : 'Algo falló. Probá de nuevo.'
      fallo(e)
    }
  }

  function vencer(): void {
    generacion++
    void api.salir().catch(() => {})
    vencido = true
    cerrarGuia()
    estado.alVencer()
    publicar()
  }

  /** Cambiar de persona corta el WebSocket del lado del servidor: se cierra antes y se abre después. */
  async function cambiarPersona<T>(f: () => Promise<T>): Promise<T> {
    generacion++
    cambiando = true
    desconectar()
    try {
      return await f()
    } catch (e) {
      fallo(e)
      throw e
    } finally {
      cambiando = false
      if (vista.nombre !== null) conexion.iniciar()
    }
  }

  const ahora = () => {
    if (vista.pantalla !== 'vincular' && vista.pantalla !== 'dado_de_baja') void consultar().catch(() => {})
  }
  en.ventana.addEventListener('online', ahora)
  en.ventana.addEventListener('offline', ahora)
  en.documento.addEventListener('visibilitychange', () => {
    if (aLaVista()) ahora()
  })
  // Otro QR con la app abierta: solo cambia el fragmento.
  en.ventana.addEventListener('hashchange', () => {
    const nuevo = tomarCodigo(en.ubicacion, en.historial)
    if (nuevo === null) return
    codigo = nuevo
    if (vista.pantalla === 'dado_de_baja') {
      estado.alVincularDeNuevo()
      publicar()
    }
  })
  // La guía abierta desde Más tiene su lugar en el historial: Atrás la cierra.
  en.ventana.addEventListener('popstate', () => (verInstalar = false))
  en.ventana.addEventListener('appinstalled', () => {
    instalada = true
    dejarInstalar()
  })

  /** Saca también su lugar en el historial: si no, el próximo Atrás no haría nada. */
  function cerrarGuia(): void {
    if (verInstalar) en.historial.back()
    verInstalar = false
  }

  function dejarInstalar(): void {
    cerrarGuia()
    if (vista.pantalla !== 'instalar') return
    estado.alDejarInstalar()
    publicar()
  }

  return {
    productos,
    copia,
    sinSistema,
    anotaciones,
    compras,
    api: pedidos,
    /** Para lo que no es JSON (la imagen de un cartel): lleva la llave del Dueño. */
    fetch: api.fetch,
    get vista() {
      return vista
    },
    get codigo() {
      return codigo
    },
    get probando() {
      return probando
    },
    get personas() {
      return personas
    },
    get errorPersonas() {
      return errorPersonas
    },
    get puedeInstalar() {
      return pedidoInstalar !== null
    },
    get instalada() {
      return instalada
    },
    get verInstalar() {
      return verInstalar
    },
    get vencido() {
      return vencido
    },
    get nuevaVersion() {
      return nuevaVersion
    },

    abrir(): void {
      void sinSistema.abrir()
      void compras.abrir(anotaciones.abrir())
      // Sin vínculo no es de nadie: puede haber quedado de una baja que se cortó en el medio (RN-28).
      if (vista.nombre === null) {
        void copia.borrar()
        compras.salio()
      } else void copia.abrir(estado.esDelDueno())
      void consultar().catch(() => {})
    },
    /** Sin conexión se elige quién vende, sin PIN. Si no es el Dueño que estaba, deja de ver los costos (RF-95, CP-120). */
    elegirVendedor(v: VendedorCopia): void {
      const dueno = estado.dueno()
      if (dueno !== null && dueno.usuarioId !== v.id) {
        generacion++
        api.olvidarLlave()
        vencido = false
        personas = null
        estado.alSalir()
        copia.salio()
        compras.salio()
        publicar()
      }
      sinSistema.elegirVendedor(v)
    },
    /** Un pedido no llegó: se mira ya si hay conexión. */
    revisarConexion(): void {
      void consultar().catch(() => {})
    },
    async probar(): Promise<void> {
      probando = true
      await consultar().catch(() => {})
      probando = false
    },

    async vincular(cod: string, nombre: string): Promise<void> {
      let r: { nombre: string }
      try {
        r = await api.vincular(cod, nombre)
      } catch (e) {
        if (e instanceof ErrorApi && e.codigo === 'ya_vinculado') return consultar()
        throw e
      }
      codigo = null
      // Lo que haya quedado es de otra vinculación.
      void copia.borrar()
      sinSistema.olvidarAviso()
      estado.alVincular(r.nombre)
      publicar()
      // Renueva la cookie y abre el WebSocket.
      void consultar().catch(() => {})
    },
    vincularDeNuevo(): void {
      estado.alVincularDeNuevo()
      publicar()
    },

    pedirInstalar(p: PedidoInstalar): void {
      pedidoInstalar = p
    },
    async instalar(): Promise<void> {
      const p = pedidoInstalar
      if (p === null) {
        en.historial.pushState(null, '')
        verInstalar = true
        return
      }
      // El pedido de Chrome sirve una sola vez.
      pedidoInstalar = null
      await p.prompt()
      if ((await p.userChoice).outcome === 'accepted') {
        instalada = true
        dejarInstalar()
      }
    },
    dejarInstalar,

    cargarPersonas,
    entrar(usuarioId: number, pin: string): Promise<void> {
      return cambiarPersona(async () => {
        const op = await api.entrar(usuarioId, pin)
        vencido = false
        estado.alEntrar(op)
        publicar()
        actualizarCopia(0)
        actualizarCompras(0)
        subirAnotado()
      })
    },
    async cambiarDePersona(): Promise<void> {
      // En «Poné tu PIN de nuevo» ya no hay nadie adentro: no hace falta el servidor.
      if (vista.operador !== null) {
        try {
          await cambiarPersona(() => api.salir())
        } catch {
          return // sin conexión: queda como estaba, con la franja
        }
      }
      vencido = false
      personas = null
      estado.alSalir()
      // Desde «Poné tu PIN de nuevo» no había nadie adentro.
      copia.salio()
      compras.salio()
      publicar()
    },

    conectarActualizacion(a: Actualizacion): void {
      actualizacion = a
      if (version !== null) a.alSaludo(version)
    },
    hayVersionNueva(): void {
      nuevaVersion = true
    },
    actualizar(): void {
      actualizacion?.actualizar()
    },
  }
}

export type Celular = ReturnType<typeof crearCelular>
