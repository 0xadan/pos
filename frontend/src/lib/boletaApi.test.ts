// RF-72, HU-12: cliente de «Leer boleta». Forma exacta de la lectura: el fixture copia las claves que fija
// TestAPIBoleta_FormaDeClaves_RF72 (backend/cmd/server/boletas_test.go). Leer cuenta para el tope de lecturas:
// nunca se repite solo (un solo fetch, también ante un 503). Plan T-PC5-09, tanda 1.
//
// Contrato que asumen estas pruebas (frontend/src/lib/boletaApi.ts):
//   export function crearClienteBoleta(api: Api): {
//     leer(proveedorId: number, foto: Blob): Promise<Lectura>          // POST /api/compras/boleta/leer?proveedor_id=N, cuerpo crudo
//     confirmar(pedido: Record<string, unknown>): Promise<CompraGuardada & { avisoFoto: string | null }>
//   }
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, MENSAJE_GENERICO, crearApi } from './api'
import { crearClienteBoleta } from './boletaApi'
import { mapearRevision } from './comprasApi'
import fixture from './fixtures/boletaLectura.json'

// Las mismas listas que TestAPIBoleta_FormaDeClaves_RF72 (ordenadas).
const CLAVES_LINEA =
  'candidatos,cantidad_milesimas,cantidad_texto,codigo,confianza,descripcion,dudosa,indice,motivos,pack_texto,precio_costo_centavos,precio_texto,producto,propuesta,revision,tildable,unidad_pack'
const CLAVES_REVISION =
  'alerta_costo,costo_anterior_centavos,costo_nuevo_centavos,factor_sospechoso,margen_actual_pb,margen_bajo,margen_objetivo_pb,precio_sugerido_centavos,precio_vigente_centavos,producto_id,suba_pb,variacion_grande,variacion_pb'

function json(estado: number, cuerpo: unknown): Response {
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
}

function clienteCon(responder: () => Response) {
  const fetch = vi.fn(async () => responder())
  return { fetch, cliente: crearClienteBoleta(crearApi({ fetch: fetch as unknown as typeof globalThis.fetch })) }
}

const foto = (tipo = 'image/png') => new Blob([new Uint8Array([1, 2, 3])], { type: tipo })

describe('fixture de la lectura (forma exacta, RF-72)', () => {
  it('las claves de cada línea y de cada revisión son las del backend', () => {
    for (const l of fixture.lectura.lineas) {
      expect(Object.keys(l).sort().join(',')).toBe(CLAVES_LINEA)
      if (l.revision !== null) expect(Object.keys(l.revision).sort().join(',')).toBe(CLAVES_REVISION)
    }
  })
})

describe('leer (RF-72)', () => {
  it('mapea la lectura: líneas, propuesta, candidatos, revisión y lecturas restantes', async () => {
    const { cliente } = clienteCon(() => json(200, fixture.lectura))
    const l = await cliente.leer(7, foto())
    expect(l.boletaToken).toBe('tok-boleta-0123')
    expect(l.proveedorId).toBe(7)
    expect(l.lineas).toHaveLength(7)
    expect(l.descartadas).toBe(0)
    expect(l.yaCargada).toBeNull()
    expect(l.lecturasRestantesHoy).toBe(27)
    const coca = l.lineas[1]!
    expect(coca.propuesta).toEqual({ modo: 'PACK', cantidadMilesimas: 16000, costoUnitarioCentavos: 120000, packs: 2, unidadesPorPack: 8, costoPackCentavos: 960000 })
    expect(coca.unidadPack).toBe(8)
    expect(coca.packTexto).toBe('x8')
    const aceite = l.lineas[2]!
    expect(aceite.revision?.variacionPb).toBe(1500)
    expect(aceite.revision?.subaPb).toBe(1500)
    expect(aceite.revision?.precioSugeridoCentavos).toBe(150000)
    expect(aceite.motivos).toEqual(['variacion_grande'])
    const fideos = l.lineas[3]!
    expect(fideos.propuesta).toBeNull()
    expect(fideos.revision).toBeNull()
    expect(fideos.precioCostoCentavos).toBeNull()
    const oreo = l.lineas[4]!
    expect(oreo.producto).toBeNull()
    expect(oreo.codigo).toBeNull()
    expect(oreo.candidatos).toEqual([
      { id: 15, nombre: 'Galletitas Oreo 118 g' },
      { id: 16, nombre: 'Galletitas Oreo 354 g' },
    ])
    expect(l.lineas[5]!.producto).toEqual({ id: 17, nombre: 'Queso cremoso', tipo: 'PESABLE', categoriaId: 1 })
    expect(l.lineas[5]!.tildable).toBe(false)
  })

  it('mapea ya_cargada y descartadas', async () => {
    const { cliente } = clienteCon(() => json(200, { ...fixture.lectura, descartadas: 2, ya_cargada: { compra_id: 41 } }))
    const l = await cliente.leer(7, foto())
    expect(l.descartadas).toBe(2)
    expect(l.yaCargada).toEqual({ compraId: 41 })
  })

  it('un número donde va texto da ErrorApi genérico (RN-24)', async () => {
    const mala = structuredClone(fixture.lectura) as unknown as { lineas: Array<Record<string, unknown>> }
    mala.lineas[0]!.descripcion = 123
    const { cliente } = clienteCon(() => json(200, mala))
    const e = await cliente.leer(7, foto()).catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).message).toBe(MENSAJE_GENERICO)
  })

  it('un importe con decimales o un motivo que no es texto dan ErrorApi', async () => {
    const mala = structuredClone(fixture.lectura) as unknown as { lineas: Array<Record<string, unknown>> }
    mala.lineas[0]!.precio_costo_centavos = 3300.5
    await expect(clienteCon(() => json(200, mala)).cliente.leer(7, foto())).rejects.toBeInstanceOf(ErrorApi)
    const mala2 = structuredClone(fixture.lectura) as unknown as { lineas: Array<Record<string, unknown>> }
    mala2.lineas[0]!.motivos = [5]
    await expect(clienteCon(() => json(200, mala2)).cliente.leer(7, foto())).rejects.toBeInstanceOf(ErrorApi)
  })

  it('manda el Blob crudo, con su Content-Type, a ?proveedor_id=7', async () => {
    const { cliente, fetch } = clienteCon(() => json(200, fixture.lectura))
    const f = foto('image/png')
    await cliente.leer(7, f)
    expect(fetch).toHaveBeenCalledTimes(1)
    const [ruta, init] = fetch.mock.calls[0] as unknown as [string, RequestInit]
    expect(ruta).toBe('/api/compras/boleta/leer?proveedor_id=7')
    expect(init.method).toBe('POST')
    expect(init.body).toBe(f)
    expect((init.headers as Record<string, string>)['Content-Type']).toBe('image/png')
  })

  it('no reintenta: un solo fetch, también ante un 503', async () => {
    const { cliente, fetch } = clienteCon(() =>
      json(503, { error: { codigo: 'ia_no_disponible', mensaje: 'No se pudo conectar con la IA. Probá más tarde o cargala a mano.' } }),
    )
    const e = await cliente.leer(7, foto()).catch((x: unknown) => x)
    expect((e as ErrorApi).codigo).toBe('ia_no_disponible')
    expect((e as ErrorApi).estado).toBe(503)
    expect(fetch).toHaveBeenCalledTimes(1)
  })
})

describe('mapearRevision (HU-20)', () => {
  it('mapea todas las claves, con la variación con signo', () => {
    const r = mapearRevision({ ...fixture.lectura.lineas[2]!.revision, suba_pb: null, variacion_pb: -2200 })
    expect(r.variacionPb).toBe(-2200)
    expect(r.subaPb).toBeNull()
    expect(r.productoId).toBe(13)
    expect(r.margenObjetivoPb).toBe(3000)
  })
  it('un campo de otro tipo da ErrorApi', () => {
    expect(() => mapearRevision({ ...fixture.lectura.lineas[2]!.revision, alerta_costo: 'si' })).toThrow(ErrorApi)
    expect(() => mapearRevision({ ...fixture.lectura.lineas[2]!.revision, costo_nuevo_centavos: 1.5 })).toThrow(ErrorApi)
  })
})

describe('confirmar (RF-72)', () => {
  it('devuelve la compra con alertas y el aviso de foto', async () => {
    const compra = {
      id: 9, proveedor_id: 7, fecha: '2026-12-16', numero_comprobante: null, total_centavos: 58800, origen: 'BOLETA_IA',
      archivo_path: 'boletas/a.png', items: [], alertas_costo: [fixture.lectura.lineas[2]!.revision], aviso_foto: 'La foto no se pudo archivar.',
    }
    const { cliente, fetch } = clienteCon(() => json(201, compra))
    const c = await cliente.confirmar({ clave_solicitud: 'k' })
    expect(c.id).toBe(9)
    expect(c.alertasCosto).toHaveLength(1)
    expect(c.alertasCosto[0]!.variacionPb).toBe(1500)
    expect(c.avisoFoto).toBe('La foto no se pudo archivar.')
    expect(fetch).toHaveBeenCalledTimes(1)
  })
})

describe('leer sin permiso (RN-21, RF-41, HU-20)', () => {
  it('un 403 sin_permiso llega como ErrorApi con su código y no se reintenta', async () => {
    const { fetch, cliente } = clienteCon(() => json(403, { error: { codigo: 'sin_permiso', mensaje: 'No tenés permiso.' } }))
    const e = await cliente.leer(7, foto()).catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).codigo).toBe('sin_permiso')
    expect((e as ErrorApi).estado).toBe(403)
    expect(fetch).toHaveBeenCalledTimes(1)
  })
})

// RF-83 (T-PC6-09, tanda 1): reabrir la compra a revisar que dejó el asistente.
describe('lectura(id) (RF-83)', () => {
  const pendiente = { ...fixture.lectura, lectura_id: 40, leida_en: '2026-12-17T14:03:20.000Z', vence_en: '2026-12-18T14:03:20.000Z' }
  it('200: la lectura más lecturaId, leidaEn y venceEn', async () => {
    const { fetch, cliente } = clienteCon(() => json(200, pendiente))
    const l = await cliente.lectura(40)
    expect((fetch.mock.calls[0] as unknown as [string, RequestInit])[0]).toBe('/api/compras/boleta/lecturas/40')
    expect(l.lecturaId).toBe(40)
    expect(l.leidaEn).toBe('2026-12-17T14:03:20.000Z')
    expect(l.venceEn).toBe('2026-12-18T14:03:20.000Z')
    expect(l.boletaToken).toBe('tok-boleta-0123')
    expect(l.lineas).toHaveLength(7)
  })
  it('404, 410 y 409 con compra_id llegan como ErrorApi', async () => {
    const e404 = await clienteCon(() => json(404, { error: { codigo: 'boleta_no_existe', mensaje: 'No encontré esa boleta.' } })).cliente.lectura(1).catch((e: unknown) => e)
    expect(e404).toMatchObject({ codigo: 'boleta_no_existe', estado: 404 })
    const e410 = await clienteCon(() => json(410, { error: { codigo: 'boleta_vencida', mensaje: 'Pasaron 24 horas.' } })).cliente.lectura(1).catch((e: unknown) => e)
    expect(e410).toMatchObject({ codigo: 'boleta_vencida', estado: 410 })
    const e409 = (await clienteCon(() => json(409, { error: { codigo: 'boleta_ya_cargada', mensaje: 'Ya la cargaste.', compra_id: 33 } })).cliente.lectura(1).catch((e: unknown) => e)) as ErrorApi
    expect(e409).toMatchObject({ codigo: 'boleta_ya_cargada', estado: 409 })
    expect(e409.detalle.compra_id).toBe(33)
  })
  it('una respuesta sin vence_en es inválida', async () => {
    const mala = { ...pendiente } as Record<string, unknown>
    delete mala.vence_en
    await expect(clienteCon(() => json(200, mala)).cliente.lectura(40)).rejects.toBeInstanceOf(ErrorApi)
  })
})
