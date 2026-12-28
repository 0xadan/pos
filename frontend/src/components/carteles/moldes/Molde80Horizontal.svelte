<script lang="ts">
  // Etiqueta de góndola apaisada para la Epson de 80 mm (72 mm de ancho, sale derecha, una por corte).
  // Copia de los artboards `Cartel80Horizontal2` del lienzo (precio gigante, estrella, antes y ahora, cinta,
  // de la semana), con los textos y números de `Partes` (RF-16, ADR 0068). La pantalla no calcula plata.
  import Dibujo from './Dibujo.svelte'
  import { BLANCO, L, P, R, T, W, anchoDigitos, badge, cabecera, con, ean, precio, tach, type El } from './dibujo'
  import { DIAS_CORTOS, TEXTOS_CARTEL, datosCartel, diasDeSemana, type DatosCartel } from '../../../lib/cartelesTextos'
  import type { Partes } from '../../../lib/cartelesApi'

  interface Props {
    partes: Partes
    /** `precio_gigante`, `estrella`, `antes_ahora`, `cinta` o `semana` (claves de `Partes.modelos.horizontal`). */
    modelo: string
  }
  let { partes, modelo }: Props = $props()

  const VW = 72

  function gigante(d: DatosCartel): { h: number; els: El[] } {
    const h = 52
    const su = d.porPeso ? 3.4 : 2.6
    const o: El[] = []
    if (d.comercio) o.push(T(3, 5.6, d.comercio.toUpperCase(), 2.2, { ls: 0.3, maxw: 44 }))
    o.push(T(69, 5.6, d.fecha, 2.2, { a: 'end' }), L(3, 7.4, 69, 7.4, 0.5))
    o.push(T(3, 13.4, d.nombre, 4.4, { maxw: 66 }))
    if (d.antesTexto) o.push(...tach(3, 18.6, `Antes ${d.antesTexto}${d.porPeso ? ` ${d.unidad}` : ''}`, 2.7))
    if (d.precio) {
      o.push(T(3, 27, '$', 6), T(9, 39, d.precio.entero, 25, { fit: Math.min(51, anchoDigitos(d.precio.entero, 12.2, 2.2), 58 - W(d.unidad, su)) }))
      o.push(T(69, 26, d.precio.centavos, 5, { a: 'end' }), L(63, 27.4, 69, 27.4, 0.5), T(69, 39, d.unidad, su, { a: 'end' }))
    }
    // Franja negra de abajo: el precio por kilo (si hay) y la vigencia, en dos renglones.
    o.push(R(0, h - 10.6, VW, 10.6))
    if (d.ppu) {
      o.push(T(VW / 2, h - 6.2, d.ppu, 2.5, { a: 'middle', fill: BLANCO, maxw: 66 }), T(VW / 2, h - 2.6, d.vigenciaMayus, 2.1, { b: false, a: 'middle', fill: BLANCO, maxw: 66 }))
    } else {
      o.push(T(VW / 2, h - 4.1, d.vigenciaMayus, 2.3, { a: 'middle', fill: BLANCO, maxw: 66 }))
    }
    return { h, els: o }
  }

  function estrella(d: DatosCartel): { h: number; els: El[] } {
    const h = 45
    const o: El[] = cabecera(VW, d.banda, d.fecha, d.comercio.toUpperCase())
    if (d.ahorroTexto) {
      const pts: [number, number][] = []
      for (let i = 0; i < 32; i++) {
        const r = i % 2 === 0 ? 11.5 : 9.4
        pts.push([14.5 + r * Math.cos((Math.PI * i) / 16 - Math.PI / 2), 27 + r * Math.sin((Math.PI * i) / 16 - Math.PI / 2)])
      }
      o.push(P(pts), T(14.5, 25, TEXTOS_CARTEL.ahorras.toUpperCase(), 2.1, { a: 'middle', fill: BLANCO, ls: 0.2 }), T(14.5, 30.5, d.ahorroTexto, 4.4, { a: 'middle', fill: BLANCO, maxw: 15 }))
    }
    o.push(T(29, 15, d.nombre, 4.2, { maxw: 40 }))
    if (d.detalle) o.push(T(29, 19.4, d.detalle, 2.4, { b: false, maxw: 40 }))
    if (d.antesTexto) o.push(...tach(29, 24.4, `Antes ${d.antesTexto}`, 2.6))
    if (d.precio) o.push(...precio(69, 37.5, d.precio.entero, d.precio.centavos, 12, 40).els)
    if (d.porPeso) o.push(T(69, 42.4, d.porPeso, 3.2, { a: 'end', maxw: 66 }))
    else if (d.ppu) o.push(T(69, 42.2, d.ppu, 2.2, { b: false, a: 'end' }))
    return { h, els: o }
  }

  function antesAhora(d: DatosCartel): { h: number; els: El[] } {
    const h = 46
    const o: El[] = cabecera(VW, d.banda, d.fecha, d.comercio.toUpperCase())
    o.push(T(3, 14.5, d.nombre, 4.2, { maxw: 66 }))
    if (d.antesTexto) o.push(R(3, 18, 26, 20, 1.6, BLANCO, '#000', 0.5), T(16, 23, 'ANTES', 2.3, { a: 'middle', ls: 0.4 }), ...tach(16, 32, d.antesTexto, 4.4, true, 'middle'))
    o.push(P([[30, 25], [33, 28], [30, 31]]), R(34, 18, 35, 20, 1.6), T(37, 23, 'AHORA', 2.3, { fill: BLANCO, ls: 0.4 }))
    if (d.precio) o.push(...precio(67, 35, d.precio.entero, d.precio.centavos, 11, 30, BLANCO).els)
    if (d.porPeso) o.push(T(69, 43.2, d.porPeso, 3.2, { a: 'end', maxw: 66 }))
    else if (d.ppu) o.push(T(69, 43, d.ppu, 2.2, { b: false, a: 'end' }))
    return { h, els: o }
  }

  function cinta(d: DatosCartel): { h: number; els: El[] } {
    const h = 45
    const o: El[] = con([R(-20, 6.5, 60, 6.6), T(10, 11.2, d.banda, 3, { a: 'middle', fill: BLANCO, ls: 0.6, maxw: 36 })], 'rotate(-38 10 10)')
    o.push(T(69, 5.6, d.fecha, 2.2, { a: 'end' }), T(24, 12, d.nombre, 4.4, { maxw: 45 }))
    if (d.detalle) o.push(T(24, 16.4, d.detalle, 2.4, { b: false, maxw: 45 }))
    if (d.antesTexto) {
      const at = `Antes ${d.antesTexto}`
      o.push(...tach(69, 23, at, 2.6, true, 'end'))
      if (d.pct) o.push(...badge(69 - W(at, 2.6) - 2, 23.4, `-${d.pct}`, 3, 1, true, 'end').els)
    }
    o.push(...ean(3, 24, d.codigo, 0.25, 9, 1.9))
    if (d.precio) o.push(...precio(69, 37.5, d.precio.entero, d.precio.centavos, 12, 40).els)
    if (d.porPeso) o.push(T(69, 42.4, d.porPeso, 3.2, { a: 'end', maxw: 66 }))
    else if (d.ppu) o.push(T(69, 42.2, d.ppu, 2.2, { b: false, a: 'end' }))
    return { h, els: o }
  }

  function semana(d: DatosCartel, p: Partes): { h: number; els: El[] } {
    const h = d.porPeso ? 51 : 48 // el renglón de cuánto es necesita aire abajo
    const o: El[] = [R(0, 0, VW, 10), T(VW / 2, 6.9, TEXTOS_CARTEL.ofertaSemana.join(' '), 3.8, { a: 'middle', fill: BLANCO, ls: 0.5 })]
    const on = diasDeSemana(p.vigencia)
    DIAS_CORTOS.forEach((dia, i) => {
      const x = 2.7 + i * 9.6
      o.push(R(x, 12, 9, 5.8, 1, on[i] ? '#000' : BLANCO, '#000', 0.4), T(x + 4.5, 16.1, dia, 2.3, { a: 'middle', fill: on[i] ? BLANCO : '#000' }))
    })
    o.push(T(3, 24.2, d.nombre, 4, { maxw: 66 }))
    if (d.antesTexto) o.push(...tach(3, 29.2, `Antes ${d.antesTexto}`, 2.6))
    if (d.ahorroTexto) o.push(...badge(3, 36.4, `${TEXTOS_CARTEL.ahorras.toUpperCase()} ${d.ahorroTexto}`, 2.8, 1.1).els)
    if (d.porPeso) o.push(T(69, 46.4, d.porPeso, 3, { a: 'end', maxw: 66 }))
    else if (d.ppu) o.push(T(3, 43.6, d.ppu, 2.2, { b: false }))
    if (d.precio) o.push(...precio(69, d.porPeso ? 42 : 43, d.precio.entero, d.precio.centavos, 12, 36).els)
    return { h, els: o }
  }

  const dibujo = $derived.by(() => {
    const d = datosCartel(partes)
    switch (modelo) {
      case 'estrella':
        return estrella(d)
      case 'antes_ahora':
        return antesAhora(d)
      case 'cinta':
        return cinta(d)
      case 'semana':
        return semana(d, partes)
      default:
        return gigante(d)
    }
  })
</script>

<Dibujo w={VW} h={dibujo.h} els={dibujo.els} marco etiqueta={`Cartel ${partes.titulo}`} testid="molde-80-horizontal" />
