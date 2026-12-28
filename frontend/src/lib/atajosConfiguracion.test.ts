// RN-15, punto 87: al capturar una tecla se avisa si otra acción que se escucha a la vez ya la usa.
import { describe, expect, it } from 'vitest'
import type { Atajo } from './teclado'
import { accionQueUsa } from './atajosConfiguracion'

const atajos: Pick<Atajo, 'accion' | 'modo'>[] = [
  { accion: 'volver', modo: 'global' },
  { accion: 'buscar', modo: 'escaneo' },
  { accion: 'cantidad', modo: 'escaneo' },
  { accion: 'medio_efectivo', modo: 'cobro' },
  { accion: 'asignar_cliente', modo: 'escaneo' },
]
const teclas = { volver: 'Escape', buscar: 'b', cantidad: '*', medio_efectivo: 'e', asignar_cliente: 'c' }

describe('accionQueUsa', () => {
  it('el mismo modo o una global', () => {
    expect(accionQueUsa(atajos, teclas, 'cantidad', 'b')?.accion).toBe('buscar')
    expect(accionQueUsa(atajos, teclas, 'cantidad', 'Escape')?.accion).toBe('volver')
    expect(accionQueUsa(atajos, teclas, 'volver', 'e')?.accion).toBe('medio_efectivo')
  })
  it('«Elegir cliente» choca con los medios de cobro', () => {
    expect(accionQueUsa(atajos, teclas, 'asignar_cliente', 'e')?.accion).toBe('medio_efectivo')
  })
  it('otro modo, la propia tecla o una libre: nada', () => {
    expect(accionQueUsa(atajos, teclas, 'medio_efectivo', 'b')).toBeUndefined()
    expect(accionQueUsa(atajos, teclas, 'buscar', 'b')).toBeUndefined()
    expect(accionQueUsa(atajos, teclas, 'buscar', 'z')).toBeUndefined()
  })
})
