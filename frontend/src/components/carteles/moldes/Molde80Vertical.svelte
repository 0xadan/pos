<script lang="ts">
  // Cartel vertical para la Epson de 80 mm (72 × 110 mm). Copia de los artboards `Cartel80Vertical2` del
  // lienzo (precio gigante, estrella, antes y ahora, cinta, de la semana), con los textos y números de
  // `Partes` (RF-16, ADR 0068). La pantalla no calcula plata: solo da forma a lo que trae el backend.
  import Dibujo from './Dibujo.svelte'
  import { EN_PARTICIPANTES, MENOS, etiquetaCartel, renglonesNombre, textoLlevando, textosCategoria } from './dibujoCategoria'
  import { ANCHO80, BLANCO, BORDE, L, P, R, T, W, badge, cabecera, con, ean, envolver, nombre, pie, precioLleno, tach, type El } from './dibujo'
  import { DIAS_CORTOS, TEXTOS_CARTEL, datosCartel, diasDeSemana, type DatosCartel } from '../../../lib/cartelesTextos'
  import type { Partes } from '../../../lib/cartelesApi'
  import { formatearPantalla } from '../../../lib/dinero'
  import { fechaDMA4, textoDiasElegidos } from '../../../lib/fechaAR'

  interface Props {
    partes: Partes
    /** `precio_gigante`, `estrella`, `antes_ahora`, `cinta` o `semana` (claves de `Partes.modelos`). */
    modelo: string
  }
  let { partes, modelo }: Props = $props()

  const VW = ANCHO80
  const medio = VW / 2
  /** Borde derecho del contenido y ancho útil: todo el papel menos `BORDE` de cada lado. */
  const XD = VW - BORDE
  const UTIL = XD - BORDE

  /** Nombre (uno o dos renglones) y presentación desde la línea base `y`; `fin` es la última línea usada. */
  function titulo(d: DatosCartel, y: number, s = 8): { els: El[]; fin: number } {
    const n = nombre(medio, y, d.nombre, s, UTIL, 'middle')
    let fin = y + n.extra
    if (d.detalle) {
      fin += 5.6
      n.els.push(T(medio, fin, d.detalle, 4, { b: false, a: 'middle', maxw: UTIL }))
    }
    return { els: n.els, fin }
  }
  /** Oferta por kilo (lámina 0130-2): «el kilo» bien grande debajo del precio; en fiambrería, «los 100 g» y el kilo en chico. */
  function dePeso(d: DatosCartel, y: number): { els: El[]; fin: number } {
    const o: El[] = [T(medio, y, d.unidad, 7.6, { a: 'middle', maxw: UTIL })]
    if (d.ppu) o.push(T(medio, y + 6, d.ppu, 4.4, { a: 'middle', maxw: UTIL }))
    return { els: o, fin: d.ppu ? y + 6 : y }
  }
  /** Lo que va debajo del precio: de cuánto es (por kilo) o el precio por kilo o litro. `y` es el borde de arriba. */
  function cierre(d: DatosCartel, y: number): { els: El[]; fin: number } {
    if (d.porPeso) {
      const p = dePeso(d, y + 6.6)
      return { els: p.els, fin: p.fin + 1.6 }
    }
    return d.ppu ? { els: [T(medio, y + 4, d.ppu, 3.6, { b: false, a: 'middle', maxw: UTIL })], fin: y + 5 } : { els: [], fin: y }
  }
  function antes(d: DatosCartel, y: number, sufijo = ''): El[] {
    const txt = `Antes ${d.antesTexto}${sufijo}`
    return tach(medio, y, txt, Math.min(5.6, (5.6 * UTIL) / Math.max(UTIL, W(txt, 5.6))), true, 'middle')
  }
  /** Barras y pie negro a partir de `y`. */
  function barrasYPie(o: El[], d: DatosCartel, y: number, txt: string): { h: number; els: El[] } {
    if (d.codigo) {
      o.push(...ean(medio - 11.9, y + 1.5, d.codigo, 0.25, 8, 2.4))
      y += 1.5 + 11
    }
    const p = pie(VW, y + 1.2, txt)
    o.push(...p.els)
    return { h: y + 1.2 + p.h, els: o }
  }

  function gigante(d: DatosCartel): { h: number; els: El[] } {
    const o: El[] = []
    if (d.comercio) o.push(T(BORDE, 5, d.comercio.toUpperCase(), 3.2, { ls: 0.3, maxw: 46 }))
    o.push(T(XD, 5, d.fecha, 3.2, { a: 'end' }), L(0, 7, VW, 7, 0.8))
    const t = titulo(d, 16)
    o.push(...t.els)
    let y = t.fin + 2
    if (d.antesTexto) {
      o.push(...antes(d, y + 6, d.porPeso ? ` ${d.unidad}` : ''))
      y += 8
    }
    if (d.precio) {
      o.push(...precioLleno(BORDE, XD, y + 35, d.precio.entero, d.precio.centavos, 46, { min: 0.55 }))
      y += 37
      if (!d.porPeso) {
        o.push(T(medio, y + 4.4, d.unidad, 5, { a: 'middle', maxw: UTIL }))
        y += 6
      }
    }
    o.push(L(0, y + 1.5, VW, y + 1.5, 0.8))
    const c = cierre(d, y + 2)
    o.push(...c.els)
    return barrasYPie(o, d, c.fin, d.vigenciaMayus)
  }

  function estrella(d: DatosCartel): { h: number; els: El[] } {
    const o: El[] = cabecera(VW, d.banda, d.fecha, d.comercio.toUpperCase())
    let y = 10
    if (d.ahorroTexto) {
      const cy = y + 22
      const pts: [number, number][] = []
      for (let i = 0; i < 36; i++) {
        const r = i % 2 === 0 ? 22 : 18.4
        pts.push([medio + r * Math.cos((Math.PI * i) / 18 - Math.PI / 2), cy + r * Math.sin((Math.PI * i) / 18 - Math.PI / 2)])
      }
      o.push(P(pts), T(medio, cy - 4, TEXTOS_CARTEL.ahorras.toUpperCase(), 4.6, { a: 'middle', fill: BLANCO, ls: 0.3 }), T(medio, cy + 8, d.ahorroTexto, 11, { a: 'middle', fill: BLANCO, maxw: 32 }))
      y += 45
    }
    const t = titulo(d, y + 8)
    o.push(...t.els)
    y = t.fin + 2
    if (d.antesTexto) {
      o.push(...antes(d, y + 6))
      y += 8
    }
    if (d.precio) {
      o.push(...precioLleno(BORDE, XD, y + 28, d.precio.entero, d.precio.centavos, 38, { min: 0.65 }))
      y += 30
    }
    const c = cierre(d, y)
    o.push(...c.els)
    const p = pie(VW, c.fin + 2, d.vigenciaMayus)
    return { h: c.fin + 2 + p.h, els: [...o, ...p.els] }
  }

  function antesAhora(d: DatosCartel): { h: number; els: El[] } {
    const o: El[] = cabecera(VW, d.banda, d.fecha, d.comercio.toUpperCase())
    const t = titulo(d, 18)
    o.push(...t.els)
    let y = t.fin + 3
    if (d.antesTexto) {
      const s = Math.min(13, (13 * 44) / W(d.antesTexto, 13))
      const w = W(d.antesTexto, s)
      o.push(R(BORDE, y, UTIL, 18, 1.5, BLANCO, '#000', 0.8), T(2.4, y + 7, 'ANTES', 4.6, { ls: 0.4 }))
      o.push(T(XD - 2, y + 13.8, d.antesTexto, s, { a: 'end' }), L(XD - 2 - w - 0.8, y + 9.4, XD - 1.2, y + 9.4, 1.2))
      y += 18
    }
    o.push(P([[medio - 5, y + 1], [medio + 5, y + 1], [medio, y + 6]]))
    y += 7
    o.push(R(0, y, VW, 40), T(1.5, y + 7, 'AHORA', 4.6, { fill: BLANCO, ls: 0.4 }))
    if (d.precio) o.push(...precioLleno(1.2, VW - 1.2, y + 35, d.precio.entero, d.precio.centavos, 34, { min: 0.65, fill: BLANCO }))
    y += 40
    const c = cierre(d, y + 0.5)
    o.push(...c.els)
    const p = pie(VW, c.fin + 2, d.vigenciaMayus)
    return { h: c.fin + 2 + p.h, els: [...o, ...p.els] }
  }

  function cinta(d: DatosCartel): { h: number; els: El[] } {
    const o: El[] = con([R(-20, 13, 80, 11), T(19, 21, d.banda, 5.4, { a: 'middle', fill: BLANCO, ls: 0.5, maxw: 40 })], 'rotate(-38 19 19)')
    o.push(T(XD, 5, d.fecha, 3.2, { a: 'end' }))
    const t = titulo(d, 48) // debajo de la cinta, que en la punta izquierda baja hasta los 41 mm
    o.push(...t.els, L(0, t.fin + 3, VW, t.fin + 3, 0.8))
    let y = t.fin + 4
    if (d.antesTexto) {
      o.push(...antes(d, y + 7))
      y += 9
    }
    if (d.precio) {
      o.push(...precioLleno(BORDE, XD, y + 30, d.precio.entero, d.precio.centavos, 40, { min: 0.62 }))
      y += 32
    }
    if (d.pct) {
      o.push(...badge(medio, y + 9, `-${d.pct}`, 8, 3, true, 'middle').els)
      y += 12
    }
    const c = cierre(d, y)
    o.push(...c.els)
    return barrasYPie(o, d, c.fin, d.vigenciaMayus)
  }

  function semana(d: DatosCartel, p: Partes): { h: number; els: El[] } {
    const o: El[] = [R(0, 0, VW, 22), T(medio, 8, TEXTOS_CARTEL.ofertaSemana[0], 5.4, { a: 'middle', fill: BLANCO, ls: 0.6, maxw: UTIL }), T(medio, 19, TEXTOS_CARTEL.ofertaSemana[1], 11, { a: 'middle', fill: BLANCO, ls: 1.5, maxw: UTIL })]
    const on = diasDeSemana(p.vigencia)
    const caja = (UTIL - 6 * 0.8 - 0.6) / 7
    DIAS_CORTOS.forEach((dia, i) => {
      const x = BORDE + 0.3 + i * (caja + 0.8)
      o.push(R(x, 24, caja, 10, 1.2, on[i] ? '#000' : BLANCO, '#000', 0.6), T(x + caja / 2, 30.6, dia, 4.4, { a: 'middle', fill: on[i] ? BLANCO : '#000' }))
    })
    const vigencia = envolver(d.vigenciaTexto, 3.8, UTIL)
    vigencia.forEach((r, i) => o.push(T(medio, 39.6 + i * 4.6, r, 3.8, { b: false, a: 'middle', maxw: UTIL })))
    const t = titulo(d, 50 + (vigencia.length - 1) * 4.6)
    o.push(...t.els)
    let y = t.fin + 2
    if (d.antesTexto) {
      o.push(...antes(d, y + 6))
      y += 8
    }
    if (d.precio) {
      o.push(...precioLleno(BORDE, XD, y + 30, d.precio.entero, d.precio.centavos, 40, { min: 0.62 }))
      y += 32
    }
    if (d.ahorroTexto) {
      const txt = `${TEXTOS_CARTEL.ahorras.toUpperCase()} ${d.ahorroTexto}`
      o.push(R(BORDE, y + 1.5, UTIL, 10, 1.2), T(medio, y + 8.8, txt, 6.4, { a: 'middle', fill: BLANCO, maxw: UTIL - 3 }))
      y += 11.5
    }
    const c = cierre(d, y)
    o.push(...c.els)
    return barrasYPie(o, d, c.fin, TEXTOS_CARTEL.hastaAgotarMayus)
  }

  /** Láminas P-Cartel-escalera (576 puntos de ancho: 8 por mm). Un renglón por escalón; con uno solo, el precio gigante. */
  function escalera(d: DatosCartel, p: Partes): { h: number; els: El[] } {
    const izq = 2.5
    const der = VW - izq
    const ancho = der - izq
    const centrado = (y: number, txt: string, s: number, b = true) => T(medio, y, txt, s, { b, a: 'middle', maxw: ancho })
    const escalones = p.escalones ?? []
    const o: El[] = [T(medio, 7.4, d.banda, 5, { a: 'middle', ls: 0.5, maxw: ancho }), R(izq, 11, ancho, 0.5)]
    let y = 13.75
    for (const linea of envolver(d.nombre.toUpperCase(), 6.75, ancho)) {
      o.push(centrado(y + 5.8, linea, 6.75))
      y += 7.1
    }
    if (escalones.length === 1) {
      const [e] = escalones
      y += 1.75
      o.push(centrado(y + 5.3, `LLEVANDO ${e.cantidad_desde} O MÁS`, 5.5))
      y += 6.9
      o.push(centrado(y + 15.9, formatearPantalla(e.precio_centavos), 18.75))
      y += 18.75
      o.push(centrado(y + 5.5, 'c/u', 6.75))
      y += 6.75 + 1.75
    } else {
      y += 1.75
      const xPrecio = der - W('c/u', 3.25) - 1.5
      escalones.forEach((e, i) => {
        if (i > 0) {
          o.push(R(izq, y, ancho, 0.25))
          y += 0.25
        }
        const base = y + 9.4
        o.push(T(izq, base, `${e.cantidad_desde} o más`, 5), T(xPrecio, base, formatearPantalla(e.precio_centavos), 10.5, { a: 'end', maxw: 40 }), T(der, base, 'c/u', 3.25, { a: 'end' }))
        y += 12
      })
      y += 1.5
    }
    if (p.productos.length > 0) {
      o.push(centrado(y + 3.9, `Llevando 1: ${formatearPantalla(p.antes_centavos ?? p.productos[0].precio_normal_centavos)}`, 4))
      y += 5
    }
    y += 2.25
    o.push(R(izq, y, ancho, 0.5))
    y += 2.75
    const hasta = `${fechaDMA4(new Date(new Date(p.vigencia.hasta).getTime() - 1))}`
    if (p.vigencia.dias_semana.length === 0) {
      o.push(centrado(y + 3.9, `Hasta el ${hasta}`, 4))
      y += 5
    } else {
      o.push(centrado(y + 3.9, textoDiasElegidos(p.vigencia.dias_semana), 4), centrado(y + 8, `hasta el ${hasta}`, 3.25, false))
      y += 9.1
    }
    return { h: y + 3.5, els: o }
  }

  /** Láminas P-Cartel-categoria-80mm y -nombre-largo: el porcentaje grande, sin precios. */
  function categoria(p: Partes): { h: number; els: El[] } {
    const izq = 2.5
    const ancho = VW - 2 * izq
    const t = textosCategoria(p)
    const centrado = (y: number, txt: string, s: number, b = true) => T(medio, y, txt, s, { b, a: 'middle', maxw: ancho })
    const o: El[] = [T(medio, 7.4, p.banda, 5, { a: 'middle', ls: 0.5, maxw: ancho }), R(izq, 11, ancho, 0.5)]
    let y = 13.75
    for (const linea of renglonesNombre(t.categoria.toUpperCase(), 9.5, ancho)) {
      o.push(centrado(y + 8.4, linea, 9.5))
      y += 10
    }
    o.push(centrado(y + 20.2, t.porcentaje, 23.75))
    y += 23.75
    o.push(centrado(y + 8.4, MENOS, 9.5))
    y += 11.75
    o.push(centrado(y + 3.9, EN_PARTICIPANTES, 4))
    y += 5 + 2.25
    o.push(R(izq, y, ancho, 0.5))
    y += 2.75
    if (t.dias === null) {
      o.push(centrado(y + 3.9, t.hasta, 4))
      y += 5
    } else {
      o.push(centrado(y + 3.9, t.dias, 4), centrado(y + 8, t.hasta, 3.25, false))
      y += 9.1
    }
    return { h: y + 3.5, els: o }
  }

  /** Lámina P-Cartel-monto-80mm: el porcentaje, desde qué importe y sin más precios. */
  function monto(p: Partes): { h: number; els: El[] } {
    const izq = 2.5
    const ancho = VW - 2 * izq
    const t = textosCategoria(p)
    const centrado = (y: number, txt: string, s: number, b = true) => T(medio, y, txt, s, { b, a: 'middle', maxw: ancho })
    const o: El[] = [T(medio, 7.4, p.banda, 5, { a: 'middle', ls: 0.5, maxw: ancho }), R(izq, 11, ancho, 0.5)]
    o.push(centrado(34, t.porcentaje, 23.75), centrado(45.9, MENOS, 9.5), centrado(53.85, textoLlevando(p), 5.5), centrado(59.65, EN_PARTICIPANTES, 4))
    let y = 63
    o.push(R(izq, y, ancho, 0.5))
    y += 2.75
    if (t.dias === null) {
      o.push(centrado(y + 3.9, t.hasta, 4))
      y += 5
    } else {
      o.push(centrado(y + 3.9, t.dias, 4), centrado(y + 8, t.hasta, 3.25, false))
      y += 9.1
    }
    return { h: y + 3.5, els: o }
  }

  const dibujo = $derived.by(() => {
    if (modelo === 'monto') return monto(partes)
    if (modelo === 'categoria') return categoria(partes)
    const d = datosCartel(partes)
    switch (modelo) {
      case 'escalera':
        return escalera(d, partes)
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

<Dibujo w={VW} h={dibujo.h} els={dibujo.els} etiqueta={etiquetaCartel(partes)} testid="molde-80-vertical" />
