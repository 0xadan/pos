// RF-72, RF-41, CP-17, HU-12: lógica pura de la revisión de la boleta (T-PC5-09, tanda 2). El backend calcula; acá
// solo se decide qué líneas se pueden tildar, qué motivos siguen vigentes después de editar y qué se manda al confirmar.
//
// Contrato que asumen estas pruebas (frontend/src/lib/boleta.ts):
//   estadoInicial(lectura, hoy, clave): EstadoBoleta          // las dudosas y las bloqueadas arrancan sin tildar
//   bloqueada(e, i) / puedeTildar(e, i) / tildar(e, i, valor?) / estadoRevision(linea)
//   motivosVigentes(e, i): string[]                             // los 11 códigos, según la tabla del plan (AdD 4)
//   abrirEdicion(e, i): CamposLinea                             // AdD 5
//   elegirProducto(e, i, producto): number | null               // AdD 6; devuelve el nº de pedido de revisión
//   listoLinea(e, i, campos): { ok: true; pedido: number | null } | { ok: false; error: string }   // armarLinea + editarLinea
//   editarLinea(e, i, linea: LineaBorrador): number | null
//   iniciarRevision(e, i) / aplicarRevision(e, i, pedido, revision | null)  // respuestas viejas se descartan (AdD 3)
//   totalTildadas(e) / contarTildadas(e) / pedidoConfirmarBoleta(e, aceptaciones?) / esLaMismaConfirmacion(pedido, compra)
//   cambiarProveedor / cambiarNumero / cambiarFecha / aceptarNumeroRepetido / aceptarBoletaRepetida (AdD 7)
import { describe, expect, it } from 'vitest'
import type { Lectura, LineaLeida } from './boletaApi'
import { crearClienteBoleta } from './boletaApi'
import { crearApi } from './api'
import fixture from './fixtures/boletaLectura.json'
import {
  aceptarBoletaRepetida,
  aceptarNumeroRepetido,
  aplicarRevision,
  abrirEdicion,
  bloqueada,
  cambiarFecha,
  cambiarNumero,
  cambiarProveedor,
  contarTildadas,
  editarLinea,
  elegirProducto,
  esLaMismaConfirmacion,
  estadoFila,
  estadoInicial,
  estadoRevision,
  iniciarRevision,
  listoLinea,
  motivosVigentes,
  pedidoConfirmarBoleta,
  puedeTildar,
  tildar,
  totalTildadas,
  type EstadoBoleta,
} from './boleta'
import type { Compra, RevisionCosto } from './comprasApi'
import { armarLinea } from './compra'
import { MAX_IMPORTE_CENTAVOS } from './dinero'

async function lecturaFija(): Promise<Lectura> {
  const api = crearApi({ fetch: (async () => new Response(JSON.stringify(fixture.lectura), { status: 200, headers: { 'Content-Type': 'application/json' } })) as unknown as typeof fetch })
  return crearClienteBoleta(api).leer(7, new Blob([new Uint8Array([1])], { type: 'image/png' }))
}

const rev = (o: Partial<RevisionCosto> = {}): RevisionCosto => ({
  productoId: 1,
  costoAnteriorCentavos: 100000,
  costoNuevoCentavos: 100000,
  subaPb: null,
  variacionPb: 0,
  variacionGrande: false,
  factorSospechoso: false,
  alertaCosto: false,
  margenActualPb: null,
  margenObjetivoPb: 3000,
  margenBajo: false,
  precioVigenteCentavos: null,
  precioSugeridoCentavos: null,
  ...o,
})

const linea = (o: Partial<LineaLeida> = {}): LineaLeida => ({
  indice: 0,
  descripcion: 'X',
  codigo: null,
  precioTexto: '1.000',
  cantidadTexto: '1',
  packTexto: null,
  unidadPack: null,
  precioCostoCentavos: 100000,
  cantidadMilesimas: 1000,
  confianza: 95,
  dudosa: false,
  tildable: true,
  motivos: [],
  producto: { id: 1, nombre: 'Prod 1', tipo: 'NORMAL', categoriaId: 1 },
  candidatos: [],
  propuesta: { modo: 'UNIDAD', cantidadMilesimas: 1000, costoUnitarioCentavos: 100000, packs: 0, unidadesPorPack: 1, costoPackCentavos: 0 },
  revision: rev(),
  ...o,
})

function estadoCon(...ls: LineaLeida[]): EstadoBoleta {
  const lectura: Lectura = { boletaToken: 'tok', proveedorId: 7, lineas: ls.map((l, i) => ({ ...l, indice: i })), descartadas: 0, yaCargada: null, lecturasRestantesHoy: 20 }
  return estadoInicial(lectura, '2026-12-17', 'clave-1')
}

const campos = (c: Partial<ReturnType<typeof abrirEdicion>> = {}) => ({ modo: 'UNIDAD' as const, cantidad: '1', costo: '1000', unidadesPorPack: '', ...c })
const prod = (id: number, tipo: 'NORMAL' | 'PESABLE' | 'PRECIO_LIBRE' = 'NORMAL') => ({ id, nombre: `Prod ${id}`, tipo, activo: true })

describe('estado inicial (CP-17, RF-41)', () => {
  it('solo las buenas arrancan tildadas: las dudosas y las bloqueadas no', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'clave-xyz')
    expect(e.lineas.map((l) => l.tildada)).toEqual([true, true, false, false, false, false, false])
    expect(e.claveSolicitud).toBe('clave-xyz')
    expect(e.boletaToken).toBe('tok-boleta-0123')
    expect(e.proveedorId).toBe(7)
    expect(e.fecha).toBe('2026-12-17')
    expect(e.aceptarNumeroRepetido).toBe(false)
    expect(e.aceptarBoletaRepetida).toBe(false)
  })

  it('nunca pretilda una dudosa aunque sea tildable y tenga producto y propuesta', () => {
    const e = estadoCon(linea({ dudosa: true, motivos: ['confianza_baja'] }))
    expect(e.lineas[0].tildada).toBe(false)
    expect(puedeTildar(e, 0)).toBe(true) // se puede tildar a mano (HU-12)
  })

  it('la línea de «Jamón cocido» con confianza 60 queda dudosa y sin tildar', () => {
    const e = estadoCon(linea({ descripcion: 'Jamón cocido', confianza: 60, dudosa: true, motivos: ['confianza_baja'] }), linea())
    expect(e.lineas.map((l) => l.tildada)).toEqual([false, true])
  })

  it('totalTildadas es la suma de importeLinea de las tildadas ($39.600 + $19.200)', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    expect(totalTildadas(e)).toBe(5_880_000) // $39.600 + $19.200 = $58.800 en centavos
    expect(contarTildadas(e)).toBe(2)
  })
})

describe('bloqueadas (tildable:false)', () => {
  it('tildar rechaza una bloqueada', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    expect(bloqueada(e, 5)).toBe(true)
    expect(bloqueada(e, 6)).toBe(true)
    tildar(e, 5, true)
    tildar(e, 6, true)
    expect(e.lineas[5].tildada).toBe(false)
    expect(e.lineas[6].tildada).toBe(false)
    expect(puedeTildar(e, 5)).toBe(false)
  })

  it('un pesable por pack sigue bloqueado y pasa a «Por unidad» al desbloquearse', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    expect(motivosVigentes(e, 5)).toContain('pack_invalido')
    expect(abrirEdicion(e, 5)).toEqual({ modo: 'UNIDAD', cantidad: '', costo: '', unidadesPorPack: '' })
    const r = listoLinea(e, 5, campos({ cantidad: '5', costo: '6200' }))
    expect(r.ok).toBe(true)
    expect(motivosVigentes(e, 5)).not.toContain('pack_invalido')
    expect(bloqueada(e, 5)).toBe(false)
    expect(e.lineas[5].propuesta?.modo).toBe('UNIDAD')
  })

  it('el repetido se desbloquea al cambiarle el producto', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    expect(motivosVigentes(e, 6)).toContain('repetido')
    const p = elegirProducto(e, 6, prod(99))
    expect(p).not.toBeNull()
    expect(bloqueada(e, 6)).toBe(false)
    expect(motivosVigentes(e, 6)).not.toContain('repetido')
    // hasta que no vuelve la revisión no se puede tildar
    expect(puedeTildar(e, 6)).toBe(false)
    aplicarRevision(e, 6, p as number, rev({ productoId: 99 }))
    expect(puedeTildar(e, 6)).toBe(true)
  })

  it('la primera yerba no se marca repetida por el solo hecho de compartir producto con la segunda', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    expect(motivosVigentes(e, 0)).not.toContain('repetido')
    expect(bloqueada(e, 0)).toBe(false)
  })

  it('al elegirle a una línea el producto de otra, queda bloqueada como repetida', () => {
    const e = estadoCon(linea(), linea({ producto: { id: 2, nombre: 'Prod 2', tipo: 'NORMAL', categoriaId: 1 }, revision: rev({ productoId: 2 }) }))
    elegirProducto(e, 1, prod(1))
    expect(motivosVigentes(e, 1)).toContain('repetido')
    expect(bloqueada(e, 1)).toBe(true)
  })
})

describe('motivosVigentes (AdD 4)', () => {
  it.each(['sin_cruce', 'ambiguo', 'codigo_sin_nombre'])('%s sigue hasta que se elige un producto', (m) => {
    const e = estadoCon(linea({ producto: null, revision: null, dudosa: true, motivos: [m] }))
    expect(motivosVigentes(e, 0)).toEqual([m])
    elegirProducto(e, 0, prod(5))
    expect(motivosVigentes(e, 0)).toEqual([])
  })

  it('sin_costo sigue mientras la propuesta no tenga costo y se va con un «Listo» válido', () => {
    const e = estadoCon(linea({ dudosa: true, motivos: ['sin_costo'], propuesta: null, revision: null }))
    expect(motivosVigentes(e, 0)).toContain('sin_costo')
    expect(listoLinea(e, 0, campos({ costo: '950' })).ok).toBe(true)
    expect(motivosVigentes(e, 0)).not.toContain('sin_costo')
  })

  it('sin_costo no se va si elegir otro producto deja la propuesta en null', () => {
    const e = estadoCon(linea({ dudosa: true, motivos: ['sin_costo'], propuesta: null, revision: null }))
    elegirProducto(e, 0, prod(8))
    expect(motivosVigentes(e, 0)).toContain('sin_costo')
  })

  it('sin_cantidad (propuesta con cantidad supuesta) sigue hasta una edición real', () => {
    const e = estadoCon(linea({ dudosa: true, motivos: ['sin_cantidad'] }))
    expect(motivosVigentes(e, 0)).toContain('sin_cantidad')
    expect(listoLinea(e, 0, campos({ cantidad: '1', costo: '1000' })).ok).toBe(true) // sin cambios
    expect(motivosVigentes(e, 0)).toContain('sin_cantidad')
    expect(listoLinea(e, 0, campos({ cantidad: '4', costo: '1000' })).ok).toBe(true)
    expect(motivosVigentes(e, 0)).not.toContain('sin_cantidad')
  })

  it('un «Listo» sin cambios conserva confianza_baja, factor_sospechoso y variacion_grande', () => {
    const e = estadoCon(
      linea({ dudosa: true, motivos: ['confianza_baja', 'factor_sospechoso', 'variacion_grande'], revision: rev({ factorSospechoso: true, variacionGrande: true, variacionPb: 1500 }) }),
    )
    const antes = motivosVigentes(e, 0)
    expect(antes).toEqual(expect.arrayContaining(['confianza_baja', 'factor_sospechoso', 'variacion_grande']))
    const r = listoLinea(e, 0, campos({ cantidad: '1', costo: '1000' })) // mismo costo y cantidad que la propuesta
    expect(r.ok).toBe(true)
    expect(motivosVigentes(e, 0)).toEqual(antes)
  })

  it('un «Listo» con otro costo borra confianza_baja, pero factor_sospechoso y variacion_grande esperan la revisión nueva', () => {
    const e = estadoCon(
      linea({ dudosa: true, motivos: ['confianza_baja', 'factor_sospechoso', 'variacion_grande'], revision: rev({ factorSospechoso: true, variacionGrande: true, variacionPb: 90000 }) }),
    )
    const r = listoLinea(e, 0, campos({ cantidad: '1', costo: '1100' }))
    expect(r.ok && r.pedido).toBeTruthy()
    expect(motivosVigentes(e, 0)).not.toContain('confianza_baja')
    expect(motivosVigentes(e, 0)).toEqual(expect.arrayContaining(['factor_sospechoso', 'variacion_grande']))
    aplicarRevision(e, 0, (r as { pedido: number }).pedido, rev({ costoNuevoCentavos: 110000, variacionPb: 1000, factorSospechoso: false, variacionGrande: false }))
    expect(motivosVigentes(e, 0)).toEqual([])
  })

  it('una revisión nueva con factor_sospechoso en true lo trae aunque no estuviera', () => {
    const e = estadoCon(linea())
    const p = iniciarRevision(e, 0) as number
    aplicarRevision(e, 0, p, rev({ factorSospechoso: true }))
    expect(motivosVigentes(e, 0)).toContain('factor_sospechoso')
  })

  it('unidad_distinta sigue después de un «Listo» que armarLinea rechaza y se va con uno válido', () => {
    const e = estadoCon(linea({ dudosa: true, motivos: ['unidad_distinta'] }))
    const mal = listoLinea(e, 0, campos({ costo: 'abc' }))
    expect(mal).toEqual({ ok: false, error: 'Revisá el costo.' })
    expect(motivosVigentes(e, 0)).toContain('unidad_distinta')
    expect(listoLinea(e, 0, campos()).ok).toBe(true)
    expect(motivosVigentes(e, 0)).not.toContain('unidad_distinta')
  })

  it('unidad_distinta se va con elegirProducto de otro producto, no del mismo', () => {
    const e = estadoCon(linea({ dudosa: true, motivos: ['unidad_distinta'] }))
    elegirProducto(e, 0, prod(1))
    expect(motivosVigentes(e, 0)).toContain('unidad_distinta')
    elegirProducto(e, 0, prod(2))
    expect(motivosVigentes(e, 0)).not.toContain('unidad_distinta')
  })

  it('confianza_baja se va con elegirProducto de otro producto', () => {
    const e = estadoCon(linea({ dudosa: true, motivos: ['confianza_baja'] }))
    elegirProducto(e, 0, prod(1))
    expect(motivosVigentes(e, 0)).toContain('confianza_baja')
    elegirProducto(e, 0, prod(3))
    expect(motivosVigentes(e, 0)).not.toContain('confianza_baja')
  })

  it('cubre los 11 códigos: cada uno aparece en alguna situación', () => {
    const vistos = new Set<string>()
    const casos: LineaLeida[] = [
      linea({ producto: null, revision: null, motivos: ['sin_cruce', 'ambiguo', 'codigo_sin_nombre'] }),
      linea({ propuesta: null, revision: null, motivos: ['sin_costo', 'sin_cantidad'] }),
      linea({ motivos: ['confianza_baja', 'unidad_distinta'], revision: rev({ variacionGrande: true, factorSospechoso: true }) }),
      linea({ producto: { id: 2, nombre: 'Q', tipo: 'PESABLE', categoriaId: 1 }, propuesta: { modo: 'PACK', cantidadMilesimas: 8000, costoUnitarioCentavos: 100, packs: 2, unidadesPorPack: 4, costoPackCentavos: 400 }, tildable: false, motivos: ['pack_invalido'], revision: null }),
      linea({ tildable: false, motivos: ['repetido'] }),
    ]
    const e = estadoCon(...casos)
    for (let i = 0; i < casos.length; i++) for (const m of motivosVigentes(e, i)) vistos.add(m)
    expect([...vistos].sort()).toEqual(
      ['ambiguo', 'codigo_sin_nombre', 'confianza_baja', 'factor_sospechoso', 'pack_invalido', 'repetido', 'sin_cantidad', 'sin_costo', 'sin_cruce', 'unidad_distinta', 'variacion_grande'].sort(),
    )
  })
})

describe('abrirEdicion (AdD 5)', () => {
  it('con propuesta null abre en «Por unidad» con cantidad y costo vacíos', () => {
    const e = estadoCon(linea({ propuesta: null, revision: null, motivos: ['sin_costo'] }))
    expect(abrirEdicion(e, 0)).toEqual({ modo: 'UNIDAD', cantidad: '', costo: '', unidadesPorPack: '' })
  })

  it('con propuesta PACK abre con packs, unidades por pack y costo del pack', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    expect(abrirEdicion(e, 1)).toEqual({ modo: 'PACK', cantidad: '2', costo: '9600', unidadesPorPack: '8' })
  })

  it('con propuesta UNIDAD abre con cantidad y costo (centavosAEntrada)', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    expect(abrirEdicion(e, 0)).toEqual({ modo: 'UNIDAD', cantidad: '12', costo: '3300', unidadesPorPack: '' })
  })
})

describe('elegirProducto (AdD 6)', () => {
  it('un pesable sobre una propuesta PACK deja la propuesta en null, no se puede tildar y el motivo es el de armarLinea', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    elegirProducto(e, 1, prod(40, 'PESABLE')) // la Coca llega por pack
    expect(e.lineas[1].propuesta).toBeNull()
    expect(e.lineas[1].errorPropuesta).toBe('Por pack solo se cargan productos por unidad.')
    expect(e.lineas[1].tildada).toBe(false)
    expect(puedeTildar(e, 1)).toBe(false)
  })

  it('con un NORMAL conserva la propuesta, destilda y pide la revisión', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    expect(e.lineas[1].tildada).toBe(true)
    const p = elegirProducto(e, 1, prod(41))
    expect(e.lineas[1].propuesta?.modo).toBe('PACK')
    expect(e.lineas[1].propuesta?.costoPackCentavos).toBe(960000)
    expect(e.lineas[1].tildada).toBe(false)
    expect(p).not.toBeNull()
    expect(estadoRevision(e.lineas[1])).toBe('pendiente')
  })

  it('un producto de precio libre se rechaza con el texto de armarLinea', () => {
    const e = estadoCon(linea())
    elegirProducto(e, 0, prod(50, 'PRECIO_LIBRE'))
    expect(e.lineas[0].propuesta).toBeNull()
    expect(e.lineas[0].errorPropuesta).toBe('Los productos de precio libre no se cargan en compras.')
  })

  it('sin propuesta no hay nada que validar: queda sin propuesta y sin error', () => {
    const e = estadoCon(linea({ propuesta: null, revision: null, motivos: ['sin_costo'] }))
    const p = elegirProducto(e, 0, prod(8))
    expect(e.lineas[0].propuesta).toBeNull()
    expect(e.lineas[0].errorPropuesta).toBeNull()
    expect(p).toBeNull() // sin costo no hay qué comparar
    expect(puedeTildar(e, 0)).toBe(false)
  })

  it('«Listo» después de elegir limpia el error de la propuesta', () => {
    const e = estadoCon(linea())
    elegirProducto(e, 0, prod(50, 'PRECIO_LIBRE'))
    elegirProducto(e, 0, prod(51))
    // la propuesta anterior se perdió: hay que completarla
    expect(listoLinea(e, 0, campos()).ok).toBe(true)
    expect(e.lineas[0].errorPropuesta).toBeNull()
    expect(e.lineas[0].propuesta?.costoUnitarioCentavos).toBe(100000)
  })
})

describe('revisión de costos al editar (AdD 3)', () => {
  it('con la revisión pendiente o fallida la línea no se puede tildar y se destilda', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    expect(puedeTildar(e, 0)).toBe(true)
    const p = iniciarRevision(e, 0) as number
    expect(estadoRevision(e.lineas[0])).toBe('pendiente')
    expect(e.lineas[0].tildada).toBe(false)
    expect(puedeTildar(e, 0)).toBe(false)
    tildar(e, 0, true)
    expect(e.lineas[0].tildada).toBe(false)
    aplicarRevision(e, 0, p, null)
    expect(estadoRevision(e.lineas[0])).toBe('fallo')
    expect(puedeTildar(e, 0)).toBe(false)
    const p2 = iniciarRevision(e, 0) as number
    aplicarRevision(e, 0, p2, rev({ productoId: 11 }))
    expect(estadoRevision(e.lineas[0])).toBe('al_dia')
    expect(puedeTildar(e, 0)).toBe(true)
  })

  it('una línea con la revisión fallida se ve dudosa (ámbar) y con la comparación pendiente sigue como estaba', () => {
    const e = estadoCon(linea())
    expect(estadoFila(e, 0)).toBe('buena')
    const p = iniciarRevision(e, 0) as number
    expect(estadoFila(e, 0)).toBe('buena')
    aplicarRevision(e, 0, p, null)
    expect(estadoFila(e, 0)).toBe('dudosa')
  })

  it('una respuesta vieja que llega después de una nueva se ignora', () => {
    const e = estadoCon(linea())
    const p1 = iniciarRevision(e, 0) as number
    const p2 = iniciarRevision(e, 0) as number
    expect(p2).toBeGreaterThan(p1)
    expect(aplicarRevision(e, 0, p2, rev({ variacionPb: 500, costoNuevoCentavos: 105000 }))).toBe(true)
    expect(aplicarRevision(e, 0, p1, rev({ variacionPb: 9999, factorSospechoso: true }))).toBe(false)
    expect(e.lineas[0].revision?.variacionPb).toBe(500)
    expect(motivosVigentes(e, 0)).not.toContain('factor_sospechoso')
  })

  it('una respuesta vieja de fallo no pisa la revisión nueva ni la vuelve a fallida', () => {
    const e = estadoCon(linea())
    const p1 = iniciarRevision(e, 0) as number
    const p2 = iniciarRevision(e, 0) as number
    aplicarRevision(e, 0, p2, rev())
    aplicarRevision(e, 0, p1, null)
    expect(estadoRevision(e.lineas[0])).toBe('al_dia')
  })

  it('la variación y el factor salen siempre de la revisión vigente, no de la lectura', () => {
    const e = estadoCon(linea({ motivos: ['variacion_grande'], dudosa: true, revision: rev({ variacionGrande: true, variacionPb: 1500, costoAnteriorCentavos: 100000, costoNuevoCentavos: 115000 }) }))
    expect(e.lineas[0].revision?.variacionPb).toBe(1500)
    const p = editarLinea(e, 0, armarOk(prod(1), campos({ cantidad: '1', costo: '1000' }))) as number
    aplicarRevision(e, 0, p, rev({ variacionGrande: false, variacionPb: 0 }))
    expect(motivosVigentes(e, 0)).not.toContain('variacion_grande')
    expect(e.lineas[0].revision?.variacionPb).toBe(0)
  })

  it('editarLinea destilda, deja la revisión pendiente y guarda la propuesta nueva', () => {
    const e = estadoCon(linea())
    tildar(e, 0, true)
    expect(e.lineas[0].tildada).toBe(true)
    const p = editarLinea(e, 0, armarOk(prod(1), campos({ cantidad: '3', costo: '1200' })))
    expect(p).not.toBeNull()
    expect(e.lineas[0].tildada).toBe(false)
    expect(estadoRevision(e.lineas[0])).toBe('pendiente')
    expect(e.lineas[0].propuesta).toEqual({ modo: 'UNIDAD', cantidadMilesimas: 3000, costoUnitarioCentavos: 120000, packs: 0, unidadesPorPack: 1, costoPackCentavos: 0 })
  })
})

function armarOk(p: { id: number; nombre: string; tipo: 'NORMAL' | 'PESABLE' | 'PRECIO_LIBRE'; activo: boolean }, c: ReturnType<typeof campos>) {
  const r = armarLinea(p, c)
  if (!r.ok) throw new Error(r.error)
  return r.linea
}

describe('pedidoConfirmarBoleta (CP-17, RF-72)', () => {
  it('manda solo las tildadas con producto y propuesta; nunca una sin tildar ni una tildable:false sin corregir, aunque se fuerce tildada: true', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    for (const l of e.lineas) l.tildada = true // se fuerza en el estado
    const r = pedidoConfirmarBoleta(e)
    expect(r.ok).toBe(true)
    if (!r.ok) return
    const ids = (r.pedido.lineas as { producto_id: number }[]).map((l) => l.producto_id)
    // 0 (yerba), 1 (coca) y 2 (aceite, dudosa tildada a mano). La 3 no tiene propuesta, la 4 no tiene producto,
    // la 5 y la 6 son tildable:false sin corregir.
    expect(ids).toEqual([11, 12, 13])
  })

  it('una línea sin tildar no se manda', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    tildar(e, 1, false)
    const r = pedidoConfirmarBoleta(e)
    expect(r.ok && (r.pedido.lineas as unknown[]).length).toBe(1)
  })

  it('una línea con la revisión pendiente no se manda aunque diga tildada', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    iniciarRevision(e, 1)
    e.lineas[1].tildada = true
    const r = pedidoConfirmarBoleta(e)
    expect(r.ok && (r.pedido.lineas as { producto_id: number }[]).map((l) => l.producto_id)).toEqual([11])
  })

  it('el modo PACK manda packs, unidades_por_pack y costo_pack_centavos; UNIDAD, cantidad y costo unitario', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    const r = pedidoConfirmarBoleta(e)
    expect(r.ok).toBe(true)
    if (!r.ok) return
    expect(r.pedido.lineas).toEqual([
      { producto_id: 11, modo: 'UNIDAD', cantidad_milesimas: 12000, costo_unitario_centavos: 330000 },
      { producto_id: 12, modo: 'PACK', packs: 2, unidades_por_pack: 8, costo_pack_centavos: 960000 },
    ])
  })

  it('el pedido lleva la clave del estado, el token, el proveedor y la fecha, y pedido_id null sin pedido', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'clave-estable')
    cambiarNumero(e, '  A-0003-00012398 ')
    const r = pedidoConfirmarBoleta(e)
    expect(r.ok).toBe(true)
    if (!r.ok) return
    expect(r.pedido).toMatchObject({
      clave_solicitud: 'clave-estable',
      boleta_token: 'tok-boleta-0123',
      proveedor_id: 7,
      fecha: '2026-12-17',
      numero_comprobante: 'A-0003-00012398',
      pedido_id: null,
      aceptar_numero_repetido: false,
      aceptar_boleta_repetida: false,
    })
    // el mismo estado da siempre la misma clave
    const r2 = pedidoConfirmarBoleta(e)
    expect(r2.ok && r2.pedido.clave_solicitud).toBe('clave-estable')
  })

  it('el número vacío va como null', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    const r = pedidoConfirmarBoleta(e)
    expect(r.ok && r.pedido.numero_comprobante).toBeNull()
  })

  it('las aceptaciones salen de las opciones o, si no se pasan, del estado', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    const a = pedidoConfirmarBoleta(e, { aceptarNumeroRepetido: true, aceptarBoletaRepetida: true })
    expect(a.ok && a.pedido).toMatchObject({ aceptar_numero_repetido: true, aceptar_boleta_repetida: true })
    aceptarBoletaRepetida(e)
    const b = pedidoConfirmarBoleta(e)
    expect(b.ok && b.pedido).toMatchObject({ aceptar_numero_repetido: false, aceptar_boleta_repetida: true })
  })

  it('valida proveedor, fecha y tildadas con los textos de la compra a mano', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    cambiarProveedor(e, null)
    expect(pedidoConfirmarBoleta(e)).toEqual({ ok: false, error: 'Elegí el proveedor.' })
    cambiarProveedor(e, 7)
    cambiarFecha(e, '')
    expect(pedidoConfirmarBoleta(e)).toEqual({ ok: false, error: 'Poné la fecha.' })
    cambiarFecha(e, '2026-12-17')
    tildar(e, 0, false)
    tildar(e, 1, false)
    expect(pedidoConfirmarBoleta(e)).toEqual({ ok: false, error: 'Tildá al menos un producto.' })
  })
})

describe('aceptaciones (AdD 7)', () => {
  it('aceptarNumeroRepetido vuelve a false al cambiar proveedor, número o fecha; sin cambios se conserva', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    aceptarNumeroRepetido(e)
    expect(e.aceptarNumeroRepetido).toBe(true)
    cambiarNumero(e, e.numero) // mismo valor: no es un cambio
    cambiarFecha(e, e.fecha)
    cambiarProveedor(e, e.proveedorId)
    expect(e.aceptarNumeroRepetido).toBe(true)
    for (const cambio of [() => cambiarProveedor(e, 8), () => cambiarNumero(e, 'B-1'), () => cambiarFecha(e, '2026-12-16')]) {
      aceptarNumeroRepetido(e)
      cambio()
      expect(e.aceptarNumeroRepetido).toBe(false)
    }
  })

  it('aceptarBoletaRepetida se conserva al cambiar los datos y vuelve a false con otra lectura', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    aceptarBoletaRepetida(e)
    cambiarNumero(e, 'X')
    cambiarProveedor(e, 9)
    expect(e.aceptarBoletaRepetida).toBe(true)
    const otra = estadoInicial(await lecturaFija(), '2026-12-17', 'otra')
    expect(otra.aceptarBoletaRepetida).toBe(false)
  })
})

describe('esLaMismaConfirmacion (idempotencia, RF-72)', () => {
  const compra = (o: Partial<Compra> = {}): Compra => ({
    id: 5,
    proveedorId: 7,
    fecha: '2026-12-17',
    numeroComprobante: null,
    pedidoId: null,
    totalCentavos: 58800,
    items: [
      { productoId: 11, descripcion: 'Yerba', cantidadMilesimas: 12000, unidadesPorPack: 1, costoUnitarioCentavos: 330000 },
      { productoId: 12, descripcion: 'Coca', cantidadMilesimas: 16000, unidadesPorPack: 8, costoUnitarioCentavos: 120000 },
    ],
    ...o,
  })

  it('compara proveedor, fecha, número y líneas con lo enviado (PACK por unidades y unitario)', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    const r = pedidoConfirmarBoleta(e)
    expect(r.ok).toBe(true)
    if (!r.ok) return
    expect(esLaMismaConfirmacion(r.pedido, compra())).toBe(true)
    expect(esLaMismaConfirmacion(r.pedido, compra({ proveedorId: 8 }))).toBe(false)
    expect(esLaMismaConfirmacion(r.pedido, compra({ fecha: '2026-12-16' }))).toBe(false)
    expect(esLaMismaConfirmacion(r.pedido, compra({ numeroComprobante: 'Z' }))).toBe(false)
    expect(esLaMismaConfirmacion(r.pedido, compra({ items: compra().items.slice(0, 1) }))).toBe(false)
    const otroCosto = compra()
    otroCosto.items[0] = { ...otroCosto.items[0], costoUnitarioCentavos: 1 }
    expect(esLaMismaConfirmacion(r.pedido, otroCosto)).toBe(false)
  })
})

describe('pedido_id de la boleta (RF-90)', () => {
  it('va en el cuerpo, cambiar de proveedor lo vuelve a null y esLaMismaConfirmacion no lo mira: puede haber cambiado (CP-97)', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    e.pedidoId = 36
    const r = pedidoConfirmarBoleta(e)
    expect(r.ok && r.pedido.pedido_id).toBe(36)
    if (!r.ok) return
    const base: Compra = {
      id: 5, proveedorId: 7, fecha: '2026-12-17', numeroComprobante: null, pedidoId: 36, totalCentavos: 58800,
      items: [
        { productoId: 11, descripcion: 'Yerba', cantidadMilesimas: 12000, unidadesPorPack: 1, costoUnitarioCentavos: 330000 },
        { productoId: 12, descripcion: 'Coca', cantidadMilesimas: 16000, unidadesPorPack: 8, costoUnitarioCentavos: 120000 },
      ],
    }
    expect(esLaMismaConfirmacion(r.pedido, base)).toBe(true)
    expect(esLaMismaConfirmacion(r.pedido, { ...base, pedidoId: 37 })).toBe(true)
    expect(esLaMismaConfirmacion(r.pedido, { ...base, pedidoId: null })).toBe(true)
    cambiarProveedor(e, 8)
    expect(e.pedidoId).toBeNull()
    e.pedidoId = 40
    cambiarProveedor(e, 8)
    expect(e.pedidoId).toBe(40)
  })
})

describe('esLaMismaConfirmacion con otro unidades_por_pack (RF-72, HU-20)', () => {
  it('misma cantidad y mismo costo unitario pero otro unidades_por_pack no es la misma confirmación', async () => {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    const r = pedidoConfirmarBoleta(e)
    expect(r.ok).toBe(true)
    if (!r.ok) return
    const compra = (u: number): Compra => ({
      id: 5, proveedorId: 7, fecha: '2026-12-17', numeroComprobante: null, pedidoId: null, totalCentavos: 58800,
      items: [
        { productoId: 11, descripcion: 'Yerba', cantidadMilesimas: 12000, unidadesPorPack: 1, costoUnitarioCentavos: 330000 },
        { productoId: 12, descripcion: 'Coca', cantidadMilesimas: 16000, unidadesPorPack: u, costoUnitarioCentavos: 120000 },
      ],
    })
    expect(esLaMismaConfirmacion(r.pedido, compra(8))).toBe(true)
    expect(esLaMismaConfirmacion(r.pedido, compra(1))).toBe(false)
  })
})

describe('pedidoConfirmarBoleta: tope del total (RF-72, HU-20)', () => {
  async function conTotal(costoCentavos: number) {
    const e = estadoInicial(await lecturaFija(), '2026-12-17', 'c')
    e.lineas.forEach((l, i) => {
      l.tildada = i === 0
    })
    e.lineas[0].propuesta = { modo: 'UNIDAD', cantidadMilesimas: 1000, costoUnitarioCentavos: costoCentavos, packs: 0, unidadesPorPack: 1, costoPackCentavos: costoCentavos }
    return pedidoConfirmarBoleta(e)
  }
  it('un total igual a MAX_IMPORTE_CENTAVOS pasa', async () => {
    expect((await conTotal(MAX_IMPORTE_CENTAVOS)).ok).toBe(true)
  })
  it('un total de tope + 1 da «El total es demasiado grande.»', async () => {
    expect(await conTotal(MAX_IMPORTE_CENTAVOS + 1)).toEqual({ ok: false, error: 'El total es demasiado grande.' })
  })
})
