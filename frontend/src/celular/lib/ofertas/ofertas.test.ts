// RF-95 RF-14 RN-06 RN-18: el celular sin conexión cobra lo mismo que la PC. Los vectores de
// testdata/ofertas/ticket.json los genera y los verifica Go (pos/dominio/ofertas_vectores_test.go).
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import type { OfertaCopia, ProductoCopia } from '../copia'
import { aplicarOfertas, ErrorTicket, quitarRenglon, restarUno, sumarProducto, sumarUno, totalDe, type Datos, type Renglon } from '.'

interface Paso {
  op: 'sumar' | 'uno' | 'restar' | 'quitar' | 'aplicar'
  ahora: string
  producto?: number
  codigo?: string
  multiplicador?: number
  gramos?: number
  importe?: number
  posicion: number
  renglones?: Renglon[]
  error?: boolean
  quedan: Renglon[]
  total: number
}

interface Caso {
  nombre: string
  agrupar: boolean
  productos: ProductoCopia[]
  ofertas: OfertaCopia[]
  pasos: Paso[]
}

const casos = JSON.parse(readFileSync(new URL('../../../../../testdata/ofertas/ticket.json', import.meta.url), 'utf8')) as Caso[]

function hacer(p: Paso, renglones: Renglon[], datos: Datos): Renglon[] {
  const ahora = new Date(p.ahora)
  switch (p.op) {
    case 'aplicar':
      return aplicarOfertas(renglones, datos.ofertas, ahora)
    case 'sumar': {
      const producto = datos.productos.get(p.producto!)!
      const pedido = {
        producto,
        codigo: producto.codigos.find((c) => c.codigo === p.codigo),
        multiplicador: p.multiplicador,
        gramos: p.gramos,
        importeCentavos: p.importe,
      }
      return sumarProducto(renglones, pedido, datos, ahora).renglones
    }
    case 'uno':
      return sumarUno(renglones, p.posicion, datos, ahora).renglones
    case 'restar':
      return restarUno(renglones, p.posicion, datos, ahora).renglones
    case 'quitar':
      return quitarRenglon(renglones, p.posicion, datos, ahora).renglones
  }
}

/** El primer paso en que un caso no da lo que dio la PC, o null. */
function diferencia(c: Caso): string | null {
  const datos: Datos = { ofertas: c.ofertas, productos: new Map(c.productos.map((p) => [p.id, p])), agrupar: c.agrupar }
  let renglones: Renglon[] = []
  for (const [i, p] of c.pasos.entries()) {
    if (p.renglones) renglones = p.renglones
    const antes = JSON.stringify(renglones)
    let fallo = false
    try {
      renglones = hacer(p, renglones, datos)
    } catch (e) {
      if (!(e instanceof ErrorTicket)) throw e
      fallo = true
      if (JSON.stringify(renglones) !== antes) return `${c.nombre}, paso ${i}: el error cambió el ticket`
    }
    if (fallo !== (p.error ?? false)) return `${c.nombre}, paso ${i}: error ${fallo}, la PC ${p.error ?? false}`
    const da = JSON.stringify(renglones)
    const quiero = JSON.stringify(p.quedan)
    if (da !== quiero || totalDe(renglones) !== p.total) return `${c.nombre}, paso ${i} (${p.op}):\n da     ${da}\n quiero ${quiero}`
  }
  return null
}

describe('ticket sin sistema: los mismos vectores que la PC', () => {
  it('hay cientos de casos, con ofertas de todos los tipos', () => {
    expect(casos.length).toBeGreaterThan(350)
    const descontadas = new Set<string>()
    for (const c of casos) {
      for (const p of c.pasos) {
        for (const r of p.quedan) {
          const o = c.ofertas.find((o) => o.id === r.oferta_id)
          if (o) descontadas.add(`${o.tipo}${o.mezcla ? ' de grupo' : ''}`)
        }
      }
    }
    expect([...descontadas].sort()).toEqual(['CANTIDAD', 'CANTIDAD de grupo', 'COMBO', 'CRUZADA', 'PRECIO'])
  })

  it('cada paso de cada caso da renglón por renglón lo mismo', () => {
    const distintos = casos.map(diferencia).filter((d) => d !== null)
    expect(distintos.slice(0, 3)).toEqual([])
    expect(distintos.length).toBe(0)
  })
})

describe('ticket sin sistema: lo que usa la pantalla', () => {
  const ahora = new Date('2026-12-15T12:00:00Z')
  const producto = (id: number, nombre: string): ProductoCopia => ({
    id,
    nombre,
    marca: null,
    tipo: 'NORMAL',
    categoria_id: 1,
    codigo_generico: null,
    plu: null,
    precio_centavos: 100_000,
    codigos: [],
  })
  const yerba = producto(1, 'Yerba')
  const pan = producto(2, 'Pan')
  const datos: Datos = { ofertas: [], productos: new Map([yerba, pan].map((p) => [p.id, p])) }

  it('dice qué renglón se tocó y no cambia el ticket que recibe', () => {
    const uno = sumarProducto([], { producto: yerba }, datos, ahora)
    const dos = sumarProducto(uno.renglones, { producto: pan }, datos, ahora)
    const tres = sumarProducto(dos.renglones, { producto: yerba }, datos, ahora)
    expect([uno.ultimo, dos.ultimo, tres.ultimo, tres.totalCentavos]).toEqual([0, 1, 0, 300_000])
    expect(uno.renglones[0].cantidad_milesimas).toBe(1000)
    expect(restarUno(tres.renglones, 1, datos, ahora).ultimo).toBe(0)
    expect(quitarRenglon(uno.renglones, 0, datos, ahora)).toEqual({ renglones: [], totalCentavos: 0, ultimo: null })
  })

  it('un nombre largo se corta a los 200 bytes que acepta la PC, sin partir una letra', () => {
    const t = sumarProducto([], { producto: producto(3, 'ñ'.repeat(99) + 'a€ñ') }, datos, ahora)
    expect(t.renglones[0].descripcion).toBe('ñ'.repeat(99) + 'a')
  })
})
