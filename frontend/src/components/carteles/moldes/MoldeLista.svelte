<script lang="ts">
  // «Lista de ofertas» para la Epson de 80 mm (72 mm de ancho, alto según cuántas). Copia del artboard
  // CartelLista del lienzo, con los textos y números de `Partes` (RF-16, ADR 0068). La pantalla no calcula
  // plata: solo da forma a lo que trae el backend.
  import Dibujo from './Dibujo.svelte'
  import { EN_PARTICIPANTES, textoLlevando, textosCategoria } from './dibujoCategoria'
  import { BLANCO, BORDE, L, R, T, W, badge, pie, precio, tach, type El } from './dibujo'
  import { TEXTOS_CARTEL, datosCartel, rangoFechas } from '../../../lib/cartelesTextos'
  import type { Partes } from '../../../lib/cartelesApi'
  import { formatearPantalla } from '../../../lib/dinero'

  interface Props {
    lista: Partes[]
  }
  let { lista }: Props = $props()

  const VW = 72
  const medio = VW / 2

  const LETRA = 4.6
  const INTERLINEA = 5.1
  const XD = VW - BORDE

  /** El nombre en los renglones que haga falta, con la misma letra (apretado entero no se leía). */
  function partir(texto: string, ancho: number): string[] {
    // Si se pasa por poco, un renglón apenas apretado se lee mejor que dejar una palabra sola abajo.
    if (W(texto, LETRA) <= ancho * 1.2) return [texto]
    const lineas: string[] = []
    for (const palabra of texto.split(/\s+/).filter((x) => x)) {
      const junta = lineas.length > 0 ? `${lineas[lineas.length - 1]} ${palabra}` : palabra
      if (lineas.length > 0 && W(junta, LETRA) <= ancho) lineas[lineas.length - 1] = junta
      else lineas.push(palabra)
    }
    return lineas
  }

  /** «… a $2.300» al final del nombre sobra: ese precio ya va grande a la derecha. */
  function sinPrecio(nombre: string, precioTexto: string | null): string {
    const m = /^(.*?)\s+(?:a|por)\s+\$\s?([\d.]+(?:,\d{2})?)$/.exec(nombre.trim())
    return m !== null && precioTexto !== null && m[2] === precioTexto.replace(/[$\s]/g, '') ? m[1] : nombre
  }

  const dibujo = $derived.by(() => {
    const rango = rangoFechas(lista.map((p) => p.vigencia))
    const comercio = lista[0]?.comercio ?? ''
    const sub = [comercio.toUpperCase(), rango].filter((x) => x).join(' · ')
    const o: El[] = [R(0, 0, VW, 25), T(medio, 14, TEXTOS_CARTEL.listaTitulo, 14, { a: 'middle', fill: BLANCO, ls: 1, maxw: VW - 2 })]
    if (sub) o.push(T(medio, 21.5, sub, 3.6, { a: 'middle', fill: BLANCO, maxw: VW - 2 }))
    let y = 26
    for (const p of lista) {
      if (p.tipo === 'CATEGORIA' || p.tipo === 'MONTO') {
        // Láminas P-Lista-ofertas-categoria y -monto: la categoría (o «Llevando $30.000 o más») y «10 % menos».
        const t = textosCategoria(p)
        const llevando = textoLlevando(p)
        const titulo = p.tipo === 'MONTO' ? llevando.charAt(0).toUpperCase() + llevando.slice(1) : t.categoria
        for (const [i, linea] of partir(titulo, VW - 4).entries()) {
          if (i > 0) y += INTERLINEA
          o.push(T(BORDE, y + 5, linea, LETRA, { maxw: VW - 4 }))
        }
        o.push(T(BORDE, y + 9.5, EN_PARTICIPANTES, 3.4, { b: false }))
        o.push(T(XD - W('menos', 5) - 1.5, y + 22, t.porcentaje, 14, { a: 'end', maxw: 45 }), T(XD, y + 22, 'menos', 5, { a: 'end' }))
        y += 24.5
        o.push(L(0, y, VW, y, 0.6))
        continue
      }
      const d = datosCartel(p)
      const dosPorUno = p.modelos.a4.includes('dos_por_uno')
      const nombre = d.precio ? sinPrecio(d.nombre, d.precioTexto) : d.nombre
      // El precio de una oferta por cantidad es el de todas juntas: «2 × Yerba» (el 2x1 ya lo dice abajo).
      const ancho = VW - 4
      const lineas = partir(d.n !== null && !dosPorUno ? `${d.n} × ${nombre}` : nombre, ancho)
      const extra = (lineas.length - 1) * INTERLINEA
      for (const [i, linea] of lineas.entries()) o.push(T(BORDE, y + 5 + i * INTERLINEA, linea, LETRA, { maxw: ancho }))
      if (p.tipo === 'ESCALERA') {
        // Lámina P-Lista-ofertas-escalera: «Llevando 1» y un renglón por escalón, sin tachado.
        let fila = y + extra + 9.5
        o.push(T(BORDE, fila, `Llevando 1: ${formatearPantalla(p.antes_centavos ?? p.productos[0]?.precio_normal_centavos ?? 0)}`, 3.4, { b: false }))
        const xPrecio = XD - W('c/u', 3.25) - 1.25
        for (const e of p.escalones ?? []) {
          fila += 8.9
          o.push(T(BORDE, fila, `${e.cantidad_desde} o más`, 4), T(xPrecio, fila, formatearPantalla(e.precio_centavos), 8.5, { a: 'end', maxw: 38 }), T(XD, fila, 'c/u', 3.25, { a: 'end' }))
        }
        y = fila + 2.5
        o.push(L(0, y, VW, y, 0.6))
        continue
      }
      // Abajo del nombre: a la izquierda de cuánto es o el precio de antes; a la derecha, el precio grande.
      const base = y + extra + 17
      if (dosPorUno) o.push(...badge(BORDE + 0.2, base - 4, '2x1', 4.4, 1).els, T(BORDE, base, 'las dos', 3.4, { b: false }))
      else if (d.porPeso) {
        o.push(T(BORDE, base - (d.antesTexto ? 4.6 : 0), d.unidad, 3.8, { maxw: 30 }))
        if (d.antesTexto) o.push(...tach(BORDE + 0.3, base, `antes ${d.antesTexto}`, 3.4, false))
      } else if (d.antesTexto) o.push(...tach(BORDE + 0.3, base, `antes ${d.antesTexto}`, 3.4, false))
      else if (p.condicion) o.push(T(BORDE, base, p.condicion, 3.4, { b: false, maxw: 30 }))
      if (d.precio) o.push(...precio(XD, base, d.precio.entero, d.precio.centavos, 14, 40).els)
      y = base + 2.5
      o.push(L(0, y, VW, y, 0.6))
    }
    o.push(T(medio, y + 4.6, TEXTOS_CARTEL.listaNota, 3, { b: false, a: 'middle', maxw: VW - 2 }))
    const abajo = pie(VW, y + 6.6, TEXTOS_CARTEL.listaPie, 4.6)
    o.push(...abajo.els)
    return { h: y + 6.6 + abajo.h, els: o }
  })
</script>

<Dibujo w={VW} h={dibujo.h} els={dibujo.els} etiqueta="Lista de ofertas" testid="molde-lista" />
