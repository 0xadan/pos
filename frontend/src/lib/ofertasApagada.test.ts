// T-NUE-157, tanda 3: la oferta que se apaga sola bajo el costo. RN-25, CP-150, HU-11 @PC-5.
// Textos de las láminas P-Ofertas-apagadas-*, P-Oferta-apagada* e I-Hoy-*apagada* (propuesta 0192).
//
// Contrato que asumen estas pruebas:
//   ofertasApi: interface Apagada { motivo: 'SUBIO_COSTO'|'BAJO_COSTO'; desde; productoNombre: string|null;
//     grupo: boolean; costoCentavos; precioCentavos; porKilo: boolean; cartelSacado: boolean }
//     Oferta.apagada: Apagada|null; AlertaOferta.apagada: boolean; EvaluacionOferta.bajoCosto: boolean
//   cartelesApi: AvisoCartel suma tipo: 'TERMINADA'|'APAGADA' y apagada: Apagada|null (mapeada a camelCase);
//     impreso_en: string|null
//   ofertasVista: motivoApagada(a: Apagada): string; estadoVisible, filtrar, marca, vencePronto
//   hoyVista: avisosDeCartel(avisos, hoy) — apagadas primero y una por una; el agrupado es solo de terminadas
import { describe, expect, it, vi } from 'vitest'
import { crearApi } from './api'
import { crearClienteCarteles, type AvisoCartel } from './cartelesApi'
import fixture from './fixtures/oferta.json'
import { resumenTerminan } from './hoyTerminan'
import { avisosDeCartel } from './hoyVista'
import { crearClienteOfertasApi, mapearEvaluacion, mapearOferta, type Apagada, type Oferta } from './ofertasApi'
import { estadoVisible, filtrar, marca, motivoApagada, vencePronto, vigentes } from './ofertasVista'

const AHORA = new Date('2026-12-31T15:00:00.000Z')
const HOY = '2026-12-31'
const ESTADO = 'Apagada sola: bajo el costo'

// CP-150: oferta a $1.650 con el costo que pasa de $1.380 a $1.700.
const WIRE = {
  motivo: 'SUBIO_COSTO',
  desde: '2026-12-31T14:00:00.000Z',
  producto_nombre: 'Galletitas Oreo 118 g',
  grupo: false,
  costo_centavos: 170_000,
  precio_centavos: 165_000,
  por_kilo: false,
  cartel_sacado: false,
}
const APAGADA: Apagada = {
  motivo: 'SUBIO_COSTO',
  desde: '2026-12-31T14:00:00.000Z',
  productoNombre: 'Galletitas Oreo 118 g',
  grupo: false,
  costoCentavos: 170_000,
  precioCentavos: 165_000,
  porKilo: false,
  cartelSacado: false,
}
const apagada = (p: Partial<Apagada> = {}): Apagada => ({ ...APAGADA, ...p })

const base = fixture.oferta
const oferta = (p: Partial<Oferta> = {}): Oferta => ({
  ...mapearOferta(base),
  estado: 'ACTIVA',
  vigenciaDesde: '2026-12-12T03:00:00.000Z',
  vigenciaHasta: '2027-01-01T02:59:59.999Z',
  vigente: true,
  apagada: null,
  ...p,
})
const apagadaHoy = (p: Partial<Oferta> = {}): Oferta => oferta({ id: 7, vigente: false, apagada: APAGADA, ...p })

const json = (cuerpo: unknown): Response => new Response(JSON.stringify(cuerpo), { status: 200, headers: { 'Content-Type': 'application/json' } })
const fetchCon = (cuerpo: unknown) => vi.fn<typeof fetch>(async () => json(cuerpo))

describe('RN-25 CP-150: lo que llega de la API', () => {
  it('la oferta trae apagada en camelCase, o null', () => {
    expect(mapearOferta({ ...base, vigente: false, apagada: WIRE }).apagada).toEqual(APAGADA)
    expect(mapearOferta({ ...base, apagada: null }).apagada).toBeNull()
    expect(mapearOferta({ ...base, vigente: false, apagada: { ...WIRE, producto_nombre: null } }).apagada?.productoNombre).toBeNull()
  })

  it('las alertas dicen si está apagada', async () => {
    const [a] = fixture.alertas.alertas
    const ft = fetchCon({ alertas: [{ ...a, apagada: true }, { ...a, oferta_id: 13, apagada: false }] })
    const r = await crearClienteOfertasApi(crearApi({ fetch: ft })).alertas()
    expect(r.map((x) => x.apagada)).toEqual([true, false])
  })

  it('la evaluación dice si queda bajo el costo', () => {
    const ev = fixture.alertas.alertas[0].evaluacion
    expect(mapearEvaluacion({ ...ev, bajo_costo: true }).bajoCosto).toBe(true)
    expect(mapearEvaluacion({ ...ev, bajo_costo: false }).bajoCosto).toBe(false)
  })

  it('colgados y sacados traen el tipo y el apagado', async () => {
    const aviso = { oferta_id: 7, titulo: 'Oreo', tipo: 'APAGADA', impreso_en: null, termino_en: WIRE.desde, termino_dia: HOY, apagada: WIRE }
    const ft = fetchCon({ avisos: [aviso] })
    const c = crearClienteCarteles(crearApi({ fetch: ft }), ft)
    for (const l of [await c.colgados(), await c.sacados([1])]) {
      expect(l).toHaveLength(1)
      expect(l[0]).toMatchObject({ oferta_id: 7, tipo: 'APAGADA' })
      expect(l[0].apagada).toEqual(APAGADA)
    }
  })
})

describe('RN-25: el motivo del aviso', () => {
  it.each<[string, Partial<Apagada>, string]>([
    ['un solo producto (CP-150)', {}, 'Subió el costo a $1.700'],
    ['grupo: nombra el producto', { grupo: true, productoNombre: 'Yogur Ser durazno 190 g', costoCentavos: 95_000 }, 'Subió el costo de Yogur Ser durazno 190 g a $950'],
    ['combo o cruzada: el conjunto', { productoNombre: null, costoCentavos: 1_330_080 }, 'Subió el costo de todo junto a $13.300,80'],
    ['por kilo', { porKilo: true, costoCentavos: 920_000 }, 'Subió el costo del kilo a $9.200'],
    ['grupo por kilo', { porKilo: true, grupo: true, productoNombre: 'Queso cremoso', costoCentavos: 920_000 }, 'Subió el costo del kilo de Queso cremoso a $9.200'],
    ['ya estaba bajo el costo', { motivo: 'BAJO_COSTO', costoCentavos: 198_000 }, 'Quedó por debajo del costo ($1.980)'],
    ['ya estaba, el conjunto', { motivo: 'BAJO_COSTO', productoNombre: null, costoCentavos: 215_000 }, 'Quedó por debajo del costo de todo junto ($2.150)'],
  ])('%s', (_, p, texto) => {
    expect(motivoApagada(apagada(p))).toBe(texto)
  })
})

describe('RN-25 CP-150: la fila y los filtros', () => {
  it('el estado de la fila es «Apagada sola: bajo el costo»', () => {
    expect(estadoVisible(apagadaHoy(), AHORA)).toBe(ESTADO)
    expect(estadoVisible(apagadaHoy({ vigenciaDesde: '2027-01-05T03:00:00.000Z', vigenciaHasta: '2027-01-20T02:59:59.999Z' }), AHORA)).toBe(ESTADO)
    expect(estadoVisible(apagadaHoy({ estado: 'FINALIZADA' }), AHORA)).toBe('Terminada')
    expect(estadoVisible(oferta(), AHORA)).toBe('✓ Vigente')
  })

  it('no cuenta en «Vigentes», «Vencen pronto» ni «Bajo tu margen»; sigue en «Todas»', () => {
    const l = [oferta({ id: 1 }), apagadaHoy()]
    const ids = (x: Oferta[]) => x.map((o) => o.id)
    expect(ids(vigentes(l, AHORA))).toEqual([1])
    expect(ids(filtrar(l, 'activas', [], AHORA))).toEqual([1])
    expect(ids(filtrar(l, 'bajo-piso', [1, 7], AHORA))).toEqual([1])
    expect(ids(filtrar(l, 'terminadas', [], AHORA))).toEqual([])
    expect(ids(filtrar(l, 'todas', [], AHORA))).toEqual([1, 7])
    expect(vencePronto(apagadaHoy(), AHORA)).toBe(false)
    expect(marca(apagadaHoy(), [7])).not.toBe('bajo-piso')
  })

  it('Hoy no la anuncia entre las que terminan', () => {
    expect(resumenTerminan([apagadaHoy()], AHORA)).toBeNull()
  })
})

describe('RN-25 CP-150: los avisos de «Sacá el cartel»', () => {
  const comun = { impreso_en: '2026-12-15T12:00:00.000Z', termino_en: '2026-12-30T14:00:00.000Z', termino_dia: '2026-12-30' }
  const terminada = (oferta_id: number, titulo: string): AvisoCartel => ({ oferta_id, titulo, ...comun, tipo: 'TERMINADA', apagada: null })
  const sola = (oferta_id: number, titulo: string, p: Partial<Apagada> = {}): AvisoCartel => ({ oferta_id, titulo, ...comun, impreso_en: null, tipo: 'APAGADA', apagada: apagada(p) })
  const renglon = (oferta_id: number, titulo: string, detalle: string) => ({ clave: `cartel-${oferta_id}`, titulo: `Sacá el cartel de ${titulo}.`, detalle, boton: 'Ya lo saqué', ofertaIds: [oferta_id] })

  it('dice el motivo y que la caja cobra el precio normal', () => {
    expect(avisosDeCartel([sola(7, 'Galletitas Oreo 118 g a $1.650')], HOY)).toEqual([
      renglon(7, 'Galletitas Oreo 118 g a $1.650', 'Subió el costo a $1.700: se apagó sola y la caja cobra el precio normal.'),
    ])
    expect(avisosDeCartel([sola(8, 'Fernet + Coca', { motivo: 'BAJO_COSTO', productoNombre: null, costoCentavos: 1_330_080 })], HOY)[0].detalle).toBe(
      'Quedó por debajo del costo de todo junto ($13.300,80): se apagó sola y la caja cobra el precio normal.',
    )
  })

  it('las apagadas van primero y una por una; el agrupado junta solo terminadas', () => {
    const terminadas = [terminada(1, 'Sidra'), terminada(2, 'Turrón'), terminada(3, 'Budín'), terminada(4, 'Jugo')]
    const r = avisosDeCartel([terminadas[0], sola(7, 'Oreo'), ...terminadas.slice(1), sola(8, 'Fernet')], HOY)
    expect(r.map((x) => x.ofertaIds)).toEqual([[7], [8], [1, 2, 3, 4]])
    expect(r[2]).toMatchObject({ titulo: 'Sacá los carteles de 4 ofertas.', detalle: 'Sidra, Turrón, Budín y Jugo.', boton: 'Ya los saqué' })
  })

  it('cuatro apagadas no se agrupan', () => {
    const r = avisosDeCartel([1, 2, 3, 4].map((i) => sola(i, `O${i}`)), HOY)
    expect(r.map((x) => x.ofertaIds)).toEqual([[1], [2], [3], [4]])
  })

  it('con pocas terminadas, cada una con su texto de siempre y después de las apagadas', () => {
    const r = avisosDeCartel([terminada(1, 'Sidra'), sola(7, 'Oreo')], HOY)
    expect(r.map((x) => x.ofertaIds)).toEqual([[7], [1]])
    expect(r[1].detalle).toBe('Terminó ayer. La caja ya cobra el precio normal.')
  })
})
