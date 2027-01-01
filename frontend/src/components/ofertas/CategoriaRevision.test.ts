// T-NUE-159, revisión ronda 1 (C1 a C5 y A1; RF-14, RN-31, CP-135). Sin DOM: la lógica se prueba como función y el
// HTML con `render` de svelte/server; lo que solo pasa con la ficha montada se mira en el código (`?raw`).
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import { ErrorApi } from '../../lib/api'
import { mapearResultado } from '../../lib/combosApi'
import fixture from '../../lib/fixtures/resultadoOferta.json'
import type { Oferta, Participantes, ProductoAfuera } from '../../lib/ofertasApi'
import { conParticipantes, estadoVisible, sinProductos } from '../../lib/ofertasVista'
import { focoTrasSumar } from '../../lib/participantesOferta'
import hoy from '../../views/Hoy.svelte?raw'
import ficha from './FichaOferta.svelte?raw'
import PanelResultado from './PanelResultado.svelte'
import ParticipantesOferta from './ParticipantesOferta.svelte'
import lista from './ParticipantesOferta.svelte?raw'

const texto = (h: string) => h.replace(/<!--[\s\S]*?-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()

const AFUERA: ProductoAfuera = {
  productoId: 7,
  nombre: 'Yogur',
  porKilo: false,
  precioCentavos: 100_000,
  precioOfertaCentavos: 90_000,
  costoCentavos: 50_000,
  costoEstimado: false,
  margenCentavos: 40_000,
  margenPb: 4444,
  conComisionCentavos: null,
  situacion: 'VUELVE_A_CUMPLIR',
  motivo: null,
  salioEn: '2026-12-28T12:00:00.000Z',
  subioCosto: false,
}

const participantes = (participan: number, afuera: ProductoAfuera[]): Participantes => ({
  total: participan + afuera.length,
  participan,
  ultimaSalidaId: 0,
  comision: { pb: 0, medio: null, cuotasPb: 0 },
  menosDejan: [],
  masDeja: null,
  afuera,
})

describe('C1: «Sumarlo» actualiza también el estado de la oferta', () => {
  const vacia = { tipo: 'CATEGORIA', estado: 'ACTIVA', vigenciaDesde: '2026-01-01T03:00:00.000Z', vigenciaHasta: '2099-01-01T02:59:59.999Z', apagada: null, participantes: participantes(0, [AFUERA]), participan: 0, salidos: 1 } as unknown as Oferta

  it('una «Sin productos» deja de serlo y no queda con salidos viejos', () => {
    const o = conParticipantes(vacia, participantes(1, []))
    expect(sinProductos(o)).toBe(false)
    expect(o.participan).toBe(1)
    expect(o.salidos).toBe(0)
    expect(estadoVisible(o, new Date('2026-12-31T12:00:00.000Z'))).toBe('✓ Vigente')
  })

  it('salidos cuenta solo los que salieron y siguen afuera', () => {
    expect(conParticipantes(vacia, participantes(1, [AFUERA, { ...AFUERA, productoId: 8, salioEn: null, situacion: 'NUEVO' }])).salidos).toBe(1)
  })

  it('la ficha la usa al sumar', () => {
    expect(ficha).toContain('oferta = conParticipantes(oferta, p)')
  })
})

describe('C2: «Antes de la oferta» con productos por peso', () => {
  const panel = (extra: Record<string, unknown>) => {
    const resultado = mapearResultado({ ...fixture.sinComision, tipo: 'CATEGORIA', vendidas_milesimas: 212_000, dias: 6, vendidas_por_dia_milesimas: 35_333, antes_por_dia_milesimas: 20_000, ...extra })
    return texto(render(PanelResultado, { props: { estado: { tipo: 'listo', resultado } } }).body)
  }

  it('muestra el total de los mismos días, con los kilos', () => {
    const t = panel({ vendidas_gramos: 3400, antes_gramos: 1200 })
    expect(t).toContain('Vendidas en 6 días 212 u. y 3,4 kg')
    expect(t).toContain('Antes de la oferta 120 u. y 1,2 kg')
  })

  it('si antes se vendían kilos y ahora ninguno, las dos cifras siguen siendo totales', () => {
    const t = panel({ vendidas_gramos: 0, antes_gramos: 1200 })
    expect(t).toContain('Vendidas en 6 días 212 u. Antes')
    expect(t).toContain('Antes de la oferta 120 u. y 1,2 kg')
  })

  it('sin productos por peso queda por día', () => {
    expect(panel({ vendidas_gramos: 0, antes_gramos: 0 })).toContain('Antes de la oferta 20 por día')
  })
})

describe('C3 y C4: foco y botones de «Sumarlo»', () => {
  it('al sumar bien, o si ya no cumple, el foco va al encabezado; si falló, vuelve al botón', () => {
    expect(focoTrasSumar(null)).toBe('encabezado')
    expect(focoTrasSumar(new ErrorApi('no_cumple', 'x', 409))).toBe('encabezado')
    expect(focoTrasSumar(new ErrorApi('error_interno', 'x', 500))).toBe('boton')
    expect(focoTrasSumar(new Error('x'))).toBe('boton')
  })

  it('el encabezado de la lista se puede enfocar', () => {
    const h = render(ParticipantesOferta, { props: { participantes: participantes(1, [AFUERA]), descuentoPb: 1000, sumable: true, conFechas: true, alSumar: async () => {} } }).body
    expect(h).toMatch(/<h3[^>]*tabindex="-1"/)
  })

  it('con un pedido en curso se apagan todos los «Sumarlo»', () => {
    expect(lista).toContain('disabled={sumando !== null}')
  })
})

describe('D6: los importes negativos de la lista, con el menos de las láminas', () => {
  it('«Quedaría» y «comisión» llevan «−», como el porcentaje', () => {
    const a: ProductoAfuera = { ...AFUERA, situacion: 'NO_CUMPLE', motivo: 'NO_CUBRE_COMISION', margenCentavos: -5_000, margenPb: -530, conComisionCentavos: -1_639 }
    const t = texto(render(ParticipantesOferta, { props: { participantes: participantes(1, [a]), descuentoPb: 1000, sumable: false, conFechas: false, alSumar: async () => {} } }).body)
    expect(t).toContain('−$50 · −5,3 %')
    expect(t).toContain('comisión: −$16,39')
    expect(t).not.toContain('-$')
  })
})

describe('C5: las categorías no se pudieron leer', () => {
  it('se dice y se puede reintentar', () => {
    expect(ficha).toContain('<ErrorCarga mensaje="No se pudieron leer las categorías."')
    expect(ficha).toContain('onReintentar={cargarCategorias}')
    expect(ficha).not.toContain('.catch(() => {})\n  })\n\n  onDestroy')
  })
})

describe('D2: Hoy, la franja de los que salieron con el título en dos renglones', () => {
  it('el ícono va con el primer renglón, sin mover las otras franjas', () => {
    expect(hoy).toContain("testid: 'hoy-aviso-salidas', iconoArriba: true")
    expect(hoy.match(/iconoArriba: true/g)).toHaveLength(1)
    expect(hoy).toContain("a.iconoArriba ? 'items-start' : 'items-center'")
  })
})

describe('A1: una categoría vencida', () => {
  it('ofrece «Repetir la oferta» como los otros tipos, sin «Guardar»', () => {
    expect(ficha).toContain('{:else if oferta !== null && yaTermino(oferta, ahora)}')
  })
})
