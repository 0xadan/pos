// AplicarOfertas: recalcula los descuentos de oferta del ticket. Espejo de pos/dominio/ofertas.go.
import { importeLinea, prorratear } from '../../../lib/dinero'
import type { OfertaCopia } from '../copia'
import { repartirDisputas, soloConservados } from './competencia'
import {
  cociente,
  delJuego,
  deProducto,
  descuentoCruzada,
  mezcla,
  ofertasDelTicket,
  por,
  porJuego,
  type Ajuste,
  type OfertaTicket,
} from './reglas'
import { ErrorTicket, type Linea, type Renglon } from './tipos'

export const MSG_OFERTA_NETO_CERO = 'Ese producto tiene un descuento que, con la oferta, lo deja en $0 o menos: sacá el descuento primero.'

/** El tope de texto de un renglón en la PC son 200 bytes: se corta antes para que la venta no se rechace al pasarla. */
export function recortar(texto: string): string {
  const bytes = new TextEncoder().encode(texto)
  if (bytes.length <= 200) return texto
  // Un carácter cortado al medio sale como U+FFFD: se saca.
  return new TextDecoder().decode(bytes.slice(0, 200)).replace(/\uFFFD+$/, '')
}

export const aLineas = (renglones: readonly Renglon[]): Linea[] =>
  renglones.map(({ ajusta_a, ...r }, i) => ({ ...r, id: i + 1, ajustado: ajusta_a === null ? null : ajusta_a + 1 }))

/** Los renglones que quedan, en el orden en que entraron, con ajusta_a como posición. */
export function aRenglones(items: readonly Linea[]): Renglon[] {
  const activas = items.filter((l) => l.cantidad_milesimas > 0)
  const posicion = new Map(activas.map((l, i) => [l.id, i]))
  return activas.map((l) => ({
    tipo: l.tipo,
    producto_id: l.producto_id,
    oferta_id: l.oferta_id,
    ajusta_a: l.ajustado === null ? null : (posicion.get(l.ajustado) ?? null),
    descripcion: l.descripcion,
    cantidad_milesimas: l.cantidad_milesimas,
    unidades_por_pack: l.unidades_por_pack,
    precio_unitario_centavos: l.precio_unitario_centavos,
    importe_centavos: l.importe_centavos,
    por_importe: l.por_importe,
  }))
}

export const siguienteId = (items: readonly Linea[]): number => items.reduce((m, l) => Math.max(m, l.id), 0) + 1

const otrosAjustes = (items: readonly Linea[], lineaId: number, ofertaId: number): number =>
  items
    .filter((a) => a.tipo === 'AJUSTE' && a.cantidad_milesimas > 0 && a.ajustado === lineaId && a.oferta_id !== ofertaId)
    .reduce((s, a) => s + a.importe_centavos, 0)

/** El reparto de una oferta por cantidad o combo sobre los renglones que la traen puesta. */
function deseadoCantidadCombo(items: readonly Linea[], o: OfertaTicket): Ajuste[] {
  const lineas = items.filter((l) => deProducto(l) && l.oferta_id === o.id && l.unidades_por_pack <= 1)
  if (lineas.length === 0 || o.items.length === 0) return []
  let juegos = -1
  let normal = 0
  for (const it of delJuego(o)) {
    // Los renglones ya son de esta oferta: si se mezclan cuentan todos.
    const suyas = lineas.filter((l) => l.producto_id === it.producto_id || mezcla(o))
    if (suyas.length === 0) return []
    const precio = Math.min(...suyas.map((l) => l.precio_unitario_centavos))
    const unidades = suyas.reduce((s, l) => s + l.cantidad_milesimas, 0)
    const cantidad = porJuego(o, it)
    if (cantidad <= 0) return []
    const j = cociente(unidades, cantidad)
    if (juegos < 0 || j < juegos) juegos = j
    normal += importeLinea(precio, cantidad)
  }
  if (juegos <= 0 || normal <= o.precio_centavos) return []
  const total = por(juegos, normal - o.precio_centavos)
  const partes = prorratear(
    -total,
    lineas.map((l) => l.importe_centavos),
  )
  return lineas.flatMap((l, i) => {
    if (l.importe_centavos + otrosAjustes(items, l.id, o.id) + partes[i] <= 0) throw new ErrorTicket(MSG_OFERTA_NETO_CERO)
    return partes[i] === 0 ? [] : [{ linea: l.id, monto: partes[i] }]
  })
}

/** El descuento de la venta cruzada sobre su primer complemento (RN-18). */
function deseadoCruzada(items: readonly Linea[], o: OfertaTicket): Ajuste[] {
  let veces = -1
  for (const it of o.items) {
    if (it.rol !== 'DISPARADOR' || it.cantidad_milesimas <= 0) continue
    const unidades = items.filter((l) => deProducto(l) && l.producto_id === it.producto_id).reduce((s, l) => s + l.cantidad_milesimas, 0)
    const j = cociente(unidades, it.cantidad_milesimas)
    if (veces < 0 || j < veces) veces = j
  }
  const comp = o.items.find((it) => it.rol === 'COMPLEMENTO')
  if (veces <= 0 || !comp || comp.cantidad_milesimas <= 0) return []
  const lineas = items.filter((l) => deProducto(l) && l.producto_id === comp.producto_id && l.oferta_id === null)
  const enTicket = lineas.reduce((s, l) => s + l.cantidad_milesimas, 0)
  let restante = Math.min(enTicket, por(veces, comp.cantidad_milesimas))
  const out: Ajuste[] = []
  let cantidad = 0
  let importe = 0
  let anterior = 0
  for (const l of lineas) {
    if (restante <= 0) break
    const q = Math.min(l.cantidad_milesimas, restante)
    restante -= q
    cantidad += q
    importe += q === l.cantidad_milesimas ? l.importe_centavos : importeLinea(l.precio_unitario_centavos, q)
    const acumulado = descuentoCruzada(o, importe, cantidad, comp.cantidad_milesimas)
    let parte = acumulado - anterior
    anterior = acumulado
    parte = Math.min(parte, l.importe_centavos + otrosAjustes(items, l.id, o.id) - 1) // el renglón nunca queda en $0
    if (parte > 0) out.push({ linea: l.id, monto: -parte })
  }
  return out
}

/** Recalcula desde cero los ajustes de estas ofertas, cambiando items: anula los que ya no van y agrega los nuevos. */
export function aplicarALineas(items: Linea[], ofertas: readonly OfertaTicket[]): void {
  const disputadas = repartirDisputas(items, ofertas)
  const deseados = new Map(
    ofertas.map((o) => {
      const disputada = disputadas.get(o.id)
      if (disputada) return [o.id, disputada]
      let d: Ajuste[] = []
      if (o.tipo === 'CANTIDAD' || o.tipo === 'COMBO') d = deseadoCantidadCombo(items, o)
      else if (o.tipo === 'CRUZADA') d = deseadoCruzada(items, o)
      return [o.id, o.tipo === 'CRUZADA' && !o.vigente ? soloConservados(items, o.id, d) : d]
    }),
  )

  const nuevos: Linea[] = []
  let proximo = siguienteId(items)
  for (const o of ofertas) {
    const d = deseados.get(o.id) ?? []
    const usado = d.map(() => false)
    for (const a of items) {
      if (a.tipo !== 'AJUSTE' || a.cantidad_milesimas <= 0 || a.oferta_id !== o.id) continue
      const j = d.findIndex((x, j) => !usado[j] && x.linea === a.ajustado && x.monto === a.importe_centavos)
      if (j >= 0) usado[j] = true
      else {
        a.cantidad_milesimas = 0
        a.importe_centavos = 0
      }
    }
    d.forEach((x, j) => {
      if (usado[j]) return
      nuevos.push({
        id: proximo++,
        ajustado: x.linea,
        tipo: 'AJUSTE',
        producto_id: null,
        oferta_id: o.id,
        descripcion: recortar(`Oferta: ${o.titulo}`),
        cantidad_milesimas: 1000,
        unidades_por_pack: 1,
        precio_unitario_centavos: x.monto,
        importe_centavos: x.monto,
        por_importe: false,
      })
    })
  }
  items.push(...nuevos)
}

/**
 * Los renglones con sus descuentos de oferta al día. Entran los que ya tenía el ticket, ajustes incluidos (una oferta
 * terminada conserva lo puesto); salen los mismos con los ajustes recalculados. No toca lo que recibe.
 */
export function aplicarOfertas(renglones: readonly Renglon[], ofertas: readonly OfertaCopia[], ahora: Date): Renglon[] {
  const items = aLineas(renglones)
  aplicarALineas(items, ofertasDelTicket(items, ofertas, ahora))
  return aRenglones(items)
}

/** El total del ticket en centavos. */
export const totalDe = (renglones: readonly Renglon[]): number => renglones.reduce((s, r) => s + r.importe_centavos, 0)
