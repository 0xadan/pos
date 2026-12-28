<script lang="ts">
  // Tira de estante para la Epson de 80 mm: 150 × 72 mm (estante, verdulería, 2x1, combo) o 180 × 72 mm (tira larga).
  // Sale girada: el papel de 72 mm queda como alto. Copia de `Cartel80Horizontal2` (tiras) y `Cartel80Tira`
  // del lienzo, con los textos y números de `Partes` (RF-16, ADR 0068). La pantalla no calcula plata.
  import Dibujo from './Dibujo.svelte'
  import { BLANCO, C, L, R, T, W, badge, ean, precio, tach, type El } from './dibujo'
  import { datosCartel, diaYFecha, type DatosCartel } from '../../../lib/cartelesTextos'
  import type { Partes } from '../../../lib/cartelesApi'

  interface Props {
    partes: Partes
    /** `estante`, `verduleria`, `dos_por_uno`, `combo` o `tira` (claves de `Partes.modelos.tira`). */
    modelo: string
  }
  let { partes, modelo }: Props = $props()

  const H = 72

  const HOY_EN_VERDULERIA = [T(24, 22, 'HOY EN', 4, { a: 'middle', fill: BLANCO, ls: 0.6 }), T(24, 33, 'VERDULERÍA', 6.2, { a: 'middle', fill: BLANCO, maxw: 42 })]
  const OFERTA = [T(24, 31, 'OFERTA', 9, { a: 'middle', fill: BLANCO, maxw: 42 })]

  /** Vigencia de «Estante»: las fechas y los días en renglones que entran en la columna negra sin apretar la letra. */
  function vigenciaEnRenglones(texto: string): El[] {
    const s = 3.6
    const [fechas, ...dias] = texto.split(', ')
    const renglones = fechas.replace(' al ', '\nal ').split('\n')
    let actual = ''
    for (const palabra of dias.join(', ').replace(' y ', ' y\u00a0').split(' ')) {
      const junto = actual ? `${actual} ${palabra}` : palabra
      if (actual && W(junto, s) > 42) {
        renglones.push(actual)
        actual = palabra
      } else actual = junto
    }
    if (actual) renglones.push(actual)
    return renglones.map((t, i) => T(24, 46 + i * 5.2, t.replace('\u00a0', ' '), s, { a: 'middle', fill: BLANCO, maxw: 42 }))
  }

  /** Oferta de precio: «Estante» y «Verdulería» solo cambian la columna negra (propuesta 0134). La fecha sola se lee bien con «HOY»; con «OFERTA» va la vigencia entera. */
  function dePrecio(d: DatosCartel, titulo: El[], vigencia: El[]): { w: number; els: El[] } {
    const o: El[] = [R(0, 0, 48, H), ...titulo]
    o.push(L(8, 39, 40, 39, 0.6, BLANCO), ...vigencia)
    o.push(T(54, 17, d.nombre, 7, { maxw: 90 }))
    if (d.antesTexto) o.push(...tach(54, 25.5, `Antes ${d.antesTexto} ${d.unidad}`, 3.6))
    if (d.precio) o.push(...precio(146, 55, d.precio.entero, d.precio.centavos, 26, 88).els, T(146, 64.5, d.unidad.toUpperCase(), d.porPeso ? 4.6 : 3.4, { a: 'end', ls: 0.5 }))
    if (d.ahorroTexto) o.push(...badge(54, 65, `AHORRÁS ${d.ahorroTexto}`, 4, 1.4).els)
    if (d.ppu) o.push(T(146, 69.8, d.ppu, 2.4, { b: false, a: 'end' }))
    return { w: 150, els: o }
  }

  function dosPorUno(d: DatosCartel): { w: number; els: El[] } {
    const o: El[] = [C(30, 36, 24), T(30, 43.5, '2x1', 20, { a: 'middle', fill: BLANCO })]
    if (d.comercio) o.push(T(62, 10, d.comercio.toUpperCase(), 2.6, { ls: 0.3, maxw: 70 }))
    o.push(T(146, 10, d.fecha, 2.6, { a: 'end' }), L(62, 12.5, 146, 12.5, 0.5))
    o.push(T(62, 24, d.nombre, 7, { maxw: 84 }))
    o.push(R(62, 28.5, 46, 8, 1.4, BLANCO, '#000', 0.6), T(85, 34.2, 'LLEVÁ 2 · PAGÁ 1', 3.8, { a: 'middle' }))
    if (d.cadaUnaTexto) o.push(T(62, 52, 'Las dos por', 3.4, { b: false }), T(62, 60, `c/u ${d.cadaUnaTexto}`, 3.4))
    if (d.precio) o.push(...precio(146, 62, d.precio.entero, d.precio.centavos, 20, 64).els)
    if (d.ppu) o.push(T(146, 68.5, d.ppu, 2.4, { b: false, a: 'end' }))
    return { w: 150, els: o }
  }

  function combo(d: DatosCartel): { w: number; els: El[] } {
    const o: El[] = []
    if (d.comercio) o.push(T(5, 9.5, d.comercio.toUpperCase(), 2.6, { ls: 0.3, maxw: 60 }))
    o.push(T(86, 9.5, d.fecha, 2.6, { a: 'end' }))
    // Hasta 4 productos apilados con un «+» entre cada par.
    const nombres = d.nombres.slice(0, 4)
    const n = nombres.length
    const step = n <= 2 ? 20 : n === 3 ? 12 : 10
    const y0 = n <= 2 ? 22 : n === 3 ? 19 : 17
    const s = n <= 2 ? 6.4 : n === 3 ? 5.4 : 4.6
    nombres.forEach((nom, i) => {
      const y = y0 + i * step
      o.push(T(5, y, nom, s, { maxw: 80 }))
      if (i < n - 1) o.push(C(10, y + step * 0.42, step >= 12 ? 3.8 : 3), T(10, y + step * 0.42 + (step >= 12 ? 2 : 1.5), '+', step >= 12 ? 5.6 : 4.2, { a: 'middle', fill: BLANCO }))
    })
    const yAntes = Math.min(y0 + (n - 1) * step + 10, 56)
    if (d.antesTexto) o.push(...tach(5, yAntes, `Por separado ${d.antesTexto}`, 3.4))
    if (d.ahorroTexto) o.push(...badge(5, 64.5, `AHORRÁS ${d.ahorroTexto}`, 4, 1.4).els)
    o.push(R(92, 0, 58, H), T(121, 17, 'COMBO', 6, { a: 'middle', fill: BLANCO, ls: 1 }), T(121, 26, `LOS ${d.nombres.length}`, 3.4, { a: 'middle', fill: BLANCO, ls: 0.6 }))
    if (d.precio) o.push(...precio(146, 50, d.precio.entero, d.precio.centavos, 16, 50, BLANCO).els)
    o.push(T(121, 64, d.vigenciaTexto, 2.4, { a: 'middle', fill: BLANCO, maxw: 52 }))
    if (d.ppu) o.push(T(146, 58, d.ppu, 2.2, { b: false, a: 'end', fill: BLANCO, maxw: 52 }))
    return { w: 150, els: o }
  }

  function larga(d: DatosCartel): { w: number; els: El[] } {
    const o: El[] = [R(0, 0, 58, H), T(29, 28, d.banda, 7, { a: 'middle', fill: BLANCO, ls: 0.8, maxw: 52 })]
    if (d.pct) o.push(T(29, 55, `-${d.pct}`, 20, { a: 'middle', fill: BLANCO, maxw: 52 }))
    else if (d.ahorroTexto) o.push(T(29, 52, d.ahorroTexto, 12, { a: 'middle', fill: BLANCO, maxw: 52 }))
    if (d.comercio) o.push(T(64, 16, d.comercio.toUpperCase(), 2.8, { ls: 0.4, maxw: 70 }))
    o.push(T(176, 16, d.fecha, 2.8, { a: 'end' }), T(64, 30, d.nombre, 7, { maxw: 110 }))
    if (d.antesTexto) o.push(...tach(64, 39, `Antes ${d.antesTexto}`, 4))
    o.push(...ean(64, 45, d.codigo, 0.3, 13, 2.2))
    if (d.precio) o.push(...precio(176, 62, d.precio.entero, d.precio.centavos, 26, 70).els)
    if (d.ppu) o.push(T(176, 68.6, d.ppu, 2.6, { b: false, a: 'end' }))
    return { w: 180, els: o }
  }

  const dibujo = $derived.by(() => {
    const d = datosCartel(partes)
    switch (modelo) {
      case 'estante':
        return dePrecio(d, OFERTA, vigenciaEnRenglones(d.vigenciaTexto))
      case 'verduleria':
        return dePrecio(d, HOY_EN_VERDULERIA, [T(24, 48, diaYFecha(partes.vigencia), 3.6, { a: 'middle', fill: BLANCO, ls: 0.3, maxw: 42 })])
      case 'dos_por_uno':
        return dosPorUno(d)
      case 'combo':
        return combo(d)
      default:
        return larga(d)
    }
  })
</script>

<Dibujo w={dibujo.w} h={H} els={dibujo.els} marco etiqueta={`Cartel ${partes.titulo}`} testid="molde-tira" />
