// RF-63 RN-06 CP-88 @PC-5 (propuesta 0130, T-NUE-135): al tocar un botón del panel, el recuadro de peso pide el precio que rige
// ahora: el panel pudo cargarse antes de que una oferta por kilo empezara o terminara.
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { ProductoCodigoCaja, ProductoPanel } from '../lib/panel'
import { crearEntradaCaja } from './entradaCaja.svelte'
import type { ModalesCaja } from './modalesCaja.svelte'
import { clientePanel } from './panel.svelte'

const TOMATE: ProductoPanel = {
  posicion: null, productoId: 9, nombre: 'Tomate', tipo: 'PESABLE', codigoGenerico: null, plu: 305, precioVentaCentavos: null, precioKgCentavos: 200_000,
  categoriaId: 4, categoriaNombre: 'Verdulería', rubroId: 4, rubroNombre: 'Verdulería', activo: true, fotoUrl: null, precioOfertaCentavos: null, ofertaId: null,
}
const ahora = (precioOfertaCentavos: number | null, extra: Partial<ProductoCodigoCaja> = {}) => ({ ...TOMATE, precioOfertaCentavos, ...extra }) as unknown as ProductoCodigoCaja

function armar() {
  let responder: (p: ProductoCodigoCaja) => void = () => {}
  let fallar: () => void = () => {}
  const pedido = vi.spyOn(clientePanel, 'consultarCodigo').mockImplementation(() => new Promise((si, no) => { responder = si; fallar = () => no(new Error('sin red')) }))
  const e = crearEntradaCaja({ audio: { error: () => {} }, modales: { abierto: false, avisoCaja: null } as unknown as ModalesCaja, enfocarCampo: () => {} })
  const asentar = async (accion: () => void) => { accion(); await Promise.resolve(); await new Promise((r) => setTimeout(r, 0)) }
  return { e, pedido, responder: (p: ProductoCodigoCaja) => asentar(() => responder(p)), fallar: () => asentar(() => fallar()) }
}
afterEach(() => vi.restoreAllMocks())

describe('precio del recuadro de peso al abrirlo', () => {
  it('la oferta empezó después de cargar el panel', async () => {
    const { e, pedido, responder } = armar()
    e.alElegirProductoPanel(TOMATE)
    expect(e.pesablePendiente?.precioOfertaCentavos).toBeNull()
    expect(pedido).toHaveBeenCalledWith('305')
    await responder(ahora(150_000))
    expect(e.pesablePendiente).toMatchObject({ precioKgCentavos: 200_000, precioOfertaCentavos: 150_000 })
  })
  it('la oferta terminó: vuelve al precio normal', async () => {
    const { e, responder } = armar()
    e.alElegirProductoPanel({ ...TOMATE, precioOfertaCentavos: 150_000, ofertaId: 7 })
    expect(e.pesablePendiente?.precioOfertaCentavos).toBe(150_000)
    await responder(ahora(null))
    expect(e.pesablePendiente?.precioOfertaCentavos).toBeNull()
  })
  it('sin respuesta queda el del botón; si ya se cerró o se abrió otro, no se toca', async () => {
    const a = armar()
    a.e.alElegirProductoPanel(TOMATE)
    await a.fallar()
    expect(a.e.pesablePendiente?.precioKgCentavos).toBe(200_000)
    vi.restoreAllMocks()

    const b = armar()
    b.e.alElegirProductoPanel(TOMATE)
    b.e.cerrarModalPesable()
    await b.responder(ahora(150_000))
    expect(b.e.pesablePendiente).toBeNull()
    vi.restoreAllMocks()

    const c = armar()
    c.e.alElegirProductoPanel(TOMATE)
    c.e.abrirPesable({ ...TOMATE, productoId: 10, nombre: 'Papa', precioKgCentavos: 90_000 })
    await c.responder(ahora(150_000))
    expect(c.e.pesablePendiente).toMatchObject({ productoId: 10, precioKgCentavos: 90_000, precioOfertaCentavos: null })
  })
})
