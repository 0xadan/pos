<script lang="ts">
  // Tira de estante para la Epson de 80 mm: 150 × 72 mm (estante, verdulería, 2x1, combo) o 180 × 72 mm (tira larga).
  // Sale girada: el papel de 72 mm queda como alto. Copia de `Cartel80Horizontal2` (tiras) y `Cartel80Tira`
  // del lienzo, con los textos y números de `Partes` (RF-16, ADR 0068). La pantalla no calcula plata.
  import Dibujo from './Dibujo.svelte'
  import { BLANCO, BORDE, C, L, R, T, W, badge, ean, envolver, nombre, precioLleno, tach, type El } from './dibujo'
  import { datosCartel, diaYFecha, type DatosCartel } from '../../../lib/cartelesTextos'
  import type { Partes } from '../../../lib/cartelesApi'

  interface Props {
    partes: Partes
    /** `estante`, `verduleria`, `dos_por_uno`, `combo` o `tira` (claves de `Partes.modelos.tira`). */
    modelo: string
  }
  let { partes, modelo }: Props = $props()

  const H = 72

  const HOY_EN_VERDULERIA = [T(24, 18, 'HOY EN', 6.4, { a: 'middle', fill: BLANCO, ls: 0.6 }), T(24, 30, 'VERDULERÍA', 7.4, { a: 'middle', fill: BLANCO, maxw: 46 })]
  const OFERTA = [T(24, 29, 'OFERTA', 12, { a: 'middle', fill: BLANCO, maxw: 46 })]

  /** Vigencia de «Estante»: las fechas y los días en renglones que entran en la columna negra sin apretar la letra. */
  function vigenciaEnRenglones(texto: string): El[] {
    const s = 4
    const [fechas, ...dias] = texto.split(', ')
    const renglones = fechas.replace(' al ', '\nal ').split('\n')
    let actual = ''
    for (const palabra of dias.join(', ').replace(' y ', ' y\u00a0').split(' ')) {
      const junto = actual ? `${actual} ${palabra}` : palabra
      if (actual && W(junto, s) > 46) {
        renglones.push(actual)
        actual = palabra
      } else actual = junto
    }
    if (actual) renglones.push(actual)
    return renglones.map((t, i) => T(24, 46 + i * 5.6, t.replace('\u00a0', ' '), s, { a: 'middle', fill: BLANCO, maxw: 46 }))
  }

  /** Oferta de precio: «Estante» y «Verdulería» solo cambian la columna negra (propuesta 0134). La fecha sola se lee bien con «HOY»; con «OFERTA» va la vigencia entera. */
  function dePrecio(d: DatosCartel, titulo: El[], vigencia: El[]): { w: number; els: El[] } {
    const o: El[] = [R(0, 0, 48, H), ...titulo]
    o.push(L(5, 37.5, 43, 37.5, 0.8, BLANCO), ...vigencia)
    const xd = 150 - BORDE
    const n = nombre(50, 9, d.nombre, 9.6, xd - 50)
    o.push(...n.els)
    let y = 9 + n.extra
    if (d.antesTexto) {
      o.push(...tach(50, y + 8.4, `Antes ${d.antesTexto} ${d.unidad}`, 6))
      y += 9
    }
    if (d.precio) {
      // Lo que queda entre el «antes» y la unidad, para el precio.
      const s = Math.min(46, (58 - y - 1.5) / 0.73)
      o.push(...precioLleno(50, xd, 58, d.precio.entero, d.precio.centavos, s, { min: 0.6 }))
      o.push(T(xd, 65, d.unidad.toUpperCase(), d.porPeso ? 6 : 4.6, { a: 'end', ls: 0.4 }))
    }
    if (d.ahorroTexto) o.push(...badge(50, 68.6, `AHORRÁS ${d.ahorroTexto}`, 5.4, 1.6).els)
    if (d.ppu) o.push(T(xd, 70.8, d.ppu, 3.4, { b: false, a: 'end' }))
    return { w: 150, els: o }
  }

  function dosPorUno(d: DatosCartel): { w: number; els: El[] } {
    const xd = 150 - BORDE
    const o: El[] = [R(0, 0, 48, H), T(24, 45, '2x1', 26, { a: 'middle', fill: BLANCO, maxw: 45 })]
    if (d.comercio) o.push(T(50, 4.4, d.comercio.toUpperCase(), 3.6, { ls: 0.3, maxw: 70 }))
    o.push(T(xd, 4.4, d.fecha, 3.6, { a: 'end' }), L(48, 6.4, 150, 6.4, 0.8))
    const n = nombre(50, 16.5, d.nombre, 9, xd - 50)
    o.push(...n.els)
    const yCaja = 20 + n.extra
    o.push(R(50, yCaja, xd - 50, 11, 1.4, BLANCO, '#000', 0.8), T((50 + xd) / 2, yCaja + 8, 'LLEVÁ 2 · PAGÁ 1', 6.6, { a: 'middle' }))
    if (d.cadaUnaTexto) o.push(T(50, 52, 'Las dos por', 4.4, { b: false }), T(50, 62, `c/u ${d.cadaUnaTexto}`, 4.8, { maxw: 30 }))
    if (d.precio) o.push(...precioLleno(84, xd, 64, d.precio.entero, d.precio.centavos, Math.min(36, (64 - yCaja - 12) / 0.73), { min: 0.6 }))
    if (d.ppu) o.push(T(xd, 70.5, d.ppu, 3.4, { b: false, a: 'end' }))
    return { w: 150, els: o }
  }

  function combo(d: DatosCartel): { w: number; els: El[] } {
    const o: El[] = []
    if (d.comercio) o.push(T(BORDE, 4.6, d.comercio.toUpperCase(), 3.6, { ls: 0.3, maxw: 56 }))
    o.push(T(89, 4.6, d.fecha, 3.6, { a: 'end' }))
    // Hasta 4 productos apilados con un «+» entre cada par.
    const nombres = d.nombres.slice(0, 4)
    const n = nombres.length
    const step = n <= 2 ? 20 : n === 3 ? 14 : 11
    const y0 = n <= 2 ? 18 : n === 3 ? 16 : 14
    const s = n <= 2 ? 8.4 : n === 3 ? 7 : 5.8
    let extra = 0
    nombres.forEach((nom, i) => {
      const y = y0 + i * step
      // Un solo producto tiene lugar para partir su nombre; en un combo va uno por renglón.
      if (n === 1) {
        const partido = nombre(BORDE, y, nom, s, 89 - BORDE)
        extra = partido.extra
        o.push(...partido.els)
      } else o.push(T(BORDE, y, nom, s, { maxw: 89 - BORDE }))
      if (i < n - 1) o.push(C(5, y + step * 0.42, step >= 14 ? 4.2 : 3), T(5, y + step * 0.42 + (step >= 14 ? 2.2 : 1.5), '+', step >= 14 ? 6 : 4.2, { a: 'middle', fill: BLANCO }))
    })
    const yAntes = Math.min(y0 + (n - 1) * step + extra + 10, 58)
    if (d.antesTexto) o.push(...tach(BORDE, yAntes, `Por separado ${d.antesTexto}`, 4.8))
    if (d.ahorroTexto) o.push(...badge(BORDE, 69, `AHORRÁS ${d.ahorroTexto}`, 6, 1.6).els)
    o.push(R(90, 0, 60, H), T(120, 14, 'COMBO', 10, { a: 'middle', fill: BLANCO, ls: 1 }), T(120, 23, `LOS ${d.nombres.length}`, 5, { a: 'middle', fill: BLANCO, ls: 0.6 }))
    if (d.precio) o.push(...precioLleno(91, 149, 52, d.precio.entero, d.precio.centavos, 30, { min: 0.6, fill: BLANCO }))
    const vigencia = envolver(d.vigenciaTexto, 3.4, 58)
    vigencia.forEach((r, i) => o.push(T(120, 69 - (vigencia.length - 1 - i) * 4.2, r, 3.4, { a: 'middle', fill: BLANCO, maxw: 58 })))
    if (d.ppu) o.push(T(149, 58, d.ppu, 3, { b: false, a: 'end', fill: BLANCO, maxw: 58 }))
    return { w: 150, els: o }
  }

  function larga(d: DatosCartel): { w: number; els: El[] } {
    const xd = 180 - BORDE
    const o: El[] = [R(0, 0, 58, H), T(29, 26, d.banda, 9, { a: 'middle', fill: BLANCO, ls: 0.8, maxw: 56 })]
    if (d.pct) o.push(T(29, 58, `-${d.pct}`, 24, { a: 'middle', fill: BLANCO, maxw: 56 }))
    else if (d.ahorroTexto) o.push(T(29, 52, d.ahorroTexto, 14, { a: 'middle', fill: BLANCO, maxw: 56 }))
    if (d.comercio) o.push(T(60, 5, d.comercio.toUpperCase(), 3.6, { ls: 0.4, maxw: 80 }))
    const n = nombre(60, 17, d.nombre, 9, xd - 60)
    o.push(T(xd, 5, d.fecha, 3.6, { a: 'end' }), ...n.els)
    if (d.antesTexto) o.push(...tach(60, 28 + n.extra, `Antes ${d.antesTexto}`, 6))
    o.push(...ean(63, 45, d.codigo, 0.3, 19, 3))
    // Sin código de barras, el precio se queda con su lugar.
    if (d.precio) o.push(...precioLleno(d.codigo ? 96 : 60, xd, 66, d.precio.entero, d.precio.centavos, Math.min(44, (66 - (30 + n.extra)) / 0.73), { min: 0.6 }))
    if (d.ppu) o.push(T(xd, 71, d.ppu, 3.4, { b: false, a: 'end' }))
    return { w: 180, els: o }
  }

  const dibujo = $derived.by(() => {
    const d = datosCartel(partes)
    switch (modelo) {
      case 'estante':
        return dePrecio(d, OFERTA, vigenciaEnRenglones(d.vigenciaTexto))
      case 'verduleria':
        return dePrecio(d, HOY_EN_VERDULERIA, [T(24, 50, diaYFecha(partes.vigencia), 4.6, { a: 'middle', fill: BLANCO, ls: 0.3, maxw: 46 })])
      case 'dos_por_uno':
        return dosPorUno(d)
      case 'combo':
        return combo(d)
      default:
        return larga(d)
    }
  })
</script>

<Dibujo w={dibujo.w} h={H} els={dibujo.els} etiqueta={`Cartel ${partes.titulo}`} testid="molde-tira" />
