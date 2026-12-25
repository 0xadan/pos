// RF-92, CP-75 (T-PC6-20, tanda 4b): la boleta leída con impuestos. El store manda el precio leído de cada línea al
// backend (cliente falso), aplica el final, pide la revisión con ese final, apaga Guardar mientras calcula o con error,
// descarta respuestas viejas y recuerda al proveedor solo con la compra ya guardada. Nunca la IA ni el backend reales.
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from '../lib/api'
import { tildar } from '../lib/boleta'
import { crearClienteBoleta, type BoletaConfirmada, type ClienteBoleta } from '../lib/boletaApi'
import type { ClienteCompras, RespuestaRevision, RevisionCosto } from '../lib/comprasApi'
import type { ClienteCostoImpuestos, LineaCosto, ResultadoCosto } from '../lib/costoImpuestos'
import { costoUnitarioDePack } from '../lib/dinero'
import fixture from '../lib/fixtures/boletaLectura.json'
import { MENSAJE_NO_RECORDO, type ImpuestosBoleta } from '../lib/impuestosBoleta'
import { abrirLectura, aplicarImpuestosDelProveedor, boletaEnCurso, cambiarImpuestosDeBoleta, confirmarBoleta, descartarBoleta, leerBoleta, listoBoleta } from './boleta.svelte'
import { compraGuardada, olvidarCompraGuardada } from './compra.svelte'

const SUMAR: ImpuestosBoleta = { modo: 'SUMAR', ivaPb: 2100, otros: '3', recordar: false }
const FINAL: ImpuestosBoleta = { modo: 'FINAL', ivaPb: 2100, otros: '0', recordar: false }

/** Backend de mentira: final = neto × 1,24 (la cuenta real es del backend; acá solo hace falta que sea reconocible). */
function costoFalso(): ClienteCostoImpuestos & { calcular: ReturnType<typeof vi.fn> } {
  return {
    calcular: vi.fn(async (ls: LineaCosto[]): Promise<ResultadoCosto[]> =>
      ls.map((l) => ({ netoCentavos: l.netoCentavos, ivaCentavos: 0, otrosImpuestosCentavos: 0, finalCentavos: l.netoCentavos * 2 })),
    ),
  }
}

const revision = (productoId: number, costo: number): RevisionCosto => ({
  productoId, costoAnteriorCentavos: costo, costoNuevoCentavos: costo, subaPb: null, variacionPb: 0, variacionGrande: false,
  factorSospechoso: false, alertaCosto: false, margenActualPb: null, margenObjetivoPb: 3000, margenBajo: false,
  precioVigenteCentavos: null, precioSugeridoCentavos: null,
})

function comprasFalsas(): ClienteCompras & { revisarCostos: ReturnType<typeof vi.fn> } {
  return {
    listar: vi.fn(),
    ver: vi.fn(),
    aplicarPrecios: vi.fn(), anular: vi.fn(), cambiarPedido: vi.fn(),
    registrar: vi.fn(),
    revisarCostos: vi.fn(async (ls: Array<{ productoId: number; costoUnitarioCentavos: number }>): Promise<RespuestaRevision> => ({
      umbralPb: 1000,
      multiploCentavos: 100,
      revisiones: ls.map((l) => revision(l.productoId, l.costoUnitarioCentavos)),
    })),
  }
}

async function conLectura(): Promise<void> {
  descartarBoleta()
  const api = crearApi({ fetch: (async () => new Response(JSON.stringify(fixture.lectura), { status: 200, headers: { 'Content-Type': 'application/json' } })) as unknown as typeof fetch })
  boletaEnCurso.proveedorId = 7
  boletaEnCurso.foto = { blob: new Blob([new Uint8Array([1])], { type: 'image/png' }), nombre: 'b.png', vista: 'data:image/png;base64,AA==' }
  await leerBoleta(crearClienteBoleta(api) as ClienteBoleta)
}

function compraDe(pedido: Record<string, unknown>): BoletaConfirmada {
  const lineas = pedido.lineas as Record<string, number | string>[]
  return {
    id: 90,
    pedidoId: (pedido.pedido_id as number | null | undefined) ?? null,
    proveedorId: pedido.proveedor_id as number,
    fecha: pedido.fecha as string,
    numeroComprobante: null,
    totalCentavos: 0,
    items: lineas.map((l) => {
      const pack = l.modo === 'PACK'
      const u = pack ? (l.unidades_por_pack as number) : 1
      return {
        productoId: l.producto_id as number,
        descripcion: 'P',
        cantidadMilesimas: pack ? (l.packs as number) * u * 1000 : (l.cantidad_milesimas as number),
        unidadesPorPack: u,
        costoUnitarioCentavos: pack ? costoUnitarioDePack(l.costo_pack_centavos as number, u) : (l.costo_unitario_centavos as number),
      }
    }),
    alertasCosto: [],
    avisoFoto: null,
  }
}

beforeEach(() => {
  descartarBoleta()
  olvidarCompraGuardada()
})

describe('boleta con impuestos en el store (RF-92, CP-75)', () => {
  it('«Falta sumar»: manda el precio leído de cada línea, aplica el final y revisa el costo con el final', async () => {
    await conLectura()
    const costo = costoFalso()
    const compras = comprasFalsas()
    const antes = boletaEnCurso.estado!.lineas.map((l) => l.propuesta?.costoUnitarioCentavos)
    await cambiarImpuestosDeBoleta(SUMAR, costo, compras)
    const e = boletaEnCurso.estado!
    const pedido = costo.calcular.mock.calls[0][0] as LineaCosto[]
    // la primera línea es por unidad ($3.300) y la segunda por pack ($9.600 el pack): el impuesto va sobre ese importe
    expect(pedido[0]).toEqual({ netoCentavos: 330_000, ivaPb: 2100, otrosImpuestosPb: 300 })
    expect(pedido[1].netoCentavos).toBe(960_000)
    expect(e.lineas[0].propuesta?.costoUnitarioCentavos).toBe(660_000)
    expect(e.lineas[1].propuesta?.costoPackCentavos).toBe(1_920_000)
    expect(e.lineas[1].propuesta?.costoUnitarioCentavos).toBe(costoUnitarioDePack(1_920_000, 8))
    expect(compras.revisarCostos.mock.calls.some((c) => c[0][0].costoUnitarioCentavos === 660_000)).toBe(true)
    expect(boletaEnCurso.calculo.fase).toBe('inactivo')
    // las que estaban tildadas siguen tildadas (revisión buena)
    expect(e.lineas.slice(0, 2).map((l) => l.tildada)).toEqual([true, true])
    // volver a «precio final» devuelve lo leído, sin componer
    await cambiarImpuestosDeBoleta(FINAL, costo, compras)
    expect(e.lineas.map((l) => l.propuesta?.costoUnitarioCentavos)).toEqual(antes)
  })

  it('mientras calcula no se puede guardar; si falla, tampoco, y no se toca la propuesta', async () => {
    await conLectura()
    const compras = comprasFalsas()
    let soltar!: () => void
    const espera = new Promise<void>((r) => (soltar = r))
    const lento: ClienteCostoImpuestos = {
      calcular: vi.fn(async (ls: LineaCosto[]) => {
        await espera
        return ls.map((l) => ({ netoCentavos: l.netoCentavos, ivaCentavos: 0, otrosImpuestosCentavos: 0, finalCentavos: l.netoCentavos + 1 }))
      }),
    }
    const cliente = { leer: vi.fn(), lectura: vi.fn(), confirmar: vi.fn(async (p: Record<string, unknown>) => compraDe(p)) }
    const p = cambiarImpuestosDeBoleta(SUMAR, lento, compras)
    expect(boletaEnCurso.calculo.fase).toBe('calculando')
    await confirmarBoleta(cliente)
    expect(cliente.confirmar).not.toHaveBeenCalled()
    soltar()
    await p
    expect(boletaEnCurso.calculo.fase).toBe('inactivo')

    const falla: ClienteCostoImpuestos = { calcular: vi.fn(async () => { throw new ErrorApi('datos_invalidos', 'Línea 1: los otros impuestos van de 0 a 100 %.', 400) }) }
    const antes = boletaEnCurso.estado!.lineas[0].propuesta?.costoUnitarioCentavos
    await cambiarImpuestosDeBoleta({ ...SUMAR, otros: '4' }, falla, compras)
    expect(boletaEnCurso.calculo).toEqual({ fase: 'error', mensaje: 'Línea 1: los otros impuestos van de 0 a 100 %.' })
    expect(boletaEnCurso.estado!.lineas[0].propuesta?.costoUnitarioCentavos).toBe(antes)
    await confirmarBoleta(cliente)
    expect(cliente.confirmar).not.toHaveBeenCalled()
  })

  it('una respuesta vieja se descarta', async () => {
    await conLectura()
    const compras = comprasFalsas()
    let soltarViejo!: () => void
    const viejo: ClienteCostoImpuestos = {
      calcular: vi.fn(async (ls: LineaCosto[]) => {
        await new Promise<void>((r) => (soltarViejo = r))
        return ls.map((l) => ({ netoCentavos: l.netoCentavos, ivaCentavos: 0, otrosImpuestosCentavos: 0, finalCentavos: 111 }))
      }),
    }
    const a = cambiarImpuestosDeBoleta(SUMAR, viejo, compras)
    const b = cambiarImpuestosDeBoleta({ ...SUMAR, otros: '5' }, costoFalso(), compras)
    await b
    soltarViejo()
    await a
    expect(boletaEnCurso.estado!.lineas[0].propuesta?.costoUnitarioCentavos).toBe(660_000)
  })

  it('«Listo» en una línea con impuestos calcula con el IVA de ese producto y lo revisa con el final', async () => {
    await conLectura()
    const costo = costoFalso()
    const compras = comprasFalsas()
    await cambiarImpuestosDeBoleta(SUMAR, costo, compras)
    costo.calcular.mockClear()
    const r = listoBoleta(0, { modo: 'UNIDAD', cantidad: '12', costo: '3500', unidadesPorPack: '' }, compras, { ivaPropioPb: 1050, costo })
    expect(r.ok).toBe(true)
    if (r.ok) await r.revision
    expect(costo.calcular).toHaveBeenCalledWith([{ netoCentavos: 350_000, ivaPb: 1050, otrosImpuestosPb: 300 }])
    expect(boletaEnCurso.estado!.lineas[0].propuesta?.costoUnitarioCentavos).toBe(700_000)
    expect(boletaEnCurso.estado!.lineas[0].ivaPropioPb).toBe(1050)
  })

  it('recordar: con la compra guardada llama al proveedor; si falla, aviso suave y la compra queda', async () => {
    await conLectura()
    cambiarImpuestosBoletaRecordar()
    const cliente = { leer: vi.fn(), lectura: vi.fn(), confirmar: vi.fn(async (p: Record<string, unknown>) => compraDe(p)) }
    const recordar = vi.fn(async () => { throw new ErrorApi('error_interno', 'x', 500) })
    await confirmarBoleta(cliente, undefined, recordar)
    expect(recordar).toHaveBeenCalledWith(7, { costoSinImpuestos: true, ivaPb: 2100, otrosImpuestosPb: 300 })
    expect(compraGuardada.actual).toMatchObject({ id: 90, avisoRecordar: MENSAJE_NO_RECORDO })
  })

  it('sin la casilla marcada no se recuerda nada', async () => {
    await conLectura()
    boletaEnCurso.estado!.impuestos = { ...SUMAR, recordar: false }
    const cliente = { leer: vi.fn(), lectura: vi.fn(), confirmar: vi.fn(async (p: Record<string, unknown>) => compraDe(p)) }
    const recordar = vi.fn(async () => undefined)
    await confirmarBoleta(cliente, undefined, recordar)
    expect(recordar).not.toHaveBeenCalled()
    expect(compraGuardada.actual?.avisoRecordar).toBeNull()
  })
})

// I50 (RF-92, RF-83): la lectura que se reabre (asistente o «Abrir esa lectura») arranca como la recién leída.
describe('impuestos del proveedor en una lectura reabierta (RF-92, RF-83)', () => {
  const SIN_IVA = { id: 7, costoSinImpuestos: true, ivaPb: 2100, otrosImpuestosPb: 300 }
  const abrir = (): Promise<void> => {
    const cuerpo = { ...fixture.lectura, lectura_id: 5, leida_en: '2026-12-18T10:00:00Z', vence_en: '2026-12-19T10:00:00Z' }
    const api = crearApi({ fetch: (async () => new Response(JSON.stringify(cuerpo), { status: 200, headers: { 'Content-Type': 'application/json' } })) as unknown as typeof fetch })
    return abrirLectura(crearClienteBoleta(api), 5)
  }

  it('el proveedor pasa los precios sin IVA: se suma, aunque la lista de proveedores llegue después', async () => {
    await abrir()
    const costo = costoFalso()
    await aplicarImpuestosDelProveedor([], costo, comprasFalsas())
    expect(costo.calcular).not.toHaveBeenCalled()
    await aplicarImpuestosDelProveedor([SIN_IVA], costo, comprasFalsas())
    expect(boletaEnCurso.estado!.impuestos).toEqual(SUMAR)
    expect(boletaEnCurso.estado!.lineas[0].propuesta?.costoUnitarioCentavos).toBe(660_000)
  })

  it('una sola vez por lectura: no pisa lo que la persona eligió antes ni después', async () => {
    await abrir()
    const costo = costoFalso()
    await cambiarImpuestosDeBoleta(FINAL, costo, comprasFalsas()) // eligió antes de que llegara la lista
    await aplicarImpuestosDelProveedor([SIN_IVA], costo, comprasFalsas())
    expect(boletaEnCurso.estado!.impuestos.modo).toBe('FINAL')

    descartarBoleta()
    await abrir()
    await aplicarImpuestosDelProveedor([SIN_IVA], costo, comprasFalsas())
    await cambiarImpuestosDeBoleta(FINAL, costo, comprasFalsas())
    await abrir() // volver a la misma ruta no la vuelve a pedir
    await aplicarImpuestosDelProveedor([SIN_IVA], costo, comprasFalsas())
    expect(boletaEnCurso.estado!.impuestos.modo).toBe('FINAL')
  })

  it('un proveedor que pasa el precio final no cambia nada', async () => {
    await abrir()
    const costo = costoFalso()
    await aplicarImpuestosDelProveedor([{ ...SIN_IVA, costoSinImpuestos: false }], costo, comprasFalsas())
    expect(boletaEnCurso.estado!.impuestos.modo).toBe('FINAL')
    expect(costo.calcular).not.toHaveBeenCalled()
  })
})

function cambiarImpuestosBoletaRecordar(): void {
  boletaEnCurso.estado!.impuestos = { ...SUMAR, recordar: true }
  tildar(boletaEnCurso.estado!, 0)
}
