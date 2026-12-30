// T-AND1-02 tanda 2. RF-23: la clave_solicitud es la misma mientras no se sepa si el pedido entró.
//
// Contrato (frontend/src/celular/lib/solicitud.ts):
//   crearSolicitud(nuevaClave: () => string): { clave(datos: object): string; cerrar(): void }
import { describe, expect, it } from 'vitest'
import { crearSolicitud } from './solicitud'

const contador = () => {
  let n = 0
  return () => `k${++n}`
}

describe('clave de solicitud', () => {
  it('reintentar los mismos datos repite la clave; datos distintos piden otra', () => {
    const s = crearSolicitud(contador())
    const datos = { producto_id: 1, precio_centavos: 290_000 }
    expect(s.clave(datos)).toBe('k1')
    expect(s.clave({ ...datos })).toBe('k1')
    expect(s.clave({ ...datos, precio_centavos: 300_000 })).toBe('k2')
  })

  it('cerrado el pedido, los mismos datos son otro pedido («Deshacer» y volver a cambiar)', () => {
    const s = crearSolicitud(contador())
    s.clave({ a: 1 })
    s.cerrar()
    expect(s.clave({ a: 1 })).toBe('k2')
  })
})
