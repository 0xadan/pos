// T-AND1-04, lámina 04f §9: los estados al guardar o imprimir.
// RF-99 RN-30 CP-125 CP-128: si no se guardó, se dice y lo cargado queda.
import { describe, expect, it } from 'vitest'
import { ErrorApi } from '../../lib/api'
import { falloSimple } from './falloSimple'

describe('estados', () => {
  it('sin conexión al guardar y al imprimir', () => {
    const e = new ErrorApi('sin_conexion', 'x', 0)
    expect(falloSimple(e)).toEqual({ icono: 'sinred', titulo: 'No se guardó', texto: 'No hay conexión con el local. Lo que cargaste sigue acá.', probar: true })
    expect(falloSimple(e, 'imprimir')).toMatchObject({ titulo: 'No se mandó a imprimir', probar: true })
  })
  it('sin permiso, sin botón', () => {
    expect(falloSimple(new ErrorApi('sin_permiso', 'Un encargado no puede hacer esto.', 403))).toEqual({ icono: 'apagado', titulo: 'Esto lo hace solo el Dueño', texto: '', probar: false })
  })
  it('el local contestó con un error', () => {
    expect(falloSimple(new ErrorApi('error_interno', 'Algo falló.', 500))).toEqual({ icono: 'error', titulo: 'No se pudo guardar', texto: 'Lo que cargaste sigue acá.', probar: true })
  })
  it('un rechazo con motivo lo dice', () => {
    expect(falloSimple(new ErrorApi('precio_bajo_costo', 'El precio queda por debajo del costo. No se creó.', 409))).toMatchObject({
      titulo: 'No se pudo guardar',
      texto: 'El precio queda por debajo del costo. No se creó.',
      probar: false,
    })
  })
})
