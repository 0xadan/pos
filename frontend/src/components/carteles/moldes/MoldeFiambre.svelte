<script lang="ts">
  // Cartel de fiambrería para la hoja A4 (siempre vertical; 1, 2 o 4 por hoja; de a 4 es la hoja entera a la mitad). Copia de los artboards
  // FiambreA4 y FiambreA4x2 del lienzo: doble marco, guarda a cuadros, cinta, salame y queso, y el peso de cada
  // producto en una etiqueta colgante, con la letra de serifa. Los textos e importes salen de `Partes`
  // (RF-16, ADR 0068): la pantalla no calcula plata.
  import Dibujo from './Dibujo.svelte'
  import { T, TS, cinta, con, corte, cuadros, marcoF, precio, queso, salame, tach, tag, type El } from './dibujo'
  import { TEXTOS_CARTEL, cantidadPesable, cantidadUnidad, datosCartel, importeConEspacio, lineaFiambre, type DatosCartel } from '../../../lib/cartelesTextos'
  import type { Partes, ProductoCartel } from '../../../lib/cartelesApi'
  import type { Destacar } from './dibujoA4'

  interface Props {
    partes: Partes
    porHoja: 1 | 2 | 4
    /** Fiambrería siempre muestra el precio del combo y el ahorro: no cambia el dibujo aprobado. */
    destacar?: Destacar
  }
  let { partes, porHoja }: Props = $props()

  const NUM = ['', '', 'LOS DOS POR', 'LOS TRES POR', 'LOS CUATRO POR', 'LOS CINCO POR']
  const MAX = 5

  const peso = (p: ProductoCartel): string => (p.pesable ? cantidadPesable(p.cantidad_milesimas) : cantidadUnidad(p.cantidad_milesimas))
  const vigPie = (d: DatosCartel): string => (d.comercio ? `${d.vigencia} · ${d.comercio}` : d.vigencia)

  function cabeza(titulo: string, sub: string): El[] {
    const o = [...marcoF(8, 8, 194, 281, 1.6, 2.4, 0.5), ...cuadros(12, 13.5, 186, 4), ...salame(30, 42, 12), ...queso(180, 43, 12.5)]
    o.push(TS(105, 32, TEXTOS_CARTEL.fiambreria, 6.4, { a: 'middle', ls: 2.2 }), ...cinta(105, 36, 92, 16, titulo, 10.5), TS(105, 64, sub, 5.6, { a: 'middle', it: true }))
    return o
  }

  /** Cierre: «LOS DOS POR», por separado tachado, precio grande y cinta del ahorro. */
  function cierre(d: DatosCartel, p: Partes, n: number): El[] {
    const o: El[] = [TS(12, 197, NUM[n] ?? 'TODO POR', 7.4, { ls: 1 })]
    if (d.antesTexto) o.push(...tach(198, 197, `${TEXTOS_CARTEL.porSeparado} ${d.antesTexto.replace('$', '$ ')}`, 6, true, 'end'))
    if (d.precio) o.push(...precio(198, 240, d.precio.entero, d.precio.centavos, 56, 186).els)
    if (p.ahorro_centavos !== null) {
      const ahorro = `${TEXTOS_CARTEL.ahorras.toUpperCase()} ${importeConEspacio(p.ahorro_centavos)}`
      o.push(...cinta(105, 246, 74, 12.5, ahorro, 7.4))
    }
    return o
  }

  function hojaCompleta(p: Partes): El[] {
    const d = datosCartel(p)
    const prods = p.productos.slice(0, MAX)
    const n = prods.length
    const un = n === 1
    const o = cabeza(un ? prods[0].nombre.toUpperCase() : p.titulo.toUpperCase(), un ? 'natural · feteado en el momento' : '— oferta de la semana —')
    if (un) {
      o.push(...tag(40, 84, 130, 46, peso(prods[0]), 28))
      const linea = lineaFiambre(prods[0])
      if (linea) o.push(T(105, 148, linea, 6, { a: 'middle', maxw: 180 }))
    } else {
      const g = n <= 3 ? 11 : 3.5
      const h = Math.min(32, (108 - (n - 1) * g) / n)
      let y = 72 + (108 - (n * h + (n - 1) * g)) / 2
      prods.forEach((pr, i) => {
        const s = Math.min(11.5, h * 0.36)
        o.push(...tag(12, y, 60, h, peso(pr), h * 0.42), TS(78, y + h * 0.48, pr.nombre, s, { maxw: 120 }))
        const linea = lineaFiambre(pr)
        if (linea) o.push(T(78, y + h * 0.48 + s * 0.85, linea, Math.min(5, h * 0.17), { b: false, maxw: 120 }))
        if (i < n - 1) {
          if (g >= 8) o.push(TS(42, y + h + g / 2 + 3.2, '+', 10, { a: 'middle' }))
          o.push({ k: 'l', x1: 78, y1: y + h + g / 2, x2: 198, y2: y + h + g / 2, sw: 0.5, stroke: '#000', dash: '0.1 1.6', round: true })
        }
        y += h + g
      })
    }
    o.push(...cierre(d, p, n), TS(105, 266, vigPie(d), 4.6, { a: 'middle', it: true, maxw: 180 }), ...cuadros(12, 271.5, 186, 4))
    return o
  }

  /** Media hoja (148,5 mm de alto), a partir de `oy`. */
  function mitad(p: Partes, oy: number): El[] {
    const d = datosCartel(p)
    const prods = p.productos.slice(0, 4)
    const n = prods.length
    const o: El[] = [...marcoF(8, oy + 6, 194, 136.5, 1.2, 1.8, 0.4), ...cuadros(12, oy + 10, 186, 3), ...salame(24, oy + 27, 7), ...queso(186, oy + 28, 7.5)]
    o.push(...cinta(105, oy + 20, 84, 12, p.titulo.toUpperCase(), 8))
    const paso = Math.min(30, 78 / Math.max(n, 1))
    const f = paso / 30
    let y = oy + 40
    prods.forEach((pr, i) => {
      o.push(...tag(12, y, 36, 24 * f, peso(pr), 9.4 * f), TS(52, y + 11 * f, pr.nombre, 6.8 * Math.max(f, 0.7), { maxw: 60 }))
      const linea = lineaFiambre(pr)
      if (linea) o.push(T(52, y + 18.5 * f, linea, 3.8, { b: false, maxw: 66 }))
      if (i < n - 1) o.push(TS(31, y + 29.6 * f, '+', 7, { a: 'middle' }))
      y += paso
    })
    o.push(TS(198, oy + 46, NUM[n] ?? 'TODO POR', 5.4, { a: 'end', ls: 0.6 }))
    if (d.precio) o.push(...precio(198, oy + 78, d.precio.entero, d.precio.centavos, 32, 78).els)
    if (d.antesTexto) o.push(...tach(198, oy + 89, `${TEXTOS_CARTEL.porSeparado} ${d.antesTexto.replace('$', '$ ')}`, 4.4, true, 'end'))
    if (p.ahorro_centavos !== null) o.push(...cinta(160, oy + 95, 48, 9, `${TEXTOS_CARTEL.ahorras.toUpperCase()} ${importeConEspacio(p.ahorro_centavos)}`, 5))
    o.push(TS(105, oy + 120, vigPie(d), 3.8, { a: 'middle', it: true, maxw: 180 }), ...cuadros(12, oy + 124, 186, 3))
    return o
  }

  const dibujo = $derived.by((): El[] => {
    if (porHoja === 2) return [...mitad(partes, 0), corte(4, 148.5, 206, 148.5), ...mitad(partes, 148.5)]
    if (porHoja === 4) {
      const uno = hojaCompleta(partes)
      const els: El[] = []
      for (let i = 0; i < 4; i++) els.push(...con(uno, `translate(${105 * (i % 2)} ${148.5 * Math.floor(i / 2)}) scale(0.5)`))
      return [...els, corte(0, 148.5, 210, 148.5), corte(105, 0, 105, 297)]
    }
    return hojaCompleta(partes)
  })
</script>

<Dibujo w={210} h={297} els={dibujo} hoja etiqueta={`Cartel ${partes.titulo}`} testid="molde-fiambre" />
