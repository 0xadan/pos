// Ofertas que se pisan: la combinación que más le conviene al cliente y cada unidad en una sola. Espejo, paso por paso,
// de ofertas_competencia.go y ofertas_menos_juegos.go: el orden en que se prueban decide los empates, no se cambia.
import { importeLinea, prorratear } from '../../../lib/dinero'
import {
  cociente,
  comparten,
  delJuego,
  descuentoCruzada,
  deProducto,
  mezcla,
  nombra,
  por,
  porJuego,
  porRecientes,
  sirve,
  type Ajuste,
  type OfertaTicket,
} from './reglas'
import type { Linea } from './tipos'

type Item = OfertaTicket['items'][number]

/** Cuántas ofertas de un grupo se comparan en todos los órdenes (6!). */
const MAX_EN_DISPUTA = 6
/** Cuántos repartos con menos juegos se prueban por ticket (ADR 0098). */
const MAX_PRUEBAS = 6_000

const MUCHAS_PRUEBAS = Symbol('se alcanzó el tope de repartos')

const activoDe = (a: Linea, ofertaId: number): boolean => a.tipo === 'AJUSTE' && a.cantidad_milesimas > 0 && a.oferta_id === ofertaId

export const ajustaLinea = (items: readonly Linea[], ofertaId: number, lineaId: number): boolean =>
  items.some((a) => activoDe(a, ofertaId) && a.ajustado === lineaId)

/** Si la oferta ya descontó, con un ajuste, un renglón sin oferta puesta. */
const enLineaLibre = (items: readonly Linea[], ofertaId: number): boolean =>
  items.some((a) => activoDe(a, ofertaId) && items.some((l) => l.id === a.ajustado && l.oferta_id === null))

/** Una venta cruzada terminada no agranda lo que ya tenía puesto. */
export function soloConservados(items: readonly Linea[], ofertaId: number, deseados: readonly Ajuste[]): Ajuste[] {
  const usado = new Set<Linea>()
  return deseados.filter((x) => {
    const a = items.find((a) => !usado.has(a) && activoDe(a, ofertaId) && a.ajustado === x.linea && x.monto >= a.importe_centavos)
    if (a) usado.add(a)
    return a !== undefined
  })
}

/** Las ofertas que se pisan, directa o indirectamente. Una sola entra si ya había descontado un renglón libre. */
function gruposEnDisputa(items: readonly Linea[], ofertas: readonly OfertaTicket[]): OfertaTicket[][] {
  let resto = [...ofertas].sort(porRecientes)
  const grupos: OfertaTicket[][] = []
  while (resto.length > 0) {
    const grupo = [resto[0]]
    resto = resto.slice(1)
    for (let i = 0; i < grupo.length; i++) {
      resto = resto.filter((o) => {
        if (!comparten(grupo[i], o)) return true
        grupo.push(o)
        return false
      })
    }
    if (grupo.length > 1 || (grupo[0].tipo !== 'CRUZADA' && enLineaLibre(items, grupo[0].id))) grupos.push(grupo)
  }
  return grupos
}

/** La oferta de precio y la cruzada solo toman renglones libres. */
const usable = (o: OfertaTicket, l: Linea): boolean =>
  l.oferta_id === null || (l.oferta_id === o.id && (o.tipo === 'CANTIDAD' || o.tipo === 'COMBO'))

interface Tomado {
  linea: number
  cantidad: number
  importe: number
}

/** Un intento de reparto: lo que queda libre de cada renglón y lo que descuenta cada oferta. */
class Tanteo {
  libre: number[]
  total = 0
  partes: Map<number, Ajuste[]> | null = new Map()

  constructor(
    readonly lineas: Linea[],
    public neto: number[],
    private readonly puesta: (ofertaId: number, lineaId: number) => boolean,
    private readonly conserva: (ofertaId: number, lineaId: number) => number,
  ) {
    this.libre = lineas.map((l) => l.cantidad_milesimas)
  }

  copia(): Tanteo {
    const t = new Tanteo(this.lineas, [...this.neto], this.puesta, this.conserva)
    t.libre = [...this.libre]
    t.total = this.total
    t.partes = null
    return t
  }

  disponibles(o: OfertaTicket, productoId: number): { total: number; minimo: number } {
    let total = 0
    let minimo = 0
    this.lineas.forEach((l, i) => {
      if (!sirve(o, productoId, l.producto_id!) || this.libre[i] <= 0 || !usable(o, l)) return
      if (total === 0 || l.precio_unitario_centavos < minimo) minimo = l.precio_unitario_centavos
      total += this.libre[i]
    })
    return { total, minimo }
  }

  /** Si el ticket tiene lo que pide la oferta, con todo libre. De una cruzada cuenta solo el primer complemento. */
  alcanza(o: OfertaTicket): boolean {
    const hay = (it: Item): boolean => {
      const pide = o.tipo === 'PRECIO' || it.rol === 'COMPLEMENTO' ? 1 : porJuego(o, it)
      return this.disponibles(o, it.producto_id).total >= pide
    }
    if (o.tipo === 'PRECIO') return o.items.some(hay)
    const primero = o.items.findIndex((it) => it.rol === 'COMPLEMENTO')
    return delJuego(o).every((it, i) => (it.rol === 'COMPLEMENTO' && i !== primero) || hay(it))
  }

  private tomar(o: OfertaTicket, productoId: number, cantidad: number, reparto: number[] | null): Tomado[] {
    const out: Tomado[] = []
    for (let i = 0; i < this.lineas.length && cantidad > 0; i++) {
      const l = this.lineas[i]
      if (!sirve(o, productoId, l.producto_id!) || this.libre[i] <= 0 || !usable(o, l)) continue
      let q = Math.min(this.libre[i], cantidad)
      if (reparto) q = Math.min(q, reparto[i])
      if (q <= 0) continue
      const importe = q === l.cantidad_milesimas ? l.importe_centavos : importeLinea(l.precio_unitario_centavos, q)
      this.libre[i] -= q
      cantidad -= q
      out.push({ linea: i, cantidad: q, importe })
    }
    return out
  }

  /** El renglón nunca queda en $0. */
  private descontar(ofertaId: number, linea: number, parte: number): void {
    parte = Math.min(parte, this.neto[linea] - 1)
    if (parte <= 0 || parte > this.conserva(ofertaId, this.lineas[linea].id)) return
    this.neto[linea] -= parte
    this.total += parte
    if (!this.partes) return
    const lista = this.partes.get(ofertaId) ?? []
    lista.push({ linea: this.lineas[linea].id, monto: -parte })
    this.partes.set(ofertaId, lista)
  }

  aplicar(o: OfertaTicket, tope: number, reparto: number[] | null): void {
    if (o.tipo === 'PRECIO') this.precio(o)
    else if (o.tipo === 'CRUZADA') this.cruzada(o, tope)
    else this.juegos(o, tope, reparto)
  }

  /** Por peso: un renglón por importe vale lo que dice, y una oferta terminada no toma pesadas nuevas. */
  private admitePrecio(o: OfertaTicket, l: Linea): boolean {
    return l.tipo === 'PRODUCTO' || (l.tipo === 'PESABLE' && !l.por_importe && (o.vigente || this.puesta(o.id, l.id)))
  }

  precio(o: OfertaTicket): void {
    for (const it of o.items) {
      this.lineas.forEach((l, i) => {
        if (l.producto_id !== it.producto_id || this.libre[i] <= 0 || !usable(o, l) || !this.admitePrecio(o, l)) return
        const q = this.libre[i]
        const normal = q === l.cantidad_milesimas ? l.importe_centavos : importeLinea(l.precio_unitario_centavos, q)
        const promo = importeLinea(o.precio_centavos, q)
        if (promo >= normal) return
        this.libre[i] = 0
        this.descontar(o.id, i, normal - promo)
      })
    }
  }

  /** Cuántos juegos entran en lo que queda libre y cuánto baja cada uno; cero si no alcanza o no conviene. */
  private juegosPosibles(o: OfertaTicket): { juegos: number; baja: number } {
    const nada = { juegos: 0, baja: 0 }
    let juegos = -1
    let normal = 0
    for (const it of delJuego(o)) {
      const cantidad = porJuego(o, it)
      const { total, minimo } = this.disponibles(o, it.producto_id)
      if (cantidad <= 0 || total < cantidad) return nada
      const j = cociente(total, cantidad)
      if (juegos < 0 || j < juegos) juegos = j
      normal += importeLinea(minimo, cantidad)
    }
    if (juegos <= 0 || normal <= o.precio_centavos) return nada
    return { juegos, baja: normal - o.precio_centavos }
  }

  private juegos(o: OfertaTicket, tope: number, reparto: number[] | null): void {
    const posibles = this.juegosPosibles(o)
    const juegos = Math.min(posibles.juegos, tope)
    if (juegos <= 0) return
    const total = por(juegos, posibles.baja)
    const usados: Tomado[] = []
    for (const it of delJuego(o)) usados.push(...this.tomar(o, it.producto_id, por(porJuego(o, it), juegos), reparto))
    usados.sort((a, b) => a.linea - b.linea)
    const partes = prorratear(
      total,
      usados.map((u) => u.importe),
    )
    usados.forEach((u, i) => this.descontar(o.id, u.linea, partes[i]))
  }

  /** Cuántas veces alcanzan los disparadores de la cruzada y cuál es el complemento que baja. */
  private vecesPosibles(o: OfertaTicket): { comp: Item; veces: number } | null {
    let comp: Item | undefined
    let veces = -1
    for (const it of o.items) {
      if (it.rol === 'COMPLEMENTO') {
        comp ??= it
        continue
      }
      if (it.cantidad_milesimas <= 0) continue
      const j = cociente(this.disponibles(o, it.producto_id).total, it.cantidad_milesimas)
      if (veces < 0 || j < veces) veces = j
    }
    return !comp || comp.cantidad_milesimas <= 0 || veces <= 0 ? null : { comp, veces }
  }

  private cruzada(o: OfertaTicket, tope: number): void {
    const posibles = this.vecesPosibles(o)
    if (!posibles) return
    const { comp } = posibles
    const veces = Math.min(posibles.veces, tope)
    if (veces <= 0) return
    const usados = this.tomar(o, comp.producto_id, por(veces, comp.cantidad_milesimas), null)
    if (usados.length === 0) return
    let cantidad = 0
    let importe = 0
    let anterior = 0
    for (const u of usados) {
      cantidad += u.cantidad
      importe += u.importe
      const acumulado = descuentoCruzada(o, importe, cantidad, comp.cantidad_milesimas)
      this.descontar(o.id, u.linea, acumulado - anterior)
      anterior = acumulado
    }
    // Los disparadores de los juegos usados ya no cuentan para otra oferta.
    const usadas = cociente(cantidad + comp.cantidad_milesimas - 1, comp.cantidad_milesimas)
    for (const it of o.items) {
      if (it.rol === 'COMPLEMENTO' || it.cantidad_milesimas <= 0) continue
      this.tomar(o, it.producto_id, por(it.cantidad_milesimas, usadas), null)
    }
  }

  /** Cuántos juegos de la oferta entran en lo que queda libre. */
  posibles(o: OfertaTicket): number {
    if (o.tipo !== 'CRUZADA') return this.juegosPosibles(o).juegos
    const p = this.vecesPosibles(o)
    if (!p) return 0
    const hay = this.disponibles(o, p.comp.producto_id).total
    return Math.min(p.veces, cociente(hay + p.comp.cantidad_milesimas - 1, p.comp.cantidad_milesimas))
  }

  clave(paso: number): string {
    return `${paso}|${this.libre.join(',')}`
  }

  /** En una oferta de grupo, los renglones agrupados según lo que importa para las ofertas que siguen. */
  private lineasDistintas(o: OfertaTicket, siguen: readonly OfertaTicket[]): number[][] {
    const clases = new Map<string, number[]>()
    this.lineas.forEach((l, i) => {
      if (this.libre[i] <= 0 || !nombra(o, l.producto_id!) || !usable(o, l)) return
      let producto = 0
      const ids: number[] = []
      for (const s of siguen) {
        if (!nombra(s, l.producto_id!)) continue
        ids.push(s.id)
        if (s.tipo !== 'PRECIO' && !mezcla(s)) producto = l.producto_id!
      }
      const clave = `${producto}|${l.precio_unitario_centavos}|${l.oferta_id ?? 0}|${ids.join(',')}`
      const lista = clases.get(clave)
      if (lista) lista.push(i)
      else clases.set(clave, [i])
    })
    return [...clases.values()]
  }

  /** Llama a f con cada forma de juntar n juegos; f devuelve false para cortar. */
  repartos(o: OfertaTicket, n: number, siguen: readonly OfertaTicket[], f: (reparto: number[] | null) => boolean): void {
    const clases = n > 0 && mezcla(o) ? this.lineasDistintas(o, siguen) : []
    if (clases.length < 2) {
      f(null)
      return
    }
    const reparto = this.lineas.map(() => 0)
    const paso = (clase: number, falta: number): boolean => {
      if (clase === clases.length) return falta > 0 ? true : f([...reparto])
      const hay = clases[clase].reduce((s, i) => s + this.libre[i], 0)
      for (let q = Math.min(hay, falta); q >= 0; q -= 1000) {
        let resta = q
        for (const i of clases[clase]) {
          reparto[i] = Math.min(resta, this.libre[i])
          resta -= reparto[i]
        }
        if (!paso(clase + 1, falta - q)) return false
        if (clase === clases.length - 1) break // la última pone todo lo que falta
      }
      return true
    }
    paso(0, por(porJuego(o, o.items[0]), n))
  }
}

/** Llama a f con cada orden de 0..n-1, empezando por el dado. */
function permutaciones(n: number, f: (orden: number[]) => void): void {
  const orden: number[] = []
  const usado: boolean[] = []
  const paso = (): void => {
    if (orden.length === n) return f(orden)
    for (let i = 0; i < n; i++) {
      if (usado[i]) continue
      usado[i] = true
      orden.push(i)
      paso()
      orden.pop()
      usado[i] = false
    }
  }
  paso()
}

interface Eleccion {
  juegos: number
  reparto: number[] | null
  baja: number
}

/** Recorre las ofertas en un orden y prueba cada cantidad de juegos; cada situación se calcula una vez. */
class Busqueda {
  conJuegos: OfertaTicket[] = []
  hechas = new Map<string, Eleccion>()
  quedan = MAX_PRUEBAS

  constructor(readonly precios: OfertaTicket[]) {}

  private aplicarPrecios(t: Tanteo): void {
    for (const o of this.precios) t.precio(o)
  }

  /** Lo más que se puede bajar desde t con las ofertas que faltan. */
  decidir(t: Tanteo, paso: number): number {
    if (paso === this.conJuegos.length) {
      const fin = t.copia()
      this.aplicarPrecios(fin)
      return fin.total - t.total
    }
    const clave = t.clave(paso)
    const hecha = this.hechas.get(clave)
    if (hecha) return hecha.baja
    const o = this.conJuegos[paso]
    let mejor: Eleccion = { juegos: 0, reparto: null, baja: -1 }
    const siguen = [...this.conJuegos.slice(paso + 1), ...this.precios]
    for (let n = t.posibles(o); n >= 0; n--) {
      if (this.quedan <= 0 && mejor.baja >= 0) break
      t.repartos(o, n, siguen, (reparto) => {
        this.quedan--
        const con = t.copia()
        con.aplicar(o, n, reparto)
        const sigue = this.decidir(con, paso + 1)
        const baja = con.total - t.total + sigue
        if (baja > mejor.baja) mejor = { juegos: n, reparto, baja }
        return this.quedan > 0
      })
    }
    this.hechas.set(clave, mejor)
    return mejor.baja
  }

  /** Rehace, ya con el reparto por renglón, lo que eligió decidir. */
  armar(t: Tanteo): void {
    this.conJuegos.forEach((o, paso) => {
      const e = this.hechas.get(t.clave(paso))
      t.aplicar(o, e?.juegos ?? 0, e?.reparto ?? null)
    })
    this.aplicarPrecios(t)
  }
}

/** Si un mismo producto está en renglones que no son iguales: recién ahí importa qué oferta toma primero. */
const preciosMezclados = (lineas: readonly Linea[]): boolean =>
  lineas.some((a, i) =>
    lineas
      .slice(0, i)
      .some((b) => a.producto_id === b.producto_id && (a.precio_unitario_centavos !== b.precio_unitario_centavos || a.oferta_id !== b.oferta_id)),
  )

/** El reparto que más baja contando también los que no toman todos los juegos; el actual si ninguno le gana. */
function mejorConMenosJuegos(ofertas: readonly OfertaTicket[], nuevo: () => Tanteo, actual: Tanteo): Tanteo {
  const base = ofertas.filter((o) => o.tipo !== 'PRECIO')
  if (base.length === 0 || ofertas.length < 2) return actual
  const b = new Busqueda(ofertas.filter((o) => o.tipo === 'PRECIO').sort((x, y) => x.precio_centavos - y.precio_centavos))
  let mejor = actual
  const probar = (orden: number[]): void => {
    if (b.quedan <= 0) throw MUCHAS_PRUEBAS
    b.hechas = new Map()
    b.conJuegos = orden.map((i) => base[i])
    const inicio = nuevo()
    inicio.partes = null
    b.decidir(inicio, 0)
    const t = nuevo()
    b.armar(t)
    if (t.total > mejor.total) mejor = t
  }
  try {
    if (preciosMezclados(nuevo().lineas)) permutaciones(base.length, probar)
    else probar(base.map((_, i) => i))
  } catch (e) {
    if (e !== MUCHAS_PRUEBAS) throw e
  }
  return mejor
}

/** Prueba las ofertas del grupo en todos los órdenes y con menos juegos, y se queda con la que más descuenta. */
function repartirDisputa(items: readonly Linea[], grupo: readonly OfertaTicket[]): Map<number, Ajuste[]> {
  const delGrupo = new Set(grupo.map((o) => o.id))
  const lineas = items.filter((l) => deProducto(l) && l.unidades_por_pack <= 1 && (l.oferta_id === null || delGrupo.has(l.oferta_id)))
  const netos = lineas.map((l) =>
    items
      .filter((a) => a.tipo === 'AJUSTE' && a.cantidad_milesimas > 0 && a.ajustado === l.id && (a.oferta_id === null || !delGrupo.has(a.oferta_id)))
      .reduce((s, a) => s + a.importe_centavos, l.importe_centavos),
  )
  // Lo más que cada oferta puede descontar en un renglón: sin límite, salvo las cruzadas terminadas.
  const terminadas = new Set(grupo.filter((o) => o.tipo === 'CRUZADA' && !o.vigente).map((o) => o.id))
  const conserva = (ofertaId: number, lineaId: number): number =>
    terminadas.has(ofertaId)
      ? items.filter((a) => activoDe(a, ofertaId) && a.ajustado === lineaId).reduce((s, a) => Math.max(s, -a.importe_centavos), 0)
      : Infinity
  const puesta = (ofertaId: number, lineaId: number): boolean => ajustaLinea(items, ofertaId, lineaId)
  const nuevo = (): Tanteo => new Tanteo(lineas, [...netos], puesta, conserva)

  // Una cruzada vencida solo compite si ya estaba puesta, y no agrega nada.
  const entero = nuevo()
  const candidatas = grupo
    .filter((o) => entero.alcanza(o) && !(o.tipo === 'CRUZADA' && !o.vigente && !items.some((a) => activoDe(a, o.id))))
    .sort(porRecientes)
  const comparadas = Math.min(candidatas.length, MAX_EN_DISPUTA)
  const sobran = candidatas.map((_, i) => i).slice(comparadas)
  let mejor: Tanteo | null = null
  const probar = (orden: number[]): void => {
    const t = nuevo()
    for (const i of orden) t.aplicar(candidatas[i], Infinity, null)
    if (mejor === null || t.total > mejor.total) mejor = t
  }
  permutaciones(comparadas, (orden) => probar([...orden, ...sobran]))
  for (const primera of sobran) probar([primera, ...candidatas.map((_, i) => i).filter((i) => i !== primera)])
  const elegido = mejorConMenosJuegos(candidatas, nuevo, mejor!)

  return new Map(
    grupo.map((o) => {
      const partes = elegido.partes?.get(o.id) ?? []
      return [o.id, o.tipo === 'CRUZADA' && !o.vigente ? soloConservados(items, o.id, partes) : partes]
    }),
  )
}

/** El reparto de todas las ofertas que se pisan, por id de oferta. */
export function repartirDisputas(items: readonly Linea[], ofertas: readonly OfertaTicket[]): Map<number, Ajuste[]> {
  return new Map(gruposEnDisputa(items, ofertas).flatMap((grupo) => [...repartirDisputa(items, grupo)]))
}
