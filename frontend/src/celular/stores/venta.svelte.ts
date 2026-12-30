// Vender desde el celular (RF-23): el ticket de este celular y su cobro con un solo medio. El total y el vuelto son los
// del servidor. Cuando no se sabe cómo terminó un cobro, manda ventaPendiente: se consulta y no se vuelve a cobrar.
import { ErrorApi, type Api } from '../../lib/api'
import { crearClienteBusqueda, type ProductoConsultado } from '../../lib/busqueda'
import { crearClienteClientesApi } from '../../lib/clientesApi'
import { crearClienteCobroQR, type CobroQR, type LecturaQR } from '../../lib/cobroQR'
import { parecidasDe, type TransferenciaParecida } from '../../lib/transferenciaRepetida'
import { crearClienteTicket, type ItemTicket, type OrigenCodigo, type VentaTicket } from '../../lib/ticket'
import type { ApiCelular } from '../lib/apiCelular'
import { textoFallo } from '../lib/avisos'
import { leerCuentasCelular, type Cuenta } from '../lib/cuentasCelular'
import { textoPinDueno } from '../lib/textoPin'
import { COBRADA, type Medio, type Resultado, type VentaPendiente } from '../lib/ventaPendiente'

export const CADA_ESPERA_MS = 2000
export const CADA_CORTE_MS = 3000
export const CADA_TURNO_MS = 5000
/** Sin poder comprobarlo por este tiempo, se dice que no se sabe. */
export const NO_SE_SABE_MS = 30_000
const ESPERA_IMPRIMIR_MS = 15_000

export const CANCELADA_PC = 'La caja canceló esta venta'
export const COBRADA_TARDE = 'Esa venta quedó cobrada.'
/** Lo fiscal que desde el celular no se puede completar (falta el documento, o el rubro no está habilitado). */
const SIGUE_EN_LA_PC = new Set(['falta_receptor', 'rubro_no_habilitado', 'rubro_no_habilitado_c'])
export const NO_SE_PUDO_CANCELAR = 'No se pudo cancelar. Probá de nuevo.'
export const QR_OCUPADO = 'La caja está cobrando otro QR'
const NO_ENCONTRADA = 'No encontramos esa venta.'
const EN_ESPERA = ['Creado', 'EsperandoPago', 'Timeout']

export type { Cuenta }

export interface Intento {
  medio: Medio
  totalCentavos: number
  /** Milisegundos; solo si el cobro salió de esta pantalla. */
  hora: number | null
  cuentaId?: number
  clienteId?: number
}

export interface Hecha {
  ventaId: number
  totalCentavos: number
  vueltoCentavos: number
  medio: Medio
  cuenta: string | null
  cliente: string | null
  /** Saldo del cliente después de la venta, leído del servidor. */
  debeCentavos: number | null
}

export type Cobro = { ok: true } | { ok: false; codigo: string; mensaje: string; esperaSeg?: number; parecidas?: TransferenciaParecida[] }

export type ProductoParaPesar = Pick<ProductoConsultado, 'productoId' | 'nombre' | 'tipo' | 'precioKgCentavos'>

export type Lectura =
  | { tipo: 'sumado'; item: ItemTicket | null }
  | { tipo: 'pesable' | 'libre'; producto: ProductoParaPesar; codigo: string }
  | { tipo: 'no_esta'; codigo: string }
  | { tipo: 'error'; mensaje: string }

export type Fase = 'libre' | 'corte' | 'no_quedo' | 'espera' | 'hecha'

export function crearVenta(op: { api: Api & Pick<ApiCelular, 'pedir'>; pendiente: VentaPendiente }) {
  const { api, pendiente } = op
  const tickets = crearClienteTicket(api)
  const cobros = crearClienteCobroQR(api)
  const clientes = crearClienteClientesApi(api)
  const busqueda = crearClienteBusqueda(api)

  let fase = $state<Fase>('libre')
  let ticket = $state.raw<VentaTicket | null>(null)
  let cargado = $state(false)
  let turnoAbierto = $state(true)
  let fiado = $state(true)
  let cuentas = $state.raw<Cuenta[]>([])
  let ocupado = $state(false)
  let error = $state<string | null>(null)
  let aviso = $state<string | null>(null)
  /** El aviso ya se mostró en el ticket: recién entonces lo borra lo siguiente que se toque. */
  let avisoVisto = false
  let medio = $state<Medio>('EFECTIVO')
  let intento = $state.raw<Intento | null>(null)
  let cobro = $state.raw<CobroQR | null>(null)
  let elegida = $state<number | null>(null)
  /** La confirmación que espera el PIN del Dueño. El PIN no se guarda acá. */
  let confirmaConPin = $state.raw<{ pago: number; vistas: string[] } | null>(null)
  let manual = $state.raw<{ cuentaId: number; ventaId: number } | null>(null)
  /** «¿Es la misma transferencia?» (RN-03): la acción que cobra espera la respuesta. */
  let repetida = $state.raw<{ parecidas: TransferenciaParecida[]; totalCentavos: number } | null>(null)
  let contestar: ((esOtra: boolean) => void) | null = null
  let tarde = $state(false)
  let hecha = $state.raw<Hecha | null>(null)
  let impresion = $state<'no' | 'imprimiendo' | 'impreso' | 'fallo'>('no')

  let vivo = false
  /** Cambia con cada acción: una lectura vieja no pisa lo nuevo. */
  let generacion = 0
  let reloj: ReturnType<typeof setTimeout> | undefined
  let relojTarde: ReturnType<typeof setTimeout> | undefined

  function programar(): void {
    clearTimeout(reloj)
    if (!vivo) return
    const cada = fase === 'espera' ? CADA_ESPERA_MS : fase === 'corte' ? CADA_CORTE_MS : turnoAbierto ? null : CADA_TURNO_MS
    if (cada !== null) reloj = setTimeout(() => void latir(), cada)
  }

  async function latir(): Promise<void> {
    if (!ocupado) {
      if (fase === 'espera') await mirarCobro()
      else if (fase === 'corte') await comprobar()
      else await leerCaja()
    }
    programar()
  }

  function pasar(a: Fase): void {
    if (a === 'corte' && fase !== 'corte') {
      tarde = false
      clearTimeout(relojTarde)
      relojTarde = setTimeout(() => (tarde = true), NO_SE_SABE_MS)
    }
    if (a !== 'corte') clearTimeout(relojTarde)
    fase = a
    programar()
  }

  async function leerCaja(): Promise<void> {
    try {
      const r = await api.pedir<{ turno_abierto: boolean; fiado_habilitado?: boolean }>('GET', '/api/celular/caja')
      turnoAbierto = r.turno_abierto !== false
      fiado = r.fiado_habilitado !== false
    } catch {
      // Sin respuesta queda lo último que se supo; el servidor rechaza igual.
    }
  }

  async function leerCuentas(): Promise<void> {
    try {
      cuentas = await leerCuentasCelular(api)
    } catch {
      // Sin cuentas quedan efectivo y fiado.
    }
  }

  async function refrescar(): Promise<void> {
    if (pendiente.pendiente() !== null) return
    const antes = ticket
    let t: VentaTicket | null
    try {
      t = await tickets.obtener()
      error = null
    } catch (e) {
      // Sin turno alcanza con «La caja está cerrada».
      if (e instanceof ErrorApi && e.codigo === 'sin_turno') {
        turnoAbierto = false
        error = null
      } else error = textoFallo(e)
      return
    }
    await cambiarDeTicket(antes, t)
    if (t?.estado === 'EsperandoPago') await retomar(t)
  }

  /** El ticket del servidor. Si el que se veía ya no está, se dice qué pasó con él. */
  async function cambiarDeTicket(antes: VentaTicket | null, t: VentaTicket | null): Promise<void> {
    ticket = t
    // La hoja «Cargar a mano» es de un ticket: sin él o con otro, se cierra.
    if (manual !== null && t?.id !== manual.ventaId) manual = null
    if (antes !== null && antes.items.length > 0 && t?.id !== antes.id) await avisarQuePaso(antes.id)
  }

  function avisarDe(texto: string): void {
    aviso = texto
    avisoVisto = false
  }

  async function avisarQuePaso(id: number): Promise<void> {
    try {
      const r = await api.pedir<{ estado: string }>('GET', `/api/celular/ventas/${id}`)
      if (r.estado === 'Cancelada') avisarDe(CANCELADA_PC)
      // El cobro que parecía no haber quedado entró tarde.
      else if (COBRADA.has(r.estado)) avisarDe(COBRADA_TARDE)
    } catch {
      // el aviso es un extra
    }
  }

  /** Hay un cobro esperando que este celular no tenía anotado. */
  async function retomar(t: VentaTicket): Promise<void> {
    try {
      const l = await cobros.ver()
      if (l.cobro?.ventaId === t.id) {
        const m: Medio = l.cobro.medio === 'TRANSFERENCIA' ? 'TRANSFERENCIA' : 'QR'
        pendiente.recordar({ ventaId: t.id, totalCentavos: t.totalFinalCentavos, medio: m })
        intento = { medio: m, totalCentavos: t.totalFinalCentavos, hora: null, cuentaId: l.cobro.cuentaCobroId }
        cobro = l.cobro
        pasar('espera')
        return
      }
    } catch {
      // se avisa abajo
    }
    error = 'Esta venta tiene un cobro en curso. Miralo en la PC.'
  }

  function preguntar(parecidas: TransferenciaParecida[], totalCentavos: number): Promise<boolean> {
    repetida = { parecidas, totalCentavos }
    return new Promise((r) => (contestar = r))
  }

  function responder(esOtra: boolean): void {
    const r = contestar
    repetida = null
    contestar = null
    r?.(esOtra)
  }

  function limpiarCobro(): void {
    cobro = null
    elegida = null
    manual = null
  }

  async function terminada(h: Omit<Hecha, 'cuenta' | 'cliente' | 'debeCentavos'>): Promise<void> {
    const i = intento
    hecha = { ...h, cuenta: cuentas.find((c) => c.id === i?.cuentaId)?.nombre ?? null, cliente: null, debeCentavos: null }
    impresion = 'no'
    ticket = null
    error = null
    medio = 'EFECTIVO'
    limpiarCobro()
    pasar('hecha')
    if (h.medio !== 'FIADO' || i?.clienteId === undefined) return
    try {
      const c = await clientes.obtener(i.clienteId)
      if (hecha?.ventaId === h.ventaId) hecha = { ...hecha, cliente: c.nombre, debeCentavos: c.saldoCentavos }
    } catch {
      // la venta está hecha igual
    }
  }

  async function aplicar(r: Resultado): Promise<void> {
    switch (r.paso) {
      case 'hecha':
        await terminada({ ventaId: r.ventaId, totalCentavos: r.totalCentavos, vueltoCentavos: r.vueltoCentavos, medio: r.medio })
        return
      case 'esperando':
        intento ??= { medio: r.medio, totalCentavos: pendiente.pendiente()?.totalCentavos ?? 0, hora: null }
        pasar('espera')
        await mirarCobro(true)
        return
      case 'cobrar_de_nuevo':
        intento ??= { medio, totalCentavos: r.totalCentavos, hora: null }
        limpiarCobro()
        pasar('no_quedo')
        await refrescar()
        return
      case 'cancelada':
        ticket = null
        limpiarCobro()
        avisarDe(CANCELADA_PC)
        pasar('libre')
        return
      case 'no_encontrada':
        ticket = null
        limpiarCobro()
        pasar('libre')
        await refrescar()
        error = NO_ENCONTRADA
        return
      case 'no_se_sabe': {
        const p = pendiente.pendiente()
        if (p) intento ??= { medio: p.medio, totalCentavos: p.totalCentavos, hora: null }
        manual = null
        pasar('corte')
        return
      }
    }
  }

  async function comprobar(): Promise<void> {
    if (ocupado) return
    ocupado = true
    try {
      const r = await pendiente.comprobar()
      if (r === null) pasar('libre')
      else await aplicar(r)
    } finally {
      ocupado = false
    }
  }

  function motivoDelFin(l: LecturaQR): string {
    if (l.ultimoFallido?.estado === 'Vencido') return intento?.medio === 'QR' ? 'El QR venció.' : 'No apareció.'
    return 'El pago no pasó.'
  }

  /** Cómo va el cobro en espera. «dentro»: lo llama una acción que ya tiene la pantalla tomada. */
  async function mirarCobro(dentro = false): Promise<void> {
    const mia = generacion
    let l: LecturaQR
    try {
      l = await cobros.ver()
    } catch {
      return
    }
    if (mia !== generacion || fase !== 'espera' || (!dentro && ocupado)) return
    const p = pendiente.pendiente()
    if (p === null) return
    if (l.cobro && l.cobro.ventaId === p.ventaId && EN_ESPERA.includes(l.cobro.estado)) {
      cobro = l.cobro
      return
    }
    if (dentro) return
    ocupado = true
    try {
      const r = await pendiente.comprobar()
      if (r === null) return
      if (r.paso === 'esperando') {
        cobro = l.cobro ?? cobro
      } else if (r.paso === 'cobrar_de_nuevo') {
        // Venció o se rechazó: se vuelve a «Cobrar» con el motivo.
        limpiarCobro()
        pasar('libre')
        await refrescar()
        error = motivoDelFin(l)
      } else {
        await aplicar(r)
      }
    } finally {
      ocupado = false
    }
  }

  async function mandar(datos: Intento, pedido: { ruta: string; cuerpo: object }): Promise<Cobro> {
    const t = ticket!
    intento = datos
    error = null
    aviso = null
    try {
      const r = await pendiente.cobrar({ ventaId: t.id, totalCentavos: datos.totalCentavos, medio: datos.medio }, pedido)
      if (r.paso !== 'respondio') {
        await aplicar(r)
        return { ok: true }
      }
      const res = r.respuesta as { venta?: { id: number; total_final_centavos: number }; vuelto_centavos?: number }
      if (res.venta) {
        await terminada({
          ventaId: res.venta.id,
          totalCentavos: res.venta.total_final_centavos,
          vueltoCentavos: res.vuelto_centavos ?? 0,
          medio: datos.medio,
        })
      } else {
        cobro = null
        elegida = null
        pasar('espera')
        await mirarCobro(true)
      }
      return { ok: true }
    } catch (e) {
      const parecidas = parecidasDe(e)
      if (parecidas !== null) return { ok: false, codigo: 'transferencia_repetida', mensaje: textoFallo(e), parecidas }
      const codigo = e instanceof ErrorApi ? e.codigo : 'error'
      let mensaje = codigo === 'cobro_en_curso' && datos.medio === 'QR' ? QR_OCUPADO : textoFallo(e)
      if (e instanceof ErrorApi && codigo === 'pin_incorrecto') mensaje = textoPinDueno(e)
      if (SIGUE_EN_LA_PC.has(codigo)) mensaje += ' Cancelá la venta y cobrala en la PC.'
      if (!codigo.startsWith('pin_')) {
        await refrescar()
        // Si la canceló la PC, alcanza con ese aviso.
        error = aviso === CANCELADA_PC ? null : mensaje
      }
      return { ok: false, codigo, mensaje, ...(e instanceof ErrorApi && e.reintentarEnSeg !== undefined ? { esperaSeg: e.reintentarEnSeg } : {}) }
    }
  }

  function sePuedeCobrar(): boolean {
    return !ocupado && pendiente.pendiente() === null && ticket !== null && ticket.estado === 'EnCurso' && ticket.items.length > 0
  }

  /** Con un solo medio y por todo el total. */
  async function cobrar(p: { recibidoCentavos?: number; cuentaId?: number; pin?: string } = {}): Promise<Cobro | null> {
    if (!sePuedeCobrar()) return null
    const total = ticket!.totalFinalCentavos
    const cuenta = cuentas.find((c) => c.id === p.cuentaId)
    const datos: Intento = { medio, totalCentavos: total, hora: Date.now() }
    if (medio === 'TRANSFERENCIA' || medio === 'QR') {
      if (!cuenta) return null
      datos.cuentaId = cuenta.id
      if (medio === 'QR' ? cuenta.buscaQr : cuenta.buscaTransferencia) {
        ocupado = true
        generacion++
        try {
          return await mandar(datos, {
            ruta: medio === 'QR' ? '/api/caja/ticket/cobro-qr' : '/api/caja/ticket/cobro-transferencia',
            cuerpo: { cuenta_cobro_id: cuenta.id, monto_centavos: total },
          })
        } finally {
          ocupado = false
        }
      }
      // Sin búsqueda, la transferencia se carga a mano. El QR no.
      if (medio === 'QR') return null
      manual = { cuentaId: cuenta.id, ventaId: ticket!.id }
      return { ok: true }
    }
    const pago: Record<string, unknown> = { medio, monto_centavos: total }
    if (medio === 'EFECTIVO') {
      const recibido = p.recibidoCentavos ?? total
      if (!Number.isSafeInteger(recibido) || recibido < total) return null
      pago.efectivo_recibido_centavos = recibido
    } else {
      if (ticket!.clienteId == null) return null
      datos.clienteId = ticket!.clienteId
    }
    ocupado = true
    generacion++
    try {
      return await mandar(datos, { ruta: '/api/caja/ticket/cobrar', cuerpo: { pagos: [pago], ...(p.pin === undefined ? {} : { pin: p.pin }) } })
    } finally {
      ocupado = false
    }
  }

  /**
   * «Ya pagó: cargar a mano», solo transferencia: primero se corta la búsqueda y se confirma que la venta volvió a
   * estar sin cobrar; recién ahí se cobra a mano (como la caja).
   */
  async function cargarAMano(pin?: string): Promise<Cobro | null> {
    if (manual === null || ocupado) return null
    // Apareció una mientras se escribía el PIN: primero se confirma esa, o el mismo pago contaría dos veces.
    if (cobro !== null && cobro.candidatas.length > 0) {
      manual = null
      return null
    }
    const cuentaId = manual.cuentaId
    ocupado = true
    generacion++
    try {
      if (pendiente.pendiente() !== null) {
        try {
          await cobros.cancelar()
        } catch {
          // Lo que vale es el estado de la venta.
        }
        const r = await pendiente.comprobar()
        if (r?.paso === 'esperando') return { ok: false, codigo: 'sigue_esperando', mensaje: NO_SE_PUDO_CANCELAR }
        if (r?.paso !== 'cobrar_de_nuevo') {
          manual = null
          if (r) await aplicar(r)
          return null
        }
        cobro = null
        elegida = null
        pasar('libre')
        const visto = { id: r.ventaId, total: r.totalCentavos }
        await refrescar()
        if (ticket?.id !== visto.id || ticket.totalFinalCentavos !== visto.total) {
          manual = null
          if (aviso !== COBRADA_TARDE) error = 'El ticket cambió. Revisalo.'
          return null
        }
      }
      if (ticket === null || ticket.estado !== 'EnCurso') return null
      const { id, totalFinalCentavos: total } = ticket
      let vistas: string[] = []
      for (;;) {
        const r = await mandar(
          { medio: 'TRANSFERENCIA', totalCentavos: total, hora: Date.now(), cuentaId },
          {
            ruta: '/api/caja/ticket/cobrar',
            cuerpo: {
              pagos: [{ medio: 'TRANSFERENCIA', monto_centavos: total, cuenta_cobro_id: cuentaId }],
              ...(vistas.length === 0 ? {} : { transferencias_vistas: vistas }),
              ...(pin === undefined ? {} : { pin }),
            },
          },
        )
        if (r.ok || r.parecidas === undefined) return r
        // Si es la misma no se cobra nada: se vuelve a «Cobrar».
        if (!(await preguntar(r.parecidas, total))) {
          manual = null
          return null
        }
        // Al volver a la app se relee el ticket: si mientras preguntaba cambió, no se cobra ese otro.
        if (ticket?.id !== id || ticket.totalFinalCentavos !== total) {
          manual = null
          if (aviso !== COBRADA_TARDE) error = 'El ticket cambió. Revisalo.'
          return null
        }
        vistas = r.parecidas.map((p) => p.clave)
      }
    } finally {
      ocupado = false
    }
  }

  async function cancelarCobro(): Promise<void> {
    if (ocupado) return
    ocupado = true
    generacion++
    error = null
    let fallo: unknown
    try {
      try {
        await cobros.cancelar()
      } catch (e) {
        fallo = e
      }
      const r = await pendiente.comprobar()
      if (r === null) return
      if (r.paso === 'esperando') {
        error = fallo instanceof ErrorApi && fallo.codigo === 'pago_no_coincide' ? fallo.message : NO_SE_PUDO_CANCELAR
      } else if (r.paso === 'cobrar_de_nuevo') {
        limpiarCobro()
        pasar('libre')
        await refrescar()
      } else {
        await aplicar(r)
      }
    } finally {
      ocupado = false
    }
  }

  /** La transferencia elegida; con una sola ya viene puesta, con varias hay que tocar. */
  function transferenciaElegida(): number | null {
    const c = cobro?.candidatas ?? []
    if (elegida !== null && c.some((x) => x.id === elegida)) return elegida
    return c.length === 1 ? c[0].id : null
  }

  /** Con `pin`, repite la confirmación que lo pidió (RN-23: la transferencia puede ser de otro pago). */
  async function confirmar(pin?: string): Promise<Cobro | null> {
    const pago = pin === undefined ? transferenciaElegida() : (confirmaConPin?.pago ?? null)
    if (ocupado || pago === null) return null
    ocupado = true
    generacion++
    error = null
    try {
      let vistas = pin === undefined ? [] : (confirmaConPin?.vistas ?? [])
      for (;;) {
        let fallo: unknown
        try {
          await cobros.confirmarTransferencia(pago, vistas, pin)
        } catch (e) {
          fallo = e
        }
        const r = await pendiente.comprobar()
        if (r === null) return null
        if (r.paso !== 'esperando') {
          confirmaConPin = null
          await aplicar(r)
          return null
        }
        const parecidas = parecidasDe(fallo)
        if (parecidas === null) {
          if (fallo instanceof ErrorApi && fallo.codigo.startsWith('pin_')) {
            confirmaConPin = { pago, vistas }
            const { codigo, reintentarEnSeg: esperaSeg } = fallo
            return { ok: false, codigo, mensaje: codigo === 'pin_incorrecto' ? textoPinDueno(fallo) : textoFallo(fallo), ...(esperaSeg === undefined ? {} : { esperaSeg }) }
          }
          if (fallo !== undefined) error = textoFallo(fallo)
          break
        }
        if (!(await preguntar(parecidas, cobro?.montoCentavos ?? 0))) break
        vistas = parecidas.map((p) => p.clave)
      }
      confirmaConPin = null
      await mirarCobro(true)
      return null
    } finally {
      ocupado = false
    }
  }

  async function revisar(): Promise<void> {
    if (ocupado) return
    ocupado = true
    error = null
    try {
      await cobros.verificar()
    } catch (e) {
      error = textoFallo(e)
    } finally {
      ocupado = false
    }
    await mirarCobro()
  }

  /** Lo que toca el ticket. Nunca se repite solo: ante la duda se relee. */
  async function enTicket(hacer: () => Promise<VentaTicket>): Promise<boolean> {
    if (ocupado || pendiente.pendiente() !== null) return false
    ocupado = true
    generacion++
    error = null
    try {
      const antes = ticket
      const t = await hacer()
      if (avisoVisto) aviso = null
      await cambiarDeTicket(antes, t)
      return true
    } catch (e) {
      const mensaje = textoFallo(e)
      if (e instanceof ErrorApi && e.codigo === 'sin_turno') turnoAbierto = false
      await refrescar()
      error = mensaje
      programar()
      return false
    } finally {
      ocupado = false
    }
  }

  return {
    get fase() {
      return fase
    },
    get ticket() {
      return ticket
    },
    get cargado() {
      return cargado
    },
    get turnoAbierto() {
      return turnoAbierto
    },
    get fiado() {
      return fiado
    },
    get cuentas() {
      return cuentas
    },
    get ocupado() {
      return ocupado
    },
    get error() {
      return error
    },
    get aviso() {
      return aviso
    },
    get medio() {
      return medio
    },
    set medio(m: Medio) {
      medio = m
      error = null
    },
    get intento() {
      return intento
    },
    get cobro() {
      return cobro
    },
    get elegida() {
      return transferenciaElegida()
    },
    set elegida(id: number | null) {
      elegida = id
    },
    get confirmaConPin() {
      return confirmaConPin
    },
    cerrarPinConfirmar(): void {
      confirmaConPin = null
    },
    get manual() {
      return manual
    },
    get repetida() {
      return repetida
    },
    responderRepetida: responder,
    get tarde() {
      return tarde
    },
    get hecha() {
      return hecha
    },
    get impresion() {
      return impresion
    },
    /** Mientras sea true no se ofrece «Cobrar». */
    get sinSaber() {
      return fase === 'corte'
    },
    pendiente: () => {
      // Lo anotado cambia siempre dentro de una acción: leer esto hace que la pantalla se entere.
      void fase
      void ocupado
      return pendiente.pendiente()
    },
    avisoVisto(): void {
      avisoVisto = true
    },

    /** Al entrar a Vender (y al volver a la app). */
    async entrar(): Promise<void> {
      vivo = true
      const extras = Promise.all([leerCaja(), leerCuentas()])
      const p = pendiente.pendiente()
      if (p !== null && !ocupado) {
        intento ??= { medio: p.medio, totalCentavos: p.totalCentavos, hora: null }
        if (fase !== 'espera') pasar('corte')
        await comprobar()
      } else if (p === null) {
        if (fase !== 'hecha') await refrescar()
      }
      await extras
      cargado = true
      programar()
    },
    /** Cambió la persona: se olvida la pantalla, no lo que falta saber. */
    reiniciar(): void {
      responder(false)
      confirmaConPin = null
      vivo = false
      generacion++
      clearTimeout(reloj)
      clearTimeout(relojTarde)
      fase = 'libre'
      ticket = null
      cargado = false
      error = null
      aviso = null
      intento = null
      hecha = null
      medio = 'EFECTIVO'
      limpiarCobro()
    },

    comprobar,
    cobrar,
    cargarAMano,
    cancelarCobro,
    confirmar,
    revisar,
    abrirAMano(cuentaId: number): void {
      const ventaId = ticket?.id ?? pendiente.pendiente()?.ventaId
      if (ventaId !== undefined) manual = { cuentaId, ventaId }
    },
    cerrarAMano(): void {
      manual = null
    },

    /** «Cobrar de nuevo» y «Ver el ticket» de «La venta no quedó hecha». */
    seguir(): void {
      pasar('libre')
    },
    async otraVenta(): Promise<void> {
      hecha = null
      intento = null
      error = null
      pasar('libre')
      await refrescar()
    },
    async imprimir(): Promise<void> {
      if (hecha === null || impresion === 'imprimiendo' || impresion === 'impreso') return
      impresion = 'imprimiendo'
      try {
        await api.pedir('POST', `/api/celular/ventas/${hecha.ventaId}/imprimir`, undefined, { esperaMs: ESPERA_IMPRIMIR_MS })
        impresion = 'impreso'
      } catch {
        impresion = 'fallo'
      }
    },

    async leer(codigos: string[], origen: OrigenCodigo): Promise<Lectura> {
      for (const codigo of codigos) {
        let producto: ProductoConsultado
        try {
          producto = await busqueda.consultarPrecio(codigo, origen)
        } catch (e) {
          if (e instanceof ErrorApi && e.codigo === 'codigo_inexistente') continue
          return { tipo: 'error', mensaje: textoFallo(e) }
        }
        if (producto.tipo === 'PESABLE') return { tipo: 'pesable', producto, codigo }
        if (producto.tipo === 'PRECIO_LIBRE') return { tipo: 'libre', producto, codigo }
        if (!(await enTicket(() => tickets.escanear({ codigo, origen })))) return { tipo: 'error', mensaje: error ?? 'No se pudo sumar.' }
        return { tipo: 'sumado', item: ticket?.items.find((i) => i.id === ticket?.ultimoItemId) ?? null }
      }
      return { tipo: 'no_esta', codigo: codigos[0] }
    },
    buscar: (texto: string) => busqueda.buscar(/^\d+$/.test(texto.trim()) ? 'articulo' : 'nombre', texto),
    agregar: (productoId: number) => enTicket(() => tickets.agregarProducto({ productoId })),
    pesar: (productoId: number, gramos: number) => enTicket(() => tickets.agregarPesable({ productoId, gramosMilesimas: gramos })),
    libre: (codigo: string, importeCentavos: number) => enTicket(() => tickets.escanear({ codigo, origen: 'teclado', importeCentavos })),
    sumar: (itemId: number) => enTicket(() => tickets.sumarItem(itemId)),
    restar: (itemId: number) => enTicket(() => tickets.suprimirItem(itemId)),
    quitar: (itemId: number) => enTicket(() => tickets.quitarItem(itemId)),
    async cliente(clienteId: number | null): Promise<boolean> {
      return enTicket(async () => (await tickets.asignarCliente(clienteId))!)
    },
    listarClientes: (q: string) => clientes.listar({ q }),
    async cancelarVenta(motivo: string): Promise<boolean> {
      if (ocupado || pendiente.pendiente() !== null) return false
      ocupado = true
      generacion++
      error = null
      try {
        await tickets.cancelar(motivo)
        ticket = null
        manual = null
        medio = 'EFECTIVO'
        return true
      } catch (e) {
        const mensaje = textoFallo(e)
        await refrescar()
        error = mensaje
        return false
      } finally {
        ocupado = false
      }
    },
  }
}

export type VentaCelular = ReturnType<typeof crearVenta>
