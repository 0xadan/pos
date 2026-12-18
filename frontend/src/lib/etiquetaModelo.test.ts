// RF-15, CP-76: armado puro de la etiqueta con modelo. Plan T-PC6-21, tanda 3.
import { describe, expect, it } from 'vitest'
import {
  achicarPrecio,
  anchoDisponible,
  barrasASvg,
  barrasEan,
  escaparXml,
  familiaDe,
  marcasEn,
  partirNombre,
  reemplazarMarcas,
} from './etiquetaModelo'
import type { TextosEtiqueta } from './modelosEtiquetaApi'

// Cada letra mide medio tamaño de ancho.
const medir = (t: string, tam: number) => t.length * tam * 0.5

const textos: TextosEtiqueta = { nombre: 'Yerba', precio: '$1.250,50', precio_kilo: '$12.000,00', precio_100g: '$1.200,00', antes: '', fecha: '18/12/2026' }

describe('escaparXml', () => {
  it('escapa los cinco', () => {
    expect(escaparXml(`a&b<c>"d"'e'`)).toBe('a&amp;b&lt;c&gt;&quot;d&quot;&apos;e&apos;')
  })
})

describe('reemplazarMarcas', () => {
  it('reemplaza y deja vacía la marca sin dato', () => {
    expect(reemplazarMarcas('{{nombre}} {{precio}} antes {{antes}}|', textos)).toBe('Yerba $1.250,50 antes |')
  })
  it('precio_kilo y precio_100g no se pisan con precio', () => {
    expect(reemplazarMarcas('{{precio_kilo}} {{precio_100g}}', textos)).toBe('$12.000,00 $1.200,00')
  })
  it('A7: un producto llamado «{{precio}}» sale tal cual, no se vuelve a reemplazar', () => {
    const t = { ...textos, nombre: '{{precio}}' }
    expect(reemplazarMarcas('{{nombre}}', t)).toBe('{{precio}}')
    expect(reemplazarMarcas('{{nombre}} - {{precio}}', t)).toBe('{{precio}} - $1.250,50')
  })
  it('marcasEn', () => {
    expect(marcasEn('{{precio}} y {{nombre}} {{precio}}')).toEqual(['nombre', 'precio'])
  })
})

describe('familiaDe', () => {
  it('Liberation y genéricas; lo demás, Sans', () => {
    expect(familiaDe('Liberation Serif')).toBe('CartelSerif')
    expect(familiaDe("'Liberation Sans', serif")).toBe('CartelSans')
    expect(familiaDe('serif')).toBe('CartelSerif')
    expect(familiaDe('sans-serif')).toBe('CartelSans')
    expect(familiaDe('Comic Sans MS')).toBe('CartelSans')
    expect(familiaDe(null)).toBe('CartelSans')
  })
})

describe('anchoDisponible', () => {
  it('data-ancho manda; sin él, del x al borde', () => {
    expect(anchoDisponible(20, 'start', 300)).toBe(300)
    expect(anchoDisponible(20, 'start', 900)).toBe(576)
    expect(anchoDisponible(20, null, null)).toBe(556)
    expect(anchoDisponible(500, 'end', null)).toBe(500)
    expect(anchoDisponible(100, 'middle', null)).toBe(200)
  })
})

describe('partirNombre', () => {
  it('entra: sin cambios', () => {
    expect(partirNombre('Yerba', 200, 40, medir)).toEqual({ lineas: ['Yerba'], tamano: 40 })
  })
  it('achica hasta que entre sin pasar del 70 %', () => {
    // 20 letras: a 40 mide 400; ancho 330 → entra a 33.
    const r = partirNombre('x'.repeat(20), 330, 40, medir)
    expect(r.lineas).toHaveLength(1)
    expect(r.tamano).toBe(33)
  })
  it('si ni al 70 % entra, 2 renglones por palabras al 70 %', () => {
    const r = partirNombre('Yerba Mate Playadito Suave 1 kg', 150, 40, medir)
    expect(r.tamano).toBe(28)
    expect(r.lineas).toHaveLength(2)
    expect(r.lineas.every((l) => medir(l, 28) <= 150)).toBe(true)
    expect(r.lineas[0].startsWith('Yerba Mate')).toBe(true)
  })
  it('el segundo renglón se corta con puntos suspensivos si sobra', () => {
    const r = partirNombre('Aaaa Bbbb Cccc Dddd Eeee Ffff Gggg Hhhh Iiii Jjjj', 100, 40, medir)
    expect(r.lineas).toHaveLength(2)
    expect(r.lineas[1].endsWith('…')).toBe(true)
    expect(medir(r.lineas[1], r.tamano)).toBeLessThanOrEqual(100)
  })
  it('una palabra larguísima se corta en dos', () => {
    const r = partirNombre('x'.repeat(60), 100, 40, medir)
    expect(r.lineas.length).toBeLessThanOrEqual(2)
    expect(r.lineas.every((l) => medir(l, r.tamano) <= 100)).toBe(true)
  })
})

describe('achicarPrecio', () => {
  it('solo achica, nunca parte; no baja de 8', () => {
    expect(achicarPrecio('$1.250,50', 1000, 60, medir)).toBe(60)
    expect(achicarPrecio('$1.250,50', 200, 60, medir)).toBe(44) // 9 letras: 9*44*.5 = 198
    expect(achicarPrecio('$1.250,50', 5, 60, medir)).toBe(8)
  })
})

describe('barrasEan', () => {
  const r = { x: 10, y: 20, width: 190, height: 50 }
  it('EAN-13 válido: módulo de 2, centrado, barras dentro del recuadro', () => {
    const b = barrasEan('4006381333931', r)
    expect(b.length).toBeGreaterThan(20)
    expect(b[0].x).toBe(10) // 190 = 95 × 2: sin margen; empieza con barra
    expect(b[0].width).toBe(2)
    const ult = b[b.length - 1]
    expect(ult.x + ult.width).toBeLessThanOrEqual(10 + 190)
    expect(b.every((x) => x.y === 20 && x.height === 50)).toBe(true)
  })
  it('sin EAN válido o sin lugar, no hay barras', () => {
    expect(barrasEan('4006381333932', r)).toEqual([])
    expect(barrasEan(null, r)).toEqual([])
    expect(barrasEan('4006381333931', { ...r, width: 90 })).toEqual([])
  })
  it('EAN-8', () => {
    expect(barrasEan('73513537', { x: 0, y: 0, width: 134, height: 10 }).length).toBeGreaterThan(10)
  })
  it('barrasASvg', () => {
    expect(barrasASvg([{ x: 1, y: 2, width: 3, height: 4 }])).toBe('<rect x="1" y="2" width="3" height="4" fill="#000"/>')
  })
})
