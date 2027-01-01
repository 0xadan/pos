// T-NUE-160, tanda 3b: el descuento por monto en la caja. RF-14, RF-63, RF-84, RN-18, RN-31, CP-136, CP-137.
// Láminas C-Venta-descuento-por-monto, -falta-para-descuento, -descuento-a-mano-* y C-Descuento-*.
//
// Contrato que asumen estas pruebas:
//   ticket: TipoOfertaItem suma 'MONTO'; VentaTicket.descuentoMonto
//     {ofertaId,descuentoPb,montoMinimoCentavos,baseCentavos,importeCentavos}|null;
//     VentaTicket.descuentosEnPausa {itemId,descripcion,importeCentavos}[]; ItemTicket.detalle?: string, enPausa?: boolean
//   lineaTicket: ordenarTicket(items, venta?) junta los AJUSTE de MONTO en un renglón, el último, con los textos de
//     venta.descuentoMonto, y suma los descuentos en pausa (id = itemId) antes de ese renglón; detalleLinea usa `detalle`
//   cruzadaCaja: AvisoCruzada.tipo 'CRUZADA'|'FALTA_UNA'|'MONTO', faltaCentavos, complemento|null; conAgregar(aviso);
//     montoPorAceptar(venta, mostradas): number|null (la oferta mostrada que ya se aplicó; claves de claveAviso)
//   ajustePrevia: PreviaAjuste suma vale 'MANO'|'MONTO'|null; textoValeMonto(previa): {aviso, enPausa: string|null}|null;
//     rechazoDePrevia(e): string|null (el error va bajo «Cuánto»)
import { describe, expect, it, vi } from 'vitest'
import { crearClientePreviaAjuste, rechazoDePrevia, textoValeMonto } from './ajustePrevia'
import { ErrorApi, crearApi } from './api'
import { claveAviso, conAgregar, crearClienteCruzada, montoPorAceptar } from './cruzadaCaja'
import { DESCUENTO_MONTO_WIRE, PAUSA_WIRE, ventaMontoWire } from './fixtures/ofertaMonto'
import { cantidadVisible, controlesLinea, detalleLinea, nombreDeLinea, ordenarTicket } from './lineaTicket'
import { mapearVenta } from './ticket'

const json = (cuerpo: unknown): Response => new Response(JSON.stringify(cuerpo), { status: 200, headers: { 'Content-Type': 'application/json' } })
const apiCon = (cuerpo: unknown) => {
  const f = vi.fn<typeof fetch>(async () => json(cuerpo))
  return { f, api: crearApi({ fetch: f }) }
}
const venta = (extra: Record<string, unknown> = {}) => mapearVenta(ventaMontoWire(extra))
const renglones = (v = venta()) => ordenarTicket(v.items, v)

describe('RF-63: lo que llega de la venta', () => {
  it('el descuento por monto y los descuentos en pausa', () => {
    const v = venta({ descuentos_en_pausa: [PAUSA_WIRE] })
    expect(v.descuentoMonto).toEqual({ ofertaId: 30, descuentoPb: 500, montoMinimoCentavos: 3_000_000, baseCentavos: 2_295_000, importeCentavos: -114_750 })
    expect(v.descuentosEnPausa).toEqual([{ itemId: 200, descripcion: 'Descuento', importeCentavos: -50_000 }])
  })

  it('sin descuento por monto no hay renglón', () => {
    const v = venta({ descuento_monto: null, descuentos_en_pausa: [], items: [] })
    expect(v.descuentoMonto).toBeNull()
    expect(ordenarTicket(v.items, v)).toEqual([])
  })
})

describe('CP-136: un solo renglón, último', () => {
  it('«Descuento 5 % por llevar $30.000 o más», «sobre $22.950» y −$1.147,50', () => {
    const r = renglones()
    expect(r).toHaveLength(10)
    const ultimo = r[r.length - 1]
    expect(nombreDeLinea(ultimo, r)).toBe('Descuento 5 % por llevar $30.000 o más')
    expect(detalleLinea(ultimo)).toBe('sobre $22.950')
    expect(ultimo.importeCentavos).toBe(-114_750)
    expect(ultimo.tipo).toBe('AJUSTE')
    expect(r.filter((i) => i.tipo === 'AJUSTE')).toHaveLength(1)
  })

  it('sin cantidad y sin botones: se recalcula solo', () => {
    const ultimo = renglones()[9]
    expect(cantidadVisible(ultimo)).toBe('')
    expect(controlesLinea(ultimo)).toBe('ninguno')
  })

  it('un porcentaje con decimales se dice como en la oferta', () => {
    const v = venta({ descuento_monto: { ...DESCUENTO_MONTO_WIRE, descuento_pb: 750, monto_minimo_centavos: 2_050_050 } })
    const r = renglones(v)
    expect(r[r.length - 1].descripcion).toBe('Descuento 7,5 % por llevar $20.500,50 o más')
  })
})

describe('CP-137 decisión 35: el descuento a mano en pausa', () => {
  it('va arriba del de monto: «Descuento», «En pausa», «−$500 sin aplicar» y $0', () => {
    const v = venta({ descuentos_en_pausa: [PAUSA_WIRE] })
    const r = renglones(v)
    expect(r).toHaveLength(11)
    const pausa = r[9]
    expect(pausa.id).toBe(200)
    expect(pausa.enPausa).toBe(true)
    expect(nombreDeLinea(pausa, r)).toBe('Descuento')
    expect(detalleLinea(pausa)).toMatch(/^[−-]\$500 sin aplicar$/)
    expect(pausa.importeCentavos).toBe(0)
    expect(r[10].descripcion).toBe('Descuento 5 % por llevar $30.000 o más')
    expect(r[10].enPausa ?? false).toBe(false)
  })

  it('se elige y se quita con su cruz', () => {
    expect(controlesLinea(renglones(venta({ descuentos_en_pausa: [PAUSA_WIRE] }))[9])).toBe('quitar')
  })

  it('si el backend además lo manda como ajuste en cero, sale una sola vez', () => {
    const base = ventaMontoWire()
    const cero = { id: 200, producto_id: null, tipo: 'AJUSTE', descripcion: 'Descuento', cantidad_milesimas: 0, unidades_por_pack: 1, precio_unitario_centavos: -50_000, importe_centavos: 0 }
    const r = renglones(venta({ items: [...base.items, cero], descuentos_en_pausa: [PAUSA_WIRE] }))
    expect(r.filter((i) => i.id === 200)).toHaveLength(1)
  })

  it('cuando gana el de mano queda solo su renglón de hoy', () => {
    const mano = { id: 201, producto_id: null, tipo: 'AJUSTE', descripcion: 'Descuento', cantidad_milesimas: 1000, unidades_por_pack: 1, precio_unitario_centavos: -313_500, importe_centavos: -313_500 }
    const v = venta({ items: [{ ...ventaMontoWire().items[1] }, mano], descuento_monto: null })
    const r = renglones(v)
    expect(r.map((i) => i.id)).toEqual([2, 201])
  })
})

describe('RF-84: «Le faltan…»', () => {
  const WIRE = {
    oferta_id: 30,
    titulo: '5 % llevando $30.000 o más',
    tipo: 'MONTO',
    texto: 'Le faltan $2.400 para el 5 % de descuento.',
    motivo: null,
    descuento_centavos: 114_750,
    falta_centavos: 240_000,
    ya_mostrado: false,
    complemento: null,
  }

  it('llega sin complemento: no hay «Agregar», solo «No, gracias»', async () => {
    const { api } = apiCon({ aviso: WIRE })
    const a = (await crearClienteCruzada(api).aviso())!
    expect(a).toMatchObject({ tipo: 'MONTO', ofertaId: 30, faltaCentavos: 240_000, complemento: null, texto: 'Le faltan $2.400 para el 5 % de descuento.' })
    expect(conAgregar(a)).toBe(false)
  })

  it('la venta cruzada conserva su «Agregar»', async () => {
    const complemento = { producto_id: 4, nombre: 'Fernet', tipo: 'NORMAL', plu: null, cantidad_milesimas: 1000 }
    const { api } = apiCon({ aviso: { ...WIRE, tipo: 'CRUZADA', falta_centavos: undefined, complemento } })
    expect(conAgregar((await crearClienteCruzada(api).aviso())!)).toBe(true)
  })

  it('si se había mostrado y ahora se aplicó, se marca aceptado', () => {
    const v = venta()
    expect(montoPorAceptar(v, new Set([claveAviso(500, 30)]))).toBe(30)
    expect(montoPorAceptar(v, new Set())).toBeNull()
    expect(montoPorAceptar(v, new Set([claveAviso(499, 30)]))).toBeNull()
    expect(montoPorAceptar(venta({ descuento_monto: null }), new Set([claveAviso(500, 30)]))).toBeNull()
  })
})

describe('«Descuento o recargo»: la vista previa', () => {
  const previa = async (extra: Record<string, unknown>) => {
    const { api } = apiCon({ total_actual_centavos: 3_020_250, ajuste_centavos: -50_000, total_nuevo_centavos: 3_020_250, oferta_bajo_margen: [], ...extra })
    return crearClientePreviaAjuste(api).previa({ tipo: 'DESCUENTO', alcance: 'TOTAL', modo: 'IMPORTE', valor: 50_000 })
  }

  it('no suma: vale el de monto y el de mano queda en pausa', async () => {
    const p = await previa({ vale: 'MONTO', descuento_monto_centavos: -114_750 })
    expect(p.vale).toBe('MONTO')
    expect(textoValeMonto(p)).toEqual({ aviso: 'No se suma: vale el descuento por monto.', enPausa: 'Descuento de $500, en pausa' })
  })

  it('gana el de mano: «Reemplaza al descuento por monto.»', async () => {
    const p = await previa({ ajuste_centavos: -313_500, total_nuevo_centavos: 2_821_500, vale: 'MANO', descuento_monto_centavos: -114_750 })
    expect(textoValeMonto(p)).toEqual({ aviso: 'Reemplaza al descuento por monto.', enPausa: null })
  })

  it('sin descuento por monto (o en un recargo) no sale ningún aviso', async () => {
    const p = await previa({ vale: null, descuento_monto_centavos: 0 })
    expect(textoValeMonto(p)).toBeNull()
    expect(textoValeMonto(await previa({}))).toBeNull()
  })

  it('D2: el rechazo va debajo de «Cuánto»; otro error, no', () => {
    const texto = 'Con ese descuento el cliente pagaría más: pierde el descuento por monto.'
    expect(rechazoDePrevia(new ErrorApi('datos_invalidos', texto, 400))).toBe(texto)
    expect(rechazoDePrevia(new ErrorApi('error_interno', 'Algo falló.', 500))).toBeNull()
    expect(rechazoDePrevia(new Error('sin red'))).toBeNull()
  })
})
