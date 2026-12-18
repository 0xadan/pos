// RF-15, CP-76 (T-PC6-21): «Qué trae», nombre propuesto y mensajes de los modelos de etiqueta.
import { describe, expect, it } from 'vitest'
import { esErrorDeSvg, nombreDeArchivo, partirMensaje, queTrae } from './etiquetaModeloMuestra'

describe('queTrae', () => {
  it('lo que tiene primero y lo que no después', () => {
    const f = queTrae(['nombre', 'precio', 'precio_kilo', 'fecha'], true)
    expect(f.map((x) => `${x.tiene ? '✓' : '–'} ${x.texto}`)).toEqual([
      '✓ Nombre',
      '✓ Precio',
      '✓ Código de barras',
      '✓ Precio por kilo',
      '✓ Fecha',
      '– Cada 100 g: no tiene',
    ])
  })
  it('sin kilo ni 100 g lo dice junto, y el precio de antes solo si lo trae', () => {
    const f = queTrae(['nombre', 'precio', 'antes', 'fecha'], false).map((x) => x.texto)
    expect(f).toEqual(['Nombre', 'Precio', 'Precio de antes', 'Fecha', 'Código de barras: no tiene', 'Por kilo y cada 100 g: no tiene'])
    expect(queTrae(['nombre', 'precio'], false).map((x) => x.texto)).not.toContain('Precio de antes')
  })
})

describe('textos', () => {
  it('nombre propuesto', () => {
    expect(nombreDeArchivo('gondola-almacen.svg')).toBe('Gondola almacen')
    expect(nombreDeArchivo('.svg')).toBe('')
  })
  it('parte el mensaje en la primera oración', () => {
    expect(partirMensaje('El modelo mide 600 de ancho. Tiene que medir 576, que es el ancho del papel.')).toEqual({
      titulo: 'El modelo mide 600 de ancho.',
      resto: 'Tiene que medir 576, que es el ancho del papel.',
    })
    expect(partirMensaje('Ya hay 20 modelos.')).toEqual({ titulo: 'Ya hay 20 modelos.', resto: '' })
  })
  it('errores del archivo', () => {
    expect(esErrorDeSvg('svg_ancho')).toBe(true)
    expect(esErrorDeSvg('modelo_muy_grande')).toBe(true)
    expect(esErrorDeSvg('modelo_repetido')).toBe(false)
  })
})
