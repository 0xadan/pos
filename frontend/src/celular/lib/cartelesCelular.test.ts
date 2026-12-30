// RF-16, HU-09: desde el celular solo salen los carteles de la impresora de la caja.
import { describe, expect, it } from 'vitest'
import { ErrorApi } from '../../lib/api'
import type { Cartel, Partes } from '../../lib/cartelesApi'
import { crearImpresionCarteles, medioDe, modeloPara, opcionesDe, vigenciaDe } from './cartelesCelular'

const partes = (modelos: Partial<Partes['modelos']>, extra: Partial<Partes> = {}): Partes =>
  ({
    tipo: 'CANTIDAD',
    modelos: { vertical: [], horizontal: [], tira: [], a4: [], ...modelos },
    vigencia: { hasta: '2027-01-01T02:59:59Z', solo_hoy: false },
    ...extra,
  }) as Partes

describe('medio', () => {
  it('mostrador si se puede; si no, otro de la impresora; la hoja A4 no', () => {
    expect(medioDe(partes({ vertical: ['estrella'], horizontal: ['cinta'] }))).toBe('mostrador')
    expect(medioDe(partes({ horizontal: ['cinta'], a4: ['precio'] }))).toBe('gondola')
    expect(medioDe(partes({ a4: ['precio'] }))).toBeNull()
    expect(modeloPara(partes({ a4: ['precio'] }), null, [], null)).toBeNull()
    expect(opcionesDe(partes({ a4: ['precio'] }), [{ id: 1, nombre: 'Mío' }])).toEqual([])
  })
})

describe('modelo', () => {
  const p = partes({ vertical: ['precio_gigante', 'estrella'] })

  it('el elegido vale solo si le sirve a la oferta', () => {
    expect(modeloPara(p, 'estrella', [], null)).toBe('estrella')
    expect(modeloPara(p, 'combo', [], null)).toBe('precio_gigante')
    expect(modeloPara(p, 'subido:3', [3], null)).toBe('subido:3')
    expect(modeloPara(p, 'subido:3', [], null)).toBe('precio_gigante')
    expect(opcionesDe(p, [{ id: 3, nombre: 'Mío' }]).map((o) => o.id)).toEqual(['precio_gigante', 'estrella', 'subido:3'])
  })
})

it('la vigencia se dice en hora de Buenos Aires', () => {
  expect(vigenciaDe(partes({}))).toBe('Hasta el 31/12')
  expect(vigenciaDe(partes({}, { vigencia: { hasta: '2027-01-01T02:59:59Z', solo_hoy: true } as Partes['vigencia'] }))).toBe('Solo hoy')
})

describe('tras un corte se consulta antes de repetir (ajuste 11)', () => {
  type Carteles = Parameters<typeof crearImpresionCarteles>[0]
  const cartel = (id: number) => ({ id, oferta_id: 8, version: 'v1', estado: 'IMPRESA' }) as Cartel
  const pedido = [new Blob(), { copias: 1, ofertaId: 8, version: 'v1' }] as const

  function armar(cortados = new Map<string, number>()) {
    const impresas: Cartel[] = [cartel(3)]
    let pendientes: Cartel[] = []
    let caida = false
    const enviados: number[] = []
    const reintentados: number[] = []
    const api = {
      cola: async (estado?: string) => (estado === 'IMPRESA' ? [...impresas] : [...pendientes]),
      imprimir: async () => {
        enviados.push(1)
        const c = cartel(3 + enviados.length)
        impresas.push(c)
        if (caida) throw new ErrorApi('sin_conexion', 'x', 0)
        return c
      },
      reintentar: async (id: number) => (reintentados.push(id), cartel(id)),
    } as Carteles
    const r = crearImpresionCarteles(api, cortados)
    const otraVez = () => (r.imprimir = crearImpresionCarteles(api, cortados).imprimir)
    return { r, otraVez, enviados, reintentados, cortar: (v: boolean) => (caida = v), encolar: (c: Cartel[]) => (pendientes = c) }
  }

  it('el que salió y no contestó no se imprime otra vez; el siguiente sí', async () => {
    const a = armar()
    a.cortar(true)
    await expect(a.r.imprimir(...pedido)).rejects.toMatchObject({ codigo: 'sin_conexion' })
    a.cortar(false)
    expect((await a.r.imprimir(...pedido)).id).toBe(4)
    expect(a.enviados).toHaveLength(1)
    await a.r.imprimir(...pedido) // otra copia, a propósito
    expect(a.enviados).toHaveLength(2)
  })

  it('«Reintentar» de uno que ya no está en la cola no manda nada', async () => {
    const a = armar()
    expect(await a.r.reintentar(9)).toBeNull()
    a.encolar([cartel(9)])
    expect((await a.r.reintentar(9))?.id).toBe(9)
    expect(a.reintentados).toEqual([9])
  })

  it('si quedó pendiente en la cola no se manda otro', async () => {
    const a = armar()
    a.cortar(true)
    await expect(a.r.imprimir(...pedido)).rejects.toMatchObject({ codigo: 'sin_conexion' })
    a.cortar(false)
    a.encolar([{ ...cartel(12), estado: 'PENDIENTE' }])
    expect((await a.r.imprimir(...pedido)).id).toBe(12)
    expect((await a.r.imprimir(...pedido)).id).toBe(12)
    expect(a.enviados).toHaveLength(1)
  })

  it('la marca de «cortado» no se pierde al salir de Carteles', async () => {
    const a = armar()
    a.cortar(true)
    await expect(a.r.imprimir(...pedido)).rejects.toMatchObject({ codigo: 'sin_conexion' })
    a.cortar(false)
    a.otraVez()
    expect((await a.r.imprimir(...pedido)).id).toBe(4)
    expect(a.enviados).toHaveLength(1)
  })
})
