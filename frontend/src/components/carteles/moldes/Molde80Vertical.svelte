<script lang="ts">
  // Cartel vertical para la Epson de 80 mm (72 × 110 mm). Copia de los artboards `Cartel80Vertical2` del
  // lienzo (precio gigante, estrella, antes y ahora, cinta, de la semana), con los textos y números de
  // `Partes` (RF-16, ADR 0068). La pantalla no calcula plata: solo da forma a lo que trae el backend.
  import Dibujo from './Dibujo.svelte'
  import { BLANCO, C, L, P, R, T, W, anchoDigitos, badge, cabecera, con, ean, pie, precio, precioCentrado, tach, type El } from './dibujo'
  import { DIAS_CORTOS, TEXTOS_CARTEL, datosCartel, diasDeSemana, type DatosCartel } from '../../../lib/cartelesTextos'
  import type { Partes } from '../../../lib/cartelesApi'

  interface Props {
    partes: Partes
    /** `precio_gigante`, `estrella`, `antes_ahora`, `cinta` o `semana` (claves de `Partes.modelos`). */
    modelo: string
  }
  let { partes, modelo }: Props = $props()

  const VW = 72
  const medio = VW / 2

  function lineas(d: DatosCartel, y: number, s: number, yd: number, sd: number): El[] {
    const o: El[] = [T(medio, y, d.nombre, s, { a: 'middle', maxw: 66 })]
    if (d.detalle) o.push(T(medio, yd, d.detalle, sd, { b: false, a: 'middle' }))
    return o
  }
  /** Oferta por kilo (lámina 0130-2): «el kilo» bien grande debajo del precio; en fiambrería, «los 100 g» y el kilo en chico. */
  function dePeso(d: DatosCartel, y: number): El[] {
    const o: El[] = [T(medio, y, d.unidad, 6.4, { a: 'middle', maxw: 66 })]
    if (d.ppu) o.push(T(medio, y + 4.8, d.ppu, 3.4, { a: 'middle', maxw: 66 }))
    return o
  }
  function cierre(d: DatosCartel, yPpu: number): El[] {
    if (d.porPeso) return dePeso(d, yPpu + 2)
    return d.ppu ? [T(medio, yPpu, d.ppu, 2.6, { b: false, a: 'middle' })] : []
  }

  function gigante(d: DatosCartel): { h: number; els: El[] } {
    const h = 110
    const o: El[] = []
    if (d.comercio) o.push(T(3, 8, d.comercio.toUpperCase(), 2.4, { ls: 0.4, maxw: 44 }))
    o.push(T(69, 8, d.fecha, 2.4, { a: 'end' }), L(3, 10.5, 69, 10.5, 0.6))
    o.push(...lineas(d, 21, 5.2, 26.5, 3))
    if (d.antesTexto) o.push(...tach(medio, 35, `Antes ${d.antesTexto}${d.porPeso ? ` ${d.unidad}` : ''}`, 3.6, true, 'middle'))
    if (d.precio) {
      o.push(T(3, 49, '$', 9), T(9, 84, d.precio.entero, 50, { fit: Math.min(52, anchoDigitos(d.precio.entero, 12.2, 2.2), d.porPeso ? 58 : 58 - W(d.unidad, 3.4)) }))
      o.push(T(69, 49, d.precio.centavos, 7, { a: 'end' }), L(61, 51, 69, 51, 0.6))
      if (!d.porPeso) o.push(T(69, 84, d.unidad, 3.4, { a: 'end' }))
    }
    o.push(L(3, 86, 69, 86, 0.6))
    // Con precio por kilo o litro, va debajo de la raya y las barras se achican para dejarle lugar.
    if (d.porPeso) o.push(...dePeso(d, 93))
    else if (d.ppu) o.push(T(medio, 90, d.ppu, 2.6, { b: false, a: 'middle', maxw: 66 }), ...ean(medio - 11.9, 91.5, d.codigo, 0.25, 5.5, 1.7))
    else o.push(...ean(medio - 11.9, 88.5, d.codigo, 0.25, 7, 1.9))
    o.push(...pie(VW, h, d.vigenciaMayus))
    return { h, els: o }
  }

  function estrella(d: DatosCartel): { h: number; els: El[] } {
    const h = 114
    const o: El[] = cabecera(VW, d.banda, d.fecha, d.comercio.toUpperCase())
    const cy = 32
    if (d.ahorroTexto) {
      const pts: [number, number][] = []
      for (let i = 0; i < 36; i++) {
        const r = i % 2 === 0 ? 19 : 15.5
        pts.push([medio + r * Math.cos((Math.PI * i) / 18 - Math.PI / 2), cy + r * Math.sin((Math.PI * i) / 18 - Math.PI / 2)])
      }
      o.push(P(pts), T(medio, cy - 3, TEXTOS_CARTEL.ahorras.toUpperCase(), 3.4, { a: 'middle', fill: BLANCO, ls: 0.3 }), T(medio, cy + 7, d.ahorroTexto, 9, { a: 'middle', fill: BLANCO, maxw: 24 }))
    }
    o.push(...lineas(d, 60, 5.8, 65.5, 2.9))
    if (d.antesTexto) o.push(...tach(medio, 72.5, `Antes ${d.antesTexto}`, 3.4, true, 'middle'))
    if (d.precio) o.push(...precioCentrado(medio, 91, d.precio.entero, d.precio.centavos, 21, 62))
    o.push(...cierre(d, 96.5), ...pie(VW, h, d.vigenciaMayus))
    return { h, els: o }
  }

  function antesAhora(d: DatosCartel): { h: number; els: El[] } {
    const h = 116
    const o: El[] = cabecera(VW, d.banda, d.fecha, d.comercio.toUpperCase())
    o.push(...lineas(d, 20, 5.6, 25.5, 2.9))
    if (d.antesTexto) {
      const w = W(d.antesTexto, 9)
      o.push(R(3, 30, 66, 22, 2, BLANCO, '#000', 0.6), T(8, 38, 'ANTES', 3.2, { ls: 0.5 }), T(64, 47.5, d.antesTexto, 9, { a: 'end' }), L(64 - w - 0.5, 44.5, 64.5, 44.5, 0.9))
    }
    o.push(P([[medio - 4, 54], [medio + 4, 54], [medio, 58.5]]), R(3, 60, 66, 32, 2), T(8, 68, 'AHORA', 3.2, { fill: BLANCO, ls: 0.5 }))
    if (d.precio) {
      o.push(...precio(64, 88, d.precio.entero, d.precio.centavos, 17, 55, BLANCO).els)
    }
    o.push(...cierre(d, 98), ...pie(VW, h, d.vigenciaMayus))
    return { h, els: o }
  }

  function cinta(d: DatosCartel): { h: number; els: El[] } {
    const h = 110
    const o: El[] = con([R(-20, 12, 76, 9), T(18, 18.6, d.banda, 4, { a: 'middle', fill: BLANCO, ls: 0.8, maxw: 60 })], 'rotate(-38 18 18)')
    o.push(T(69, 8, d.fecha, 2.4, { a: 'end' }))
    o.push(...lineas(d, 34, 6, 40, 2.9), L(3, 44, 69, 44, 0.6))
    if (d.antesTexto) o.push(...tach(medio, 52, `Antes ${d.antesTexto}`, 3.4, true, 'middle'))
    if (d.precio) o.push(...precioCentrado(medio, 72, d.precio.entero, d.precio.centavos, 22, 62))
    if (d.pct) o.push(...badge(medio, 81, `-${d.pct}`, 4.4, 2, true, 'middle').els)
    o.push(...cierre(d, 88), ...ean(medio - 11.9, 90, d.codigo, 0.25, 6, 1.8), ...pie(VW, h, d.vigenciaMayus))
    return { h, els: o }
  }

  function semana(d: DatosCartel, p: Partes): { h: number; els: El[] } {
    const h = 118
    const o: El[] = [R(0, 0, VW, 17), T(medio, 8, TEXTOS_CARTEL.ofertaSemana[0], 3.4, { a: 'middle', fill: BLANCO, ls: 0.8 }), T(medio, 15, TEXTOS_CARTEL.ofertaSemana[1], 6.2, { a: 'middle', fill: BLANCO, ls: 1.2 })]
    const on = diasDeSemana(p.vigencia)
    DIAS_CORTOS.forEach((dia, i) => {
      const x = 3 + i * 9.6
      o.push(R(x, 20, 8.4, 9, 1.2, on[i] ? '#000' : BLANCO, '#000', 0.5), T(x + 4.2, 26.2, dia, 3, { a: 'middle', fill: on[i] ? BLANCO : '#000' }))
    })
    o.push(T(medio, 34, d.vigenciaTexto, 2.7, { b: false, a: 'middle', maxw: 66 }))
    o.push(...lineas(d, 45, 5.8, 50.5, 2.9))
    if (d.antesTexto) o.push(...tach(medio, 58, `Antes ${d.antesTexto}`, 3.4, true, 'middle'))
    if (d.precio) o.push(...precioCentrado(medio, 80, d.precio.entero, d.precio.centavos, 22, 62))
    if (d.ahorroTexto) o.push(...badge(medio, 89, `${TEXTOS_CARTEL.ahorras.toUpperCase()} ${d.ahorroTexto}`, 3.8, 1.6, true, 'middle').els)
    // Con precio por kilo o litro, va debajo del ahorro y las barras bajan y se achican.
    if (d.porPeso) o.push(...dePeso(d, 97))
    else if (d.ppu) o.push(T(medio, 94, d.ppu, 2.6, { b: false, a: 'middle', maxw: 66 }), ...ean(medio - 11.9, 96, d.codigo, 0.25, 5.5, 1.7))
    else o.push(...ean(medio - 11.9, 93, d.codigo, 0.25, 7, 1.9))
    o.push(...pie(VW, h, TEXTOS_CARTEL.hastaAgotarMayus))
    return { h, els: o }
  }

  // Sin código de la estrella central: un círculo de respaldo no hace falta.
  void C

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

<Dibujo w={VW} h={dibujo.h} els={dibujo.els} marco etiqueta={`Cartel ${partes.titulo}`} testid="molde-80-vertical" />
