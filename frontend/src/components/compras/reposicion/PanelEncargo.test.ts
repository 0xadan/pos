// RF-78, RF-41 (T-AND2-03): los textos de la rendición y de la tabla. Sin DOM.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { EncargoPC } from '../../../lib/encargo'
import PanelEncargo from './PanelEncargo.svelte'
import TablaEncargo from './TablaEncargo.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const encargo = (o: Partial<EncargoPC> = {}): EncargoPC => ({
  id: 9, proveedor: 'Maxiconsumo', compradorId: 3, comprador: 'Ana', mandadoPor: 'Carlos', mandadoEn: '2026-12-30T12:15:00.000Z',
  conCostos: true, tope: 100, efectivo: 100, consultarDesde: 1000, renglones: [], fotos: 0, terminada: true,
  gastado: 50, vuelto: 50, respondidos: 0, terminadaEn: '2026-12-30T14:00:00.000Z', ultimaRespuesta: null, hojas: [], ...o,
})
const panel = (e: EncargoPC) => texto(render(PanelEncargo, { props: { encargo: e, proveedorId: 1, abierto: true, encargoApi: { hoja: async () => new Blob() } } }).body)
const hoja = (id: number) => ({ id, sacadaEn: '2026-12-30T14:00:00.000Z' })

describe('PanelEncargo', () => {
  it('con una hoja o ninguna el botón dice «Leer la boleta»; con dos, cuál', () => {
    for (const hojas of [[], [hoja(1)]]) {
      expect(panel(encargo({ hojas }))).toContain('Leer la boleta')
      expect(panel(encargo({ hojas }))).not.toContain('Leer la hoja')
    }
    expect(panel(encargo({ hojas: [hoja(1), hoja(2)] }))).toContain('Leer la hoja 1')
  })
  it('sin fotos habla de quien compró; si fue el Dueño, le habla de vos', () => {
    expect(panel(encargo())).toContain('Ana no sacó la foto de la boleta.')
    const yo = panel(encargo({ comprador: 'Carlos' }))
    expect(yo).toContain('No sacaste la foto de la boleta.')
    expect(yo).not.toContain('Carlos no sacó')
  })
})

describe('TablaEncargo', () => {
  const renglon = (pesable: boolean) => ({
    id: 1, productoId: 1, nombre: 'Queso', pesable, rubro: '', motivo: null, cantidad: pesable ? 3000 : 6000, porBulto: pesable ? 1 : 6, piezas: null, ultimoCosto: 715_000,
    respuesta: { resultado: 'LLEVADO' as const, cantidad: pesable ? 3000 : 6000, porBulto: pesable ? 1 : 6, precioBulto: 715_000, reemplazo: null, hora: '2026-12-30T13:00:00.000Z' },
  })
  const tabla = (...pesables: boolean[]) => texto(render(TablaEncargo, { props: { encargo: encargo({ renglones: pesables.map((p, i) => ({ ...renglon(p), id: i })) }) } }).body)

  it('el kilo se dice «/kg» y el pie no promete packs donde hay kilos', () => {
    expect(tabla(true)).toContain('$7.150/kg')
    expect(tabla(true)).not.toContain('Los precios son por pack')
    expect(tabla(false)).toContain('Los precios son por pack.')
    expect(tabla(false, true)).toContain('Los precios son por pack; por kilo donde dice «/kg».')
  })
})
