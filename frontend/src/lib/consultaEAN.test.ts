// U-128 (RF-12, RF-16): la presentación que trae la fuente del código («300 g») completa «Contenido neto» si está vacío.
import { describe, expect, it } from 'vitest'
import { ConsultaEAN, textoContenido } from './consultaEAN.svelte'
import { contenidoDeCantidad, indicadoresFuente, type ResultadoEAN } from './ean'
import { CAMPOS_VACIOS, type CamposProducto } from './formProducto'
import type { FotoAlta } from './fotoAlta.svelte'

const respuesta = (cantidad: string): ResultadoEAN => ({
  estado: 'encontrado',
  nombre: `Galletitas de agua ${cantidad}`,
  marca: 'Marca Ejemplo',
  cantidad,
  fuente: 'falso',
  fuentes: { nombre: 'falso', marca: 'falso', cantidad: 'falso' },
  fotoSugerida: null,
  desdeCache: false,
  productoId: null,
})

async function consultar(cantidad: string, previos: Partial<CamposProducto> = {}): Promise<CamposProducto> {
  const campos: CamposProducto = { ...CAMPOS_VACIOS, ...previos }
  const foto = { nuevaSugerencia: () => {}, sugerida: null } as unknown as FotoAlta
  await new ConsultaEAN({ consultar: async () => respuesta(cantidad) }, foto).consultar('7790000000001', campos, () => {})
  return campos
}

describe('contenidoDeCantidad', () => {
  it.each([
    ['300 g', '300', 'G'],
    ['300.0 gr', '300', 'G'],
    ['1 kg', '1.000', 'G'],
    ['2,25 L', '2.250', 'ML'],
    ['1.5 lt', '1.500', 'ML'],
    ['500 cc', '500', 'ML'],
    ['1.000 ml', '1.000', 'ML'],
  ])('«%s» → %s %s', (texto, contenido, unidadContenido) => {
    expect(contenidoDeCantidad(texto)).toEqual({ contenido, unidadContenido })
  })
  it.each(['', '6 x 200 ml', 'un paquete', '0 g', '12 u', '2,5 g'])('«%s» no se entiende', (texto) => {
    expect(contenidoDeCantidad(texto)).toBeNull()
  })
})

describe('ConsultaEAN: contenido neto', () => {
  it('completa el vacío sin tocar el nombre que armó el servidor', async () => {
    const c = await consultar('300 g')
    expect([c.contenido, c.unidadContenido]).toEqual(['300', 'G'])
    expect(c.nombre).toBe('Galletitas de agua 300 g')
  })
  it('no pisa lo escrito', async () => {
    const c = await consultar('300 g', { contenido: '250', unidadContenido: 'ML' })
    expect([c.contenido, c.unidadContenido]).toEqual(['250', 'ML'])
  })
  it('un pesable no lleva contenido', async () => {
    expect((await consultar('300 g', { tipo: 'PESABLE' })).contenido).toBe('')
  })

  // Revisor de dinero: lo que llenó una consulta no puede quedar pegado al consultar otro código (el cartel diría otro
  // precio por kilo), y tiene que verse que se llenó solo.
  it('al consultar otro código, lo que había llenado la consulta anterior se saca', async () => {
    const campos: CamposProducto = { ...CAMPOS_VACIOS }
    const foto = { nuevaSugerencia: () => {}, sugerida: null } as unknown as FotoAlta
    let cantidad = '300 g'
    const ean = new ConsultaEAN({ consultar: async () => respuesta(cantidad) }, foto)
    await ean.consultar('7790000000001', campos, () => {})
    expect(campos.contenido).toBe('300')
    cantidad = '900 g'
    await ean.consultar('7790000000002', campos, () => {})
    expect([campos.contenido, campos.unidadContenido]).toEqual(['900', 'G'])
    cantidad = '6 x 200 ml'
    await ean.consultar('7790000000003', campos, () => {})
    expect(campos.contenido).toBe('')
  })
  it('si la persona lo cambió, la consulta siguiente no lo toca', async () => {
    const campos: CamposProducto = { ...CAMPOS_VACIOS }
    const foto = { nuevaSugerencia: () => {}, sugerida: null } as unknown as FotoAlta
    const ean = new ConsultaEAN({ consultar: async () => respuesta('300 g') }, foto)
    await ean.consultar('7790000000001', campos, () => {})
    campos.contenido = '350'
    await ean.consultar('7790000000002', campos, () => {})
    expect(campos.contenido).toBe('350')
  })
  it('avisa que completó el contenido neto, mientras siga como lo dejó', async () => {
    const campos: CamposProducto = { ...CAMPOS_VACIOS }
    const foto = { nuevaSugerencia: () => {}, sugerida: null } as unknown as FotoAlta
    const ean = new ConsultaEAN({ consultar: async () => respuesta('300 g') }, foto)
    await ean.consultar('7790000000001', campos, () => {})
    const ver = () => indicadoresFuente(ean.origen, { nombre: campos.nombre, marca: campos.marca, contenido: textoContenido(campos) }).map((f) => f.etiqueta)
    expect(ver()).toEqual(['Nombre', 'Marca', 'Contenido neto'])
    campos.contenido = '350'
    expect(ver()).toEqual(['Nombre', 'Marca'])
  })
})

describe('contenidoDeCantidad: formatos con coma de miles', () => {
  it.each(['1,000 ml', '1,000 g', '1.500,5 kg', '2,500 cc'])('«%s» no se entiende con seguridad: no llena nada', (texto) => {
    expect(contenidoDeCantidad(texto)).toBeNull()
  })
  it('lo de siempre sigue andando', () => {
    expect(contenidoDeCantidad('1,5 L')).toEqual({ contenido: '1.500', unidadContenido: 'ML' })
    expect(contenidoDeCantidad('2,25 L')).toEqual({ contenido: '2.250', unidadContenido: 'ML' })
    expect(contenidoDeCantidad('1.500 kg')).toEqual({ contenido: '1.500', unidadContenido: 'G' })
    expect(contenidoDeCantidad('0,5 kg')).toEqual({ contenido: '500', unidadContenido: 'G' })
  })
})
