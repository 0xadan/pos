// T-DIS-23 (RF-93, RN-21): fila «Grupo de precio» de la ficha (02, 13), la ubicación en el bloque de precio y la
// variante modal de Compras sin grupo. HTML del servidor (svelte/server); los flujos van en e2e/productos-grupos.spec.ts.
// Contrato asumido: BloquePrecioProducto recibe `grupo?: Snippet` y lo pinta a la derecha del precio solo en NORMAL;
// GrupoEnFicha recibe `grupo: {id, nombre, cantidadProductos} | null`, `soloLectura: boolean` y callbacks `alVer`,
// `alSacar`, `alSumar`.
import { createRawSnippet } from 'svelte'
import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'
import { CAMPOS_VACIOS } from '../../lib/formProducto'
import BloquePrecioProducto from './BloquePrecioProducto.svelte'
import FormProducto from './FormProducto.svelte'
import GrupoEnFicha from './GrupoEnFicha.svelte'

// `stores/ruta.svelte` lee `location` al importarse; en el entorno de Node no existe.
vi.hoisted(() => {
  Object.assign(globalThis, { location: { hash: '#/productos/1' } })
})

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const MARCA = 'FILA-GRUPO-PRUEBA'
const grupo = createRawSnippet(() => ({ render: () => `<div>${MARCA}</div>` }))

const propsBloque = (o: { verCosto: boolean; tipo: 'NORMAL' | 'PESABLE' | 'PRECIO_LIBRE' }) => ({
  campos: { ...CAMPOS_VACIOS, tipo: o.tipo, costo: '1850', precio: '2500', precioKg: '2500', categoriaId: 1 },
  categorias: [],
  productosApi: { precioSugerido: async () => ({ precioCentavos: 0, margenPb: 0, multiploCentavos: 0 }) },
  verCosto: o.verCosto,
  existente: true,
  grupo,
})

describe('BloquePrecioProducto: fila de grupo (RF-93)', () => {
  it('NORMAL: la fila de grupo se ve junto al precio, antes del costo', () => {
    const h = render(BloquePrecioProducto, { props: propsBloque({ verCosto: true, tipo: 'NORMAL' }) }).body
    expect(h).toContain(MARCA)
    expect(h.indexOf('prod-precio')).toBeLessThan(h.indexOf(MARCA))
    expect(h.indexOf(MARCA)).toBeLessThan(h.indexOf('prod-costo'))
  })
  it('pesable: sin fila de grupo', () => {
    expect(render(BloquePrecioProducto, { props: propsBloque({ verCosto: true, tipo: 'PESABLE' }) }).body).not.toContain(MARCA)
  })
  it('precio libre: sin fila de grupo', () => {
    expect(render(BloquePrecioProducto, { props: propsBloque({ verCosto: true, tipo: 'PRECIO_LIBRE' as never }) }).body).not.toContain(MARCA)
  })
  it('RN-21 Cajero: la fila de grupo se ve pero sin costo ni margen', () => {
    const h = render(BloquePrecioProducto, { props: propsBloque({ verCosto: false, tipo: 'NORMAL' }) }).body
    const t = texto(h)
    expect(h).toContain(MARCA)
    expect(t).not.toContain('Costo')
    expect(t).not.toContain('Margen')
  })
})

describe('GrupoEnFicha', () => {
  const g = { id: 7, nombre: 'Coca-Cola 1,5 L', cantidadProductos: 3 }
  const base = { alVer: () => {}, alSacar: () => {}, alSumar: () => {} }

  it('Dueño con grupo (02): nombre, «3 productos», «Ver grupo» y «Sacar del grupo»', () => {
    const t = texto(render(GrupoEnFicha, { props: { ...base, grupo: g, soloLectura: false } }).body)
    expect(t).toContain('Grupo de precio')
    expect(t).toContain('Coca-Cola 1,5 L')
    expect(t).toContain('3 productos')
    expect(t).toContain('Ver grupo')
    expect(t).toContain('Sacar del grupo')
  })
  it('Dueño sin grupo: ofrece sumarlo a un grupo de precio', () => {
    const t = texto(render(GrupoEnFicha, { props: { ...base, grupo: null, soloLectura: false } }).body)
    expect(t).toContain('Grupo de precio')
    expect(t).toMatch(/Sumar a un grupo/)
    expect(t).not.toContain('Sacar del grupo')
  })
  it('RN-21 Cajero (13): solo el nombre y la cantidad, sin botones', () => {
    const h = render(GrupoEnFicha, { props: { ...base, grupo: g, soloLectura: true } }).body
    const t = texto(h)
    expect(t).toContain('Coca-Cola 1,5 L')
    expect(t).toContain('3 productos')
    expect(t).not.toContain('Ver grupo')
    expect(t).not.toContain('Sacar del grupo')
    expect(h).not.toContain('<button')
  })
  it('RN-21 Cajero sin grupo: no ofrece sumar', () => {
    const h = render(GrupoEnFicha, { props: { ...base, grupo: null, soloLectura: true } }).body
    expect(h).not.toContain('<button')
  })
})

describe('FormProducto variante modal (alta desde Compras)', () => {
  it('RF-93: sin fila ni selector de grupo de precio', () => {
    const t = texto(
      render(FormProducto, {
        props: {
          productoId: null,
          categorias: [],
          proveedores: [],
          productosApi: { precioSugerido: async () => ({ precioCentavos: 0, margenPb: 0, multiploCentavos: 0 }) } as never,
          eanApi: {} as never,
          alAbrir: () => {},
          alCerrar: () => {},
          variante: 'modal' as const,
        },
      }).body,
    )
    expect(t).not.toContain('Grupo de precio')
    expect(t).not.toContain('Sumar a un grupo')
  })
})
