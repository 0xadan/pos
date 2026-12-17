// RF-72, HU-12: el store de la boleta pide la revisión de costo de una línea editada y descarta las respuestas viejas
// (AdD 3). Plan T-PC5-09, tanda 2. Nunca la IA real: el cliente de la boleta y el de compras son falsos.
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../lib/api'
import type { ClienteBoleta } from '../lib/boletaApi'
import type { ClienteCompras, RevisionCosto, RespuestaRevision } from '../lib/comprasApi'
import fixture from '../lib/fixtures/boletaLectura.json'
import { crearApi } from '../lib/api'
import { crearClienteBoleta } from '../lib/boletaApi'
import { boletaEnCurso, descartarBoleta, elegirProductoBoleta, leerBoleta, listoBoleta, reintentarRevision } from './boleta.svelte'

const revision = (o: Partial<RevisionCosto> = {}): RevisionCosto => ({
  productoId: 11, costoAnteriorCentavos: 330000, costoNuevoCentavos: 330000, subaPb: null, variacionPb: 0, variacionGrande: false,
  factorSospechoso: false, alertaCosto: false, margenActualPb: null, margenObjetivoPb: 3000, margenBajo: false,
  precioVigenteCentavos: null, precioSugeridoCentavos: null, ...o,
})
const respuesta = (r: RevisionCosto): RespuestaRevision => ({ umbralPb: 1000, multiploCentavos: 100, revisiones: [r] })

function comprasCon(revisar: ClienteCompras['revisarCostos']): ClienteCompras {
  return { listar: vi.fn(), ver: vi.fn(), registrar: vi.fn(), revisarCostos: revisar }
}

async function conLectura(): Promise<void> {
  descartarBoleta()
  const api = crearApi({ fetch: (async () => new Response(JSON.stringify(fixture.lectura), { status: 200, headers: { 'Content-Type': 'application/json' } })) as unknown as typeof fetch })
  boletaEnCurso.proveedorId = 7
  boletaEnCurso.foto = { blob: new Blob([new Uint8Array([1])], { type: 'image/png' }), nombre: 'b.png', vista: 'data:image/png;base64,AA==' }
  await leerBoleta(crearClienteBoleta(api) as ClienteBoleta)
}

beforeEach(() => descartarBoleta())

describe('boleta en curso (tanda 2)', () => {
  it('al leer arma la revisión con la clave de la lectura y la fecha de hoy', async () => {
    await conLectura()
    expect(boletaEnCurso.estado).not.toBeNull()
    expect(boletaEnCurso.estado?.claveSolicitud).toBe(boletaEnCurso.claveSolicitud)
    expect(boletaEnCurso.estado?.fecha).toMatch(/^\d{4}-\d{2}-\d{2}$/)
    expect(boletaEnCurso.estado?.lineas.map((l) => l.tildada)).toEqual([true, true, false, false, false, false, false])
  })

  it('descartarBoleta borra la revisión', async () => {
    await conLectura()
    descartarBoleta()
    expect(boletaEnCurso.estado).toBeNull()
  })

  it('«Listo» pide la revisión de esa línea y la aplica', async () => {
    await conLectura()
    const revisar = vi.fn(async () => respuesta(revision({ costoNuevoCentavos: 350000, variacionPb: 606 })))
    const r = listoBoleta(0, { modo: 'UNIDAD', cantidad: '12', costo: '3500', unidadesPorPack: '' }, comprasCon(revisar))
    expect(r.ok).toBe(true)
    if (r.ok) await r.revision
    expect(revisar).toHaveBeenCalledTimes(1)
    expect(revisar).toHaveBeenCalledWith([{ productoId: 11, costoUnitarioCentavos: 350000 }])
    const l = boletaEnCurso.estado!.lineas[0]
    expect(l.estadoRev).toBe('al_dia')
    expect(l.revision?.variacionPb).toBe(606)
    expect(l.tildada).toBe(false)
  })

  it('si la revisión falla la línea queda en «fallo» y «Reintentar» la vuelve a pedir', async () => {
    await conLectura()
    const mal = vi.fn(async () => {
      throw new ErrorApi('error_interno', 'x', 500)
    })
    const m = listoBoleta(0, { modo: 'UNIDAD', cantidad: '12', costo: '3500', unidadesPorPack: '' }, comprasCon(mal))
    if (m.ok) await m.revision
    expect(boletaEnCurso.estado!.lineas[0].estadoRev).toBe('fallo')
    const bien = vi.fn(async () => respuesta(revision()))
    await reintentarRevision(0, comprasCon(bien))
    expect(boletaEnCurso.estado!.lineas[0].estadoRev).toBe('al_dia')
  })

  it('una respuesta vieja que llega después de la nueva no la pisa', async () => {
    await conLectura()
    let soltarVieja: (r: RespuestaRevision) => void = () => undefined
    const vieja = new Promise<RespuestaRevision>((res) => (soltarVieja = res))
    const a = listoBoleta(0, { modo: 'UNIDAD', cantidad: '12', costo: '3500', unidadesPorPack: '' }, comprasCon(() => vieja))
    const b = listoBoleta(0, { modo: 'UNIDAD', cantidad: '12', costo: '3400', unidadesPorPack: '' }, comprasCon(async () => respuesta(revision({ variacionPb: 303 }))))
    if (b.ok) await b.revision
    soltarVieja(respuesta(revision({ variacionPb: 9999, factorSospechoso: true })))
    if (a.ok) await a.revision
    const l = boletaEnCurso.estado!.lineas[0]
    expect(l.revision?.variacionPb).toBe(303)
    expect(l.revision?.factorSospechoso).toBe(false)
  })

  it('elegir un producto pide la revisión con su id y el costo de la propuesta', async () => {
    await conLectura()
    const revisar = vi.fn(async () => respuesta(revision({ productoId: 40 })))
    await elegirProductoBoleta(1, { id: 40, nombre: 'Otra Coca', tipo: 'NORMAL' }, comprasCon(revisar))
    expect(revisar).toHaveBeenCalledWith([{ productoId: 40, costoUnitarioCentavos: 120000 }])
    expect(boletaEnCurso.estado!.lineas[1].producto?.nombre).toBe('Otra Coca')
  })
})
