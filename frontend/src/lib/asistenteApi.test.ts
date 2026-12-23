// T-PC5-10 tanda 2 (RF-82, RN-24): cliente del asistente contra el fixture del contrato.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, type Api } from './api'
import { crearClienteAsistente, RespuestaInvalida } from './asistenteApi'
import { crearApi } from './api'
import datos from './fixtures/asistente.json'

function falsa(respuesta: unknown) {
  const pedir = vi.fn().mockResolvedValue(respuesta)
  return { pedir, api: { pedir } as unknown as Api }
}
const clon = <T>(x: T): T => JSON.parse(JSON.stringify(x)) as T

describe('asistenteApi', () => {
  it('estado: GET y camelCase; ignora las herramientas', async () => {
    const { pedir, api } = falsa(datos.estado)
    const e = await crearClienteAsistente(api).estado()
    expect(pedir.mock.calls[0]).toEqual(['GET', '/api/asistente/estado'])
    expect(e).toEqual({ disponible: true, motivo: null, modelo: 'gemini-3.5-flash-lite', cupoDiario: 30, usadosHoy: 4, maxPasos: 6, plazoSegundos: 90, ocupado: false })
  })

  it('enviar: POST con {conversacion_id,texto}; mapea pedido, respuesta, pasos y cupo; sin adjunto ni borradores, los deja vacíos', async () => {
    const { pedir, api } = falsa(datos.masVendidos)
    const r = await crearClienteAsistente(api).enviar(null, '¿Qué fue lo más vendido esta semana?')
    expect(pedir.mock.calls[0].slice(0, 3)).toEqual(['POST', '/api/asistente/mensajes', { conversacion_id: null, texto: '¿Qué fue lo más vendido esta semana?' }])
    expect(r.conversacionId).toBe(7)
    expect(r.respuesta.estado).toBe('RESPONDIDO')
    expect(r.cupo).toEqual({ usados: 5, total: 30 })
    expect(r.pasos).toHaveLength(1)
    expect(r.pasos[0]).toMatchObject({ numero: 1, herramienta: 'productos_mas_vendidos', estado: 'OK', filas: 5, recortado: false })
    expect(r.pasos[0]!.argumentos).toEqual({ dias: 7, limite: 5 })
    expect(r.adjunto).toBeNull()
    expect(r.borradores).toEqual([])
  })

  it('enviar con una conversación y con señal de corte', async () => {
    const { pedir, api } = falsa(datos.masVendidos)
    const ctl = new AbortController()
    await crearClienteAsistente(api).enviar(7, 'otra', ctl.signal)
    expect(pedir.mock.calls[0][2]).toEqual({ conversacion_id: 7, texto: 'otra' })
    expect(pedir.mock.calls[0][3]).toEqual({ signal: ctl.signal })
  })

  it('un estado distinto de RESPONDIDO viene como 200 con sus pasos', async () => {
    const { api } = falsa(datos.cortadoPasos)
    const r = await crearClienteAsistente(api).enviar(null, 'x')
    expect(r.respuesta.estado).toBe('CORTADO_PASOS')
    expect(r.pasos.map((p) => p.estado)).toEqual(['OK', 'OK', 'OK', 'OK', 'RECHAZADA', 'ARGUMENTOS_INVALIDOS'])
  })

  it('cancelar: POST /cancelar con cuerpo vacío', async () => {
    const { pedir, api } = falsa(undefined)
    await crearClienteAsistente(api).cancelar()
    expect(pedir.mock.calls[0].slice(0, 3)).toEqual(['POST', '/api/asistente/cancelar', {}])
  })

  it('conversaciones: limite por defecto 20, antes_de_id y cursor', async () => {
    const { pedir, api } = falsa(datos.conversaciones)
    const c = crearClienteAsistente(api)
    const p = await c.conversaciones()
    expect(pedir.mock.calls[0].slice(0, 2)).toEqual(['GET', '/api/asistente/conversaciones?limite=20'])
    expect(p.siguienteAntesDeId).toBe(6)
    expect(p.conversaciones[0]).toEqual({ id: 7, creadoEn: '2026-12-17T13:42:10.000Z', primeraPregunta: '¿Qué fue lo más vendido esta semana?', mensajes: 2, ultimoEstado: 'RESPONDIDO' })
    await c.conversaciones(6, 50)
    expect(pedir.mock.calls[1][1]).toBe('/api/asistente/conversaciones?limite=50&antes_de_id=6')
  })

  it('sin siguiente página el cursor es null', async () => {
    const d = clon(datos.conversaciones) as { siguiente_antes_de_id: number | null }
    d.siguiente_antes_de_id = null
    expect((await crearClienteAsistente(falsa(d).api).conversaciones()).siguienteAntesDeId).toBeNull()
  })

  it('conversacion: GET por id con mensajes y pasos', async () => {
    const { pedir, api } = falsa(datos.conversacion)
    const c = await crearClienteAsistente(api).conversacion(7)
    expect(pedir.mock.calls[0].slice(0, 2)).toEqual(['GET', '/api/asistente/conversaciones/7'])
    expect(c.mensajes.map((m) => m.rol)).toEqual(['DUENO', 'ASISTENTE'])
    expect(c.mensajes[0]!.estado).toBeNull()
    expect(c.mensajes[1]!.pasos[0]!.herramienta).toBe('productos_mas_vendidos')
  })

  it('un entero inválido tira RespuestaInvalida', async () => {
    const mala = clon(datos.masVendidos)
    ;(mala.pasos[0] as { filas: number }).filas = 2.5
    await expect(crearClienteAsistente(falsa(mala).api).enviar(null, 'x')).rejects.toBeInstanceOf(RespuestaInvalida)
    const malaCupo = clon(datos.masVendidos)
    ;(malaCupo.cupo as { total: unknown }).total = '30'
    await expect(crearClienteAsistente(falsa(malaCupo).api).enviar(null, 'x')).rejects.toBeInstanceOf(RespuestaInvalida)
    const malaEstado = clon(datos.estado)
    ;(malaEstado as { usados_hoy: unknown }).usados_hoy = null
    await expect(crearClienteAsistente(falsa(malaEstado).api).estado()).rejects.toBeInstanceOf(RespuestaInvalida)
  })

  it('el ErrorApi sigue con su código y mensaje', async () => {
    const pedir = vi.fn().mockRejectedValue(new ErrorApi('cupo_agotado', 'Llegaste al tope de 30 consultas de hoy. Mañana se renueva.', 429))
    await expect(crearClienteAsistente({ pedir } as unknown as Api).enviar(null, 'x')).rejects.toMatchObject({ codigo: 'cupo_agotado', estado: 429 })
  })
})

// RF-83 (T-PC6-09, tanda 1)
describe('asistenteApi con adjunto y borradores', () => {
  const b = datos.borradores
  it('sin adjunto ni borradores en la respuesta: null y []', async () => {
    const x = clon(datos.masVendidos) as Record<string, unknown>
    delete x.adjunto
    delete x.borradores
    const r = await crearClienteAsistente(falsa(x).api).enviar(null, 'x')
    expect(r.adjunto).toBeNull()
    expect(r.borradores).toEqual([])
  })

  it('mapea el adjunto y los cuatro tipos de borrador con enteros validados', async () => {
    const r = await crearClienteAsistente(falsa(b.compra).api).enviar(null, 'Cargala')
    expect(r.adjunto).toEqual({ id: 3, proveedorId: 7, bytes: 2516582 })
    expect(r.borradores).toEqual([{ tipo: 'COMPRA_A_REVISAR', pasoId: 21, lecturaId: 40, venceEn: '2026-12-18T14:03:20.000Z' }])
    const v = await crearClienteAsistente(falsa(b.etiquetasPedido).api).enviar(null, 'x')
    expect(v.borradores).toEqual([
      { tipo: 'ETIQUETAS', pasoId: 22, etiquetaIds: [1, 2, 3], yaEstaban: ['Coca-Cola 2,25 L'] },
      { tipo: 'PEDIDO', pasoId: 23, pedidoId: 9, yaHabia: true },
    ])
    const o = await crearClienteAsistente(falsa(b.oferta).api).enviar(null, 'x')
    expect(o.borradores).toEqual([{ tipo: 'OFERTA', pasoId: 24, ofertaId: 12 }])
  })

  it('un tipo desconocido se descarta, no tira', async () => {
    const r = await crearClienteAsistente(falsa(b.tipoDesconocido).api).enviar(null, 'x')
    expect(r.borradores).toEqual([{ tipo: 'PEDIDO', pasoId: 26, pedidoId: 4, yaHabia: false }])
  })

  it('un id que no es entero tira RespuestaInvalida', async () => {
    const mala = clon(b.oferta)
    ;(mala.borradores[0] as { oferta_id: unknown }).oferta_id = 1.5
    await expect(crearClienteAsistente(falsa(mala).api).enviar(null, 'x')).rejects.toBeInstanceOf(RespuestaInvalida)
  })

  it('con adjunto manda multipart (texto, conversacion_id, proveedor_id, foto); sin adjunto, JSON', async () => {
    const { pedir, api } = falsa(b.compra)
    const foto = new Blob([new Uint8Array([1, 2, 3])], { type: 'image/png' })
    await crearClienteAsistente(api).enviar(8, 'Cargala', undefined, { foto, proveedorId: 7 })
    const cuerpo = pedir.mock.calls[0]![2] as FormData
    expect(cuerpo).toBeInstanceOf(FormData)
    expect(cuerpo.get('texto')).toBe('Cargala')
    expect(cuerpo.get('conversacion_id')).toBe('8')
    expect(cuerpo.get('proveedor_id')).toBe('7')
    expect((cuerpo.get('foto') as Blob).type).toBe('image/png')
    expect((cuerpo.get('foto') as File).name).toBe('boleta')
    await crearClienteAsistente(api).enviar(null, 'Cargala', undefined, { foto, proveedorId: 7 })
    expect((pedir.mock.calls[1]![2] as FormData).has('conversacion_id')).toBe(false)
  })

  it('el multipart llega a fetch sin Content-Type (lo pone el navegador)', async () => {
    const f = vi.fn(async () => new Response(JSON.stringify(b.compra), { status: 200 }))
    const api = crearApi({ fetch: f as unknown as typeof fetch })
    await crearClienteAsistente(api).enviar(null, 'Cargala', undefined, { foto: new Blob([new Uint8Array([1])], { type: 'image/png' }), proveedorId: 7 })
    const init = (f.mock.calls[0] as unknown as [string, RequestInit])[1]
    expect(init.body).toBeInstanceOf(FormData)
    expect(init.headers as Record<string, string>).not.toHaveProperty('Content-Type')
  })

  it('la conversación trae adjunto y borradores por mensaje', async () => {
    const c = await crearClienteAsistente(falsa(b.conversacionConAdjunto).api).conversacion(8)
    expect(c.mensajes[0]!.adjunto).toEqual({ id: 3, proveedorId: 7, bytes: 2516582 })
    expect(c.mensajes[0]!.borradores).toEqual([])
    expect(c.mensajes[1]!.borradores[0]).toMatchObject({ tipo: 'COMPRA_A_REVISAR', lecturaId: 40 })
    const vieja = await crearClienteAsistente(falsa(datos.conversacion).api).conversacion(7)
    expect(vieja.mensajes.every((m) => m.adjunto === null && m.borradores.length === 0)).toBe(true)
  })
})
