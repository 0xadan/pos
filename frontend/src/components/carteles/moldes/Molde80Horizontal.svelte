<script lang="ts">
  // Etiqueta de góndola apaisada para la Epson de 80 mm (72 mm de ancho, sale derecha, una por corte).
  // Copia de los artboards `Cartel80Horizontal2` del lienzo (precio gigante, estrella, antes y ahora, cinta,
  // de la semana), con los textos y números de `Partes` (RF-16, ADR 0068). La pantalla no calcula plata.
  import Dibujo from './Dibujo.svelte'
  import { ANCHO80, BLANCO, BORDE, L, P, R, T, W, badge, cabecera, con, ean, nombre, pie, precioLleno, tach, type El } from './dibujo'
  import { DIAS_CORTOS, TEXTOS_CARTEL, datosCartel, diasDeSemana, type DatosCartel } from '../../../lib/cartelesTextos'
  import type { Partes } from '../../../lib/cartelesApi'

  interface Props {
    partes: Partes
    /** `precio_gigante`, `estrella`, `antes_ahora`, `cinta` o `semana` (claves de `Partes.modelos.horizontal`). */
    modelo: string
  }
  let { partes, modelo }: Props = $props()

  const VW = ANCHO80
  const XD = VW - BORDE
  const UTIL = XD - BORDE

  /** Renglón de abajo: de cuánto es (por kilo) o el precio por kilo o litro; `y` es el borde de arriba. */
  function cierre(d: DatosCartel, y: number): { els: El[]; h: number } {
    const txt = d.porPeso ?? d.ppu
    if (!txt) return { els: [], h: y + 1 }
    const s = d.porPeso ? 4.6 : 3.4
    return { els: [T(VW / 2, y + 1.6 + s * 0.8, txt, s, { b: d.porPeso !== null, a: 'middle', maxw: UTIL })], h: y + 1.6 + s * 0.8 + 3 }
  }
  function grande(d: DatosCartel, o: El[], y: number, s = 30): number {
    if (!d.precio) return y
    const yb = y + 1.2 + s * 0.74
    o.push(...precioLleno(BORDE, XD, yb, d.precio.entero, d.precio.centavos, s, { min: 0.6 }))
    return yb + 1.5
  }

  function gigante(d: DatosCartel): { h: number; els: El[] } {
    const o: El[] = []
    if (d.comercio) o.push(T(BORDE, 4.4, d.comercio.toUpperCase(), 3, { ls: 0.3, maxw: 46 }))
    o.push(T(XD, 4.4, d.fecha, 3, { a: 'end' }), L(0, 6.2, VW, 6.2, 0.8))
    const n = nombre(BORDE, 13.6, d.nombre, 7, UTIL)
    o.push(...n.els)
    let y = 15.4 + n.extra
    if (d.antesTexto) {
      o.push(...tach(BORDE, y + 4, `Antes ${d.antesTexto}${d.porPeso ? ` ${d.unidad}` : ''}`, 4.4))
      y += 6
    }
    y = grande(d, o, y, 36)
    if (d.precio) {
      o.push(T(XD, y + 4, d.unidad, 4.8, { a: 'end', maxw: UTIL }))
      y += 6
    }
    // Franja negra de abajo: el precio por kilo (si hay) y la vigencia, en los renglones que hagan falta.
    if (d.ppu) {
      o.push(R(0, y, VW, 6.4), T(VW / 2, y + 4.6, d.ppu, 3.8, { a: 'middle', fill: BLANCO, maxw: VW - 2 }))
      y += 5.4
    }
    const p = pie(VW, y, d.vigenciaMayus, 3.2)
    o.push(...p.els)
    return { h: y + p.h, els: o }
  }

  function estrella(d: DatosCartel): { h: number; els: El[] } {
    const o: El[] = cabecera(VW, d.banda, d.fecha, d.comercio.toUpperCase())
    const x = d.ahorroTexto ? 27 : BORDE
    if (d.ahorroTexto) {
      const pts: [number, number][] = []
      for (let i = 0; i < 32; i++) {
        const r = i % 2 === 0 ? 13 : 10.8
        pts.push([13.4 + r * Math.cos((Math.PI * i) / 16 - Math.PI / 2), 23 + r * Math.sin((Math.PI * i) / 16 - Math.PI / 2)])
      }
      o.push(P(pts), T(13.4, 21, TEXTOS_CARTEL.ahorras.toUpperCase(), 2.7, { a: 'middle', fill: BLANCO }), T(13.4, 27.6, d.ahorroTexto, 5.6, { a: 'middle', fill: BLANCO, maxw: 18 }))
    }
    const n = nombre(x, 16, d.nombre, 6, XD - x, 'start', 3)
    o.push(...n.els)
    let y = 16 + n.extra
    if (d.detalle) {
      y += 4.4
      o.push(T(x, y, d.detalle, 3.4, { b: false, maxw: XD - x }))
    }
    if (d.antesTexto) {
      y += 5.6
      o.push(...tach(x, y, `Antes ${d.antesTexto}`, 4))
    }
    y = Math.max(y + 2, d.ahorroTexto ? 37 : 0)
    y = grande(d, o, y)
    const c = cierre(d, y)
    return { h: c.h, els: [...o, ...c.els] }
  }

  function antesAhora(d: DatosCartel): { h: number; els: El[] } {
    const o: El[] = cabecera(VW, d.banda, d.fecha, d.comercio.toUpperCase())
    const n = nombre(BORDE, 16.4, d.nombre, 6.6, UTIL)
    o.push(...n.els)
    let y = 18.6 + n.extra
    if (d.antesTexto) {
      const s = Math.min(8, (8 * 46) / W(d.antesTexto, 8))
      o.push(R(BORDE, y, UTIL, 11, 1.4, BLANCO, '#000', 0.6), T(2.4, y + 7, 'ANTES', 3.8, { ls: 0.4 }), ...tach(XD - 2, y + 8.4, d.antesTexto, s, true, 'end'))
      y += 12.5
    }
    o.push(R(0, y, VW, 32), T(1.5, y + 5, 'AHORA', 3.8, { fill: BLANCO, ls: 0.4 }))
    if (d.precio) o.push(...precioLleno(1.2, VW - 1.2, y + 29, d.precio.entero, d.precio.centavos, 28, { min: 0.65, fill: BLANCO }))
    const c = cierre(d, y + 32)
    return { h: c.h, els: [...o, ...c.els] }
  }

  function cinta(d: DatosCartel): { h: number; els: El[] } {
    const o: El[] = con([R(-20, 7, 64, 8.4), T(12, 13.2, d.banda, 4, { a: 'middle', fill: BLANCO, ls: 0.4, maxw: 25 })], 'rotate(-38 12 12)')
    o.push(T(XD, 4.4, d.fecha, 3, { a: 'end' }))
    const n = nombre(27, 12, d.nombre, 6, XD - 27, 'start', 3)
    o.push(...n.els)
    let y = 12 + n.extra
    if (d.detalle) {
      y += 4.6
      o.push(T(27, y, d.detalle, 3.4, { b: false, maxw: XD - 27 }))
    }
    y = Math.max(y + 2, 26)
    if (d.antesTexto) {
      o.push(...tach(XD, y + 4.6, `Antes ${d.antesTexto}`, 4.4, true, 'end'))
      if (d.pct) o.push(...badge(XD - W(`Antes ${d.antesTexto}`, 4.4) - 2.5, y + 5, `-${d.pct}`, 4.8, 1.4, true, 'end').els)
      y += 7
    }
    y = grande(d, o, y)
    const c = cierre(d, y)
    o.push(...c.els)
    if (!d.codigo) return { h: c.h, els: o }
    o.push(...ean(VW / 2 - 11.9, c.h, d.codigo, 0.25, 8, 2.4))
    return { h: c.h + 12, els: o }
  }

  function semana(d: DatosCartel, p: Partes): { h: number; els: El[] } {
    const o: El[] = [R(0, 0, VW, 11), T(VW / 2, 8, TEXTOS_CARTEL.ofertaSemana.join(' '), 6, { a: 'middle', fill: BLANCO, ls: 0.3, maxw: UTIL - 1 })]
    const on = diasDeSemana(p.vigencia)
    const caja = (UTIL - 6 * 0.8 - 0.6) / 7
    DIAS_CORTOS.forEach((dia, i) => {
      const x = BORDE + 0.3 + i * (caja + 0.8)
      o.push(R(x, 12.4, caja, 7, 1, on[i] ? '#000' : BLANCO, '#000', 0.5), T(x + caja / 2, 17.2, dia, 3.4, { a: 'middle', fill: on[i] ? BLANCO : '#000' }))
    })
    const n = nombre(BORDE, 27, d.nombre, 6, UTIL)
    o.push(...n.els)
    let y = 29 + n.extra
    if (d.antesTexto || d.ahorroTexto) {
      if (d.antesTexto) o.push(...tach(BORDE, y + 4.4, `Antes ${d.antesTexto}`, 3.8))
      if (d.ahorroTexto) o.push(...badge(XD - 0.2, y + 4.6, `${TEXTOS_CARTEL.ahorras.toUpperCase()} ${d.ahorroTexto}`, 3.8, 1, true, 'end').els)
      y += 6.6
    }
    y = grande(d, o, y)
    const c = cierre(d, y)
    return { h: c.h, els: [...o, ...c.els] }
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

<Dibujo w={VW} h={dibujo.h} els={dibujo.els} etiqueta={`Cartel ${partes.titulo}`} testid="molde-80-horizontal" />
