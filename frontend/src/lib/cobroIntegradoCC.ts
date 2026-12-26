// Cobrar una deuda con el QR de la caja (RF-08, RF-21, RN-03, propuesta 0131, ADR 0128): cliente HTTP y lo que se ve, sin DOM.
// El backend es la fuente de verdad. El medio es un dato: el Point usa las mismas rutas. La espera es la de una venta: los
// estados, títulos y botones salen de lib/cobroQR y lib/estadoVisualEspera.
import type { Api } from './api'
import { mapearCobro, type CobroCCJSON, type ResultadoCobroCC } from './clientesApi'
import { receptorAJSON, type ReceptorCobro } from './cobro'
import { botonesDe, type BotonQR, type CobroQR } from './cobroQR'
import { formatearPantalla } from './dinero'
import { estadoVisualEspera, type VisualEspera } from './estadoVisualEspera'

export type MedioIntegradoCC = 'QR' | 'POINT'
export type EstadoIntegradoCC = 'Creado' | 'EsperandoPago' | 'Aprobado' | 'Rechazado' | 'Vencido' | 'Cancelado' | 'Timeout'

export interface PagoAnotadoA {
  pagoId: number
  clienteNombre: string
}

export interface CobroIntegradoCC {
  id: number
  clienteId: number
  clienteNombre: string
  /** Lo que debe ahora (negativo: a favor). */
  saldoCentavos: number
  medio: MedioIntegradoCC
  estado: EstadoIntegradoCC
  cuentaCobroId: number
  montoCentavos: number
  imprimir: boolean
  venceEn: string
  mensaje: string
  /** Mercado Pago no contesta: se puede cargar a mano. */
  sinConexion: boolean
  limitado: boolean
  reintentoEn: string | null
  revisarPago: boolean
  pasadoManual: boolean
  /** PENDIENTE: el pago entró cuando ya nadie lo esperaba y falta decidir. */
  tardio: '' | 'PENDIENTE' | 'ANOTADO' | 'DEVUELTO'
  /** Lo que entró de verdad en un pago tardío; si no, el monto del cobro. */
  montoPagadoCentavos: number
  /** Con un pago tardío: los cobros iguales anotados a mano a otros clientes; puede ser esa misma plata. */
  anotadosA: PagoAnotadoA[]
  /** El cobro ya registrado en la cuenta. */
  resultado: ResultadoCobroCC | null
}

export interface PedidoIntegradoCC {
  claveSolicitud: string
  medio: MedioIntegradoCC
  montoCentavos: number
  cuentaCobroId: number
  nota?: string | null
  receptor?: ReceptorCobro
  aFavor?: boolean
  imprimir?: boolean
}

/** Con un PagoAnotadoA se une a ese cobro, sin anotar ni facturar otra vez. */
export type DecisionTardio = 'anotar' | 'devuelto' | PagoAnotadoA

interface CobroIntegradoJSON {
  id: number
  cliente_id: number
  cliente_nombre: string
  saldo_centavos: number
  medio: MedioIntegradoCC
  estado: EstadoIntegradoCC
  cuenta_cobro_id: number
  monto_centavos: number
  imprimir: boolean
  vence_en: string
  mensaje: string
  sin_conexion: boolean
  limitado: boolean
  reintento_en: string | null
  revisar_pago: boolean
  pasado_manual: boolean
  tardio: CobroIntegradoCC['tardio']
  monto_pagado_centavos?: number
  anotados_a?: Array<{ pago_id: number; cliente_nombre: string }>
  resultado: CobroCCJSON | null
}

function deJSON(o: CobroIntegradoJSON): CobroIntegradoCC {
  return {
    id: o.id,
    clienteId: o.cliente_id,
    clienteNombre: o.cliente_nombre,
    saldoCentavos: o.saldo_centavos,
    medio: o.medio,
    estado: o.estado,
    cuentaCobroId: o.cuenta_cobro_id,
    montoCentavos: o.monto_centavos,
    imprimir: o.imprimir,
    venceEn: o.vence_en,
    mensaje: o.mensaje,
    sinConexion: o.sin_conexion,
    limitado: o.limitado,
    reintentoEn: o.reintento_en,
    revisarPago: o.revisar_pago,
    pasadoManual: o.pasado_manual,
    tardio: o.tardio,
    montoPagadoCentavos: o.monto_pagado_centavos ?? o.monto_centavos,
    anotadosA: (o.anotados_a ?? []).map((p) => ({ pagoId: p.pago_id, clienteNombre: p.cliente_nombre })),
    resultado: o.resultado ? mapearCobro(o.resultado, false) : null,
  }
}

/** Lo que dice el aviso del pago tardío si puede ser un cobro ya anotado a otro cliente; '' si no hay ninguno. */
export function textoAnotadosA(l: PagoAnotadoA[]): string {
  if (l.length === 0) return ''
  if (l.length === 1) return `Ya hay un cobro igual anotado a mano a ${l[0].clienteNombre}. Si es la misma plata, no lo anotes de nuevo.`
  return `Ya hay cobros iguales anotados a mano a ${l.map((p) => p.clienteNombre).join(', ')}. Si es la misma plata, no lo anotes de nuevo.`
}

export function crearClienteCobroIntegradoCC(api: Api) {
  const ruta = (clienteId: number, resto = '') => `/api/clientes/${clienteId}/cobro-integrado${resto}`
  async function operar(r: string, cuerpo: unknown = {}): Promise<CobroIntegradoCC> {
    return deJSON((await api.pedir<{ cobro: CobroIntegradoJSON }>('POST', r, cuerpo)).cobro)
  }
  return {
    /** Los que esperan, los pagos tardíos sin resolver y los que no se pudieron confirmar. */
    async listar(): Promise<CobroIntegradoCC[]> {
      const r = await api.pedir<{ cobros: CobroIntegradoJSON[] }>('GET', '/api/clientes/cobros-integrados')
      return r.cobros.map(deJSON)
    },
    /** El último del cliente. No consulta a Mercado Pago. */
    async ver(clienteId: number): Promise<CobroIntegradoCC | null> {
      const r = await api.pedir<{ cobro: CobroIntegradoJSON | null }>('GET', ruta(clienteId))
      return r.cobro ? deJSON(r.cobro) : null
    },
    iniciar: (clienteId: number, p: PedidoIntegradoCC) =>
      operar(ruta(clienteId), {
        clave_solicitud: p.claveSolicitud,
        medio: p.medio,
        monto_centavos: p.montoCentavos,
        cuenta_cobro_id: p.cuentaCobroId,
        ...(p.nota ? { nota: p.nota } : {}),
        ...(p.receptor !== undefined ? { receptor: receptorAJSON(p.receptor) } : {}),
        ...(p.aFavor ? { a_favor: true } : {}),
        ...(p.imprimir ? { imprimir: true } : {}),
      }),
    verificar: (clienteId: number, id: number) => operar(ruta(clienteId, `/${id}/verificar`)),
    cancelar: (clienteId: number, id: number) => operar(ruta(clienteId, `/${id}/cancelar`)),
    pasarAMano: (clienteId: number, id: number) => operar(ruta(clienteId, `/${id}/manual`)),
    /** Con un Cajero lleva el PIN del Dueño (RN-21). */
    resolverTardio: (clienteId: number, id: number, d: DecisionTardio, pin?: string) =>
      operar(ruta(clienteId, `/${id}/${typeof d === 'object' ? 'unir' : d}`), {
        ...(typeof d === 'object' ? { pago_id: d.pagoId } : {}),
        ...(pin === undefined ? {} : { pin }),
      }),
    async entendido(clienteId: number, id: number): Promise<void> {
      await api.pedir('POST', ruta(clienteId, `/${id}/visto`), {})
    },
  }
}

export type ClienteCobroIntegradoCC = ReturnType<typeof crearClienteCobroIntegradoCC>

export function cobroCCAbierto(c: CobroIntegradoCC): boolean {
  return c.estado === 'Creado' || c.estado === 'EsperandoPago' || c.estado === 'Timeout'
}

/** Como lo entiende la espera de una venta, para usar sus mismos títulos, botones y cuenta regresiva. */
export function comoCobroCaja(c: CobroIntegradoCC): CobroQR {
  return {
    ventaId: 0, numero: c.id, estado: c.estado, cuentaCobroId: c.cuentaCobroId, montoCentavos: c.montoCentavos, venceEn: c.venceEn,
    sinConexion: c.sinConexion, mensaje: c.mensaje, imprimir: c.imprimir, revisarPago: c.revisarPago, limitado: c.limitado,
    reintentoEn: c.reintentoEn, medio: c.medio, candidatas: [], ventanaHasta: null, cuotas: 1, recargoPb: 0, recargoCentavos: 0,
    requiereAccion: false, cancelacionPendiente: false,
  }
}

export function botonesCobroCC(c: CobroIntegradoCC): BotonQR[] {
  return botonesDe(comoCobroCaja(c))
}

export function visualCobroCC(c: CobroIntegradoCC, ahoraMs: number): VisualEspera {
  const v = estadoVisualEspera(comoCobroCaja(c), ahoraMs)
  if (v.tono !== 'espera' || c.medio !== 'QR') return v
  return { ...v, texto: `Le aparece ${formatearPantalla(c.montoCentavos)} en el celular. Cuando paga, el cobro se registra solo: no hace falta tocar nada.` }
}

/** Debajo de la espera: qué no se puede hacer y cómo queda la cuenta. */
export function notaEsperaCC(c: CobroIntegradoCC): string {
  const fijo = 'Mientras espera no se puede cambiar de medio ni de monto.'
  if (c.saldoCentavos <= 0) return fijo
  const queda = c.saldoCentavos - c.montoCentavos
  const fin = queda >= 0 ? `va a deber ${formatearPantalla(queda)}` : `quedan ${formatearPantalla(-queda)} a favor`
  return `${fijo} Debe ${formatearPantalla(c.saldoCentavos)}; al entrar el pago ${fin}.`
}

/** Terminó sin registrarse: el motivo y cómo sigue la cuenta. `deNuevo`: se puede armar otro cobro igual. */
export function cierreSinCobro(c: CobroIntegradoCC): { titulo: string; texto: string; deNuevo: boolean } {
  return {
    titulo: c.mensaje || 'No se cobró nada.',
    texto: c.estado !== 'Aprobado' && c.saldoCentavos > 0 ? `${c.clienteNombre} sigue debiendo ${formatearPantalla(c.saldoCentavos)}.` : '',
    deNuevo: c.estado === 'Vencido' || c.estado === 'Rechazado',
  }
}
