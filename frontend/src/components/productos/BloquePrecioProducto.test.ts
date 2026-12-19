// T-DIS-21 (RF-40, RF-92, RF-56, RN-21): forma del bloque de precio y de la tarjeta Foto del alta. HTML del servidor
// (svelte/server); el encadenado de pedidos va en lib/precioProducto.test.ts y los flujos, en e2e.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import { CAMPOS_VACIOS } from '../../lib/formProducto'
import BloquePrecioProducto from './BloquePrecioProducto.svelte'
import FotoProducto from './FotoProducto.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const props = (o: { verCosto: boolean; tipo?: 'NORMAL' | 'PESABLE'; costo?: string; precio?: string }) => ({
  campos: { ...CAMPOS_VACIOS, tipo: o.tipo ?? 'NORMAL', costo: o.costo ?? '', precio: o.precio ?? '', precioKg: o.precio ?? '', categoriaId: 1 },
  categorias: [],
  productosApi: { precioSugerido: async () => ({ precioCentavos: 0, margenPb: 0, multiploCentavos: 0 }) },
  verCosto: o.verCosto,
  existente: false,
})

describe('BloquePrecioProducto', () => {
  it('Dueño: precio de venta arriba y «Calcular desde el costo» con costo, impuestos, otros y margen; sin botón Calcular', () => {
    const h = render(BloquePrecioProducto, { props: props({ verCosto: true }) }).body
    const t = texto(h)
    expect(t).toContain('Precio de venta')
    expect(t).toContain('Calcular desde el costo')
    expect(t).toMatch(/Ya incluidos.*\+ IVA 21 %.*\+ IVA 10,5 %/)
    expect(t).toContain('Otros')
    expect(t).toContain('Margen')
    expect(h.indexOf('prod-precio')).toBeLessThan(h.indexOf('prod-costo'))
    expect(h).not.toContain('calcular-precio')
    expect(t).not.toContain('Sumar impuestos')
  })
  it('costo vacío: sin «Costo final» ni «Ganás», con la guía «Sin costo: …»', () => {
    const t = texto(render(BloquePrecioProducto, { props: props({ verCosto: true, precio: '1000' }) }).body)
    expect(t).toContain('Sin costo: escribí el precio, o cargá el costo y el margen y se calcula solo.')
    expect(t).not.toContain('Costo final')
    expect(t).not.toContain('Ganás')
  })
  it('con costo y precio: «Costo final $… · Ganás $… por unidad»', () => {
    const t = texto(render(BloquePrecioProducto, { props: props({ verCosto: true, costo: '2250', precio: '3540' }) }).body)
    expect(t).toContain('Costo final $2.250')
    // T-DIS-23: el margen sobre el costo va entre paréntesis: $1.290 sobre $2.250 = 57,33 %.
    expect(t).toMatch(/Ganás \$1\.290 \(57,33 %\)/)
    expect(t).not.toContain('por unidad')
  })
  it('pesable: «Precio por kg», «Costo por kg» y «por kg»', () => {
    const t = texto(render(BloquePrecioProducto, { props: props({ verCosto: true, tipo: 'PESABLE', costo: '1000', precio: '1500' }) }).body)
    expect(t).toContain('Precio por kg')
    expect(t).toContain('Costo por kg')
    expect(t).toContain('por kg')
    expect(t).toMatch(/Ganás \$500/)
  })
  it('RN-21: sin permiso de costo solo se ve el precio', () => {
    const t = texto(render(BloquePrecioProducto, { props: props({ verCosto: false, costo: '2250', precio: '3540' }) }).body)
    expect(t).toContain('Precio de venta')
    expect(t).not.toContain('Calcular desde el costo')
    expect(t).not.toContain('Costo')
    expect(t).not.toContain('Margen')
  })
})

describe('FotoProducto en el alta (RF-56)', () => {
  const base = { esDueno: true, alCambiar: () => {}, alAviso: () => {} }
  it('sin producto: Subir foto y webcam, sin «Quitar fondo» (hace falta el producto creado)', () => {
    const h = render(FotoProducto, { props: { ...base, productoId: null, fotoUrl: null } }).body
    expect(h).toContain('foto-subir')
    expect(h).toContain('foto-webcam')
    expect(h).not.toContain('foto-quitar-fondo')
  })
  it('con la foto elegida en memoria: vista previa y «Quitar foto», todavía sin «Quitar fondo»', () => {
    const h = render(FotoProducto, { props: { ...base, productoId: null, fotoUrl: 'data:image/png;base64,AAAA' } }).body
    expect(h).toContain('foto-miniatura')
    expect(h).toContain('foto-quitar"')
    expect(h).not.toContain('foto-quitar-fondo')
  })
})
