// RF-15, RF-16, RN-21 (T-DIS-18, propuesta 0061): pestañas de «Etiquetas y carteles» y sus permisos.
import { describe, expect, it } from 'vitest'
import { hrefPestanaEtiquetas, pestanaEtiquetasPermitida, pestanasEtiquetasPara, sumarIds, textoElegidos, textoPestanaConCuenta } from './etiquetasPantalla'
import { esPantallaGestion, hrefGestion, navGestionPara, pantallaPermitida } from './gestion'

describe('pestañas de Etiquetas y carteles', () => {
  it('el Dueño ve las tres; el Cajero, solo las etiquetas de góndola', () => {
    expect(pestanasEtiquetasPara('DUENO').map((p) => p.id)).toEqual(['etiquetas', 'carteles', 'modelos'])
    expect(pestanasEtiquetasPara(null).map((p) => p.id)).toEqual(['etiquetas', 'carteles', 'modelos'])
    expect(pestanasEtiquetasPara('CAJERO').map((p) => p.id)).toEqual(['etiquetas'])
  })

  it('la subruta elige la pestaña; una que el rol no ve o desconocida entra por «Etiquetas de góndola»', () => {
    expect(pestanaEtiquetasPermitida([], 'DUENO')).toBe('etiquetas')
    expect(pestanaEtiquetasPermitida(['carteles'], 'DUENO')).toBe('carteles')
    expect(pestanaEtiquetasPermitida(['modelos'], 'DUENO')).toBe('modelos')
    expect(pestanaEtiquetasPermitida(['carteles'], 'CAJERO')).toBe('etiquetas')
    expect(pestanaEtiquetasPermitida(['modelos'], 'CAJERO')).toBe('etiquetas')
    expect(pestanaEtiquetasPermitida(['otra'], 'DUENO')).toBe('etiquetas')
  })

  it('los hash de cada pestaña', () => {
    expect(hrefPestanaEtiquetas('etiquetas')).toBe('#/etiquetas')
    expect(hrefPestanaEtiquetas('carteles')).toBe('#/etiquetas/carteles')
    expect(hrefPestanaEtiquetas('modelos')).toBe('#/etiquetas/modelos')
    expect(hrefGestion('etiquetas')).toBe('#/etiquetas')
  })

  it('es una pantalla de gestión, también para el Cajero (lo que hacía en el modal de etiquetas)', () => {
    expect(esPantallaGestion('etiquetas')).toBe(true)
    expect(pantallaPermitida('etiquetas', 'CAJERO')).toBe(true)
    expect(navGestionPara('CAJERO').some((i) => i.id === 'etiquetas')).toBe(true)
  })

  it('textos', () => {
    expect(textoPestanaConCuenta('Carteles de oferta', 2)).toBe('Carteles de oferta · 2')
    expect(textoPestanaConCuenta('Carteles de oferta', 0)).toBe('Carteles de oferta')
    expect(textoElegidos(1)).toBe('1 elegido')
    expect(textoElegidos(5)).toBe('5 elegidos')
    expect(sumarIds([1, 2], [2, 3])).toEqual([1, 2, 3])
  })
})
