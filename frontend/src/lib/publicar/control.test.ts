// RF-57 HU-11 @PC-5 T-PC5-02: lógica del modal «Publicar» (carga, copiar, marcar publicada, avisos), sin DOM.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../api'
import type { ClientePublicacion, Publicacion } from '../publicacionApi'
import { avisoDe, crearControlPublicar, publicadaVisible, type EstadoPublicar } from './control'

const PUB: Publicacion = {
  ofertaId: 1,
  titulo: '2 Yogures Tregar 900ml a $3.500',
  tipo: 'CANTIDAD',
  estado: 'ACTIVA',
  vigente: true,
  precioCentavos: 350000,
  cantidadMinima: 2,
  descuentoCentavos: null,
  descuentoPb: null,
  precioNormalCentavos: 420000,
  precioOfertaCentavos: 350000,
  vigenciaDesde: '2030-12-18T03:00:00.000Z',
  vigenciaHasta: '2030-12-21T02:59:59.999Z',
  vigenciaTexto: 'Válido del 18/12 al 20/12.',
  publicadaEn: null,
  items: [],
  textoPropuesto: '¡Oferta!',
}
const FECHA = '2026-12-15T13:20:00.000Z'

function armar(opc: { pub?: Partial<Publicacion>; marcar?: () => Promise<{ ofertaId: number; publicadaEn: string }>; imagen?: boolean; texto?: boolean; enLinea?: boolean } = {}) {
  const marcarPublicada = vi.fn(opc.marcar ?? (async () => ({ ofertaId: 1, publicadaEn: FECHA })))
  const cliente = { obtener: vi.fn(async () => ({ ...PUB, ...opc.pub })), marcarPublicada } as unknown as ClientePublicacion
  const estados: EstadoPublicar[] = []
  const c = crearControlPublicar({
    cliente,
    ofertaId: 1,
    obtenerComercio: async () => 'Almacén La Esquina',
    copiarImagen: async () => opc.imagen ?? true,
    copiarTexto: async () => opc.texto ?? true,
    enLinea: () => opc.enLinea ?? true,
    alCambiar: (e) => estados.push(e),
  })
  return { c, cliente, marcarPublicada, ultimo: () => estados[estados.length - 1] }
}

describe('carga', () => {
  it('lista con comercio; al abrir con publicadaEn previo ya hay insignia', async () => {
    const t = armar({ pub: { publicadaEn: FECHA } })
    await t.c.cargar()
    expect(t.ultimo().carga).toBe('lista')
    expect(t.ultimo().comercio).toBe('Almacén La Esquina')
    expect(publicadaVisible(t.ultimo())).toBe(FECHA)
  })
  it('GET fallido → error con «Reintentar»; y reintentar carga', async () => {
    const t = armar()
    ;(t.cliente.obtener as ReturnType<typeof vi.fn>).mockRejectedValueOnce(new Error('red'))
    await t.c.cargar()
    expect(avisoDe(t.ultimo())).toEqual({ tono: 'error', texto: 'No se pudo cargar la oferta.', reintentar: true })
    await t.c.cargar()
    expect(t.ultimo().carga).toBe('lista')
  })
})

describe('marcar publicada (CU-04 p.5)', () => {
  it('copiar la imagen marca una vez y muestra la fecha; copiar el texto después no repite', async () => {
    const t = armar()
    await t.c.cargar()
    await t.c.copiarImagen()
    expect(t.marcarPublicada).toHaveBeenCalledTimes(1)
    expect(t.ultimo().imagenCopiada).toBe(true)
    expect(publicadaVisible(t.ultimo())).toBe(FECHA)
    await t.c.copiarTexto('hola')
    expect(t.ultimo().textoCopiado).toBe(true)
  })
  it('abrir WhatsApp Web marca; sin internet no hace nada', async () => {
    const a = armar()
    await a.c.cargar()
    await a.c.abrirWhatsApp()
    expect(a.marcarPublicada).toHaveBeenCalledTimes(1)
    const b = armar({ enLinea: false })
    await b.c.cargar()
    await b.c.abrirWhatsApp()
    expect(b.marcarPublicada).not.toHaveBeenCalled()
    expect(avisoDe(b.ultimo())?.texto).toBe('WhatsApp Web no abre sin internet.')
  })
  it('un solo pedido en vuelo', async () => {
    let resolver: (v: { ofertaId: number; publicadaEn: string }) => void = () => {}
    const t = armar({ marcar: () => new Promise((r) => (resolver = r)) })
    await t.c.cargar()
    const a = t.c.copiarImagen()
    const b = t.c.copiarTexto('x')
    await Promise.resolve()
    await Promise.resolve()
    resolver({ ofertaId: 1, publicadaEn: FECHA })
    await Promise.all([a, b])
    expect(t.marcarPublicada).toHaveBeenCalledTimes(1)
  })
  it('FINALIZADA al abrir: copia pero no marca ni muestra insignia; aviso «ya terminó»', async () => {
    const t = armar({ pub: { estado: 'FINALIZADA', vigente: false, publicadaEn: FECHA } })
    await t.c.cargar()
    await t.c.copiarImagen()
    expect(t.marcarPublicada).not.toHaveBeenCalled()
    expect(t.ultimo().imagenCopiada).toBe(true)
    expect(publicadaVisible(t.ultimo())).toBeNull()
    expect(avisoDe(t.ultimo())?.texto).toBe('Esta oferta ya terminó.')
  })
  it('409 oferta_finalizada: aviso propio, sin el mensaje del servidor y sin insignia', async () => {
    const t = armar({
      marcar: async () => {
        throw new ErrorApi('oferta_finalizada', 'Esa oferta ya terminó: no se puede marcar como publicada.', 409)
      },
    })
    await t.c.cargar()
    await t.c.copiarTexto('x')
    expect(avisoDe(t.ultimo())).toEqual({ tono: 'aviso', texto: 'Esta oferta ya terminó.' })
    expect(publicadaVisible(t.ultimo())).toBeNull()
  })
  it('POST fallido por red: sin aviso y sin insignia', async () => {
    const t = armar({
      marcar: async () => {
        throw new ErrorApi('sin_conexion', 'No hay conexión.', 0)
      },
    })
    await t.c.cargar()
    await t.c.copiarImagen()
    expect(avisoDe(t.ultimo())).toBeNull()
    expect(publicadaVisible(t.ultimo())).toBeNull()
  })
})

describe('portapapeles y avisos', () => {
  it('imagen que no se copia: aviso de error y no marca; cambiar formato lo saca', async () => {
    const t = armar({ imagen: false })
    await t.c.cargar()
    await t.c.copiarImagen()
    expect(avisoDe(t.ultimo())).toEqual({ tono: 'error', texto: 'No se pudo copiar la imagen.' })
    expect(t.marcarPublicada).not.toHaveBeenCalled()
    t.c.imagenCambio()
    expect(avisoDe(t.ultimo())).toBeNull()
  })
  it('texto que no se copia: «No se pudo copiar el texto.»', async () => {
    const t = armar({ texto: false })
    await t.c.cargar()
    await t.c.copiarTexto('x')
    expect(avisoDe(t.ultimo())?.texto).toBe('No se pudo copiar el texto.')
  })
  it('cambiar formato/plantilla vuelve «Copiar imagen»; editar el texto vuelve «Copiar texto»', async () => {
    const t = armar()
    await t.c.cargar()
    await t.c.copiarImagen()
    await t.c.copiarTexto('x')
    t.c.imagenCambio()
    expect([t.ultimo().imagenCopiada, t.ultimo().textoCopiado]).toEqual([false, true])
    t.c.textoCambio()
    expect(t.ultimo().textoCopiado).toBe(false)
  })
  it('borrador o no vigente: «Esta oferta no está vigente.» y se puede publicar igual', async () => {
    const t = armar({ pub: { estado: 'BORRADOR', vigente: false } })
    await t.c.cargar()
    expect(avisoDe(t.ultimo())?.texto).toBe('Esta oferta no está vigente.')
    await t.c.copiarImagen()
    expect(t.marcarPublicada).toHaveBeenCalledTimes(1)
  })
  it('cambio de red: «offline» pone el aviso y «online» lo saca', async () => {
    const t = armar()
    await t.c.cargar()
    t.c.cambioRed(false)
    expect(avisoDe(t.ultimo())?.texto).toBe('WhatsApp Web no abre sin internet.')
    t.c.cambioRed(true)
    expect(avisoDe(t.ultimo())).toBeNull()
  })
  it('cerrado: ya no avisa', async () => {
    const t = armar()
    await t.c.cargar()
    t.c.cerrar()
    const n = t.ultimo()
    t.c.cambioRed(false)
    expect(t.ultimo()).toBe(n)
  })
})
