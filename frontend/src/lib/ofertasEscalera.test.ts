// T-NUE-158, tanda 3: oferta por escalera en la pantalla de la PC. RF-14, RN-31, RN-18, CP-133, CP-143.
// Textos de las láminas P-Oferta-escalera-*, C-Busqueda/Consultor-escalera y C-Descuento-oferta-bajo-margen.
//
// Contrato que asumen estas pruebas (además del JSON de `02-plan.md`, «Contrato de la API»):
//   ofertasApi: TipoOferta suma 'ESCALERA'; interface Escalon { cantidadDesde; precioCentavos }; Oferta.escalones: Escalon[]
//     ([] si no viene); EvaluacionOferta.escalones?: EscalonEvaluado[] { cantidadDesde, precioCentavos, margenCentavos,
//     margenPb, cumplePiso, precioMinimoCentavos, vecesDecimas }
//   combosApi: ResultadoOferta.tipo suma 'ESCALERA'; ticketsPorEscalon: { cantidadDesde, tickets }[]
//   ofertasVista: FormOferta.escalones: EscalonForm[] = { cantidad: string; precio: string }[];
//     erroresEscalones(escalones, precioNormalCentavos|null): { escalon: number|null; campo: 'cantidad_desde'|
//     'precio_centavos'|null; mensaje }[]; rotuloEscalon(cantidadDesde, ultimo); textoVeces(decimas|null);
//     textoGanasEscalon(margenCentavos, margenPb); textoGanaLista(o: Oferta)
//   precioOferta: PrecioOferta.escalera?: { cantidadDesde; precioCentavos }; textoPorCantidad la dice si no hay por cantidad
//   consultorFichaApi: tramosOferta(texto): string[]
//   ajustePrevia: previa() suma ofertaBajoMargen: string[]; textoBajoMargen(nombres): { titulo; texto } | null
//   fichaProductoApi: oferta.escalones
import { describe, expect, it, vi } from 'vitest'
import { crearApi } from './api'
import { crearClientePreviaAjuste, textoBajoMargen } from './ajustePrevia'
import { crearClienteCombosApi, mapearResultado } from './combosApi'
import { tramosOferta } from './consultorFichaApi'
import { crearClienteFichaProducto } from './fichaProductoApi'
import fixtureOferta from './fixtures/oferta.json'
import resultados from './fixtures/resultadoOferta.json'
import { ordenarTicket } from './lineaTicket'
import { mapearEvaluacion, mapearOferta } from './ofertasApi'
import {
  TEXTO_TIPO,
  cuerpoOferta,
  erroresEscalones,
  erroresOferta,
  formDesdeOferta,
  formNuevo,
  listoParaSimular,
  rotuloEscalon,
  textoGanaLista,
  textoGanasEscalon,
  textoVeces,
  type FormOferta,
} from './ofertasVista'
import { mapearPrecioOferta, textoPorCantidad } from './precioOferta'
import { vistaResultado, type VistaResultado } from './resultadoOferta'
import type { ItemTicket } from './ticket'

const json = (cuerpo: unknown): Response => new Response(JSON.stringify(cuerpo), { status: 200, headers: { 'Content-Type': 'application/json' } })
const apiCon = (cuerpo: unknown) => crearApi({ fetch: vi.fn<typeof fetch>(async () => json(cuerpo)) })

// RF-14: láminas P-Oferta-escalera-*: Leche a $1.850 (costo $1.380), 2 a $1.750, 3 a $1.650 y 6 o más a $1.490.
const ESCALONES_WIRE = [
  { cantidad_desde: 2, precio_centavos: 175_000 },
  { cantidad_desde: 3, precio_centavos: 165_000 },
  { cantidad_desde: 6, precio_centavos: 149_000 },
]
const EVALUADO_6 = {
  cantidad_desde: 6,
  precio_centavos: 149_000,
  margen_centavos: 11_000,
  margen_pb: 797,
  cumple_piso: false,
  precio_minimo_centavos: 151_800,
  veces_decimas: 43,
}
const base = fixtureOferta.oferta
const ofertaWire = {
  ...base,
  tipo: 'ESCALERA',
  precio_centavos: null,
  cantidad_minima: null,
  escalones: ESCALONES_WIRE,
  evaluacion: { ...base.evaluacion, margen_centavos: 11_000, margen_pb: 797, escalones: [EVALUADO_6] },
}

describe('RF-14: lo que llega de la API', () => {
  it('la oferta de tipo ESCALERA trae sus escalones en camelCase', () => {
    const o = mapearOferta(ofertaWire)
    expect(o.tipo).toBe('ESCALERA')
    expect(o.precioCentavos).toBeNull()
    expect(o.escalones).toEqual([
      { cantidadDesde: 2, precioCentavos: 175_000 },
      { cantidadDesde: 3, precioCentavos: 165_000 },
      { cantidadDesde: 6, precioCentavos: 149_000 },
    ])
  })

  it('en los demás tipos no hay escalones', () => {
    expect(mapearOferta({ ...base, escalones: [] }).escalones).toEqual([])
    expect(mapearOferta(base).escalones).toEqual([])
  })

  it('un precio de escalón que no es entero se rechaza', () => {
    expect(() => mapearOferta({ ...ofertaWire, escalones: [{ cantidad_desde: 2, precio_centavos: 1.5 }] })).toThrow()
  })

  it('RN-31: la evaluación por escalón, con margen_pb y veces_decimas nulos', () => {
    const ev = mapearEvaluacion({ ...base.evaluacion, escalones: [EVALUADO_6, { ...EVALUADO_6, margen_pb: null, veces_decimas: null }] })
    expect(ev.escalones?.[0]).toEqual({
      cantidadDesde: 6,
      precioCentavos: 149_000,
      margenCentavos: 11_000,
      margenPb: 797,
      cumplePiso: false,
      precioMinimoCentavos: 151_800,
      vecesDecimas: 43,
    })
    expect(ev.escalones?.[1]).toMatchObject({ margenPb: null, vecesDecimas: null })
  })

  it('RF-85: el resultado trae los tickets por escalón y los muestra en un renglón', () => {
    const r = mapearResultado({
      ...resultados.sinComision,
      tipo: 'ESCALERA',
      tickets_por_escalon: [
        { cantidad_desde: 1, tickets: 38 },
        { cantidad_desde: 2, tickets: 24 },
        { cantidad_desde: 3, tickets: 13 },
      ],
    })
    expect(r.tipo).toBe('ESCALERA')
    expect(r.ticketsPorEscalon).toEqual([
      { cantidadDesde: 1, tickets: 38 },
      { cantidadDesde: 2, tickets: 24 },
      { cantidadDesde: 3, tickets: 13 },
    ])
    const vista = vistaResultado(r) as VistaResultado
    expect(vista.filas).toContainEqual(expect.objectContaining({ rotulo: 'Tickets que llevaron 1 · 2 · 3 o más', valor: '38 · 24 · 13' }))
  })

  it('en los demás tipos no hay renglón de tickets', () => {
    const vista = vistaResultado(mapearResultado(resultados.sinComision)) as VistaResultado
    expect(vista.filas.some((f) => f.rotulo.startsWith('Tickets'))).toBe(false)
    expect(crearClienteCombosApi(apiCon({}))).toBeDefined()
  })

  it('la ficha del producto no muestra $0: precio null y sus escalones', async () => {
    const api = apiCon({
      vendido_mes_milesimas: 0,
      ultima_compra: null,
      oferta_vigente: { id: 1, titulo: 'Leche por escalera', precio_centavos: null, hasta: '2027-01-05T02:59:59.999Z', escalones: ESCALONES_WIRE.slice(0, 1) },
    })
    const r = await crearClienteFichaProducto(api).ventasYOferta(1)
    expect(r.oferta).toMatchObject({ precioCentavos: null, escalones: [{ cantidadDesde: 2, precioCentavos: 175_000 }] })
  })
})

describe('RF-14: el precio a la vista en la caja y el consultor', () => {
  const escalera = { oferta_id: 1, cantidad_desde: 2, precio_centavos: 175_000 }

  it('«2 o más: $1.750 c/u» donde va «2 por $5.800»', () => {
    const p = mapearPrecioOferta({ oferta_escalera: escalera })
    expect(p.escalera).toEqual({ cantidadDesde: 2, precioCentavos: 175_000 })
    expect(textoPorCantidad(p)).toBe('2 o más: $1.750 c/u')
  })

  it('si hay por cantidad y escalera, se muestra la de por cantidad', () => {
    const p = mapearPrecioOferta({ oferta_cantidad: { oferta_id: 2, cantidad: 2, precio_centavos: 350_000 }, oferta_escalera: escalera })
    expect(textoPorCantidad(p)).toBe('2 por $3.500')
  })

  it('sin escalera no dice nada', () => {
    expect(textoPorCantidad(mapearPrecioOferta({ oferta_escalera: null }))).toBeNull()
  })

  it('el consultor parte la frase en un renglón por escalón', () => {
    expect(tramosOferta('2 o más: $1.750 c/u · 3 o más: $1.650 c/u hasta el 05/01')).toEqual(['2 o más: $1.750 c/u', '3 o más: $1.650 c/u hasta el 05/01'])
    expect(tramosOferta('2 × $5.800 hasta el 31/12')).toEqual(['2 × $5.800 hasta el 31/12'])
  })
})

describe('RF-14 RN-31: la ficha', () => {
  const form = (p: Partial<FormOferta> = {}): FormOferta => ({
    ...formNuevo(1000, '2026-12-31'),
    titulo: 'Leche por escalera',
    tipo: 'ESCALERA',
    hasta: '2027-01-05',
    items: [{ productoId: 7, tipoProducto: 'NORMAL', cantidad: '1', rol: 'ITEM' }],
    escalones: [
      { cantidad: '2', precio: '900' },
      { cantidad: '3', precio: '760' },
    ],
    ...p,
  })

  // T-NUE-159 sumó «Por categoría» al final y T-NUE-160, «Por monto».
  it('el selector tiene la escalera entre «Por cantidad» y «Combo», sin sorteos', () => {
    expect(Object.values(TEXTO_TIPO)).toEqual(['Precio', 'Por cantidad', 'Escalera', 'Combo', 'Venta cruzada', 'Por categoría', 'Por monto'])
  })

  it('una oferta nueva arranca sin escalones', () => {
    expect(formNuevo(1000, '2026-12-31').escalones).toEqual([])
  })

  it('CP-133: el cuerpo lleva los escalones en centavos, sin precio ni cantidad mínima', () => {
    const c = cuerpoOferta(form())
    expect(c).toMatchObject({
      tipo: 'ESCALERA',
      escalones: [
        { cantidad_desde: 2, precio_centavos: 90_000 },
        { cantidad_desde: 3, precio_centavos: 76_000 },
      ],
      items: [{ producto_id: 7, cantidad_milesimas: 1000, rol: 'ITEM' }],
    })
    expect(c).not.toHaveProperty('precio_centavos')
    expect(c).not.toHaveProperty('cantidad_minima')
    expect(c).not.toHaveProperty('descuento_centavos')
  })

  it('en un grupo va grupo_precio_id; los demás tipos no mandan escalones', () => {
    expect(cuerpoOferta(form({ grupo: { id: 4, nombre: 'Leche', cantidadProductos: 2 } }))).toMatchObject({ grupo_precio_id: 4 })
    expect(cuerpoOferta(form({ tipo: 'PRECIO', precio: '900' }))).not.toHaveProperty('escalones')
  })

  it('una oferta guardada vuelve al formulario con sus escalones', () => {
    expect(formDesdeOferta(mapearOferta(ofertaWire)).escalones).toEqual([
      { cantidad: '2', precio: expect.stringMatching(/^1\.?750/) },
      { cantidad: '3', precio: expect.stringMatching(/^1\.?650/) },
      { cantidad: '6', precio: expect.stringMatching(/^1\.?490/) },
    ])
  })

  it('lista para simular con un escalón completo; no sin escalones ni con errores', () => {
    expect(listoParaSimular(form())).toBe(true)
    expect(listoParaSimular(form({ escalones: [] }))).toBe(false)
    expect(listoParaSimular(form({ escalones: [{ cantidad: '1', precio: '900' }] }))).toBe(false)
  })

  it('sin escalones, guardar dice «Agregá al menos un escalón.» y no pide el precio suelto', () => {
    const e = erroresOferta(form({ escalones: [] }), 'pesos')
    expect(e.map((x) => x.mensaje)).toContain('Agregá al menos un escalón.')
    expect(e.some((x) => x.campo === 'precio')).toBe(false)
    expect(erroresOferta(form(), 'pesos')).toEqual([])
  })

  const e = (cantidad: string, precio: string) => ({ cantidad, precio })
  const NORMAL = 185_000

  it('los escalones correctos no tienen errores, tampoco sin precio normal', () => {
    const tres = [e('2', '1750'), e('3', '1650'), e('6', '1490')]
    expect(erroresEscalones(tres, NORMAL)).toEqual([])
    expect(erroresEscalones(tres, null)).toEqual([])
  })

  it('sin escalones y con más de tres', () => {
    expect(erroresEscalones([], NORMAL)).toEqual([{ escalon: null, campo: null, mensaje: 'Agregá al menos un escalón.' }])
    const cuatro = [e('2', '1750'), e('3', '1650'), e('4', '1600'), e('6', '1490')]
    expect(erroresEscalones(cuatro, NORMAL).map((x) => x.mensaje)).toContain('Hasta 3 escalones.')
  })

  it.each([
    ['cantidad 1', [e('1', '1750')], 0, 'cantidad_desde', 'Cada escalón va desde 2 unidades.'],
    ['cantidad vacía', [e('', '1750')], 0, 'cantidad_desde', 'Cada escalón va desde 2 unidades.'],
    ['cantidad repetida', [e('2', '1750'), e('2', '1650')], 1, 'cantidad_desde', 'Cada escalón tiene que pedir más unidades que el anterior.'],
    ['precio que no baja', [e('3', '1650'), e('6', '1700')], 1, 'precio_centavos', 'Cada escalón tiene que ser más barato que el anterior.'],
    ['precio igual al anterior', [e('3', '1650'), e('6', '1650')], 1, 'precio_centavos', 'Cada escalón tiene que ser más barato que el anterior.'],
    ['precio igual al normal', [e('2', '1850')], 0, 'precio_centavos', 'El precio de cada escalón tiene que ser menor al normal ($1.850).'],
  ] as const)('%s: el error va en su celda con el texto del contrato', (_n, escalones, escalon, campo, mensaje) => {
    expect(erroresEscalones([...escalones], NORMAL)).toEqual([{ escalon, campo, mensaje }])
  })

  it('un precio vacío o en $0 marca la celda del precio', () => {
    for (const precio of ['', '0']) {
      expect(erroresEscalones([e('2', precio)], NORMAL)).toEqual([expect.objectContaining({ escalon: 0, campo: 'precio_centavos' })])
    }
  })

  it('«o más» solo en el último escalón', () => {
    expect([rotuloEscalon(1, false), rotuloEscalon(2, false), rotuloEscalon(6, true)]).toEqual(['1', '2', '6 o más'])
  })

  it('RN-31: «veces más»', () => {
    expect(textoVeces(43)).toBe('4,3 veces más')
    expect(textoVeces(13)).toBe('1,3 veces más')
    expect(textoVeces(50)).toBe('5 veces más')
    expect(textoVeces(null)).toBe('—')
  })

  it('«Ganás» con el porcentaje truncado a un decimal, nunca redondeado', () => {
    expect(textoGanasEscalon(11_000, 797)).toBe('$110 · 7,9 %')
    expect(textoGanasEscalon(37_000, 2681)).toBe('$370 · 26,8 %')
    expect(textoGanasEscalon(6_000, 857)).toBe('$60 · 8,5 %')
    expect(textoGanasEscalon(20_000, 2000)).toBe('$200 · 20 %')
    expect(textoGanasEscalon(11_000, null)).toBe('$110')
  })

  // Hallazgo D2: redondea hacia abajo también bajo cero; truncando hacia cero mostraría más margen del que hay.
  it('«Ganás» negativo: nunca muestra más margen del que hay', () => {
    expect(textoGanasEscalon(-5_000, -795)).toBe('−$50 · −8 %')
    expect(textoGanasEscalon(-5_000, -790)).toBe('−$50 · −7,9 %')
    expect(textoGanasEscalon(-100, -5)).toBe('−$1 · −0,1 %')
    expect(textoGanasEscalon(5_000, 795)).toBe('$50 · 7,9 %')
  })

  it('en la lista, «Ganás» es el del escalón que menos deja; los otros tipos no cambian', () => {
    expect(textoGanaLista(mapearOferta(ofertaWire))).toBe('7,9 %')
    const precio = mapearOferta({ ...base, evaluacion: { ...base.evaluacion, margen_pb: 825 } })
    expect(textoGanaLista(precio)).toBe('8,25 %')
  })
})

describe('RN-18 CP-143: el ticket', () => {
  const linea = (id: number): ItemTicket => ({
    id, productoId: id, tipo: 'PRODUCTO', descripcion: `ítem ${id}`, cantidadMilesimas: 3000, unidadesPorPack: 1, precioUnitarioCentavos: 100_000, importeCentavos: 300_000,
  })
  const ajuste = (id: number, de: number): ItemTicket => ({
    ...linea(id), tipo: 'AJUSTE', productoId: null, descripcion: 'Leche por escalera', cantidadMilesimas: 1000, itemAjustadoId: de,
    ofertaId: 9, ofertaTipo: 'ESCALERA', importeCentavos: -30_000, precioUnitarioCentavos: -30_000,
  })

  it('el descuento de un grupo en dos renglones se muestra una sola vez, sumado, debajo de la última', () => {
    const r = ordenarTicket([linea(1), ajuste(2, 1), linea(3), ajuste(4, 3)])
    expect(r.map((x) => x.id)).toEqual([1, 3, 2])
    expect(r[2]).toMatchObject({ importeCentavos: -60_000, descripcion: 'Leche por escalera' })
  })
})

describe('RN-31: el aviso del descuento a mano', () => {
  const pedido = { tipo: 'DESCUENTO', alcance: 'TOTAL', modo: 'PORCENTAJE', valor: 2000 } as const
  const wire = { total_actual_centavos: 180_000, ajuste_centavos: -36_000, total_nuevo_centavos: 144_000 }

  it('la previa trae los productos que quedan bajo el margen; sin la clave, ninguno', async () => {
    const con = await crearClientePreviaAjuste(apiCon({ ...wire, oferta_bajo_margen: ['Leche La Serenísima 1 L'] })).previa(pedido)
    expect(con.ofertaBajoMargen).toEqual(['Leche La Serenísima 1 L'])
    expect((await crearClientePreviaAjuste(apiCon(wire)).previa(pedido)).ofertaBajoMargen).toEqual([])
  })

  const TEXTO = 'Con este descuento queda por debajo del margen mínimo.'
  it.each([
    [['Leche'], 'Leche ya está en oferta.'],
    [['Leche', 'Yerba'], 'Leche y Yerba ya están en oferta.'],
    [['Leche', 'Yerba', 'Fideos'], 'Leche y 2 más ya están en oferta.'],
    [['Leche', 'Yerba', 'Fideos', 'Arroz'], 'Leche y 3 más ya están en oferta.'],
  ])('con %j dice «%s»', (nombres, titulo) => {
    expect(textoBajoMargen(nombres)).toEqual({ titulo, texto: TEXTO })
  })

  it('sin productos no hay aviso', () => {
    expect(textoBajoMargen([])).toBeNull()
  })
})
