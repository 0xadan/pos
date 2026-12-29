// RF-06, RF-31 (auditoría 2026-12-26, F-006 / U-060): si la respuesta de un cobro no vuelve, la caja no queda trabada.
// El cajero sale de «Registrando el cobro…» sin que el pedido se corte (el backend puede estar terminándolo), la caja
// relee el ticket y abre Ventas para mirar antes de cobrar de nuevo. Nada se cobra dos veces solo. Stores reales, API falsa.
import { beforeEach, describe, expect, it, vi } from 'vitest'

const pedir = vi.hoisted(() => vi.fn<(metodo: string, ruta: string, cuerpo?: unknown) => Promise<unknown>>())
vi.mock('./sesion.svelte', () => ({ api: { pedir }, enganches: {} }))
vi.mock('../lib/audio', () => ({ crearAudioWeb: () => ({ error: () => {}, ok: () => {} }) }))

import { ErrorApi, sinAvisoDeConexion } from '../lib/api'
import { AVISO_COBRO_SIN_RESPUESTA } from '../lib/cobro'
import { crearCobroCaja, type AvisoVentaCobrada, type CobroCaja } from './cobroCaja.svelte'
import { cobroQR } from './cobroQR.svelte'
import { ticket } from './ticket.svelte'

const TOTAL = 500_000
const COBRAR = 'POST /api/caja/ticket/cobrar'
const TICKET = 'GET /api/caja/ticket'
const PEDIDO = { pagos: [{ medio: 'EFECTIVO' as const, montoCentavos: TOTAL, efectivoRecibidoCentavos: TOTAL }] }

const ventaJSON = (estado: string) => ({
  id: 9, numero_ticket: 9, turno_id: 1, estado, fecha_hora: '2026-12-27T13:00:00Z', total_bruto_centavos: TOTAL, ajustes_centavos: 0,
  total_final_centavos: TOTAL, unidades: 1, ultimo_item_id: 1,
  items: [{ id: 1, producto_id: 1, tipo: 'PRODUCTO', descripcion: 'Yerba', cantidad_milesimas: 1000, unidades_por_pack: 1, precio_unitario_centavos: TOTAL, importe_centavos: TOTAL }],
})
const cobradaJSON = () => ({
  venta: ventaJSON('Confirmada'),
  pagos: [{ id: 1, venta_id: 9, turno_id: 1, medio: 'EFECTIVO', monto_centavos: TOTAL, vuelto_centavos: 0, estado: 'APROBADO', autorizado_por: null, created_at: '2026-12-27T13:00:05Z' }],
  vuelto_centavos: 0, efectivo_recibido_centavos: TOTAL, imprimir: false,
})

let respuestas: Record<string, () => unknown>
let cobro: CobroCaja
let avisoCaja: string | null
let ventaAviso: AvisoVentaCobrada | null
let ventasAbiertas: number
let responder: { ok(v: unknown): void; falla(e: unknown): void }

const veces = (cual: string): number => pedir.mock.calls.filter(([m, r]) => `${m} ${r}` === cual).length

beforeEach(async () => {
  cobroQR.cerrar()
  ticket.establecerVenta(null)
  pedir.mockReset()
  avisoCaja = null
  ventaAviso = null
  ventasAbiertas = 0
  respuestas = {
    'GET /api/caja/features': () => ({ mp_integracion_enabled: false }),
    'GET /api/cuentas-cobro': () => ({ cuentas: [] }),
    [TICKET]: () => ({ venta: ventaJSON('EnCurso') }),
    'GET /api/caja/ticket/cobro-qr': () => ({ cobro: null }),
    // La respuesta del cobro queda colgada hasta que la prueba la suelta.
    [COBRAR]: () => new Promise((ok, falla) => (responder = { ok, falla })),
  }
  pedir.mockImplementation(async (m, r) => {
    const f = respuestas[`${m} ${r}`]
    if (f === undefined) throw new Error(`pedido inesperado: ${m} ${r}`)
    return f()
  })
  cobro = crearCobroCaja({
    audio: { ok: () => {}, error: () => {} }, modalAbierto: () => cobro.abierto, operandoEspera: () => false, esperarLecturas: async () => {},
    fijarAviso: (t) => (avisoCaja = t), avisoActual: () => avisoCaja, fijarVentaAviso: (a) => (ventaAviso = a), limpiarEntradaCodigo: () => {}, vaciarYEnfocarCodigo: () => {},
    // Como en la caja: abrir Ventas saca el aviso que hubiera.
    abrirVentas: () => {
      ventasAbiertas++
      avisoCaja = null
    },
  })
  await ticket.cargar()
  cobro.abierto = true
  pedir.mockClear()
})

describe('cobro sin respuesta (F-006)', () => {
  it('sin un cobro esperando, soltar no hace nada', async () => {
    await cobro.soltarCobro()
    expect(cobro.abierto).toBe(true)
    expect(avisoCaja).toBeNull()
    expect(ventasAbiertas).toBe(0)
    expect(pedir).not.toHaveBeenCalled()
  })

  it('al salir libera la caja, avisa, relee el ticket y abre Ventas; el cobro no se pide de nuevo', async () => {
    const pendiente = cobro.alConfirmarCobro(PEDIDO)
    await vi.waitFor(() => expect(veces(COBRAR)).toBe(1))
    expect(ticket.estado.enviando).toBe(true)
    expect(ticket.estado.cobrando).toBe(true)

    await cobro.soltarCobro()
    expect(ticket.estado.enviando).toBe(false)
    expect(ticket.estado.cobrando).toBe(false)
    expect(cobro.abierto).toBe(false)
    expect(avisoCaja).toBe(AVISO_COBRO_SIN_RESPUESTA)
    expect(veces(TICKET)).toBe(1)
    expect(ventasAbiertas).toBe(1)
    expect(veces(COBRAR)).toBe(1)

    // La respuesta llega después: la venta sí se había cobrado. Se anuncia y el aviso de duda se va.
    respuestas[TICKET] = () => ({ venta: null })
    responder.ok(cobradaJSON())
    expect(await pendiente).toBe(true)
    expect(ventaAviso).toMatchObject({ numeroTicket: 9, totalCentavos: TOTAL, soloEfectivo: true })
    expect(avisoCaja).toBeNull()
    await vi.waitFor(() => expect(ticket.estado.venta).toBeNull())
    expect(veces(COBRAR)).toBe(1)
  })

  it('si lo que llega tarde es un error, no abre el PIN, no pide nada más y deja lo que hay en pantalla', async () => {
    const pendiente = cobro.alConfirmarCobro(PEDIDO)
    await vi.waitFor(() => expect(veces(COBRAR)).toBe(1))
    await cobro.soltarCobro()
    pedir.mockClear()

    responder.falla(new ErrorApi('pin_requerido', 'Hace falta el PIN del Dueño.', 403))
    expect(await pendiente).toBe(false)
    expect(pedir).not.toHaveBeenCalled()
    expect(ventaAviso).toBeNull()
    expect(avisoCaja).toBe(AVISO_COBRO_SIN_RESPUESTA)
    expect(ticket.estado.error).toBeNull()
    expect(ticket.estado.venta?.id).toBe(9)
  })

  // Revisión de la Tanda 4: con el sistema colgado, releer el ticket tampoco vuelve. El aviso y Ventas no lo esperan.
  it('avisa y abre Ventas aunque releer el ticket no vuelva', async () => {
    void cobro.alConfirmarCobro(PEDIDO)
    await vi.waitFor(() => expect(veces(COBRAR)).toBe(1))
    respuestas[TICKET] = () => new Promise(() => {})
    void cobro.soltarCobro()
    expect(cobro.abierto).toBe(false)
    expect(ventasAbiertas).toBe(1)
    expect(avisoCaja).toBe(AVISO_COBRO_SIN_RESPUESTA)
  })

  // Después de salir, si la venta ya se había cobrado, el cobro siguiente vuelve con «no hay nada que cobrar». Ese
  // mensaje, con los productos todavía en pantalla, invitaba a cargarlos y cobrar otra vez.
  it.each(['ticket_vacio', 'ticket_modificado'])('después de salir, un cobro que vuelve con %s relee el ticket y manda a mirar Ventas', async (codigo) => {
    void cobro.alConfirmarCobro(PEDIDO)
    await vi.waitFor(() => expect(veces(COBRAR)).toBe(1))
    await cobro.soltarCobro()

    // El primero sí entró: la venta ya no está abierta y el segundo pedido se rechaza.
    cobro.abierto = true
    avisoCaja = null
    ventasAbiertas = 0
    respuestas[COBRAR] = () => Promise.reject(new ErrorApi(codigo, 'Agregá algún producto antes de cobrar.', 409))
    respuestas[TICKET] = () => ({ venta: null })
    expect(await cobro.alConfirmarCobro(PEDIDO)).toBe(false)
    expect(cobro.abierto).toBe(false)
    expect(ventasAbiertas).toBe(1)
    expect(avisoCaja).toBe(AVISO_COBRO_SIN_RESPUESTA)
    await vi.waitFor(() => expect(ticket.estado.venta).toBeNull())
    expect(ticket.estado.error).toBeNull()
  })

  it('sin haber salido de ningún cobro, ese mismo rechazo se muestra como siempre', async () => {
    respuestas[COBRAR] = () => Promise.reject(new ErrorApi('ticket_modificado', 'El ticket cambió mientras autorizabas. Revisá el total y cobrá de nuevo.', 409))
    expect(await cobro.alConfirmarCobro(PEDIDO)).toBe(false)
    expect(cobro.abierto).toBe(true)
    expect(ventasAbiertas).toBe(0)
    expect(avisoCaja).toBeNull()
    expect(ticket.estado.error).toBe('El ticket cambió mientras autorizabas. Revisá el total y cobrá de nuevo.')
  })

  // Un cobro que falla por la conexión es incierto: el pedido pudo llegar. El aviso queda en la caja y no se va al
  // volver la conexión (F-021 solo saca «Sin conexión con el sistema.»).
  it('si el cobro falla por la conexión, queda el aviso de mirar Ventas', async () => {
    respuestas[COBRAR] = () => Promise.reject(new ErrorApi('sin_conexion', 'Sin conexión', 0))
    expect(await cobro.alConfirmarCobro(PEDIDO)).toBe(false)
    expect(cobro.abierto).toBe(true)
    expect(avisoCaja).toBe(AVISO_COBRO_SIN_RESPUESTA)
    expect(sinAvisoDeConexion(avisoCaja)).toBe(AVISO_COBRO_SIN_RESPUESTA)
    expect(ventasAbiertas).toBe(0)
  })
})

// RN-22 (auditoría 2026-12-26, N-31): el pedido de cobro dice de qué venta es, para que uno demorado no cobre otro ticket.
describe('el cobro nombra su venta (N-31)', () => {
  const cuerpos = (): Array<{ venta_id?: number; pin?: string }> =>
    pedir.mock.calls.filter(([m, r]) => `${m} ${r}` === COBRAR).map(([, , c]) => c as { venta_id?: number; pin?: string })

  it('manda el id de la venta que estaba en pantalla al confirmar', async () => {
    const confirmado = cobro.alConfirmarCobro(PEDIDO)
    await vi.waitFor(() => expect(veces(COBRAR)).toBe(1))
    expect(cuerpos()[0]?.venta_id).toBe(9)
    responder.ok(cobradaJSON())
    expect(await confirmado).toBe(true)
  })

  it('si el backend dice que el pedido era de otro ticket, no anuncia ninguna venta cobrada', async () => {
    respuestas[COBRAR] = () => Promise.reject(new ErrorApi('ticket_modificado', 'El ticket cambió mientras autorizabas. Revisá el total y cobrá de nuevo.', 409))
    // En la caja hay otro ticket (el 12): la pantalla tiene que dejar de mostrar el viejo.
    respuestas[TICKET] = () => ({ venta: { ...ventaJSON('EnCurso'), id: 12, numero_ticket: 12 } })
    expect(await cobro.alConfirmarCobro(PEDIDO)).toBe(false)
    expect(ventaAviso).toBeNull()
    expect(veces(TICKET)).toBe(1)
    expect(ticket.estado.venta?.id).toBe(12)
    // M6: el documento y los pagos anotados en la ventana son del ticket anterior: se cierra y se avisa en la caja.
    expect(cobro.abierto).toBe(false)
    expect(avisoCaja).toBe('Ese ticket ya no está abierto y no se cobró desde acá. Buscalo en Ventas o en Tickets en espera.')
    // El próximo cobro ya nombra el ticket que hay.
    respuestas[COBRAR] = () => new Promise((ok, falla) => (responder = { ok, falla }))
    const otro = cobro.alConfirmarCobro(PEDIDO)
    await vi.waitFor(() => expect(veces(COBRAR)).toBe(2))
    expect(cuerpos()[1]?.venta_id).toBe(12)
    responder.ok(cobradaJSON())
    await otro
  })

  it('M6: el mismo ticket con otro total sigue en la ventana de cobro, con el mensaje', async () => {
    respuestas[COBRAR] = () => Promise.reject(new ErrorApi('ticket_modificado', 'El ticket cambió. Revisá el total y cobrá de nuevo.', 409))
    respuestas[TICKET] = () => ({ venta: { ...ventaJSON('EnCurso'), total_final_centavos: TOTAL + 100_000 } })
    expect(await cobro.alConfirmarCobro(PEDIDO)).toBe(false)
    expect(cobro.abierto).toBe(true)
    expect(ticket.estado.error).toBe('El ticket cambió. Revisá el total y cobrá de nuevo.')
    expect(ticket.estado.venta?.totalFinalCentavos).toBe(TOTAL + 100_000)
  })

  it('M6: el mismo ticket sin productos cierra el cobro y no manda a buscarlo a Ventas', async () => {
    respuestas[COBRAR] = () => Promise.reject(new ErrorApi('ticket_vacio', 'No hay nada que cobrar.', 409))
    respuestas[TICKET] = () => ({ venta: { ...ventaJSON('EnCurso'), items: [], total_final_centavos: 0, unidades: 0 } })
    expect(await cobro.alConfirmarCobro(PEDIDO)).toBe(false)
    expect(cobro.abierto).toBe(false)
    expect(avisoCaja).toBe('El ticket quedó sin productos. No se cobró nada.')
  })
})


// N-34 (auditoría 2026-12-26): abrir otro cobro no borra el «No llegó la respuesta del cobro…».
describe('el aviso de duda y el cobro siguiente', () => {
  it('sigue al abrir otro cobro y se va cuando uno sale bien', async () => {
    const pendiente = cobro.alConfirmarCobro(PEDIDO)
    await vi.waitFor(() => expect(veces(COBRAR)).toBe(1))
    await cobro.soltarCobro()
    responder.falla(new ErrorApi('sin_conexion', 'No hay conexión.', 0))
    await pendiente
    await cobro.abrirModalCobro()
    expect(avisoCaja).toBe(AVISO_COBRO_SIN_RESPUESTA)
    respuestas[COBRAR] = () => cobradaJSON()
    cobro.abierto = true
    await cobro.alConfirmarCobro(PEDIDO)
    expect(avisoCaja).toBeNull()
  })
})

// N-34: el cobro siguiente con QR, Point o transferencia que sale bien también se lleva el aviso.
describe('el aviso de duda y un cobro integrado que sale bien', () => {
  it.each(['QR', 'POINT', 'TRANSFERENCIA'])('%s: se va al confirmarse', async (medio) => {
    void cobro.alConfirmarCobro(PEDIDO)
    await vi.waitFor(() => expect(veces(COBRAR)).toBe(1))
    await cobro.soltarCobro()
    expect(avisoCaja).toBe(AVISO_COBRO_SIN_RESPUESTA)
    cobro.avisarCobradaQR({ ventaId: 9, cuentaCobroId: 1, medio, montoCentavos: TOTAL, recargoCentavos: 0, imprimir: false } as never)
    expect(avisoCaja).toBeNull()
  })

  it('otro aviso de la caja no se toca', () => {
    avisoCaja = 'Esta venta tiene un cobro en curso.'
    cobro.avisarCobradaQR({ ventaId: 9, cuentaCobroId: 1, medio: 'QR', montoCentavos: TOTAL, recargoCentavos: 0, imprimir: false } as never)
    expect(avisoCaja).toBe('Esta venta tiene un cobro en curso.')
  })
})
