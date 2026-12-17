// RF-56: la única regla de ruta de foto propia (lib/fotoUrl.ts).
import { describe, expect, it } from 'vitest'
import { fotoUrlPropia } from './fotoUrl'

describe('fotoUrlPropia', () => {
  it.each(['/api/productos/12/foto', '/api/productos/1/foto?v=abc123'])('acepta %s', (u) => {
    expect(fotoUrlPropia(u)).toBe(u)
  })
  it.each([
    '/api/productos/0/foto',
    '/api/productos/012/foto',
    '/api/productos/1/foto?v=',
    '/api/productos/1/foto?v=a"b',
    '/api/productos/1/foto?v=a&x=1',
    '/api/productos/1/foto/x',
    '/api/productos/1/fotox',
    '/api/productos/1/foto\n',
    'https://x.com/api/productos/1/foto',
    '',
  ])('rechaza %j', (u) => {
    expect(fotoUrlPropia(u)).toBeNull()
  })
  it.each([null, undefined, 5, {}])('rechaza lo que no es texto (%s)', (u) => {
    expect(fotoUrlPropia(u)).toBeNull()
  })
})
