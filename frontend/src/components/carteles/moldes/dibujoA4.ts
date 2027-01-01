// Carteles A4 (RF-16, ADR 0068, plan T-PC5-03): las piezas de los artboards CartelA4V, CartelA4H, CartelA4x2,
// CartelA4x4 y CartelTipos del lienzo, con los textos de `Partes`. La pantalla no calcula plata: solo da forma
// a lo que trae el backend. Medidas en mm sobre la hoja (210 × 297); la letra «Narrow» del lienzo se dibuja
// con CartelSans comprimida por textLength (decisión 1 del plan).
import { BLANCO, L, R, T, W, anchoDigitos, corte, con, type El } from './dibujo'
import { TEXTOS_CARTEL, datosCartel, diaYFecha, porcentajeDePB, partirPrecio, type DatosCartel } from '../../../lib/cartelesTextos'
import { formatearPantalla } from '../../../lib/dinero'
import type { Partes } from '../../../lib/cartelesApi'
import { EN_PARTICIPANTES, MENOS, renglonesNombre, textoLlevando, textosCategoria } from './dibujoCategoria'

export type Destacar = 'precio' | 'ahorro'

/** Lo que dice el cartel según el modelo, ya en texto. */
interface Titular {
  banda: string
  /** Texto grande (precio sin `$`, «2x1», «−16 %»…). */
  texto: string
  /** Lleva el `$` chico delante. */
  dolar: boolean
  sub: string | null
  cond: string | null
  antes: string | null
  ahorro: string | null
  ppu: string | null
  vigencia: string
  nombres: string[]
  detalle: string
}

const ancho = (s: string, size: number, k = 0.56): number => s.length * size * k

function titular(p: Partes, d: DatosCartel, modelo: string, destacar: Destacar): Titular {
  const base: Titular = {
    banda: d.banda,
    texto: d.precio?.entero ?? '',
    dolar: d.precio !== null,
    sub: null,
    cond: d.unidad,
    antes: d.antesTexto,
    ahorro: d.ahorroTexto === null ? null : `${TEXTOS_CARTEL.ahorras} ${d.ahorroTexto}`,
    ppu: d.ppu,
    vigencia: d.vigencia,
    nombres: p.productos.length > 1 ? p.productos.slice(0, 2).map((x, i) => (i === 0 ? x.nombre : `+ ${x.nombre}`)) : [d.nombre],
    detalle: d.detalle,
  }
  const cantidad = 'OFERTA POR CANTIDAD'
  switch (modelo) {
    case 'porcentaje':
      return { ...base, texto: d.pct === null ? base.texto : `−${d.pct}`, dolar: d.pct === null && d.precio !== null, sub: d.precioTexto === null ? null : `Queda a ${d.precioTexto}${d.porPeso ? ` ${d.unidad}` : ''}`, cond: null, antes: null, banda: base.banda }
    case 'dos_por_uno':
      return { ...base, banda: cantidad, texto: '2x1', dolar: false, sub: d.precioTexto === null ? null : `Llevás 2 y pagás ${d.precioTexto}`, cond: null, antes: null, ahorro: d.cadaUnaTexto === null ? null : `Cada una sale ${d.cadaUnaTexto}` }
    case 'segunda_al_50':
      return { ...base, banda: cantidad, texto: '2ª al 50%', dolar: false, sub: d.precioTexto === null ? null : `Las dos por ${d.precioTexto}`, cond: null, antes: null, ahorro: d.cadaUnaTexto === null ? null : `Cada una sale ${d.cadaUnaTexto}` }
    case 'pesable': {
      const u = p.precio_unidad
      // Oferta por kilo (lámina 0130-2): de cuánto es va grande debajo del precio; el kilo de la fiambrería, en chico (`ppu`).
      if (d.porPeso) return { ...base, sub: d.unidad, cond: null }
      return { ...base, ppu: null, sub: u === null ? null : `${formatearPantalla(u.por_100_centavos)} cada 100 g` }
    }
    case 'solo_hoy':
      return { ...base, banda: `SOLO HOY · ${diaYFecha(p.vigencia)}` }
    case 'condicion': {
      let texto = ''
      if (p.descuento_pb !== null) texto = `−${porcentajeDePB(p.descuento_pb)}%`
      else if (p.descuento_centavos !== null) texto = partirPrecio(p.descuento_centavos).entero
      const dolar = p.descuento_pb === null && p.descuento_centavos !== null
      return { ...base, texto, dolar, sub: p.descuento_pb !== null || p.descuento_centavos !== null ? 'de descuento' : null, cond: null, antes: null, ahorro: null, detalle: p.condicion ?? '', ppu: null }
    }
    default:
      break
  }
  // Destacar el ahorro: el importe del ahorro va grande y el precio pasa a la línea de abajo.
  if (destacar === 'ahorro' && d.ahorroTexto !== null && d.precioTexto !== null) {
    return { ...base, texto: d.ahorroTexto.replace('$', ''), dolar: true, sub: `Ahorrás · queda a ${d.precioTexto}${d.porPeso ? ` ${d.unidad}` : ''}`, cond: null, ahorro: null }
  }
  return base
}

/** Lámina P-Cartel-categoria-A4 (210 × 297): categoría, porcentaje y «en productos participantes», sin precios. */
function categoriaVertical(p: Partes): El[] {
  const t = textosCategoria(p)
  const centrado = (y: number, txt: string, s: number, b = true) => T(105, y, txt, s, { b, a: 'middle', maxw: 186 })
  const o: El[] = [R(10, 10, 190, 24), T(105, 28, p.banda, 16.9, { a: 'middle', fill: BLANCO, ls: 2, maxw: 180 })]
  const nombre = t.categoria.toUpperCase()
  if (W(nombre, 32.8) <= 186 * 1.1) o.push(centrado(71.5, nombre, 32.8))
  else renglonesNombre(nombre, 24, 186).slice(0, 2).forEach((linea, i) => o.push(centrado(57 + i * 22, linea, 24)))
  o.push(L(10, 84, 200, 84, 0.8), centrado(170, t.porcentaje, 78), centrado(212, MENOS, 35), centrado(233, EN_PARTICIPANTES, 12.7), L(10, 254, 200, 254, 0.8))
  if (t.dias === null) o.push(centrado(275, t.hasta, 12.7))
  else o.push(centrado(273, t.dias, 12.7), centrado(285, t.hasta, 9.5, false))
  return o
}

/** La misma, apaisada (297 × 210), para la hoja de a 2. */
function categoriaHorizontal(p: Partes): El[] {
  const t = textosCategoria(p)
  const centrado = (y: number, txt: string, s: number, b = true) => T(148.5, y, txt, s, { b, a: 'middle', maxw: 273 })
  return [
    R(10, 10, 277, 22),
    T(148.5, 26.5, p.banda, 16, { a: 'middle', fill: BLANCO, ls: 2, maxw: 265 }),
    centrado(62, t.categoria.toUpperCase(), 26),
    centrado(132, t.porcentaje, 70),
    centrado(158, MENOS, 26),
    centrado(175, EN_PARTICIPANTES, 11),
    L(10, 183, 287, 183, 0.8),
    centrado(197, t.dias === null ? t.hasta : `${t.dias} · ${t.hasta}`, 10),
  ]
}

/** Lámina P-Cartel-monto-A4 (210 × 297): el porcentaje y desde qué importe, sin nombre arriba. */
function montoVertical(p: Partes): El[] {
  const t = textosCategoria(p)
  const centrado = (y: number, txt: string, s: number, b = true) => T(105, y, txt, s, { b, a: 'middle', maxw: 186 })
  const o: El[] = [R(10, 10, 190, 24), T(105, 28, p.banda, 16.9, { a: 'middle', fill: BLANCO, ls: 2, maxw: 180 })]
  o.push(centrado(140, t.porcentaje, 78), centrado(180, MENOS, 35), centrado(207, textoLlevando(p), 15.3), centrado(225, EN_PARTICIPANTES, 12.7), L(10, 266, 200, 266, 0.8))
  if (t.dias === null) o.push(centrado(284.5, t.hasta, 12.7))
  else o.push(centrado(279, t.dias, 12.7), centrado(290, t.hasta, 9.5, false))
  return o
}

/** Lámina P-Cartel-monto-A4-de-a-2: apaisado (297 × 210). */
function montoHorizontal(p: Partes): El[] {
  const t = textosCategoria(p)
  const centrado = (y: number, txt: string, s: number, b = true) => T(148.5, y, txt, s, { b, a: 'middle', maxw: 273 })
  return [
    R(10, 10, 277, 22),
    T(148.5, 26.5, p.banda, 16, { a: 'middle', fill: BLANCO, ls: 2, maxw: 265 }),
    centrado(100, t.porcentaje, 70),
    centrado(128, MENOS, 26),
    centrado(152, textoLlevando(p), 16),
    centrado(170, EN_PARTICIPANTES, 11),
    L(10, 183, 287, 183, 0.8),
    centrado(197, t.dias === null ? t.hasta : `${t.dias} · ${t.hasta}`, 10),
  ]
}

/** Cartel vertical (artboard CartelA4V / CartelTipos), coordenadas de 210 × 297. */
export function cartelVertical(p: Partes, modelo: string, destacar: Destacar): El[] {
  if (modelo === 'monto') return montoVertical(p)
  if (modelo === 'categoria') return categoriaVertical(p)
  const d = datosCartel(p)
  const t = titular(p, d, modelo, destacar)
  const o: El[] = [R(10, 10, 190, 24)]
  o.push(T(105, 28.5, t.banda, 19, { a: 'middle', fill: BLANCO, ls: 4, fit: Math.min(180, ancho(t.banda, 19, 0.8)) }))
  const n = t.nombres.join(' ').toUpperCase()
  o.push(T(105, 57, n, 21, { a: 'middle', fit: Math.min(186, ancho(n, 21)) }))
  if (t.detalle) o.push(T(105, 71, t.detalle, 11, { b: false, a: 'middle', maxw: 186 }))
  o.push(L(10, 80, 200, 80, 0.6))
  if (t.antes) {
    const la = t.antes.length * 6.6
    o.push(T(101, 97, TEXTOS_CARTEL.antes, 11, { b: false, a: 'end' }), T(104, 97, t.antes, 13, { fit: la }), L(103, 93.2, 105 + la, 93.2, 1.4))
  }
  const sub = t.sub !== null
  if (t.dolar) {
    const l = Math.min(sub ? anchoDigitos(t.texto, 32, 11) : anchoDigitos(t.texto, 36, 12), 168)
    o.push(T(197, sub ? 180 : 198, t.texto, sub ? 100 : 118, { a: 'end', fit: l }), T(197 - l - 2, sub ? 130 : 140, '$', sub ? 36 : 42, { a: 'end' }))
  } else if (t.texto) {
    o.push(T(105, 190, t.texto, 118, { a: 'middle', fit: Math.min(sub ? 170 : 186, t.texto.length * 40) }))
  }
  if (t.cond) o.push(T(200, sub ? 197 : 216, t.cond, d.porPeso && !sub ? 18 : 13, { a: 'end' }))
  if (t.sub) o.push(T(105, 218, t.sub, 20, { a: 'middle', ...(t.sub === d.unidad ? { maxw: 186 } : { fit: Math.min(186, ancho(t.sub, 20)) }) }))
  o.push(L(10, 226, 200, 226, 0.6))
  if (t.ahorro) o.push(T(105, 249, t.ahorro, 18, { a: 'middle', fit: Math.min(150, ancho(t.ahorro, 18)) }))
  if (t.ppu) o.push(T(105, 263, t.ppu, 9, { b: false, a: 'middle', fit: Math.min(170, ancho(t.ppu, 9, 0.5)) }))
  o.push(T(105, 286, t.vigencia, 7.5, { b: false, a: 'middle', maxw: 186 }))
  return o
}

/** Cartel horizontal (artboard CartelA4H), coordenadas de 297 × 210. */
export function cartelHorizontal(p: Partes, modelo: string, destacar: Destacar): El[] {
  if (modelo === 'monto') return montoHorizontal(p)
  if (modelo === 'categoria') return categoriaHorizontal(p)
  const d = datosCartel(p)
  const t = titular(p, d, modelo, destacar)
  const o: El[] = [R(10, 10, 277, 22), T(148.5, 26.5, t.banda, 16, { a: 'middle', fill: BLANCO, fit: Math.min(265, t.banda.length * 16 * 0.78) })]
  const dos = t.nombres.length > 1
  let y = dos ? 52 : 56
  const sz = dos ? 18 : 22
  for (const ln of t.nombres) {
    const n = ln.toUpperCase()
    o.push(T(12, y, n, sz, { fit: Math.min(273, ancho(n, sz)) }))
    y += sz + 2
  }
  const prefijo = modelo === 'precio' && destacar === 'precio' && d.n !== null ? `${d.n} x` : null
  let x: number
  let l = anchoDigitos(t.texto, 38, 13)
  if (prefijo) {
    const pw = 76
    o.push(T(12, 165, prefijo, 108, { fit: pw }))
    x = 12 + pw + 10
    l = Math.min(l, 285 - x - 24)
  } else {
    x = 148.5 - ((t.dolar ? 24 : 0) + l) / 2
  }
  if (t.dolar) {
    o.push(T(x, 113, '$', 40))
    x += 24
  }
  o.push(T(x, 165, t.texto, 108, { fit: Math.min(l, 285 - x) }))
  o.push(L(10, 174, 287, 174, 0.6))
  const partes: string[] = []
  // El apaisado no tiene lugar al lado del precio: de cuánto es va primero en el renglón de abajo, en letra más grande.
  const unidadAbajo = d.porPeso !== null && (t.cond === d.unidad || t.sub === d.unidad)
  if (unidadAbajo && d.antesTexto) partes.push(`${TEXTOS_CARTEL.antes.toLowerCase()} ${d.antesTexto}`)
  if (t.sub && !(unidadAbajo && t.sub === d.unidad)) partes.push(t.sub)
  if (p.tipo === 'COMBO' && d.antesTexto) partes.push(`${TEXTOS_CARTEL.porSeparado}: ${d.antesTexto}`)
  if (modelo === 'precio' && p.tipo === 'CANTIDAD' && d.cadaUnaTexto) partes.push(`Cada una sale ${d.cadaUnaTexto}`)
  if (modelo !== 'precio' && t.ahorro && !t.ahorro.startsWith(TEXTOS_CARTEL.ahorras)) partes.push(t.ahorro)
  if (t.detalle && modelo === 'condicion') partes.unshift(t.detalle)
  if (t.ppu) partes.push(t.ppu)
  const linea = partes.join(' · ')
  const xLinea = unidadAbajo ? 12 + W(d.unidad, 17) + 6 : 12
  if (unidadAbajo) o.push(T(12, 190, d.unidad, 17))
  if (linea) o.push(T(xLinea, 190, linea, 10, { b: false, fit: Math.min(192 - xLinea, ancho(linea, 10, 0.5)) }))
  if (t.ahorro && t.ahorro.startsWith(TEXTOS_CARTEL.ahorras)) o.push(T(285, 190, t.ahorro, 15, { a: 'end', fit: Math.min(85, ancho(t.ahorro, 15)) }))
  o.push(T(148.5, 203, t.vigencia, 7, { b: false, a: 'middle', maxw: 280 }))
  return o
}

/** La hoja A4 (210 × 297) con 1, 2 o 4 carteles. 1 puede ser apaisada (297 × 210). */
export function hojaA4(p: Partes, modelo: string, orientacion: 'vertical' | 'horizontal', porHoja: 1 | 2 | 4, destacar: Destacar): { w: number; h: number; els: El[] } {
  if (porHoja === 2) {
    const k = 210 / 297
    const arriba = con(cartelHorizontal(p, modelo, destacar), `scale(${k.toFixed(5)})`)
    const abajo = con(cartelHorizontal(p, modelo, destacar), `translate(0 148.5) scale(${k.toFixed(5)})`)
    return { w: 210, h: 297, els: [...arriba, ...abajo, corte(0, 148.5, 210, 148.5)] }
  }
  if (porHoja === 4) {
    const els: El[] = []
    for (let i = 0; i < 4; i++) els.push(...con(cartelVertical(p, modelo, destacar), `translate(${105 * (i % 2)} ${148.5 * Math.floor(i / 2)}) scale(0.5)`))
    els.push(corte(0, 148.5, 210, 148.5), corte(105, 0, 105, 297))
    return { w: 210, h: 297, els }
  }
  return orientacion === 'horizontal'
    ? { w: 297, h: 210, els: cartelHorizontal(p, modelo, destacar) }
    : { w: 210, h: 297, els: cartelVertical(p, modelo, destacar) }
}
