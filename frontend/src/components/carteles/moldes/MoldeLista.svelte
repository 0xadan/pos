<script lang="ts">
  // «Lista de ofertas» para la Epson de 80 mm (72 mm de ancho, alto según cuántas). Copia del artboard
  // CartelLista del lienzo, con los textos y números de `Partes` (RF-16, ADR 0068). La pantalla no calcula
  // plata: solo da forma a lo que trae el backend.
  import Dibujo from './Dibujo.svelte'
  import { BLANCO, R, T, W, badge, pie, precio, tach, type El } from './dibujo'
  import { TEXTOS_CARTEL, datosCartel, rangoFechas } from '../../../lib/cartelesTextos'
  import type { Partes } from '../../../lib/cartelesApi'

  interface Props {
    lista: Partes[]
  }
  let { lista }: Props = $props()

  const VW = 72
  const medio = VW / 2

  const dibujo = $derived.by(() => {
    const h = 34 + lista.length * 14 + 16
    const rango = rangoFechas(lista.map((p) => p.vigencia))
    const comercio = lista[0]?.comercio ?? ''
    const sub = [comercio.toUpperCase(), rango].filter((x) => x).join(' · ')
    const o: El[] = [R(0, 0, VW, 24), T(medio, 10.5, TEXTOS_CARTEL.listaTitulo, 8, { a: 'middle', fill: BLANCO, ls: 1 })]
    if (sub) o.push(T(medio, 18.5, sub, 2.6, { a: 'middle', fill: BLANCO, ls: 0.3, maxw: 66 }))
    let y = 28
    for (const p of lista) {
      const d = datosCartel(p)
      if (lista.indexOf(p) % 2 === 0) o.push(R(2, y, 68, 13, 1.2, BLANCO, '#000', 0.35))
      const dosPorUno = p.modelos.a4.includes('dos_por_uno')
      // El precio de una oferta por cantidad es el de todas juntas: «2 × Yerba» (el 2x1 ya lo dice abajo).
      o.push(T(5, y + 5.6, d.n !== null && !dosPorUno ? `${d.n} × ${d.nombre}` : d.nombre, 3.4, { maxw: 33 }))
      if (dosPorUno) o.push(...badge(5, y + 10.8, '2x1', 2.8, 0.8).els, T(14, y + 10.6, 'las dos', 2.5, { b: false }))
      else if (d.porPeso) {
        o.push(T(5, y + 10.5, d.unidad, 2.5))
        if (d.antesTexto) o.push(...tach(6.5 + W(d.unidad, 2.5), y + 10.5, `antes ${d.antesTexto}`, 2.5, false))
      } else if (d.antesTexto) o.push(...tach(5, y + 10.5, `antes ${d.antesTexto}`, 2.5, false))
      else if (p.condicion) o.push(T(5, y + 10.5, p.condicion, 2.5, { b: false, maxw: 34 }))
      if (d.precio) o.push(...precio(67, y + 10.5, d.precio.entero, d.precio.centavos, 9, 26).els)
      y += 14
    }
    o.push(T(medio, y + 5, TEXTOS_CARTEL.listaNota, 2.3, { b: false, a: 'middle', maxw: 66 }), ...pie(VW, h, TEXTOS_CARTEL.listaPie))
    return { h, els: o }
  })
</script>

<Dibujo w={VW} h={dibujo.h} els={dibujo.els} marco etiqueta="Lista de ofertas" testid="molde-lista" />
