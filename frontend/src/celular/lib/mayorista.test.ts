// T-AND2-02, RF-42 HU-10 CP-18 @AND-2: la calculadora de pack.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../../lib/api'
import { calcular, comparar, crearCostosVistos, quienGuarda } from './mayorista'

describe('quién guarda el costo (RN-30)', () => {
  it('solo el Dueño, con conexión', () => {
    expect(quienGuarda('DUENO', false, false)).toBe('si')
    expect(quienGuarda('DUENO', false, true)).toBe('sin_red')
    expect(quienGuarda('ENCARGADO', false, false)).toBe('no')
    expect(quienGuarda('ENCARGADO', false, true)).toBe('no')
    expect(quienGuarda('CAJERO', false, false)).toBe('no')
    expect(quienGuarda('CAJERO', true, true)).toBe('sin_red')
  })
})

describe('la cuenta', () => {
  it('HU-10: pack x 12 a $24.000 sale $2.000 cada uno, 8,1 % más caro que $1.850', () => {
    const c = calcular('12', '24.000', false)
    expect(c).toEqual({ unidades: 12, packCentavos: 2_400_000, cadaUnoCentavos: 200_000 })
    expect(comparar(c!.cadaUnoCentavos, 185_000)).toEqual({ tono: 'aten', icono: 'alerta', texto: '8,1 % más caro que la última vez' })
  })
  it('lámina 04k: $2.200 contra $2.410 es 8,7 % más barato', () => {
    expect(comparar(220_000, 241_000)).toEqual({ tono: 'listo', icono: 'ok', texto: '8,7 % más barato que la última vez' })
  })
  it('igual, y una diferencia que no llega al decimal', () => {
    expect(comparar(200_000, 200_000).texto).toBe('Igual que la última vez')
    expect(comparar(200_001, 200_000).texto).toBe('Apenas más caro que la última vez')
    expect(comparar(300_000, 200_000).texto).toBe('50 % más caro que la última vez')
  })
  it('lo que va por peso se cotiza por kilo, sin unidades', () => {
    expect(calcular('', '9.200', true)).toEqual({ unidades: 1, packCentavos: 920_000, cadaUnoCentavos: 920_000 })
  })
  it.each([
    ['', '24.000'],
    ['0', '24.000'],
    ['1,5', '24.000'],
    ['12345', '24.000'],
    ['12', ''],
    ['12', '0'],
    ['12', 'hola'],
  ])('sin números que sirvan no hay cuenta: «%s» y «%s»', (u, p) => {
    expect(calcular(u, p, false)).toBeNull()
  })
  it('menos de un centavo cada uno da 0', () => {
    expect(calcular('9999', '0,01', false)?.cadaUnoCentavos).toBe(0)
  })
})

describe('guardar el costo visto', () => {
  const costo = { productoId: 7, proveedorId: 3, unidades: 12, packCentavos: 2_640_000 }
  it('si se corta, repite la misma clave; el siguiente lleva otra', async () => {
    let n = 0
    const pedir = vi.fn().mockRejectedValueOnce(new ErrorApi('sin_conexion', 'x', 0)).mockResolvedValue({})
    const guardar = crearCostosVistos({ pedir }, () => `k-${++n}`)
    await expect(guardar(costo)).rejects.toThrow()
    await guardar(costo)
    await guardar(costo)
    expect(pedir.mock.calls.map((c) => c[2].clave_solicitud)).toEqual(['k-1', 'k-1', 'k-2'])
    expect(pedir.mock.calls[0]).toEqual([
      'POST',
      '/api/celular/costos-vistos',
      { producto_id: 7, proveedor_id: 3, unidades_por_pack: 12, precio_pack_centavos: 2_640_000, clave_solicitud: 'k-1' },
    ])
  })
})
