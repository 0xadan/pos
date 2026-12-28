// RF-81, RN-23.3 (f), HU-08, CP-82 (propuesta 0124): un cobro que puede ser el pago de un fiado ya facturado.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import FilaCobroRecibido from '../components/cobros/FilaCobroRecibido.svelte'
import TablaCobros from '../components/cobros/TablaCobros.svelte'
import { ErrorApi, type Api } from './api'
import { motivosARevisar, vistaCierreCobros } from './cierreCobros'
import { accionesCobro, dudasDe, etiquetaMotivoARevisar, motivoARevisarDeJSON } from './cobrosFacturacion'
import { cobroComoFactura, cobroRecibidoDeJSON } from './cobrosRecibidos'
import { avisoDeDuda } from './cobrosRecibidosVista'

const marta = { cliente_id: 1, cliente: 'Marta G.', monto_centavos: 400_000, saldo_completo: false }
const juan = { cliente_id: 2, cliente: 'Juan P.', monto_centavos: 400_000, saldo_completo: true }
const deMarta = 'Puede ser el pago de un fiado ya facturado de Marta G.'
const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()

const cobroJSON = (extra: object = {}) => ({
  id: 7, cuenta_cobro_id: 1, cuenta_nombre: 'MP Mostrador', operacion_id: '123', monto_centavos: 400_000, fecha_pago: '2026-12-25T15:00:00Z',
  tipo: 'TRANSFERENCIA_CVU', estado: 'ARevisar', motivo_a_revisar: 'fiado_facturado', ...extra,
})

describe('motivo «fiado_facturado» (RN-23.3, CP-82)', () => {
  it('nombra al cliente que debe; con varios, cuántos son; sin el dato, solo el motivo', () => {
    expect(motivoARevisarDeJSON('fiado_facturado')).toBe('fiado_facturado')
    const fiados = cobroRecibidoDeJSON(cobroJSON({ fiados: [marta, juan] })).fiados ?? []
    expect(fiados).toEqual([
      { clienteId: 1, cliente: 'Marta G.', montoCentavos: 400_000, saldoCompleto: false },
      { clienteId: 2, cliente: 'Juan P.', montoCentavos: 400_000, saldoCompleto: true },
    ])
    expect(etiquetaMotivoARevisar('fiado_facturado', 0, fiados.slice(0, 1))).toBe(deMarta)
    expect(etiquetaMotivoARevisar('fiado_facturado', 0, fiados)).toBe('Puede ser el pago de un fiado ya facturado de 2 clientes')
    expect(etiquetaMotivoARevisar('fiado_facturado')).toBe('Puede ser el pago de un fiado ya facturado')
    expect(cobroRecibidoDeJSON(cobroJSON())).not.toHaveProperty('fiados')
  })

  it('se ve en Cobros recibidos y en la columna de la caja; unido a un pago, ya no', () => {
    const ver = (extra: object) => {
      const cobro = cobroRecibidoDeJSON(cobroJSON({ fiados: [marta], ...extra }))
      const acciones = accionesCobro(cobroComoFactura(cobro), { rubroId: 1 }, 0)
      return [
        render(TablaCobros, { props: { cobros: [cobro], ahora: new Date('2026-12-25T18:00:00Z'), accionesDe: () => acciones, elegida: null, pedidas: [], resaltados: [], ocupado: false } }).body,
        render(FilaCobroRecibido, { props: { variante: 'caja', cobro, acciones } }).body,
      ].map(texto)
    }
    for (const h of ver({})) expect(h).toContain(deMarta)
    for (const h of ver({ pago_id: 5, venta_numero_ticket: null })) expect(h).not.toContain('fiado ya facturado')
  })

  it('en el cierre, un renglón por cliente que debe', async () => {
    const cobro = (id: number, fiados: object[]) => ({ id, monto_centavos: 400_000, motivo_a_revisar: 'fiado_facturado', fiados })
    const vacio = { ids: [], cantidad: 0, monto_centavos: 0, cuentas: [] }
    const cobros = [cobro(1, [marta]), cobro(2, [marta]), cobro(3, [marta, juan])]
    const api = {
      pedir: async () => ({
        se_facturan: vacio, sin_facturar: vacio, tope: [],
        a_revisar: { ids: [1, 2, 3], cantidad: 3, monto_centavos: 1_200_000, cuentas: [{ cuenta_nombre: 'MP', cantidad: 3, monto_centavos: 1_200_000, cobros }] },
      }),
    } as unknown as Api
    expect(motivosARevisar((await vistaCierreCobros(api)).aRevisar)).toEqual([
      { texto: deMarta, cantidad: 2, montoCentavos: 800_000 },
      { texto: 'Puede ser el pago de un fiado ya facturado de 2 clientes', cantidad: 1, montoCentavos: 400_000 },
    ])
  })
})

describe('«Facturar» un cobro que puede ser un fiado ya facturado (RF-81, RN-23, CP-82)', () => {
  const aviso = (fiados?: object[]) => {
    const e = new ErrorApi('pago_anotado', 'x', 409, { motivos: [{ motivo: 'fiado_facturado', mensaje: 'm', ...(fiados ? { fiados } : {}) }], candidatos: [] })
    const [d] = dudasDe(e)
    if (!d) throw new Error('sin dudas')
    return avisoDeDuda(d, new Date())
  }
  const texto = 'Si es ese pago, anotalo en su cuenta: facturando acá queda con dos facturas.'

  it('dice quién debe y qué hacer', () => {
    expect(aviso([marta])).toEqual({ titulo: 'Marta G. debe $4.000 de un fiado que ya tiene factura.', texto })
    expect(aviso([juan])).toEqual({ titulo: 'Juan P. debe $4.000 en total, con un fiado que ya tiene factura.', texto })
    expect(aviso([marta, juan])).toEqual({
      titulo: 'Marta G. y Juan P. deben $4.000 cada uno, con un fiado que ya tiene factura.',
      texto: 'Si es el pago de uno de ellos, anotalo en su cuenta: facturando acá queda con dos facturas.',
    })
    expect(aviso()).toEqual({ titulo: 'Puede ser el pago de un fiado ya facturado.', texto })
  })
})
