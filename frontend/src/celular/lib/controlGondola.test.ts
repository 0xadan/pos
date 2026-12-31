// RF-96 (T-AND3-04): contestar si el cartel dice el precio del sistema.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../../lib/api'
import { crearControl, detalleControl, haceCuanto, llevaCartel } from './controlGondola'
import { cuando, type Ficha } from './fichaCelular'

const YERBA = { id: 7, nombre: 'Yerba Playadito 1 kg', precio: 485_000, pesable: false, sinPrecioFijo: false, etiqueta: null, oferta: null } as unknown as Ficha
const CORTE = new ErrorApi('sin_conexion', 'x', 0)

function armar(op: { sinRed?: boolean; encolar?: () => Promise<{ id: number; yaEstaba: boolean }>; fallida?: number | null; yaPedida?: boolean; lleno?: boolean } = {}) {
  const orden: string[] = []
  const cola = {
    anotar: vi.fn(async (n: { tipo: string }) => {
      if (op.lleno) throw new ErrorApi('sin_lugar', 'Este celular no la pudo guardar. No quedó anotado.', 0)
      orden.push(n.tipo)
      return 'k'
    }),
    tiene: () => op.yaPedida === true,
  }
  const productos = {
    encolarEtiqueta: vi.fn(op.encolar ?? (async () => ({ id: 31, yaEstaba: false }))),
    imprimirEtiquetas: vi.fn(async (ids: number[]) => {
      orden.push('IMPRESA')
      return { impresas: ids, fallidaId: op.fallida ?? null, mensaje: '' }
    }),
  }
  const recorrida = { sumar: vi.fn() }
  const control = crearControl({ cola: cola as never, productos: productos as never, recorrida: recorrida as never, sinRed: () => op.sinRed === true })
  return { control, cola, productos, recorrida, orden }
}
const anotado = (coincide: boolean) => ({ tipo: 'CONTROL', nombre: YERBA.nombre, datos: { producto_id: 7, coincide, precio_centavos: 485_000 } })

describe('contestar', () => {
  it('«Sí»: queda anotado con el precio que se vio y no imprime', async () => {
    const { control, cola, productos, recorrida } = armar()
    expect(await control.responder(YERBA, true)).toBe('Anotado')
    expect(cola.anotar.mock.calls).toEqual([[anotado(true)]])
    expect(recorrida.sumar).toHaveBeenCalledWith(7, true)
    expect(productos.encolarEtiqueta).not.toHaveBeenCalled()
  })
  it('«No»: anota y después imprime esa etiqueta', async () => {
    const { control, cola, productos, recorrida, orden } = armar()
    expect(await control.responder(YERBA, false)).toBe('Etiqueta impresa')
    expect(cola.anotar.mock.calls).toEqual([[anotado(false)]])
    expect(productos.encolarEtiqueta).toHaveBeenCalledWith(7)
    expect(productos.imprimirEtiquetas).toHaveBeenCalledWith([31])
    expect(recorrida.sumar).toHaveBeenCalledWith(7, false)
    expect(orden).toEqual(['CONTROL', 'IMPRESA'])
  })
  it('la impresora no anda: el control vale igual y la etiqueta queda en la cola', async () => {
    const { control, cola } = armar({ fallida: 31 })
    expect(await control.responder(YERBA, false)).toBe('No se pudo imprimir. Quedó en Imprimir.')
    expect(cola.anotar).toHaveBeenCalledTimes(1)
  })
  it('la PC rechaza la etiqueta: dice por qué', async () => {
    const { control } = armar({ encolar: () => Promise.reject(new ErrorApi('de_baja', 'El producto está dado de baja.', 409)) })
    expect(await control.responder(YERBA, false)).toBe('El producto está dado de baja.')
  })
  it('RN-29 sin conexión, o si se corta: la etiqueta queda pedida, una sola vez', async () => {
    for (const op of [{ sinRed: true }, { encolar: () => Promise.reject(CORTE) }]) {
      const { control, orden, productos } = armar(op)
      expect(await control.responder(YERBA, false)).toBe('Etiqueta pedida. Sube sola al volver la conexión')
      expect(orden).toEqual(['CONTROL', 'ETIQUETA'])
      expect(productos.imprimirEtiquetas).not.toHaveBeenCalled()
    }
    const { control, orden } = armar({ sinRed: true, yaPedida: true })
    await control.responder(YERBA, false)
    expect(orden).toEqual(['CONTROL'])
  })
  it('si el celular no lo pudo guardar, falla y no cuenta ni imprime', async () => {
    const { control, recorrida, productos } = armar({ lleno: true })
    await expect(control.responder(YERBA, false)).rejects.toThrow('No quedó anotado')
    expect(recorrida.sumar).not.toHaveBeenCalled()
    expect(productos.encolarEtiqueta).not.toHaveBeenCalled()
  })
})

describe('textos', () => {
  const ahora = new Date('2026-12-30T15:00:00Z')
  it('cuándo cambió el precio y cuándo salió la etiqueta', () => {
    const [cambio, impresa] = ['2026-12-20T15:00:00Z', '2026-12-18T15:00:00Z']
    expect(detalleControl({ ...YERBA, cambioEn: cambio, etiqueta: { pendiente: false, impresaEn: impresa } }, ahora)).toEqual([`Cambió ${cuando(cambio, ahora)} · etiqueta impresa ${cuando(impresa, ahora)}`])
    expect(detalleControl({ ...YERBA, etiqueta: { pendiente: true }, oferta: '2 × $8.500,00' }, ahora)).toEqual(['Etiqueta sin imprimir', 'En oferta: 2 × $8.500,00'])
    expect(detalleControl({ ...YERBA, oferta: 'Ninguna vigente' }, ahora)).toEqual([])
  })
  it('hace cuánto no se mira, por día de Buenos Aires', () => {
    expect(haceCuanto(null, ahora)).toBe('Nunca se miró')
    expect(haceCuanto('2026-12-30T04:00:00Z', ahora)).toBe('Se miró hoy')
    expect(haceCuanto('2026-12-30T01:00:00Z', ahora)).toBe('Se miró ayer')
    expect(haceCuanto('2026-11-12T15:00:00Z', ahora)).toBe('Hace 48 días')
  })
  it('sin precio fijo no lleva cartel', () => {
    expect(llevaCartel(YERBA)).toBe(true)
    expect(llevaCartel({ ...YERBA, sinPrecioFijo: true, precio: null })).toBe(false)
    expect(llevaCartel({ ...YERBA, precio: 0 })).toBe(false)
  })
})
