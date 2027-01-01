// T-NUE-159, tanda 3: oferta por categoría en la pantalla de la PC. RF-14, RN-31, RN-18, CP-134, CP-135.
// Textos de las láminas P-Oferta-categoria-*, P-Ofertas-categoria-avisos e I-Hoy-oferta-categoria (`laminas.md`).
//
// Contrato que asumen estas pruebas (además del «Contrato de la API» de `02-plan.md`):
//   ofertasApi: TipoOferta suma 'CATEGORIA'; Oferta.categoria {id,nombre}|null; Oferta.participantes Participantes|null;
//     Oferta.participan?, Oferta.salidos? (lista); Simulacion.participantes; cliente: salidas(): SalidaOferta[]
//     {ofertaId,titulo,porCosto,productos}, salidasVistas(ofertaId, hastaId), aceptarParticipante(ofertaId, productoId): Participantes
//   participantesOferta (nuevo): textoMotivo(a), textoFechaSalida(a), puedeSumarse(a), textoCuentaAfuera(p),
//     renglonesComision(p): {rotulo,valor}[], avisoSalida(s): {titulo,detalle,boton}, campoDeErrorCategoria(e)
//   ofertasVista: FormOferta.categoriaId: number|null (el porcentaje va en descuentoPct)
//   resultadoOferta: textoVendidas(milesimas, gramos)
//   hoyVista: avisosDeSalidas(salidas): {clave,titulo,detalle,boton,ofertaId}[]; AvisoCartel.tipo suma 'SIN_PRODUCTOS'
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { ROTULOS_ACCION } from './auditoriaVista'
import type { AvisoCartel } from './cartelesApi'
import { mapearResultado } from './combosApi'
import { renglonesFicha, tramosOferta } from './consultorFichaApi'
import { crearClienteFichaProducto } from './fichaProductoApi'
import fixtureOferta from './fixtures/oferta.json'
import resultados from './fixtures/resultadoOferta.json'
import { FLAN, LACTEOS, MANTECA_SANCOR, MARTONA, OFERTA_CATEGORIA_WIRE, PARTICIPANTES_WIRE, QUESO, YOGUR } from './fixtures/ofertaCategoria'
import { avisosDeCartel, avisosDeSalidas } from './hoyVista'
import { crearClienteOfertasApi, mapearOferta, type Oferta } from './ofertasApi'
import {
  TEXTO_TIPO,
  cuerpoOferta,
  erroresOferta,
  estadoVisible,
  formDesdeOferta,
  formNuevo,
  listoParaSimular,
  textoGanaLista,
  vigentes,
  type FormOferta,
} from './ofertasVista'
import { avisoSalida, campoDeErrorCategoria, puedeSumarse, renglonesComision, textoCuentaAfuera, textoFechaSalida, textoMotivo } from './participantesOferta'
import { textoVendidas } from './resultadoOferta'

const json = (cuerpo: unknown): Response => new Response(JSON.stringify(cuerpo), { status: 200, headers: { 'Content-Type': 'application/json' } })
const apiCon = (cuerpo: unknown) => {
  const f = vi.fn<typeof fetch>(async () => json(cuerpo))
  return { f, api: crearApi({ fetch: f }) }
}

const categoria = (p: Record<string, unknown> = {}): Oferta => mapearOferta({ ...OFERTA_CATEGORIA_WIRE, ...p })
const participantes = (p: Record<string, unknown> = {}) => categoria({ participantes: { ...PARTICIPANTES_WIRE, ...p } }).participantes!
const afuera = (wire: Record<string, unknown>) => participantes({ afuera: [wire] }).afuera[0]

describe('RF-14: lo que llega de la API', () => {
  it('la oferta por categoría trae categoría y participantes en camelCase', () => {
    const o = categoria()
    expect(o.tipo).toBe('CATEGORIA')
    expect(o.categoria).toEqual(LACTEOS)
    expect(o.descuentoPb).toBe(1000)
    expect(o.participantes).toMatchObject({
      total: 24,
      participan: 18,
      ultimaSalidaId: 345,
      comision: { pb: 630, medio: 'TARJETA', cuotasPb: 1800 },
    })
    expect(o.participantes!.menosDejan[0]).toEqual({
      productoId: 9,
      nombre: 'Manteca La Serenísima 200 g',
      porKilo: false,
      precioCentavos: 320_000,
      precioOfertaCentavos: 288_000,
      costoCentavos: 260_000,
      margenCentavos: 28_000,
      margenPb: 1076,
      conComisionCentavos: 9_856,
    })
    expect(o.participantes!.masDeja).toMatchObject({ nombre: 'Postre Serenito 100 g', margenPb: 3064 })
  })

  it('RN-31: cada producto de afuera trae situación, motivo, fecha de salida y sus marcas', () => {
    const a = categoria().participantes!.afuera
    expect(a[0]).toMatchObject({ situacion: 'NO_CUMPLE', motivo: 'NO_CUBRE_COMISION', salioEn: '2026-12-20T15:00:00.000Z', subioCosto: true, costoEstimado: false })
    expect(a[2]).toMatchObject({ motivo: 'SIN_COSTO', costoEstimado: true, costoCentavos: 170_000, margenCentavos: 46_000, margenPb: 2705, conComisionCentavos: 32_392 })
    expect(a[3]).toMatchObject({ porKilo: true, costoCentavos: null, margenCentavos: null, margenPb: null, conComisionCentavos: null })
    expect(a[4]).toMatchObject({ situacion: 'NUEVO', motivo: null, salioEn: null })
  })

  it('en los demás tipos no hay categoría ni participantes', () => {
    const o = mapearOferta(fixtureOferta.oferta)
    expect(o.categoria).toBeNull()
    expect(o.participantes).toBeNull()
  })

  it('un importe con decimales se rechaza, no se redondea (RNF-12)', () => {
    expect(() => participantes({ menos_dejan: [{ ...PARTICIPANTES_WIRE.menos_dejan[0], margen_centavos: 1.5 }] })).toThrow()
  })

  it('sin comisión cargada, el medio llega en null', () => {
    expect(participantes({ comision: { pb: 0, medio: null, cuotas_pb: 0 } }).comision).toEqual({ pb: 0, medio: null, cuotasPb: 0 })
  })

  it('la lista trae cuántos participan y cuántos salieron', async () => {
    const { api } = apiCon({ ofertas: [{ ...OFERTA_CATEGORIA_WIRE, participantes: null, participan: 18, salidos: 1 }] })
    const [o] = await crearClienteOfertasApi(api).listar()
    expect(o).toMatchObject({ categoria: LACTEOS, participan: 18, salidos: 1 })
  })

  it('«salidas», marcarlas como vistas y «Sumarlo» usan las rutas del contrato', async () => {
    const s = apiCon({ salidas: [{ oferta_id: 12, titulo: 'Lácteos 10 % menos', por_costo: true, productos: ['Manteca Sancor 100 g'] }] })
    expect(await crearClienteOfertasApi(s.api).salidas()).toEqual([{ ofertaId: 12, titulo: 'Lácteos 10 % menos', porCosto: true, productos: ['Manteca Sancor 100 g'] }])
    expect(String(s.f.mock.calls[0][0])).toBe('/api/ofertas/salidas')

    const v = apiCon({})
    await crearClienteOfertasApi(v.api).salidasVistas(12, 345)
    expect(String(v.f.mock.calls[0][0])).toBe('/api/ofertas/12/salidas/vistas')
    expect(JSON.parse(String(v.f.mock.calls[0][1]?.body))).toEqual({ hasta_id: 345 })

    const a = apiCon({ participantes: PARTICIPANTES_WIRE })
    const p = await crearClienteOfertasApi(a.api).aceptarParticipante(12, 15)
    expect(String(a.f.mock.calls[0][0])).toBe('/api/ofertas/12/participantes/15/aceptar')
    expect(a.f.mock.calls[0][1]?.method).toBe('POST')
    expect(p.participan).toBe(18)
  })
})

describe('RN-31: «Quedan afuera solos»', () => {
  it.each([
    ['Sin costo cargado', YOGUR],
    ['No llega a tu margen', MARTONA],
    ['No cubre la comisión', MANTECA_SANCOR],
    ['Nuevo en la categoría', FLAN],
    ['Vuelve a cumplir', { ...MANTECA_SANCOR, situacion: 'VUELVE_A_CUMPLIR', motivo: null }],
  ])('dice «%s»', (texto, wire) => {
    expect(textoMotivo(afuera(wire))).toBe(texto)
  })

  it('CP-135: «subió el 20/12» si salió por el costo y «salió el 28/12» si fue por otra cosa o hoy vuelve a cumplir', () => {
    expect(textoFechaSalida(afuera(MANTECA_SANCOR))).toBe('subió el 20/12')
    expect(textoFechaSalida(afuera({ ...MARTONA, salio_en: '2026-12-28T15:00:00.000Z' }))).toBe('salió el 28/12')
    expect(textoFechaSalida(afuera({ ...MANTECA_SANCOR, situacion: 'VUELVE_A_CUMPLIR', motivo: null }))).toBe('salió el 20/12')
    expect(textoFechaSalida(afuera(QUESO))).toBeNull()
  })

  it('la fecha es la de Buenos Aires', () => {
    expect(textoFechaSalida(afuera({ ...MARTONA, salio_en: '2026-12-29T01:00:00.000Z' }))).toBe('salió el 28/12')
  })

  it('CP-135: «Sumarlo» solo en el nuevo y en el que vuelve a cumplir', () => {
    expect(puedeSumarse(afuera(FLAN))).toBe(true)
    expect(puedeSumarse(afuera({ ...MANTECA_SANCOR, situacion: 'VUELVE_A_CUMPLIR', motivo: null }))).toBe(true)
    for (const w of [MANTECA_SANCOR, MARTONA, YOGUR, QUESO]) expect(puedeSumarse(afuera(w))).toBe(false)
  })

  it('la cuenta de la derecha', () => {
    expect(textoCuentaAfuera(participantes({ afuera: [MANTECA_SANCOR, MARTONA, YOGUR, QUESO, FLAN, MARTONA] }))).toBe('6 de 24 · 1 para sumar')
    expect(textoCuentaAfuera(participantes({ afuera: [MANTECA_SANCOR, MARTONA] }))).toBe('2 de 24')
    expect(textoCuentaAfuera(participantes({ total: 18, afuera: [] }))).toBe('0 de 18')
  })
})

describe('RN-31: la comisión en «¿Conviene?»', () => {
  const textos = (p: Record<string, unknown>) => renglonesComision(participantes(p)).map((r) => `${r.rotulo} | ${r.valor}`)

  it('con la comisión más alta y las cuotas aparte', () => {
    expect(textos({})).toEqual([
      'Con la comisión más alta (tarjeta en un pago, 6,3 %) te quedan | $98,56 por unidad',
      'Comisión de las cuotas: la cubre tu recargo | hasta 18 %',
    ])
  })

  it.each([
    ['TRANSFERENCIA', 150, 'transferencia, 1,5 %'],
    ['QR', 80, 'QR, 0,8 %'],
  ])('el medio %s se dice por su nombre', (medio, pb, texto) => {
    expect(textos({ comision: { pb, medio, cuotas_pb: 0 } })).toEqual([`Con la comisión más alta (${texto}) te quedan | $98,56 por unidad`])
  })

  it('sin comisiones cargadas: «Ninguna» y sin el renglón de las cuotas', () => {
    expect(textos({ comision: { pb: 0, medio: null, cuotas_pb: 0 } })).toEqual(['Comisión más alta cargada | Ninguna'])
  })
})

describe('RN-31 CP-135: avisos de los que salieron solos', () => {
  const salida = (productos: string[], porCosto: boolean) => ({ ofertaId: 12, titulo: 'Lácteos 10 % menos', porCosto, productos })
  const DOS = ['Manteca Sancor 100 g', 'Queso untable Tholem 190 g']

  it('por el costo', () => {
    expect(avisoSalida(salida(DOS, true))).toEqual({
      titulo: 'Subió el costo y 2 productos salieron solos de su oferta.',
      detalle: 'Manteca Sancor 100 g y Queso untable Tholem 190 g.',
      boton: 'Ir a Lácteos 10 % menos',
    })
  })

  it('por otra cosa', () => {
    expect(avisoSalida(salida(DOS, false)).titulo).toBe('2 productos salieron solos de su oferta.')
  })

  it('con uno', () => {
    expect(avisoSalida(salida([DOS[0]], false))).toMatchObject({ titulo: '1 producto salió solo de su oferta.', detalle: 'Manteca Sancor 100 g.' })
    expect(avisoSalida(salida([DOS[0]], true)).titulo).toMatch(/1 producto salió solo de su oferta\.$/)
  })

  it('en Hoy va un renglón por oferta, con su botón', () => {
    expect(avisosDeSalidas([])).toEqual([])
    expect(avisosDeSalidas([salida(DOS, true)])).toEqual([
      expect.objectContaining({ ofertaId: 12, titulo: 'Subió el costo y 2 productos salieron solos de su oferta.', boton: 'Ir a Lácteos 10 % menos' }),
    ])
  })

  it('RF-16: «Sacá el cartel» de la que se quedó sin productos', () => {
    const aviso: AvisoCartel = {
      oferta_id: 30,
      titulo: 'Galletitas 10 % menos',
      tipo: 'SIN_PRODUCTOS',
      apagada: null,
      impreso_en: '2026-12-15T12:00:00.000Z',
      termino_en: '2027-01-16T02:59:59.999Z',
      termino_dia: '2027-01-15',
    }
    expect(avisosDeCartel([aviso], '2026-12-31')).toEqual([
      { clave: 'cartel-30', titulo: 'Sacá el cartel de Galletitas 10 % menos.', detalle: 'Se quedó sin productos: la caja cobra el precio normal.', boton: 'Ya lo saqué', ofertaIds: [30] },
    ])
  })
})

describe('RF-14: la lista de ofertas', () => {
  const AHORA = new Date('2026-12-31T15:00:00Z')
  const o = (p: Record<string, unknown> = {}) =>
    categoria({ participantes: null, vigencia_desde: '2026-12-01T03:00:00.000Z', vigencia_hasta: '2027-02-01T02:59:59.999Z', participan: 18, salidos: 0, ...p })

  it('CP-135: «Salió 1 producto» mientras haya salidos sin sumar', () => {
    expect(estadoVisible(o(), AHORA)).toBe('✓ Vigente')
    expect(estadoVisible(o({ salidos: 1 }), AHORA)).toBe('Salió 1 producto')
    expect(estadoVisible(o({ salidos: 2 }), AHORA)).toBe('Salieron 2 productos')
  })

  it('vigente sin productos: «Sin productos», «—» en «Ganás» y fuera de «Vigentes»', () => {
    const vacia = o({ participan: 0, salidos: 2 })
    expect(estadoVisible(vacia, AHORA)).toBe('Sin productos')
    expect(textoGanaLista(vacia)).toBe('—')
    expect(vigentes([vacia, o()], AHORA)).toHaveLength(1)
  })

  it('una terminada o un borrador no dicen que salieron', () => {
    expect(estadoVisible(o({ estado: 'FINALIZADA', salidos: 1 }), AHORA)).toBe('Terminada')
    expect(estadoVisible(o({ estado: 'BORRADOR', salidos: 0, participan: 0 }), AHORA)).toBe('Borrador')
  })
})

describe('RF-14 RN-31: la ficha', () => {
  const form = (p: Partial<FormOferta> = {}): FormOferta => ({
    ...formNuevo(1000, '2026-12-31'),
    titulo: 'Lácteos 10 % menos',
    tipo: 'CATEGORIA',
    categoriaId: 7,
    descuentoPct: '10',
    hasta: '2027-01-31',
    ...p,
  })

  it('el selector tiene los tipos en el orden de las láminas, sin sorteos (T-NUE-160 sumó «Por monto»)', () => {
    expect(Object.values(TEXTO_TIPO)).toEqual(['Precio', 'Por cantidad', 'Escalera', 'Combo', 'Venta cruzada', 'Por categoría', 'Por monto'])
  })

  it('una oferta nueva arranca sin categoría', () => {
    expect(formNuevo(1000, '2026-12-31').categoriaId).toBeNull()
  })

  it('CP-134: el cuerpo lleva categoría, descuento y margen; sin ítems, precios ni grupo', () => {
    const c = cuerpoOferta(form({ grupo: { id: 4, nombre: 'Leche', cantidadProductos: 2 } }))
    expect(c).toMatchObject({ tipo: 'CATEGORIA', categoria_id: 7, descuento_pb: 1000, margen_minimo_pb: 1000, titulo: 'Lácteos 10 % menos' })
    for (const k of ['items', 'precio_centavos', 'cantidad_minima', 'descuento_centavos', 'grupo_precio_id', 'escalones']) expect(c).not.toHaveProperty(k)
  })

  it('una oferta guardada vuelve al formulario', () => {
    expect(formDesdeOferta(categoria())).toMatchObject({ tipo: 'CATEGORIA', categoriaId: 7, descuentoPct: '10', margenMinimo: '10' })
  })

  it('lista para simular sin elegir productos', () => {
    expect(listoParaSimular(form())).toBe(true)
    expect(listoParaSimular(form({ categoriaId: null }))).toBe(false)
    expect(listoParaSimular(form({ descuentoPct: '' }))).toBe(false)
    expect(listoParaSimular(form({ descuentoPct: '100' }))).toBe(false)
  })

  it('«Elegí una categoría.», sin pedir producto ni precio', () => {
    const e = erroresOferta(form({ categoriaId: null }), 'pct')
    expect(e.map((x) => x.mensaje)).toEqual(['Elegí una categoría.'])
    expect(erroresOferta(form(), 'pct')).toEqual([])
  })

  it.each(['', '0', '100', '100,01'])('descuento «%s»: «El descuento va de 0,01 %% a 99,99 %%.»', (descuentoPct) => {
    expect(erroresOferta(form({ descuentoPct }), 'pct')).toEqual([{ campo: 'descuentoPct', mensaje: 'El descuento va de 0,01 % a 99,99 %.' }])
  })

  it.each(['0,01', '99,99'])('descuento «%s» vale', (descuentoPct) => {
    expect(erroresOferta(form({ descuentoPct }), 'pct')).toEqual([])
  })

  it('el error del servidor va bajo su campo según `campo`', () => {
    const e = (campo: string) => new ErrorApi('datos_invalidos', 'x', 400, { campo })
    expect(campoDeErrorCategoria(e('categoria_id'))).toBe('categoria')
    expect(campoDeErrorCategoria(e('descuento_pb'))).toBe('descuentoPct')
    expect(campoDeErrorCategoria(new ErrorApi('sin_participantes', 'x', 409))).toBeNull()
    expect(campoDeErrorCategoria(new Error('x'))).toBeNull()
  })
})

describe('RF-85, RF-30, RF-93: resultado, caja y auditoría', () => {
  it('«Cómo le fue» junta unidades y kilos', () => {
    expect(textoVendidas(212_000, 3400)).toBe('212 u. y 3,4 kg')
    expect(textoVendidas(212_000, 0)).toBe('212 u.')
    expect(textoVendidas(0, 3400)).toBe('3,4 kg')
  })

  it('el resultado trae los gramos vendidos y los de antes', () => {
    const r = mapearResultado({
      ...resultados.sinComision,
      tipo: 'CATEGORIA',
      vendidas_milesimas: 212_000,
      dias: 6,
      vendidas_por_dia_milesimas: 35_000,
      antes_por_dia_milesimas: 20_000,
      vendidas_gramos: 3400,
      antes_gramos: 1200,
    })
    expect(r).toMatchObject({ tipo: 'CATEGORIA', vendidasGramos: 3400, antesGramos: 1200 })
  })

  it('RN-21: la auditoría dice que se sumó un producto a una oferta', () => {
    expect(ROTULOS_ACCION.OFERTA_PRODUCTO_ACEPTADO).toMatch(/oferta/i)
  })

  // Guardas: el texto lo arma el servidor y estas rutas no cambian.
  it('el consultor muestra la oferta en un renglón, con el precio que queda', () => {
    expect(tramosOferta('10 % menos: $1.665 hasta el 31/01')).toHaveLength(1)
    expect(renglonesFicha({ stock: null, grupo: null, oferta: '10 % menos: $8.820 el kilo hasta el 31/01' })).toEqual([
      ['Oferta vigente', '10 % menos: $8.820 el kilo hasta el 31/01'],
    ])
  })

  it('la ficha del producto muestra el precio rebajado, nunca $0', async () => {
    const { api } = apiCon({ vendido_mes_milesimas: 0, ultima_compra: null, oferta_vigente: { id: 1, titulo: 'Lácteos 10 % menos', precio_centavos: 166_500, hasta: '2027-02-01T02:59:59.999Z', escalones: [] } })
    expect((await crearClienteFichaProducto(api).ventasYOferta(1)).oferta).toMatchObject({ precioCentavos: 166_500 })
  })
})
