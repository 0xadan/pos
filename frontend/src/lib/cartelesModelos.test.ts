// RF-16 (ADR 0068, plan T-PC5-03): medios, galería, orientación, tamaño de la imagen y último modelo.
import { describe, expect, it } from 'vitest'
import type { Partes } from './cartelesApi'
import {
  claveUltimoModelo,
  galeria,
  galeriaUnica,
  guardarUltimoModelo,
  mediosDisponibles,
  medioInicial,
  modeloInicial,
  moldeDe,
  opcionesDestacar,
  orientacionEfectiva,
  orientacionFija,
  porHojaPosibles,
  tamanoDestino,
  type Almacen,
} from './cartelesModelos'

function partes(extra: Partial<Partes> = {}): Partes {
  return {
    oferta_id: 5,
    version: '0123456789abcdef',
    tipo: 'CANTIDAD',
    estado: 'ACTIVA',
    vigente_ahora: true,
    titulo: 'Coca-Cola 2,25 L',
    banda: 'LLEVANDO 3',
    comercio: 'Almacén',
    productos: [],
    precio_centavos: 420000,
    antes_centavos: 450000,
    ahorro_centavos: 30000,
    porcentaje: 6,
    cada_una_centavos: 140000,
    condicion: null,
    descuento_centavos: null,
    descuento_pb: null,
    precio_unidad: null,
    vigencia: { desde: '2026-12-14T03:00:00Z', hasta: '2026-12-20T03:00:00Z', dias: 6, dias_semana: [], solo_hoy: false, texto: '' },
    modelos: {
      vertical: ['precio_gigante', 'semana', 'estrella', 'antes_ahora', 'cinta'],
      horizontal: ['precio_gigante', 'semana', 'estrella', 'antes_ahora', 'cinta'],
      tira: [],
      a4: ['precio', 'porcentaje'],
    },
    ...extra,
  }
}

function almacenFalso(): Almacen & { datos: Map<string, string> } {
  const datos = new Map<string, string>()
  return { datos, getItem: (k) => datos.get(k) ?? null, setItem: (k, v) => void datos.set(k, v) }
}

describe('tamanoDestino', () => {
  const epson = (anchoMm: number, altoMm: number) => tamanoDestino({ tipo: 'epson', anchoMm, altoMm })
  it('Epson vertical 72 × 110 → 576 × 880', () => {
    expect(epson(72, 110)).toMatchObject({ ancho: 576, alto: 880, girar: false, error: null })
  })
  it('Góndola 150 × 72 sale girada → 576 × 1200 (se dibuja a 1200 × 576)', () => {
    expect(epson(150, 72)).toMatchObject({ ancho: 576, alto: 1200, girar: true, dibujoAncho: 1200, dibujoAlto: 576 })
  })
  it('cuadrado (72 × 72): no gira', () => {
    expect(epson(72, 72)).toMatchObject({ ancho: 576, alto: 576, girar: false })
  })
  it('milímetros fraccionarios: el ancho se redondea al punto más cercano (72,06 → 576; 72,07 → 577)', () => {
    expect(epson(72.06, 110)).toMatchObject({ dibujoAncho: 576, ancho: 576 })
    expect(epson(72.07, 110)).toMatchObject({ dibujoAncho: 577, ancho: 577 })
  })
  it('RF-16 la lista de ofertas con pocas ofertas (72 × 50) sale derecha: 576 de ancho', () => {
    expect(tamanoDestino({ tipo: 'epson', anchoMm: 72, altoMm: 50, sinGirar: true })).toMatchObject({ ancho: 576, alto: 400, girar: false })
  })
  it('tira 180 × 72 → 576 × 1440', () => {
    expect(epson(180, 72)).toMatchObject({ ancho: 576, alto: 1440, girar: true })
  })
  it('A4 a 300 dpi según los por hoja y la orientación', () => {
    const a4 = (porHoja: 1 | 2 | 4, orientacion: 'vertical' | 'horizontal') => tamanoDestino({ tipo: 'a4', porHoja, orientacion })
    expect(a4(1, 'vertical')).toMatchObject({ ancho: 2480, alto: 3508, girar: false })
    expect(a4(1, 'horizontal')).toMatchObject({ ancho: 3508, alto: 2480 })
    expect(a4(2, 'horizontal')).toMatchObject({ ancho: 2480, alto: 1754, dibujoAncho: 2480, dibujoAlto: 3508, recortar: true })
    expect(a4(4, 'vertical')).toMatchObject({ ancho: 1240, alto: 1754, dibujoAncho: 2480, dibujoAlto: 3508, recortar: true })
    expect(a4(1, 'horizontal').recortar).toBe(false)
  })
  it('576 × 4001 no entra: «El cartel es demasiado largo.»; 4000 sí', () => {
    expect(epson(72, 500.125).error).toBe('El cartel es demasiado largo.')
    expect(epson(72, 500).error).toBeNull()
  })
})

describe('galería por tipo y medio', () => {
  it('RF-16 (0134) el Estante de una oferta de precio: «Estante» primero y «Verdulería» para elegir', () => {
    const p = partes({ tipo: 'PRECIO', modelos: { vertical: [], horizontal: [], tira: ['estante', 'verduleria'], a4: [] } })
    expect(galeria(p, 'estante').map((g) => g.nombre)).toEqual(['Estante', 'Verdulería'])
    expect(modeloInicial(p, 'estante', null)).toBe('estante')
  })

  it('Cantidad en Mostrador: los cinco modelos de 80 mm con sus nombres', () => {
    expect(galeria(partes(), 'mostrador').map((m) => m.nombre)).toEqual(['Precio gigante', 'De la semana', 'Estrella', 'Antes y ahora', 'Cinta'])
  })
  it('la A4 «precio» se llama como el tipo: Por cantidad', () => {
    expect(galeria(partes(), 'vidriera')[0].nombre).toBe('Por cantidad')
    expect(galeria(partes({ tipo: 'COMBO' }), 'vidriera')[0].nombre).toBe('Combo')
  })
  it('CRUZADA: solo Vidriera; Góndola, Mostrador y Estante sin modelos', () => {
    const p = partes({ tipo: 'CRUZADA', modelos: { vertical: [], horizontal: [], tira: [], a4: ['porcentaje', 'condicion'] } })
    expect(mediosDisponibles(p)).toEqual(['vidriera'])
    expect(medioInicial(p)).toBe('vidriera')
  })
  it('2x1 de Cantidad: la tira trae un solo modelo, ya elegido', () => {
    const p = partes({ modelos: { vertical: ['precio_gigante'], horizontal: ['precio_gigante'], tira: ['dos_por_uno'], a4: ['precio', 'dos_por_uno'] } })
    expect(galeria(p, 'estante')).toEqual([{ id: 'dos_por_uno', nombre: '2x1' }])
    expect(galeriaUnica(p, 'estante')).toBe(true)
    expect(galeriaUnica(p, 'mostrador')).toBe(true)
    expect(galeriaUnica(partes(), 'mostrador')).toBe(false)
  })
  it('abre en Mostrador cuando se puede; si no, en el primero que sirve', () => {
    expect(medioInicial(partes())).toBe('mostrador')
    expect(medioInicial(partes({ modelos: { vertical: [], horizontal: ['semana'], tira: [], a4: ['precio'] } }))).toBe('gondola')
  })
  it('el molde que dibuja cada medio; la fiambrería tiene el suyo', () => {
    expect(moldeDe('mostrador', 'semana')).toBe('vertical80')
    expect(moldeDe('gondola', 'semana')).toBe('horizontal80')
    expect(moldeDe('estante', 'combo')).toBe('tira')
    expect(moldeDe('vidriera', 'precio')).toBe('a4')
    expect(moldeDe('vidriera', 'fiambreria')).toBe('fiambre')
  })
})

describe('orientación y por hoja', () => {
  it('de a 2 solo horizontal; de a 4 vertical; de a 1 se elige', () => {
    expect(orientacionFija('precio', 2)).toBe('horizontal')
    expect(orientacionFija('precio', 4)).toBe('vertical')
    expect(orientacionFija('precio', 1)).toBeNull()
    expect(orientacionEfectiva('horizontal', 'precio', 1)).toBe('horizontal')
    expect(orientacionEfectiva('vertical', 'precio', 2)).toBe('horizontal')
  })
  it('Fiambrería siempre vertical y sin de a 4', () => {
    expect(orientacionFija('fiambreria', 1)).toBe('vertical')
    expect(orientacionFija('fiambreria', 2)).toBe('vertical')
    expect(orientacionEfectiva('horizontal', 'fiambreria', 1)).toBe('vertical')
    expect(porHojaPosibles()).toEqual([1, 2, 4])
    expect(porHojaPosibles()).toEqual([1, 2, 4])
  })
})

describe('Destacar', () => {
  it('precio y ahorro con el texto del cartel', () => {
    expect(opcionesDestacar(partes())).toEqual([
      { id: 'precio', nombre: '3 x $4.200' },
      { id: 'ahorro', nombre: 'Ahorrás $300' },
    ])
  })
  it('sin ahorro, un solo chip', () => {
    const p = partes({ tipo: 'PRECIO', banda: 'OFERTA', precio_centavos: 180000, ahorro_centavos: null, porcentaje: null })
    expect(opcionesDestacar(p)).toEqual([{ id: 'precio', nombre: '$1.800' }])
  })
})

describe('último modelo por tipo', () => {
  it('sin nada guardado, el primero de Partes.modelos', () => {
    expect(modeloInicial(partes(), 'mostrador', almacenFalso())).toBe('precio_gigante')
  })
  it('guarda y recupera por medio y tipo', () => {
    const a = almacenFalso()
    guardarUltimoModelo('mostrador', 'CANTIDAD', 'cinta', a)
    expect(a.datos.get('pos.carteles.modelo.mostrador.CANTIDAD')).toBe('cinta')
    expect(claveUltimoModelo('vidriera', 'PRECIO')).toBe('pos.carteles.modelo.vidriera.PRECIO')
    expect(modeloInicial(partes(), 'mostrador', a)).toBe('cinta')
    expect(modeloInicial(partes({ tipo: 'PRECIO' }), 'mostrador', a)).toBe('precio_gigante')
    expect(modeloInicial(partes(), 'gondola', a)).toBe('precio_gigante')
  })
  it('un modelo guardado que ya no sirve se ignora', () => {
    const a = almacenFalso()
    guardarUltimoModelo('mostrador', 'CANTIDAD', 'cinta', a)
    const p = partes({ modelos: { vertical: ['precio_gigante', 'semana'], horizontal: [], tira: [], a4: [] } })
    expect(modeloInicial(p, 'mostrador', a)).toBe('precio_gigante')
  })
  it('sin almacén no falla', () => {
    expect(modeloInicial(partes(), 'mostrador', null)).toBe('precio_gigante')
    expect(() => guardarUltimoModelo('mostrador', 'CANTIDAD', 'cinta', null)).not.toThrow()
  })
})
