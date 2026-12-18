// Controlador puro de la pantalla del Asistente (RF-82, RN-24; T-PC5-10). Sin DOM ni runas: recibe el cliente, avisa
// cada cambio con `alCambiar` y deja que el modal solo dibuje. Toda regla (cupo, ocupado, 6 pasos, 90 s, Dueño) la
// valida el backend; acá se ordena lo que se ve. Cerrar el modal NO cancela la consulta: se cortan los sondeos pero
// no el pedido, y si la respuesta llega después se descarta (queda guardada y se ve en el historial al reabrir).
import {
  avisoDeError,
  avisoDeEstado,
  esMotivo,
  MAX_LETRAS_CONSULTA,
  MOTIVOS_NO_DISPONIBLE,
  type Aviso,
  type MotivoNoDisponible,
  type PasoAsistente,
} from './asistente'
import type { ClienteAsistente, ResumenConversacion, RespuestaMensaje } from './asistenteApi'
import { ErrorApi } from './api'

export type FaseAsistente = 'cargando' | 'vacio' | 'escribiendo' | 'respondiendo' | 'respuesta' | 'aviso' | 'nodisponible'

export interface MensajeVista {
  clave: string
  /** PASOS: los pasos de una consulta que no llegó a respuesta (cortada, cancelada…); sin tarjeta. */
  rol: 'DUENO' | 'ASISTENTE' | 'PASOS'
  texto: string
  /** Estado de la respuesta del asistente (null en la pregunta). */
  estado: string | null
  pasos: PasoAsistente[]
}

export interface EstadoVista {
  fase: FaseAsistente
  /** Si no se puede usar: el motivo y el texto del contrato. */
  noDisponible: { motivo: MotivoNoDisponible; texto: string } | null
  historial: ResumenConversacion[]
  siguienteAntesDeId: number | null
  cargandoMas: boolean
  elegida: number | null
  cargandoConversacion: boolean
  mensajes: MensajeVista[]
  /** La pregunta que se está respondiendo (burbuja con «…»). */
  pendiente: string | null
  aviso: Aviso | null
  bordeRojo: boolean
  texto: string
  cupo: { usados: number; total: number } | null
  cupoCerrado: boolean
}

export interface OpcionesAsistente {
  cliente: ClienteAsistente
  alCambiar: (e: EstadoVista) => void
  /** Espera `ms` o hasta que se corte `signal` (por defecto, setTimeout). */
  esperar?: (ms: number, signal: AbortSignal) => Promise<void>
}

export const PERIODO_SONDEO_MS = 2000

function esperarReal(ms: number, signal: AbortSignal): Promise<void> {
  return new Promise((resolver) => {
    if (signal.aborted) return resolver()
    const t = setTimeout(() => resolver(), ms)
    signal.addEventListener('abort', () => {
      clearTimeout(t)
      resolver()
    }, { once: true })
  })
}

export function crearAsistente(op: OpcionesAsistente) {
  const esperar = op.esperar ?? esperarReal
  const corte = new AbortController()
  let vivo = true
  let seqConversacion = 0
  let seqEnvio = 0
  let contador = 0
  let cargando = true
  let respondiendo = false
  let sondeando = false

  const e: Omit<EstadoVista, 'fase'> = {
    noDisponible: null,
    historial: [],
    siguienteAntesDeId: null,
    cargandoMas: false,
    elegida: null,
    cargandoConversacion: false,
    mensajes: [],
    pendiente: null,
    aviso: null,
    bordeRojo: false,
    texto: '',
    cupo: null,
    cupoCerrado: false,
  }

  function fase(): FaseAsistente {
    if (cargando) return 'cargando'
    if (e.noDisponible) return 'nodisponible'
    if (respondiendo) return 'respondiendo'
    if (e.aviso) return 'aviso'
    if (e.texto.trim() !== '') return 'escribiendo'
    return e.mensajes.length > 0 ? 'respuesta' : 'vacio'
  }
  function emitir(): void {
    if (!vivo) return
    op.alCambiar({ ...e, fase: fase(), historial: [...e.historial], mensajes: [...e.mensajes] })
  }
  const clave = (): string => `m${++contador}`

  function marcarNoDisponible(motivo: MotivoNoDisponible, texto?: string): void {
    e.noDisponible = { motivo, texto: texto ?? MOTIVOS_NO_DISPONIBLE[motivo] }
  }
  function ponerError(err: unknown): void {
    const r = avisoDeError(err)
    if (r.tipo === 'nodisponible') marcarNoDisponible(r.motivo, r.texto)
    else if (r.tipo === 'aviso') {
      e.aviso = r.aviso
      e.bordeRojo = r.bordeRojo === true
      if (r.cupoCerrado) e.cupoCerrado = true
    }
  }

  async function cargarHistorial(): Promise<void> {
    const p = await op.cliente.conversaciones()
    if (!vivo) return
    e.historial = p.conversaciones
    e.siguienteAntesDeId = p.siguienteAntesDeId
  }

  /** Reconsulta el estado cada 2 s mientras `ocupado`; al bajar, recarga lo que quedó guardado. */
  async function sondear(): Promise<void> {
    if (sondeando) return
    sondeando = true
    try {
      for (;;) {
        await esperar(PERIODO_SONDEO_MS, corte.signal)
        if (!vivo) return
        let ocupado = true
        try {
          const est = await op.cliente.estado()
          if (!vivo) return
          ocupado = est.ocupado
          e.cupo = { usados: est.usadosHoy, total: est.cupoDiario }
        } catch {
          continue
        }
        if (ocupado) continue
        const antes = e.historial[0]?.id ?? null
        try {
          await cargarHistorial()
        } catch {
          // el historial se ve al reabrir
        }
        if (!vivo) return
        const nueva = e.historial[0]?.id ?? null
        respondiendo = false
        e.pendiente = null
        if (e.elegida !== null) await recargarElegida()
        else if (nueva !== null && nueva !== antes) await elegir(nueva, true)
        emitir()
        return
      }
    } finally {
      sondeando = false
    }
  }

  async function recargarElegida(): Promise<void> {
    if (e.elegida === null) return
    try {
      const c = await op.cliente.conversacion(e.elegida)
      if (!vivo) return
      e.mensajes = c.mensajes.map((m) => ({ clave: clave(), rol: m.rol, texto: m.texto, estado: m.estado, pasos: m.pasos }))
    } catch {
      // queda lo que se veía
    }
  }

  async function iniciar(): Promise<void> {
    cargando = true
    emitir()
    const [est, hist] = await Promise.allSettled([op.cliente.estado(), op.cliente.conversaciones()])
    if (!vivo) return
    if (hist.status === 'fulfilled') {
      e.historial = hist.value.conversaciones
      e.siguienteAntesDeId = hist.value.siguienteAntesDeId
    }
    let ocupado = false
    if (est.status === 'fulfilled') {
      const s = est.value
      e.cupo = { usados: s.usadosHoy, total: s.cupoDiario }
      if (!s.disponible) marcarNoDisponible(esMotivo(s.motivo) ? s.motivo : 'desactivado')
      else if (s.ocupado) ocupado = true
    } else {
      ponerError(est.reason)
      if (e.noDisponible?.motivo === 'sin_verificar') {
        e.historial = []
        e.siguienteAntesDeId = null
      }
    }
    cargando = false
    if (ocupado) respondiendo = true
    emitir()
    if (ocupado) void sondear()
  }

  function escribir(texto: string): void {
    e.texto = texto.slice(0, MAX_LETRAS_CONSULTA)
    e.bordeRojo = false
    emitir()
  }

  function usarEjemplo(texto: string): void {
    if (e.noDisponible || respondiendo || cargando || e.cupoCerrado) return
    escribir(texto)
  }

  async function enviar(): Promise<void> {
    const pedido = e.texto.trim()
    if (cargando || respondiendo || e.noDisponible || e.cupoCerrado || pedido === '') return
    const mio = ++seqEnvio
    respondiendo = true
    e.pendiente = pedido
    e.aviso = null
    e.bordeRojo = false
    emitir()
    let r: RespuestaMensaje
    try {
      r = await op.cliente.enviar(e.elegida, pedido)
    } catch (err) {
      if (!vivo || mio !== seqEnvio) return
      e.pendiente = null
      const res = avisoDeError(err)
      ponerError(err)
      if (res.tipo === 'aviso' && res.ocupado) {
        respondiendo = true
        emitir()
        void sondear()
        return
      }
      respondiendo = false
      emitir()
      return
    }
    if (!vivo || mio !== seqEnvio) return
    respondiendo = false
    e.pendiente = null
    e.cupo = { usados: r.cupo.usados, total: r.cupo.total }
    e.elegida = r.conversacionId
    e.mensajes.push({ clave: clave(), rol: 'DUENO', texto: r.pedido.texto, estado: null, pasos: [] })
    if (r.respuesta.estado === 'RESPONDIDO') {
      e.mensajes.push({ clave: clave(), rol: 'ASISTENTE', texto: r.respuesta.texto, estado: 'RESPONDIDO', pasos: r.pasos })
      e.texto = ''
    } else {
      if (r.pasos.length > 0) e.mensajes.push({ clave: clave(), rol: 'PASOS', texto: '', estado: r.respuesta.estado, pasos: r.pasos })
      e.aviso = avisoDeEstado(r.respuesta.estado, r.respuesta.texto)
      e.texto = r.pedido.texto // la pregunta vuelve al campo, sin reenviarse
    }
    emitir()
    try {
      await cargarHistorial()
    } catch {
      // se ve al reabrir
    }
    emitir()
  }

  async function cancelar(): Promise<void> {
    if (!respondiendo) return
    try {
      await op.cliente.cancelar()
    } catch (err) {
      if (err instanceof ErrorApi && err.codigo === 'sin_consulta_en_curso') {
        try {
          const est = await op.cliente.estado()
          if (vivo && !est.ocupado && sondeando === false && e.pendiente === null) {
            respondiendo = false
            emitir()
          }
        } catch {
          // sigue el sondeo
        }
      }
    }
  }

  function nuevaConsulta(): void {
    if (cargando || respondiendo) return
    seqConversacion++
    e.elegida = null
    e.mensajes = []
    e.aviso = null
    e.bordeRojo = false
    e.cargandoConversacion = false
    emitir()
  }

  async function elegir(id: number, interna = false): Promise<void> {
    if (!interna && (cargando || respondiendo)) return
    const mio = ++seqConversacion
    e.elegida = id
    e.cargandoConversacion = true
    e.aviso = null
    e.bordeRojo = false
    emitir()
    try {
      const c = await op.cliente.conversacion(id)
      if (!vivo || mio !== seqConversacion) return
      e.mensajes = c.mensajes.map((m) => ({ clave: clave(), rol: m.rol, texto: m.texto, estado: m.estado, pasos: m.pasos }))
    } catch (err) {
      if (!vivo || mio !== seqConversacion) return
      ponerError(err)
      if (err instanceof ErrorApi && err.codigo === 'conversacion_no_existe') {
        e.historial = e.historial.filter((c) => c.id !== id)
        e.elegida = null
        e.mensajes = []
      }
    }
    e.cargandoConversacion = false
    emitir()
  }

  async function cargarMas(): Promise<void> {
    if (e.siguienteAntesDeId === null || e.cargandoMas) return
    e.cargandoMas = true
    emitir()
    try {
      const p = await op.cliente.conversaciones(e.siguienteAntesDeId)
      if (!vivo) return
      const ya = new Set(e.historial.map((c) => c.id))
      e.historial = [...e.historial, ...p.conversaciones.filter((c) => !ya.has(c.id))]
      e.siguienteAntesDeId = p.siguienteAntesDeId
    } catch (err) {
      ponerError(err)
    }
    e.cargandoMas = false
    emitir()
  }

  /** Al cerrar el modal: corta los sondeos y descarta lo que llegue; no cancela la consulta en el servidor. */
  function destruir(): void {
    vivo = false
    corte.abort()
  }

  return { iniciar, escribir, usarEjemplo, enviar, cancelar, nuevaConsulta, elegir: (id: number) => elegir(id), cargarMas, destruir }
}
export type ControladorAsistente = ReturnType<typeof crearAsistente>
