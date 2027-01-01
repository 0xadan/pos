// T-NUE-160, tanda 3a: el descuento por monto en la ficha y la lista de Ofertas. RF-14, RN-18, RN-31, CP-136.
// Textos de las láminas P-Oferta-monto-* (`docs/tareas/T-NUE-160/laminas.md`).
//
// Contrato que asumen estas pruebas:
//   ofertasApi: TipoOferta suma 'MONTO'; Oferta.montoMinimoCentavos: number|null; Oferta.ejemplo: EjemploMonto|null;
//     Participantes suma porMotivo: Record<string, number> y paraSumar: number; Simulacion.ejemplo
//   combosApi: ResultadoOferta.monto {tickets,dias,antesTickets,antesDias,conDescuento,descontadoCentavos}|null
//   ofertasVista: FormOferta.montoMinimo: string (el porcentaje va en descuentoPct); tituloMonto(f): string;
//     textoVendidoLista(o): string (la de monto cuenta tickets: vendido_milesimas / 1000)
//   ofertaMonto (nuevo): MENSAJE_FALTA_IMPORTE; textoCuentaMonto(p, sinSumar?); textoMotivoMonto(a); tonoMotivo(a);
//     notaCostoMonto(a): {texto, tono:'ambar'|'gris'}|null; textoMotivoEjemplo(motivo); descripcionEjemplo(linea);
//     tituloEjemplo(ej); renglonesEjemplo(ej, comision, descuentoPb): {rotulo,valor}[]; textoSinEjemplo(montoCentavos);
//     comoLeFueMonto(m, montoCentavos): {rotulo,valor}[] | null; campoDeErrorMonto(e); textoErrorSumar(e)
import { describe, expect, it } from 'vitest'
import { ErrorApi } from './api'
import { mapearResultado } from './combosApi'
import resultados from './fixtures/resultadoOferta.json'
import fixtureOferta from './fixtures/oferta.json'
import { ALFAJOR, AZUCAR, EJEMPLO_WIRE, FIDEOS, HIELO, OFERTA_MONTO_WIRE, PAPA, PARTICIPANTES_MONTO_WIRE, TITULO_MONTO } from './fixtures/ofertaMonto'
import {
  MENSAJE_FALTA_IMPORTE,
  campoDeErrorMonto,
  comoLeFueMonto,
  descripcionEjemplo,
  notaCostoMonto,
  renglonesEjemplo,
  textoCuentaMonto,
  textoErrorSumar,
  textoMotivoEjemplo,
  textoMotivoMonto,
  textoSinEjemplo,
  tituloEjemplo,
  tonoMotivo,
} from './ofertaMonto'
import { mapearOferta, type Oferta } from './ofertasApi'
import {
  TEXTO_TIPO,
  cuerpoOferta,
  erroresOferta,
  estadoVisible,
  formDesdeOferta,
  formNuevo,
  listoParaSimular,
  textoVendidoLista,
  tituloMonto,
  type FormOferta,
} from './ofertasVista'
import { puedeSumarse } from './participantesOferta'

const monto = (p: Record<string, unknown> = {}): Oferta => mapearOferta({ ...OFERTA_MONTO_WIRE, ...p })
const participantes = (p: Record<string, unknown> = {}) => monto({ participantes: { ...PARTICIPANTES_MONTO_WIRE, ...p } }).participantes!
const afuera = (wire: Record<string, unknown>) => participantes({ afuera: [wire] }).afuera[0]
const ejemplo = () => monto().ejemplo!

describe('RF-14: lo que llega de la API', () => {
  it('la oferta por monto trae el importe, el porcentaje, los motivos y el ejemplo', () => {
    const o = monto()
    expect(o).toMatchObject({ tipo: 'MONTO', montoMinimoCentavos: 3_000_000, descuentoPb: 500 })
    expect(o.participantes).toMatchObject({ total: 1312, paraSumar: 0, porMotivo: { NO_LLEGA_AL_MARGEN: 41, SIN_COSTO: 19, PRECIO_LIBRE: 4 } })
    expect(o.ejemplo).toMatchObject({
      totalCentavos: 3_135_000,
      baseCentavos: 2_295_000,
      descuentoCentavos: 114_750,
      pagaCentavos: 3_020_250,
      ganaCentavos: 648_340,
      ganaPb: 2733,
      sinDescuentoGanaCentavos: 763_090,
      conComisionGanaCentavos: 458_064,
    })
    expect(o.ejemplo!.lineas[1]).toEqual({
      descripcion: 'Yerba Playadito 1 kg',
      cantidadMilesimas: 1000,
      pesable: false,
      importeCentavos: 465_000,
      descuentoCentavos: 23_250,
      motivo: null,
      ganaCentavos: 101_750,
    })
  })

  it('en los demás tipos no hay importe ni ejemplo, y sin ticket de ejemplo llega null', () => {
    const otra = mapearOferta(fixtureOferta.oferta)
    expect(otra.montoMinimoCentavos).toBeNull()
    expect(otra.ejemplo ?? null).toBeNull()
    expect(monto({ ejemplo: null }).ejemplo).toBeNull()
  })

  it('un importe con decimales se rechaza, no se redondea (RNF-12)', () => {
    expect(() => monto({ monto_minimo_centavos: 1.5 })).toThrow()
    expect(() => monto({ ejemplo: { ...EJEMPLO_WIRE, paga_centavos: 10.5 } })).toThrow()
  })

  it('«Cómo le fue» trae los tickets y lo descontado; en otra oferta es null', () => {
    const wire = { tickets: 96, dias: 30, antes_tickets: 63, antes_dias: 30, con_descuento: 38, descontado_centavos: 4_180_000 }
    const base = resultados.parcial as Record<string, unknown>
    const r = mapearResultado({ ...base, tipo: 'MONTO', monto: wire })
    expect(r.monto).toEqual({ tickets: 96, dias: 30, antesTickets: 63, antesDias: 30, conDescuento: 38, descontadoCentavos: 4_180_000 })
    expect(mapearResultado({ ...base, monto: null }).monto ?? null).toBeNull()
  })
})

describe('RF-14 RN-31: la ficha', () => {
  const form = (p: Partial<FormOferta> = {}): FormOferta => ({
    ...formNuevo(1000, '2026-12-15'),
    titulo: TITULO_MONTO,
    tipo: 'MONTO',
    montoMinimo: '30000',
    descuentoPct: '5',
    hasta: '2027-01-10',
    ...p,
  })

  it('los siete tipos en el orden de las láminas, sin sorteos', () => {
    expect(Object.values(TEXTO_TIPO)).toEqual(['Precio', 'Por cantidad', 'Escalera', 'Combo', 'Venta cruzada', 'Por categoría', 'Por monto'])
  })

  it('el título se completa solo, y queda vacío hasta tener importe y descuento', () => {
    expect(tituloMonto(form())).toBe(TITULO_MONTO)
    expect(tituloMonto(form({ montoMinimo: '' }))).toBe('')
    expect(tituloMonto(form({ descuentoPct: '' }))).toBe('')
    expect(tituloMonto(form({ montoMinimo: '0' }))).toBe('')
    expect(tituloMonto(form({ descuentoPct: '100' }))).toBe('')
  })

  it('el alta manda el importe en centavos y el porcentaje en puntos básicos, sin productos ni precio', () => {
    const c = cuerpoOferta(form())
    expect(c).toMatchObject({ titulo: TITULO_MONTO, tipo: 'MONTO', monto_minimo_centavos: 3_000_000, descuento_pb: 500, margen_minimo_pb: 1000 })
    for (const k of ['precio_centavos', 'categoria_id', 'cantidad_minima', 'grupo_precio_id']) expect(c).not.toHaveProperty(k)
    expect((c.items as unknown[] | undefined) ?? []).toEqual([])
  })

  it('al abrir una guardada, los campos vuelven como se escribieron', () => {
    expect(formDesdeOferta(monto())).toMatchObject({ tipo: 'MONTO', montoMinimo: '30000', descuentoPct: '5', margenMinimo: '10' })
  })

  it.each(['', '0'])('importe «%s»: «Escribí desde qué importe vale.»', (montoMinimo) => {
    expect(erroresOferta(form({ montoMinimo }), 'pesos')).toContainEqual({ campo: 'montoMinimo', mensaje: 'Escribí desde qué importe vale.' })
  })

  it.each(['', '0', '100', '5,005'])('descuento «%s»: «El descuento va de 0,01 %% a 99,99 %%.»', (descuentoPct) => {
    expect(erroresOferta(form({ descuentoPct }), 'pesos').map((e) => e.campo)).toContain('descuentoPct')
    expect(erroresOferta(form({ descuentoPct }), 'pesos').map((e) => e.mensaje)).toContain('El descuento va de 0,01 % a 99,99 %.')
  })

  it('ficha nueva sin nada: solo los dos errores de campo (el título se completa solo)', () => {
    expect(erroresOferta(form({ titulo: '', montoMinimo: '', descuentoPct: '' }), 'pesos').map((e) => e.campo)).toEqual(['montoMinimo', 'descuentoPct'])
    expect(erroresOferta(form(), 'pesos')).toEqual([])
  })

  it('«¿Conviene?» calcula recién con importe y descuento', () => {
    expect(listoParaSimular(form())).toBe(true)
    expect(listoParaSimular(form({ montoMinimo: '' }))).toBe(false)
    expect(listoParaSimular(form({ descuentoPct: '' }))).toBe(false)
    expect(MENSAJE_FALTA_IMPORTE).toBe('Para ver cuánto ganás, escribí el importe y el descuento.')
  })

  it('el error del servidor va a su campo', () => {
    const e = (campo: string) => new ErrorApi('datos_invalidos', 'x', 400, { campo })
    expect(campoDeErrorMonto(e('monto_minimo_centavos'))).toBe('montoMinimo')
    expect(campoDeErrorMonto(e('descuento_pb'))).toBe('descuentoPct')
    expect(campoDeErrorMonto(new ErrorApi('sin_participantes', 'Ningún producto llega a tu margen con ese descuento.', 409))).toBe('participantes')
    expect(campoDeErrorMonto(new Error('x'))).toBeNull()
  })
})

describe('RN-31: «Quedan afuera solos»', () => {
  it('cuenta por motivo, en orden y sin los que están en cero', () => {
    const p = participantes({ total: 1312, afuera: Array.from({ length: 69 }, (_, i) => ({ ...AZUCAR, producto_id: 1000 + i })), para_sumar: 2, por_motivo: { PRECIO_LIBRE: 4, SIN_COSTO: 19, NO_CUBRE_COMISION: 3, NO_LLEGA_AL_MARGEN: 41 } })
    expect(textoCuentaMonto(p)).toBe('69 de 1.312 · 41 no llegan a tu margen · 3 no cubren la comisión · 19 sin costo cargado · 4 de precio libre · 2 para sumar')
    expect(textoCuentaMonto(p, true)).not.toContain('para sumar')
  })

  it('en singular', () => {
    const p = participantes({ afuera: [AZUCAR, AZUCAR, AZUCAR, AZUCAR, AZUCAR], para_sumar: 1, por_motivo: { NO_LLEGA_AL_MARGEN: 1, NO_CUBRE_COMISION: 1, SIN_COSTO: 1, PRECIO_LIBRE: 1 } })
    expect(textoCuentaMonto(p)).toBe('5 de 1.312 · 1 no llega a tu margen · 1 no cubre la comisión · 1 sin costo cargado · 1 de precio libre · 1 para sumar')
  })

  it('sin ninguno', () => {
    expect(textoCuentaMonto(participantes({ afuera: [], por_motivo: {} }))).toBe('0 de 1.312')
  })

  it.each([
    ['No llega a tu margen', 'rojo', AZUCAR],
    ['No cubre la comisión', 'rojo', { ...AZUCAR, motivo: 'NO_CUBRE_COMISION' }],
    ['Sin costo cargado', 'gris', PAPA],
    ['De precio libre', 'gris', HIELO],
    ['Producto nuevo', 'azul', ALFAJOR],
    ['Vuelve a cumplir', 'azul', FIDEOS],
  ])('«%s» va en %s', (texto, tono, wire) => {
    expect(textoMotivoMonto(afuera(wire))).toBe(texto)
    expect(tonoMotivo(afuera(wire))).toBe(tono)
  })

  it('debajo del costo: «subió el 19/12», «salió el 22/12» o «estimado»', () => {
    expect(notaCostoMonto(afuera(AZUCAR))).toEqual({ texto: 'subió el 19/12', tono: 'ambar' })
    expect(notaCostoMonto(afuera(FIDEOS))).toEqual({ texto: 'salió el 22/12', tono: 'ambar' })
    expect(notaCostoMonto(afuera(PAPA))).toEqual({ texto: 'estimado', tono: 'gris' })
    expect(notaCostoMonto(afuera(ALFAJOR))).toBeNull()
  })

  it('«Sumarlo» solo en el nuevo y en el que vuelve a cumplir', () => {
    expect([ALFAJOR, FIDEOS].map((w) => puedeSumarse(afuera(w)))).toEqual([true, true])
    expect([AZUCAR, PAPA, HIELO].map((w) => puedeSumarse(afuera(w)))).toEqual([false, false, false])
  })

  it('el error de «Sumarlo»', () => {
    expect(textoErrorSumar(new ErrorApi('no_cumple', 'x', 409))).toBe('Ese producto ya no llega a tu margen.')
    expect(textoErrorSumar(new Error('se cortó'))).toBe('Algo falló. Probá de nuevo.')
  })
})

describe('RF-14 decisión 37: «¿Conviene?» con un ticket de ejemplo', () => {
  it('el encabezado y cada renglón como en la lámina', () => {
    expect(tituloEjemplo(ejemplo())).toBe('Ganás con este ticket de ejemplo · 27,3 % sobre el costo')
    expect(ejemplo().lineas.map(descripcionEjemplo)).toEqual([
      '2 Coca-Cola 2,25 L',
      '1 Yerba Playadito 1 kg',
      '0,300 kg · Jamón cocido Paladini',
      '1 Azúcar Ledesma 1 kg',
    ])
  })

  it.each([
    ['YA_TIENE_OFERTA', 'Ya tiene oferta'],
    ['NO_LLEGA_AL_MARGEN', 'No llega a tu margen'],
    ['SIN_COSTO', 'Sin costo cargado'],
    ['PRECIO_LIBRE', 'De precio libre'],
    ['NO_CUBRE_COMISION', 'No cubre la comisión'],
    ['DESCUENTO_PROPIO', 'Ya tiene descuento'],
    ['NUEVO', 'Producto nuevo'],
  ])('el renglón que no recibe por %s dice «%s»', (motivo, texto) => {
    expect(textoMotivoEjemplo(motivo)).toBe(texto)
  })

  it('los totales: «5 % sobre $22.950», «El cliente paga» y lo que te queda con la comisión', () => {
    const r = renglonesEjemplo(ejemplo(), monto().participantes!.comision, 500)
    expect(r.map((x) => x.rotulo)).toEqual([
      'Total del ticket',
      '5 % sobre $22.950',
      'El cliente paga',
      'Sin el descuento ganabas',
      'Con la comisión más alta (tarjeta en un pago, 6,3 %) te quedan',
    ])
    expect(r[0].valor).toBe('$31.350')
    expect(r[1].valor).toMatch(/^[−-]\$1\.147,50$/)
    expect(r[2].valor).toBe('$30.202,50')
    expect(r[3].valor).toBe('$7.630,90')
    expect(r[4].valor).toBe('$4.580,64')
  })

  it('sin comisiones cargadas: «Comisión más alta cargada» · «Ninguna»', () => {
    const r = renglonesEjemplo(ejemplo(), { pb: 0, medio: null, cuotasPb: 0 }, 500)
    expect(r[r.length - 1]).toEqual({ rotulo: 'Comisión más alta cargada', valor: 'Ninguna' })
  })

  it('sin un ticket que llegue, una sola frase con el importe de la oferta', () => {
    expect(textoSinEjemplo(3_000_000)).toBe('Todavía no hay un ticket de $30.000 o más para mostrar de ejemplo.')
  })
})

describe('RF-14 RF-85: la lista y «Cómo le fue»', () => {
  const m = { tickets: 96, dias: 30, antesTickets: 63, antesDias: 30, conDescuento: 38, descontadoCentavos: 4_180_000 }

  it('tickets del importe o más por día, contra antes, y lo descontado', () => {
    expect(comoLeFueMonto(m, 3_000_000)).toEqual([
      { rotulo: 'Tickets de $30.000 o más por día', valor: '3,2 · antes 2,1' },
      { rotulo: 'Descontaste en 38 tickets', valor: '$41.800' },
    ])
    expect(comoLeFueMonto({ ...m, conDescuento: 1 }, 3_000_000)![1].rotulo).toBe('Descontaste en 1 ticket')
  })

  it('sin ventas todavía no hay cuenta («Todavía no tuvo ventas.»)', () => {
    expect(comoLeFueMonto({ ...m, tickets: 0, antesTickets: 0, conDescuento: 0, descontadoCentavos: 0 }, 3_000_000)).toBeNull()
    expect(comoLeFueMonto(null, 3_000_000)).toBeNull()
  })

  const AHORA = new Date('2027-01-01T15:00:00Z')
  const enLista = (p: Record<string, unknown> = {}) =>
    monto({ participantes: null, ejemplo: null, estado: 'ACTIVA', vigencia_desde: '2026-12-15T03:00:00.000Z', vigencia_hasta: '2027-01-11T02:59:59.999Z', participan: 1248, salidos: 0, ...p })

  it('la tarjeta dice cuántos tickets', () => {
    expect(textoVendidoLista(enLista({ vendido_milesimas: 38_000 }))).toBe('38 tickets')
    expect(textoVendidoLista(enLista({ vendido_milesimas: 1000 }))).toBe('1 ticket')
    expect(textoVendidoLista(enLista())).toBe('—')
    expect(textoVendidoLista(enLista({ estado: 'BORRADOR', vendido_milesimas: 0 }))).toBe('—')
  })

  it('el estado: vigente, «Salió 1 producto», «Sin productos» y «Terminada»', () => {
    expect(estadoVisible(enLista(), AHORA)).toBe('✓ Vigente')
    expect(estadoVisible(enLista({ salidos: 1 }), AHORA)).toBe('Salió 1 producto')
    expect(estadoVisible(enLista({ participan: 0 }), AHORA)).toBe('Sin productos')
    expect(estadoVisible(enLista({ estado: 'FINALIZADA' }), AHORA)).toBe('Terminada')
  })
})
