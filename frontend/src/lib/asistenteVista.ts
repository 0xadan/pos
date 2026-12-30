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
  validarAdjunto,
} from './asistente'
import type { AdjuntoAsistente, Borrador, ClienteAsistente, ResumenConversacion, RespuestaMensaje } from './asistenteApi'
import { ErrorApi } from './api'
import type { ClienteBoleta } from './boletaApi'

export const MENSAJE_ELEGI_PROVEEDOR = 'Elegí el proveedor.'
export const MENSAJE_SE_CORTO = 'Se cortó la conexión con el sistema. Probá de nuevo.'
export const MENSAJE_NO_SE_PUDO_CANCELAR = 'No se pudo cancelar. Probá de nuevo.'
/** Consultas de estado seguidas que pueden fallar mientras se espera la respuesta antes de darla por cortada. */
export const MAX_FALLOS_SONDEO = 5

/** La boleta que se va a mandar con la próxima pregunta (RF-83). La foto no se guarda: se manda y se descarta. */
export interface AdjuntoVista {
  foto: Blob
  nombre: string
  bytes: number
  proveedorId: number | null
  /** Qué falló: la foto o el proveedor (borde rojo en la tira). */
  error: 'foto' | 'proveedor' | null
}

/** La compra a revisar de una tarjeta: abierta, vencida (410/404) o ya cargada (409, con el id de la compra). */
export type EstadoCompra = { tipo: 'revisando'; venceEn: string } | { tipo: 'vencida' } | { tipo: 'cargada'; compraId: number }

export type FaseAsistente = 'cargando' | 'vacio' | 'escribiendo' | 'respondiendo' | 'respuesta' | 'aviso' | 'nodisponible'

export interface MensajeVista {
  clave: string
  /** PASOS: los pasos de una consulta que no llegó a respuesta (cortada, cancelada…); sin tarjeta. */
  rol: 'DUENO' | 'ASISTENTE' | 'PASOS'
  texto: string
  /** Estado de la respuesta del asistente (null en la pregunta). */
  estado: string | null
  pasos: PasoAsistente[]
  /** En la pregunta: la boleta que se mandó (sin la foto). */
  adjunto: AdjuntoAsistente | null
  /** En la respuesta: lo que dejaron las funciones de borrador. */
  borradores: Borrador[]
  productoIds?: number[]
}

export interface EstadoVista {
  fase: FaseAsistente
  /** Si no se puede usar: el motivo y el texto del contrato. */
  noDisponible: { motivo: MotivoNoDisponible; texto: string } | null
  historial: ResumenConversacion[]
  /** No se pudo leer: no se sabe si hay consultas anteriores. */
  errorHistorial: boolean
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
  adjunto: AdjuntoVista | null
  /** Estado de cada compra a revisar, por `lecturaId`; falta mientras se consulta. */
  compras: Record<number, EstadoCompra>
  /** Se pidió cancelar y todavía no terminó la consulta («Cancelando…»). */
  cancelando: boolean
}

export interface OpcionesAsistente {
  cliente: ClienteAsistente
  /** Para saber si una compra a revisar sigue abierta (GET /compras/boleta/lecturas/{id}). */
  boleta?: Pick<ClienteBoleta, 'lectura'>
  alCambiar: (e: EstadoVista) => void
  /** Qué decir cuando no se llega al servidor (en el celular, que no hay conexión con el local). */
  textoSinConexion?: string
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
  let cancelando = false
  const pidiendoCompra = new Set<number>()

  const e: Omit<EstadoVista, 'fase' | 'cancelando'> = {
    noDisponible: null,
    historial: [],
    errorHistorial: false,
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
    adjunto: null,
    compras: {},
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
    op.alCambiar({ ...e, fase: fase(), cancelando: cancelando && respondiendo, historial: [...e.historial], mensajes: [...e.mensajes], adjunto: e.adjunto ? { ...e.adjunto } : null, compras: { ...e.compras } })
  }
  const clave = (): string => `m${++contador}`

  /** La API guarda los pasos en la pregunta; se muestran con su respuesta, igual que al preguntar. */
  function mensajesDe(ms: ReadonlyArray<Parameters<typeof deConversacion>[0]>): MensajeVista[] {
    return ms.map((m, i) => {
      const pregunta = ms[i - 1]
      return deConversacion(m.rol === 'ASISTENTE' && m.pasos.length === 0 && pregunta?.rol === 'DUENO' ? { ...m, pasos: pregunta.pasos } : m)
    })
  }

  function deConversacion(m: { rol: 'DUENO' | 'ASISTENTE'; texto: string; estado: string | null; pasos: PasoAsistente[]; adjunto: AdjuntoAsistente | null; borradores: Borrador[]; productoIds?: number[] }): MensajeVista {
    return { clave: clave(), rol: m.rol, texto: m.texto, estado: m.estado, pasos: m.pasos, adjunto: m.adjunto, borradores: m.borradores, ...(m.productoIds ? { productoIds: m.productoIds } : {}) }
  }

  function marcarNoDisponible(motivo: MotivoNoDisponible, texto?: string): void {
    e.noDisponible = { motivo, texto: texto ?? MOTIVOS_NO_DISPONIBLE[motivo] }
  }
  function ponerError(err: unknown): void {
    const r = avisoDeError(err)
    if (r.tipo === 'nodisponible') marcarNoDisponible(r.motivo, r.texto)
    else if (r.tipo === 'aviso') {
      e.aviso = op.textoSinConexion && err instanceof ErrorApi && err.codigo === 'sin_conexion' ? { ...r.aviso, texto: op.textoSinConexion } : r.aviso
      e.bordeRojo = r.bordeRojo === true
      if (r.cupoCerrado) e.cupoCerrado = true
    }
  }

  async function cargarHistorial(): Promise<void> {
    const p = await op.cliente.conversaciones()
    if (!vivo) return
    e.historial = p.conversaciones
    e.siguienteAntesDeId = p.siguienteAntesDeId
    e.errorHistorial = false
  }

  /** «Reintentar» del historial. */
  async function releerHistorial(): Promise<void> {
    if (e.cargandoMas) return
    e.cargandoMas = true
    emitir()
    try {
      await cargarHistorial()
    } catch {
      e.errorHistorial = true
    }
    e.cargandoMas = false
    emitir()
  }

  /** Reconsulta el estado cada 2 s mientras `ocupado`; al bajar, recarga lo que quedó guardado. */
  async function sondear(): Promise<void> {
    if (sondeando) return
    sondeando = true
    let fallos = 0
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
          fallos = 0
        } catch {
          // Unos fallos seguidos no cortan la espera; muchos sí: se sale de «respondiendo» con un aviso.
          if (++fallos < MAX_FALLOS_SONDEO) continue
          respondiendo = false
          cancelando = false
          e.pendiente = null
          avisoRojo(MENSAJE_SE_CORTO)
          emitir()
          return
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
      e.mensajes = mensajesDe(c.mensajes)
    } catch {
      // queda lo que se veía
    }
  }

  async function iniciar(): Promise<void> {
    cargando = true
    emitir()
    const [est, hist] = await Promise.allSettled([op.cliente.estado(), op.cliente.conversaciones()])
    if (!vivo) return
    e.errorHistorial = hist.status === 'rejected'
    if (hist.status === 'fulfilled') {
      e.historial = hist.value.conversaciones
      e.siguienteAntesDeId = hist.value.siguienteAntesDeId
    }
    let ocupado = false
    let enCurso: number | undefined
    if (est.status === 'fulfilled') {
      const s = est.value
      e.cupo = { usados: s.usadosHoy, total: s.cupoDiario }
      if (!s.disponible) marcarNoDisponible(esMotivo(s.motivo) ? s.motivo : 'desactivado')
      else if (s.ocupado) {
        ocupado = true
        enCurso = s.conversacionId
      }
    } else {
      ponerError(est.reason)
      if (e.noDisponible?.motivo === 'sin_verificar') {
        e.historial = []
        e.siguienteAntesDeId = null
        e.errorHistorial = false
      }
    }
    cargando = false
    if (ocupado) respondiendo = true
    emitir()
    // Se entró con una consulta andando: se abre esa conversación, y al terminar el sondeo trae la respuesta.
    if (enCurso !== undefined) await elegir(enCurso, true)
    if (ocupado && vivo) void sondear()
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

  function puedeAdjuntar(): boolean {
    return !(e.noDisponible || respondiendo || cargando || e.cupoCerrado)
  }
  function avisoRojo(texto: string): void {
    e.aviso = { tono: 'rojo', texto }
  }
  function limpiarAvisoDeAdjunto(): void {
    if (e.aviso?.tono === 'rojo') e.aviso = null
  }

  /** Elige (o cambia) la foto de la boleta. Una foto que no sirve se queda en la tira, en rojo, con el texto del backend. */
  function adjuntar(f: { name: string; type: string; size: number } & Blob): void {
    if (!puedeAdjuntar()) return
    const falla = validarAdjunto(f)
    e.adjunto = { foto: f, nombre: f.name, bytes: f.size, proveedorId: e.adjunto?.proveedorId ?? null, error: falla ? 'foto' : null }
    if (falla) avisoRojo(falla)
    else limpiarAvisoDeAdjunto()
    emitir()
  }
  function quitarAdjunto(): void {
    if (respondiendo) return
    if (e.adjunto?.error) limpiarAvisoDeAdjunto()
    e.adjunto = null
    emitir()
  }
  function elegirProveedor(id: number | null): void {
    if (!e.adjunto || respondiendo) return
    if (e.adjunto.error === 'proveedor') limpiarAvisoDeAdjunto()
    e.adjunto = { ...e.adjunto, proveedorId: id, error: e.adjunto.error === 'proveedor' ? null : e.adjunto.error }
    emitir()
  }

  /** ¿La compra a revisar de una tarjeta sigue abierta? Una consulta por tarjeta; el resultado queda en `compras`. */
  async function comprobarCompra(lecturaId: number): Promise<void> {
    if (!op.boleta || e.compras[lecturaId] !== undefined || pidiendoCompra.has(lecturaId)) return
    pidiendoCompra.add(lecturaId)
    try {
      const l = await op.boleta.lectura(lecturaId)
      if (vivo) e.compras[lecturaId] = { tipo: 'revisando', venceEn: l.venceEn }
    } catch (err) {
      if (!vivo) return
      if (err instanceof ErrorApi && err.estado === 409 && err.codigo === 'boleta_ya_cargada') {
        const id = err.detalle.compra_id
        if (typeof id === 'number' && Number.isSafeInteger(id) && id > 0) e.compras[lecturaId] = { tipo: 'cargada', compraId: id }
      } else if (err instanceof ErrorApi && (err.estado === 410 || err.estado === 404)) {
        e.compras[lecturaId] = { tipo: 'vencida' }
      }
    } finally {
      pidiendoCompra.delete(lecturaId)
    }
    emitir()
  }

  /** El envío de una foto, para poder cortarlo mientras sube. */
  let subida: AbortController | null = null

  async function enviar(): Promise<void> {
    const pedido = e.texto.trim()
    if (cargando || respondiendo || e.noDisponible || e.cupoCerrado || pedido === '') return
    const adj = e.adjunto
    if (adj?.error === 'foto') return // el texto ya está en el aviso
    if (adj && adj.proveedorId === null) {
      e.adjunto = { ...adj, error: 'proveedor' }
      avisoRojo(MENSAJE_ELEGI_PROVEEDOR)
      emitir()
      return
    }
    const mio = ++seqEnvio
    respondiendo = true
    cancelando = false
    e.pendiente = pedido
    e.aviso = null
    e.bordeRojo = false
    if (adj) e.adjunto = { ...adj, error: null }
    emitir()
    subida = adj ? new AbortController() : null
    let r: RespuestaMensaje
    try {
      r = adj && adj.proveedorId !== null ? await op.cliente.enviar(e.elegida, pedido, subida?.signal, { foto: adj.foto, proveedorId: adj.proveedorId, nombre: adj.nombre }) : await op.cliente.enviar(e.elegida, pedido)
    } catch (err) {
      if (!vivo || mio !== seqEnvio) return
      e.pendiente = null
      const res = avisoDeError(err)
      ponerError(err)
      if (adj && err instanceof ErrorApi) {
        // vuelve la pregunta (el campo no se tocó) y la foto, con lo que falló marcado
        if (err.codigo === 'boleta_invalida' || err.codigo === 'boleta_muy_grande') e.adjunto = { ...adj, error: 'foto' }
        else if (err.codigo === 'padre_inactivo' || (err.codigo === 'datos_invalidos' && err.estado === 400)) {
          e.adjunto = { ...adj, error: 'proveedor' }
          e.bordeRojo = false
        }
      }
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
    e.mensajes.push({ clave: clave(), rol: 'DUENO', texto: r.pedido.texto, estado: null, pasos: [], adjunto: r.adjunto && adj ? { ...r.adjunto, nombre: adj.nombre } : r.adjunto, borradores: [] })
    if (r.respuesta.estado === 'RESPONDIDO') {
      e.aviso = null // un «No se pudo cancelar» de antes ya no corresponde
      e.mensajes.push({ clave: clave(), rol: 'ASISTENTE', texto: r.respuesta.texto, estado: 'RESPONDIDO', pasos: r.pasos, adjunto: null, borradores: r.borradores, ...(r.productoIds ? { productoIds: r.productoIds } : {}) })
      e.texto = ''
      e.adjunto = null
    } else {
      if (r.pasos.length > 0 || r.borradores.length > 0) {
        e.mensajes.push({ clave: clave(), rol: 'PASOS', texto: '', estado: r.respuesta.estado, pasos: r.pasos, adjunto: null, borradores: r.borradores })
      }
      e.aviso = avisoDeEstado(r.respuesta.estado, r.respuesta.texto)
      if (r.borradores.length > 0) {
        // lo hecho queda a la vista para abrir: no vuelve ni la pregunta ni la foto (decisión 7)
        e.texto = ''
        e.adjunto = null
      } else {
        e.texto = r.pedido.texto // la pregunta vuelve al campo, sin reenviarse (y la foto sigue en la tira)
      }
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
    if (!respondiendo || cancelando) return
    cancelando = true
    emitir()
    try {
      await op.cliente.cancelar()
      // Sigue «Cancelando…» hasta que el POST pendiente vuelve con CANCELADO.
    } catch (err) {
      cancelando = false
      if (err instanceof ErrorApi && err.codigo === 'sin_consulta_en_curso' && subida && e.pendiente !== null) {
        // O la foto todavía sube, o ya terminó y la respuesta viene en camino: lo dice el cupo. Solo lo primero se corta;
        // la pregunta y la foto quedan para mandarlas de nuevo.
        const mio = seqEnvio
        const est = await op.cliente.estado().catch(() => null)
        if (vivo && mio === seqEnvio && e.pendiente !== null && est && !est.ocupado && e.cupo && est.usadosHoy <= e.cupo.usados) {
          seqEnvio++
          subida?.abort()
          subida = null
          e.pendiente = null
          respondiendo = false
        }
      } else if (err instanceof ErrorApi && err.codigo === 'sin_consulta_en_curso') {
        try {
          const est = await op.cliente.estado()
          if (vivo && !est.ocupado && sondeando === false && e.pendiente === null) respondiendo = false
        } catch {
          // sigue el sondeo
        }
      } else if (vivo) {
        avisoRojo(MENSAJE_NO_SE_PUDO_CANCELAR)
      }
    }
    if (vivo) emitir()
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

  let previa: number | null = null
  async function elegir(id: number, interna = false): Promise<void> {
    if (!interna && (cargando || respondiendo)) return
    const mio = ++seqConversacion
    if (!e.cargandoConversacion) previa = e.elegida // la que se está viendo, aunque se toquen dos seguidas
    e.elegida = id
    e.cargandoConversacion = true
    e.aviso = null
    e.bordeRojo = false
    emitir()
    try {
      const c = await op.cliente.conversacion(id)
      if (!vivo || mio !== seqConversacion) return
      e.mensajes = mensajesDe(c.mensajes)
    } catch (err) {
      if (!vivo || mio !== seqConversacion) return
      ponerError(err)
      if (err instanceof ErrorApi && err.codigo === 'conversacion_no_existe') {
        e.historial = e.historial.filter((c) => c.id !== id)
        e.elegida = null
        e.mensajes = []
      } else if (!interna) {
        e.elegida = previa // se sigue viendo la anterior: la próxima pregunta va ahí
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

  return { iniciar, escribir, usarEjemplo, adjuntar, quitarAdjunto, elegirProveedor, comprobarCompra, enviar, cancelar, nuevaConsulta, elegir: (id: number) => elegir(id), cargarMas, releerHistorial, destruir }
}
export type ControladorAsistente = ReturnType<typeof crearAsistente>
