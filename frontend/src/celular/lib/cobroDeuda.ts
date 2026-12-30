// RF-21 y RF-23, riesgo R3: el cobro de una deuda en efectivo (o la transferencia a mano) del que puede no saberse el
// resultado. La clave se guarda antes de mandarlo; tras un corte se consulta por la clave y no se reenvía sin saber.
// El PIN no se guarda. La clave es una por cliente, sea cual sea el medio (también QR y transferencia buscada), y
// cambia solo con un cobro terminado, rechazado con seguridad o cancelado.
import { ErrorApi } from '../../lib/api'
import { parecidasDe, type TransferenciaParecida } from '../../lib/transferenciaRepetida'
import type { ApiCelular } from './apiCelular'
import { textoPinDueno } from './textoPin'
import { SIN_GUARDAR } from './ventaPendiente'

export const CLAVE_DEUDA = 'pos.celular.cobro_deuda'
export const ESPERA_DEUDA_MS = 15_000
export const SIN_COMPROBAR = 'No se pudo comprobar el cobro anterior. Probá de nuevo.'

export type MedioAnotado = 'EFECTIVO' | 'TRANSFERENCIA'
export type MedioCobro = MedioAnotado | 'QR'

export interface ClaveGuardada {
  clave: string
  /** El del último intento. */
  medio: MedioCobro
}

export interface PedidoDeuda {
  clienteId: number
  montoCentavos: number
  efectivoRecibidoCentavos?: number
  /** Sin él, efectivo. */
  medio?: MedioAnotado
  cuentaCobroId?: number
  /** Los cobros iguales de los que se dijo «es otra» (RN-03). */
  transferenciasVistas?: readonly string[]
  pin?: string
}

export type ResultadoDeuda =
  | { paso: 'hecho'; pagoId: number; quedaDebiendoCentavos: number }
  | { paso: 'cobrar_de_nuevo' }
  | { paso: 'no_se_sabe' }
  /** El que parecía no haber quedado entró tarde: el nuevo no se hizo. */
  | { paso: 'anterior' }
  /** La clave ya la tiene un cobro y no hay pago a la vista. */
  | ({ paso: 'clave_usada' } & ClaveGuardada)
  | { paso: 'rechazado'; mensaje: string; pin?: { codigo: string; esperaSeg?: number }; parecidas?: TransferenciaParecida[] }

interface Guardado {
  clienteId: number
  montoCentavos: number
  medio: MedioCobro
  clave: string
  /** Se consultó y no estaba: se puede cobrar de nuevo, con la misma clave por si el primero llega tarde. */
  noLlego: boolean
}

type Almacen = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>

const entero = (v: unknown): v is number => typeof v === 'number' && Number.isSafeInteger(v)

/** No se sabe si el pedido entró. */
export const sinRespuesta = (e: unknown): boolean => !(e instanceof ErrorApi) || e.codigo === 'sin_conexion' || e.codigo === 'error_interno' || e.estado >= 500

export function crearCobroDeuda(op: { api: Pick<ApiCelular, 'pedir'>; almacen: Almacen; nuevaClave: () => string }) {
  // Uno por cliente; también en memoria, por si el almacenamiento está bloqueado.
  let lista = leer()
  let enCurso: Promise<ResultadoDeuda> | null = null
  let cobrado: { clienteId: number; montoCentavos: number; medio: MedioCobro } | null = null

  function leer(): Guardado[] {
    try {
      const v: unknown = JSON.parse(op.almacen.getItem(CLAVE_DEUDA) ?? '[]')
      if (!Array.isArray(v)) return []
      return (v as Guardado[]).filter((g) => entero(g?.clienteId) && entero(g.montoCentavos) && typeof g.clave === 'string')
    } catch {
      return []
    }
  }

  /** Lo que ya pasó: queda en memoria aunque no se pueda guardar. */
  function escribir(nueva: Guardado[]): void {
    lista = nueva
    try {
      if (nueva.length === 0) op.almacen.removeItem(CLAVE_DEUDA)
      else op.almacen.setItem(CLAVE_DEUDA, JSON.stringify(nueva))
    } catch {
      // ver arriba
    }
  }

  /** Antes de pedir un cobro: si no se puede guardar, falla y no queda nada en memoria. */
  function anotarAntes(g: Guardado): void {
    const nueva = [...sin(g.clienteId), g]
    op.almacen.setItem(CLAVE_DEUDA, JSON.stringify(nueva))
    lista = nueva
  }

  const sin = (clienteId: number) => lista.filter((g) => g.clienteId !== clienteId)
  const guardar = (g: Guardado) => escribir([...sin(g.clienteId), g])
  const dudoso = () => lista.find((g) => !g.noLlego)
  const delCliente = (clienteId: number) => lista.find((g) => g.clienteId === clienteId)

  function hecho(g: Guardado, pagoId: number, queda: number, monto: number): ResultadoDeuda {
    escribir(sin(g.clienteId))
    cobrado = { clienteId: g.clienteId, montoCentavos: monto, medio: g.medio }
    return { paso: 'hecho', pagoId, quedaDebiendoCentavos: queda }
  }

  async function consultar(g: Guardado): Promise<ResultadoDeuda> {
    let r: { pago_id?: unknown; cliente_id?: unknown; monto_centavos?: unknown; queda_debiendo_centavos?: unknown }
    try {
      r = await op.api.pedir('GET', `/api/celular/pagos-cuenta/${encodeURIComponent(g.clave)}`)
    } catch (e) {
      // Solo este 404 dice que no está; otro (ruta que falta) no dice nada.
      if (e instanceof ErrorApi && e.codigo === 'pago_no_encontrado') {
        guardar({ ...g, noLlego: true })
        return { paso: 'cobrar_de_nuevo' }
      }
      return { paso: 'no_se_sabe' }
    }
    if (r?.cliente_id !== g.clienteId || !entero(r.pago_id) || !entero(r.queda_debiendo_centavos) || !entero(r.monto_centavos)) {
      return { paso: 'no_se_sabe' }
    }
    return hecho(g, r.pago_id, r.queda_debiendo_centavos, r.monto_centavos)
  }

  /** Antes de repetir una clave: ¿ya entró el cobro que la usó? */
  async function mirarAnterior(clienteId: number): Promise<'no' | 'entro' | 'no_se_sabe'> {
    const g = delCliente(clienteId)
    if (!g) return 'no'
    const r = await consultar(g)
    return r.paso === 'hecho' ? 'entro' : r.paso === 'cobrar_de_nuevo' ? 'no' : 'no_se_sabe'
  }

  async function enviar(d: PedidoDeuda): Promise<ResultadoDeuda> {
    if (delCliente(d.clienteId)) {
      const antes = await mirarAnterior(d.clienteId)
      if (antes === 'entro') return { paso: 'anterior' }
      // Sin saberlo no se manda nada.
      if (antes === 'no_se_sabe') return { paso: 'rechazado', mensaje: SIN_COMPROBAR }
    }
    const previo = delCliente(d.clienteId)
    const g: Guardado = {
      clienteId: d.clienteId,
      montoCentavos: d.montoCentavos,
      medio: d.medio ?? 'EFECTIVO',
      clave: previo?.clave ?? op.nuevaClave(),
      noLlego: false,
    }
    // Antes de mandarlo.
    try {
      anotarAntes(g)
    } catch {
      return { paso: 'rechazado', mensaje: SIN_GUARDAR }
    }
    try {
      const r = await op.api.pedir<{ pago?: { id?: unknown }; cliente?: { saldo_centavos?: unknown }; saldo_actual_centavos?: unknown }>(
        'POST',
        `/api/clientes/${d.clienteId}/pagos`,
        {
          clave_solicitud: g.clave,
          monto_centavos: d.montoCentavos,
          ...(d.efectivoRecibidoCentavos === undefined ? {} : { efectivo_recibido_centavos: d.efectivoRecibidoCentavos }),
          ...(d.medio === undefined ? {} : { medio: d.medio }),
          ...(d.cuentaCobroId === undefined ? {} : { cuenta_cobro_id: d.cuentaCobroId }),
          ...(d.transferenciasVistas === undefined ? {} : { transferencias_vistas: d.transferenciasVistas }),
          ...(d.pin === undefined ? {} : { pin: d.pin }),
        },
        { esperaMs: ESPERA_DEUDA_MS },
      )
      const queda = r?.saldo_actual_centavos ?? r?.cliente?.saldo_centavos
      if (!entero(r?.pago?.id) || !entero(queda)) return despues(g, previo)
      return hecho(g, r.pago.id, queda, d.montoCentavos)
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'clave_repetida') {
        // La usó un intento anterior: lo que aparezca es de ese medio.
        const medio = previo?.medio ?? g.medio
        const r = await consultar({ ...g, medio })
        if (r.paso === 'hecho') return { paso: 'anterior' }
        return r.paso === 'cobrar_de_nuevo' ? { paso: 'clave_usada', clave: g.clave, medio } : r
      }
      if (!(e instanceof ErrorApi) || sinRespuesta(e)) return despues(g, previo)
      // Rechazado sin cobrar. Si la clave ya se había usado sin respuesta, se conserva.
      escribir(previo ? [...sin(d.clienteId), previo] : sin(d.clienteId))
      const parecidas = parecidasDe(e)
      return {
        paso: 'rechazado',
        mensaje: textoPinDueno(e),
        ...(e.codigo.startsWith('pin_') ? { pin: { codigo: e.codigo, esperaSeg: e.reintentarEnSeg } } : {}),
        ...(parecidas === null ? {} : { parecidas }),
      }
    }
  }

  /** Sin respuesta al POST. Con la clave repetida, un pago de otro importe es del intento anterior. */
  async function despues(g: Guardado, previo: Guardado | undefined): Promise<ResultadoDeuda> {
    const r = await consultar(g)
    return previo && r.paso === 'hecho' && cobrado!.montoCentavos !== g.montoCentavos ? { paso: 'anterior' } : r
  }

  function deAUno(hacer: () => Promise<ResultadoDeuda>): Promise<ResultadoDeuda> {
    enCurso ??= hacer().finally(() => (enCurso = null))
    return enCurso
  }

  return {
    cobrar(d: PedidoDeuda): Promise<ResultadoDeuda> {
      const g = dudoso()
      return deAUno(() => (g ? consultar(g) : enviar(d)))
    },
    comprobar(): Promise<ResultadoDeuda> {
      const g = dudoso() ?? lista[0]
      return deAUno(() => (g ? consultar(g) : Promise.resolve({ paso: 'cobrar_de_nuevo' })))
    },
    /** El que no se sabe cómo terminó. */
    mirarAnterior,
    pendiente(): { clienteId: number; montoCentavos: number; medio: MedioCobro } | null {
      const g = dudoso()
      return g ? { clienteId: g.clienteId, montoCentavos: g.montoCentavos, medio: g.medio } : null
    },
    /** La clave que tiene que repetir el próximo cobro a ese cliente. */
    guardada(clienteId: number): ClaveGuardada | null {
      const g = delCliente(clienteId)
      return g ? { clave: g.clave, medio: g.medio } : null
    },
    /**
     * Para QR y transferencia buscada, que se siguen aparte: la clave queda guardada sin contar como dudoso. Se llama
     * antes de pedir: falla si no se puede guardar.
     */
    conservar(clienteId: number, montoCentavos: number, medio: MedioCobro, clave: string): void {
      anotarAntes({ clienteId, montoCentavos, medio, clave, noLlego: true })
    },
    olvidar(clienteId: number): void {
      escribir(sin(clienteId))
    },
    /** De quién y cuánto fue el último «hecho», según el servidor. */
    ultimoCobrado: () => cobrado,
  }
}

export type CobroDeuda = ReturnType<typeof crearCobroDeuda>
