// Estado vivo de cobros recibidos sin venta (RF-80, RN-23, RNF-03, CP-51).
// Escucha eventos WebSocket y respeta modalCobroAbierto para no sonar ni
// interrumpir un cobro en curso.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
import { crearAudioWeb, type ReproductorAudio } from '../lib/audio'
import {
  cobroRecibidoDeJSON,
  crearClienteCobrosRecibidos,
  estadoCuentaCobrosDeJSON,
  evaluarAvisoCobrosNuevos,
  fusionarCobrosRecibidos,
  type ClienteCobrosRecibidos,
  type CobroRecibido,
  type EstadoCuentaCobros,
} from '../lib/cobrosRecibidos'
import { ticketsSinCobrar } from '../lib/ticketEsperando'
import type { MensajeWS } from '../lib/ws'
import { api } from './sesion.svelte'

const RESALTE_MS = 15_000
// Los cobros ya mirados en la caja se recuerdan en este equipo: recargar no los vuelve a marcar «Nuevo».
const CLAVE_VISTOS = 'pos.cobros_vistos'
// Los avisos de ticket ya cerrados: al releer la lista no vuelven a salir (ADR 0113).
const CLAVE_AVISOS_CERRADOS = 'pos.cobros_avisos_cerrados'
// Holgado: la lista trae todos los pendientes, y lo que no entra vuelve a salir como «Nuevo».
const TOPE_VISTOS = 10_000

function leerIds(clave: string): number[] {
  try {
    const v: unknown = JSON.parse(localStorage.getItem(clave) ?? '[]')
    return Array.isArray(v) ? v.filter((x): x is number => Number.isSafeInteger(x)) : []
  } catch {
    return []
  }
}

function guardarIds(clave: string, ids: readonly number[]): void {
  try {
    localStorage.setItem(clave, JSON.stringify(ids))
  } catch {
    // sin almacenamiento: valen hasta recargar
  }
}
const LIMITE_LISTADO = 200
// Un mismo cobro puede avisar dos veces (la respuesta y el /ws): se junta en una sola lectura.
const PAUSA_TRAS_COBRO_MS = 300
// «Facturar» solo deja el pedido: el worker fiscal cambia el cobro un instante después. Se relee hasta verlo.
const PEDIDA_CADA_MS = 1_500
const PEDIDA_TOPE_MS = 30_000
// Tras el Cierre Z el worker toma de a una las facturas que pidió: se relee un rato para que el número baje.
const CIERRE_CADA_MS = 3_000
const CIERRE_TOPE_MS = 30_000
// Tope del backend (GET /api/cobros-recibidos?limite=): no hay pedido por id.
const LIMITE_AMPLIADO = 500

export interface EstadoCobrosRecibidosDatos {
  cobros: CobroRecibido[]
  cuentas: EstadoCuentaCobros[]
  resaltados: number[]
  /** Cobros que coinciden con un ticket sin cobrar, llegados por /ws o al releer la lista: el aviso de la caja (ADR 0113). */
  avisosTicket: number[]
  /** Cobros ya mirados en la columna de la caja. */
  vistos: number[]
  /** Cobros con la factura recién pedida, hasta que el worker los toma (sin botones mientras tanto). */
  pedidas: number[]
  cargando: boolean
  /** Ya hubo una lectura buena (distingue «todavía no cargó» de «no hay»). */
  cargado: boolean
  /** La lista se pidió con el tope más alto del backend. */
  ampliado: boolean
  actualizando: boolean
  error: string | null
  modalCobroAbierto: boolean
}

function mensajeError(e: unknown): string {
  if (e instanceof ErrorApi) {
    return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
  }
  return MENSAJE_GENERICO
}

export function crearEstadoCobrosRecibidos(
  cliente: ClienteCobrosRecibidos,
  audio: ReproductorAudio,
) {
  const estado = $state<EstadoCobrosRecibidosDatos>({
    cobros: [],
    cuentas: [],
    resaltados: [],
    avisosTicket: [],
    vistos: leerIds(CLAVE_VISTOS),
    pedidas: [],
    cargando: false,
    cargado: false,
    ampliado: false,
    actualizando: false,
    error: null,
    modalCobroAbierto: false,
  })

  let lectura = 0
  let versionWS = 0
  let timerResalte: ReturnType<typeof setTimeout> | null = null

  let timerPedidas: ReturnType<typeof setInterval> | null = null
  let pedidaEn: { id: number; desde: number }[] = []

  function frenarPedidas(): void {
    if (timerPedidas !== null) clearInterval(timerPedidas)
    timerPedidas = null
    pedidaEn = []
    estado.pedidas = []
  }

  /** Suelta las que ya cambiaron de estado y las que pasaron el tope (el worker puede omitir el pedido: vuelve el botón). */
  function revisarPedidas(): void {
    pedidaEn = pedidaEn.filter(({ id, desde }) => {
      const c = estado.cobros.find((x) => x.id === id)
      const espera = c !== undefined && (c.estado === 'Recibido' || c.estado === 'ARevisar')
      return espera && Date.now() - desde < PEDIDA_TOPE_MS
    })
    if (pedidaEn.length === 0) frenarPedidas()
    else estado.pedidas = pedidaEn.map((p) => p.id)
  }

  /** Tras «Facturar»: marca el cobro y relee la lista hasta que el worker lo toma. */
  function seguirFactura(id: number): void {
    pedidaEn = [...pedidaEn.filter((p) => p.id !== id), { id, desde: Date.now() }]
    estado.pedidas = pedidaEn.map((p) => p.id)
    timerPedidas ??= setInterval(() => {
      if (estado.cargando) return
      void cargar().then(revisarPedidas)
    }, PEDIDA_CADA_MS)
  }

  let timerCierre: ReturnType<typeof setInterval> | null = null
  function frenarCierre(): void {
    if (timerCierre !== null) clearInterval(timerCierre)
    timerCierre = null
  }

  /** Tras el Cierre Z: relee la lista y, si pidió facturas, sigue hasta que el worker las toma. */
  function releerTrasCierre(pedidas: number): void {
    frenarCierre()
    void cargar()
    if (pedidas === 0) return
    const desde = Date.now()
    timerCierre = setInterval(() => {
      if (Date.now() - desde >= CIERRE_TOPE_MS) frenarCierre()
      if (!estado.cargando) void cargar()
    }, CIERRE_CADA_MS)
  }

  let timerCobro: ReturnType<typeof setTimeout> | null = null
  function frenarCobro(): void {
    if (timerCobro !== null) clearTimeout(timerCobro)
    timerCobro = null
  }

  /** Un cobro de la caja o de una cuenta pudo usar uno de la lista: la relee, salvo que no haya nada que pueda cambiar. */
  function releerTrasCobro(): void {
    const sinResolver = estado.cobros.some((c) => c.pagoId === null && (c.estado === 'Recibido' || c.estado === 'ARevisar'))
    if (estado.cargado && estado.cuentas.length === 0 && !sinResolver) return
    timerCobro ??= setTimeout(() => {
      timerCobro = null
      void cargar()
    }, PAUSA_TRAS_COBRO_MS)
  }

  function marcarVistos(ids: readonly number[]): void {
    const nuevos = ids.filter((id) => !estado.vistos.includes(id))
    if (nuevos.length === 0) return
    estado.vistos = [...estado.vistos, ...nuevos].slice(-TOPE_VISTOS)
    guardarIds(CLAVE_VISTOS, estado.vistos)
  }

  function limpiarTimer(): void {
    if (timerResalte !== null) {
      clearTimeout(timerResalte)
      timerResalte = null
    }
  }

  function fijarResaltados(ids: number[]): void {
    limpiarTimer()
    estado.resaltados = [...ids]
    if (ids.length > 0) {
      timerResalte = setTimeout(() => {
        timerResalte = null
        estado.resaltados = []
      }, RESALTE_MS)
    }
  }

  /** Suma los avisos de ticket de esos cobros, menos los que ya se cerraron. */
  function avisarTickets(cobros: readonly CobroRecibido[]): void {
    const nuevos = cobros.filter(
      (c) =>
        c.estado === 'ARevisar' &&
        c.motivoARevisar === 'ticket_en_espera' &&
        c.pagoId === null &&
        ticketsSinCobrar(c.tickets).length > 0 &&
        !estado.avisosTicket.includes(c.id) &&
        !avisosCerrados.includes(c.id),
    )
    if (nuevos.length > 0) estado.avisosTicket = [...estado.avisosTicket, ...nuevos.map((c) => c.id)]
  }

  async function cargar(): Promise<void> {
    const mia = ++lectura
    const wsAntes = versionWS
    estado.cargando = true
    try {
      const res = await cliente.listar({ limite: estado.ampliado ? LIMITE_AMPLIADO : LIMITE_LISTADO })
      if (mia !== lectura) return
      estado.cobros =
        wsAntes === versionWS
          ? fusionarCobrosRecibidos([], res.cobros)
          : fusionarCobrosRecibidos(estado.cobros, res.cobros)
      // El aviso por /ws sale una sola vez: lo que entró con la caja desconectada o antes de recargar se ve acá.
      avisarTickets(estado.cobros)
      if (wsAntes === versionWS) {
        estado.cuentas = res.cuentas
      } else {
        const prev = estado.cuentas
        estado.cuentas = res.cuentas.map((c) => {
          const p = prev.find((x) => x.cuentaCobroId === c.cuentaCobroId)
          if (p && p.ultimoIntentoEn > c.ultimoIntentoEn) return p
          return c
        })
      }
      estado.error = null
      estado.cargado = true
    } catch (e) {
      if (mia !== lectura) return
      estado.error = mensajeError(e)
    } finally {
      if (mia === lectura) estado.cargando = false
    }
  }

  /** Vuelve a pedir la lista con el tope más alto (para hallar un cobro viejo pedido por la ruta). */
  async function ampliar(): Promise<void> {
    if (estado.ampliado) return
    estado.ampliado = true
    await cargar()
  }

  async function actualizar(): Promise<void> {
    if (estado.actualizando) return
    estado.actualizando = true
    estado.error = null
    try {
      await cliente.actualizar()
      await cargar()
    } catch (e) {
      estado.error = mensajeError(e)
    } finally {
      estado.actualizando = false
    }
  }

  function alMensajeWS(m: MensajeWS): void {
    const datos = (typeof m.datos === 'object' && m.datos !== null ? m.datos : m) as Record<string, unknown>

    // Un cobro de la caja aprobado pudo usar uno de la lista: el backend no avisa ese cambio aparte.
    if (m.tipo === 'cobro_qr') {
      if (datos.estado === 'Aprobado') releerTrasCobro()
      return
    }

    if (m.tipo === 'cobros_recibidos_nuevos') {
      versionWS++
      if (!Array.isArray(datos.cobros)) return
      const entrantes: CobroRecibido[] = []
      for (const item of datos.cobros) {
        try {
          entrantes.push(cobroRecibidoDeJSON(item))
        } catch {
          // Descarta ítems malformados sin romper el resto del flujo.
        }
      }
      const previosIds = estado.cobros.map((c) => c.id)
      avisarTickets(entrantes)
      const nuevos = entrantes.filter((c) => !previosIds.includes(c.id))
      estado.cobros = fusionarCobrosRecibidos(estado.cobros, entrantes)
      if (nuevos.length > 0) {
        const sonidoEvento = typeof datos.sonido === 'boolean' ? datos.sonido : undefined
        const ev = evaluarAvisoCobrosNuevos({
          entrantes: nuevos,
          cuentas: estado.cuentas,
          sonidoEvento,
          modalCobroAbierto: estado.modalCobroAbierto,
        })
        fijarResaltados(ev.resaltarIDs)
        if (ev.sonar) audio.ok()
      }
      return
    }

    if (m.tipo === 'cobros_recibidos_estado') {
      versionWS++
      try {
        const cta = estadoCuentaCobrosDeJSON(datos)
        if (!cta.verCobros) {
          estado.cuentas = estado.cuentas.filter((x) => x.cuentaCobroId !== cta.cuentaCobroId)
        } else {
          const idx = estado.cuentas.findIndex((x) => x.cuentaCobroId === cta.cuentaCobroId)
          estado.cuentas =
            idx >= 0
              ? estado.cuentas.map((x, i) => (i === idx ? cta : x))
              : [...estado.cuentas, cta]
        }
      } catch {
        // Evento malformado: ignorar.
      }
    }
  }

  let avisosCerrados = leerIds(CLAVE_AVISOS_CERRADOS)
  function cerrarAvisoTicket(id: number): void {
    avisosCerrados = [...avisosCerrados.filter((x) => x !== id), id].slice(-TOPE_VISTOS)
    guardarIds(CLAVE_AVISOS_CERRADOS, avisosCerrados)
    estado.avisosTicket = estado.avisosTicket.filter((x) => x !== id)
  }

  /** La cuenta tiene «Ver cobros» prendido: la caja avisa cuando entra una transferencia. */
  const avisaCuenta = (id: number | undefined): boolean => estado.cuentas.some((c) => c.cuentaCobroId === id && c.verCobros)

  function fijarModalCobroAbierto(abierto: boolean): void {
    estado.modalCobroAbierto = abierto
  }

  function limpiar(): void {
    lectura++
    versionWS++
    limpiarTimer()
    frenarPedidas()
    frenarCierre()
    frenarCobro()
    estado.cobros = []
    estado.cuentas = []
    estado.resaltados = []
    estado.avisosTicket = []
    estado.cargando = false
    estado.cargado = false
    estado.ampliado = false
    estado.actualizando = false
    estado.error = null
    estado.modalCobroAbierto = false
  }

  return {
    get estado() {
      return estado
    },
    cargar,
    ampliar,
    actualizar,
    seguirFactura,
    releerTrasCierre,
    releerTrasCobro,
    marcarVistos,
    cerrarAvisoTicket,
    avisaCuenta,
    alMensajeWS,
    fijarModalCobroAbierto,
    limpiar,
  }
}

export const cobrosRecibidos = crearEstadoCobrosRecibidos(
  crearClienteCobrosRecibidos(api),
  crearAudioWeb(),
)
