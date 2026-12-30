// RF-78 (T-AND2-03): responder un renglón. Lo pesable no se lleva «de menos»: se anota el peso que dio.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { Compra, RenglonCompra } from '../lib/compra'
import HojaResponder from './HojaResponder.svelte'

const renglon: RenglonCompra = { id: 1, productoId: 10, nombre: 'Queso', pesable: true, rubro: 'Fiambres', motivo: null, cantidad: 12_000, porBulto: 1, piezas: null, ultimoCosto: 900_000, respuesta: null }
const compra: Compra = { id: 5, proveedor: 'Vital', compradorId: 2, comprador: 'Marta', mandadoPor: 'Adán', mandadoEn: 'h', conCostos: true, tope: 1, efectivo: 0, consultarDesde: 1000, renglones: [renglon], fotos: 0, terminada: false }
const nada = async () => {}
const pintar = (r: RenglonCompra) => render(HojaResponder, { props: { compra, renglon: r, responder: nada, reemplazar: () => {}, cerrar: () => {} } }).body

describe('pesable', () => {
  it('ofrece «Otro peso»; lo demás sigue con «Llevé menos»', () => {
    expect(pintar(renglon)).toContain('Otro peso')
    expect(pintar(renglon)).not.toContain('Llevé menos')
    expect(pintar({ ...renglon, pesable: false, cantidad: 24_000, porBulto: 12 })).toContain('Llevé menos')
  })
  it('con otro peso anotado, ese botón queda marcado', () => {
    const respuesta = { resultado: 'LLEVADO' as const, cantidad: 12_350, porBulto: 1, precioBulto: 900_000, reemplazo: null, hora: 'h' }
    expect(pintar({ ...renglon, respuesta })).toMatch(/class="btn borde[^"]*elegida[^"]*"[^>]*>(?:(?!<\/button>)[\s\S])*Otro peso/)
  })
})
