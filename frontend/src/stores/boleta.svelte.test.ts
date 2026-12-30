// RF-72, HU-12: el store de la boleta pide la revisión de costo de una línea editada y descarta las respuestas viejas
// (AdD 3). Plan T-PC5-09, tanda 2. Nunca la IA real: el cliente de la boleta y el de compras son falsos.
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../lib/api'
import type { BoletaConfirmada, ClienteBoleta } from '../lib/boletaApi'
import type { ClienteCompras, RevisionCosto, RespuestaRevision } from '../lib/comprasApi'
import fixture from '../lib/fixtures/boletaLectura.json'
import { crearApi } from '../lib/api'
import { crearClienteBoleta } from '../lib/boletaApi'
import { cambiarFecha, cambiarNumero, tildar } from '../lib/boleta'
import { costoUnitarioDePack } from '../lib/dinero'
import { abrirLectura, boletaEnCurso, confirmarBoleta, consumirGuardada, descartarBoleta, elegirProductoBoleta, leerBoleta, listoBoleta, prepararBoleta, reintentarRevision } from './boleta.svelte'
import { compraGuardada, olvidarCompraGuardada } from './compra.svelte'

const revision = (o: Partial<RevisionCosto> = {}): RevisionCosto => ({
  productoId: 11, costoAnteriorCentavos: 330000, costoNuevoCentavos: 330000, subaPb: null, variacionPb: 0, variacionGrande: false,
  factorSospechoso: false, alertaCosto: false, margenActualPb: null, margenObjetivoPb: 3000, margenBajo: false,
  precioVigenteCentavos: null, precioSugeridoCentavos: null, ...o,
})
const respuesta = (r: RevisionCosto): RespuestaRevision => ({ umbralPb: 1000, multiploCentavos: 100, revisiones: [r] })

function comprasCon(revisar: ClienteCompras['revisarCostos']): ClienteCompras {
  return { listar: vi.fn(), ver: vi.fn(), registrar: vi.fn(), revisarCostos: revisar, aplicarPrecios: vi.fn(), anular: vi.fn(), cambiarPedido: vi.fn() }
}

async function conLectura(): Promise<void> {
  descartarBoleta()
  const api = crearApi({ fetch: (async () => new Response(JSON.stringify(fixture.lectura), { status: 200, headers: { 'Content-Type': 'application/json' } })) as unknown as typeof fetch })
  boletaEnCurso.proveedorId = 7
  boletaEnCurso.foto = { blob: new Blob([new Uint8Array([1])], { type: 'image/png' }), nombre: 'b.png', vista: 'data:image/png;base64,AA==' }
  await leerBoleta(crearClienteBoleta(api) as ClienteBoleta)
}

beforeEach(() => {
  descartarBoleta()
  olvidarCompraGuardada()
})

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

// Guardar (tanda 3). Riesgo alto: idempotencia y doble envío. Nunca la API real: el cliente de la boleta es falso.
type Pedido = Record<string, unknown>

/** La compra que el backend devolvería con ese pedido (para `esLaMismaConfirmacion`). */
function compraDe(pedido: Pedido, id = 90): BoletaConfirmada {
  const lineas = pedido.lineas as Record<string, number | string>[]
  const items = lineas.map((l) => {
    const pack = l.modo === 'PACK'
    const u = pack ? (l.unidades_por_pack as number) : 1
    return {
      productoId: l.producto_id as number,
      descripcion: `P${l.producto_id}`,
      cantidadMilesimas: pack ? (l.packs as number) * u * 1000 : (l.cantidad_milesimas as number),
      unidadesPorPack: u,
      costoUnitarioCentavos: pack ? costoUnitarioDePack(l.costo_pack_centavos as number, u) : (l.costo_unitario_centavos as number),
    }
  })
  return {
    id,
    proveedorId: pedido.proveedor_id as number,
    fecha: pedido.fecha as string,
    numeroComprobante: (pedido.numero_comprobante as string | null) ?? null,
    totalCentavos: 0,
    pedidoId: (pedido.pedido_id as number | null | undefined) ?? null,
    items,
    alertasCosto: [],
    avisoFoto: null,
  }
}

function clienteCon(confirmar: (p: Pedido) => Promise<BoletaConfirmada>): ClienteBoleta & { confirmar: ReturnType<typeof vi.fn> } {
  return { leer: vi.fn(), lectura: vi.fn(), confirmar: vi.fn(confirmar) }
}

const sinConexion = () => new ErrorApi('sin_conexion', 'Sin conexión con el sistema.', 0)

describe('confirmar la boleta (tanda 3)', () => {
  it('manda solo las tildadas, con la clave y el token de la lectura, guarda la compra y descarta la boleta', async () => {
    await conLectura()
    const clave = boletaEnCurso.claveSolicitud
    const token = boletaEnCurso.estado!.boletaToken
    const alerta = revision({ productoId: 13, alertaCosto: true, costoAnteriorCentavos: 100000, costoNuevoCentavos: 115000, variacionPb: 1500 })
    const cliente = clienteCon(async (p) => ({ ...compraDe(p), alertasCosto: [alerta], avisoFoto: null }))
    await confirmarBoleta(cliente)
    expect(cliente.confirmar).toHaveBeenCalledTimes(1)
    const pedido = cliente.confirmar.mock.calls[0][0] as Pedido
    expect((pedido.lineas as Pedido[]).map((l) => l.producto_id)).toEqual([11, 12])
    expect(pedido.clave_solicitud).toBe(clave)
    expect(pedido.boleta_token).toBe(token)
    expect(pedido.pedido_id).toBeNull()
    expect(compraGuardada.actual).toMatchObject({ id: 90, origen: 'boleta', avisoFoto: null, pesables: [], alertasNoDisponibles: false })
    expect(compraGuardada.actual?.alertasCosto).toEqual([alerta])
    expect(boletaEnCurso.estado).toBeNull()
    expect(boletaEnCurso.guardadaId).toBe(90)
    expect(consumirGuardada()).toBe(90)
    expect(boletaEnCurso.guardadaId).toBeNull()
  })

  it('un doble clic manda un solo pedido', async () => {
    await conLectura()
    let soltar!: () => void
    const espera = new Promise<void>((r) => (soltar = r))
    const cliente = clienteCon(async (p) => {
      await espera
      return compraDe(p)
    })
    const a = confirmarBoleta(cliente)
    const b = confirmarBoleta(cliente)
    expect(boletaEnCurso.guardando).toBe(true)
    soltar()
    await Promise.all([a, b])
    expect(cliente.confirmar).toHaveBeenCalledTimes(1)
    expect(boletaEnCurso.guardando).toBe(false)
  })

  it('sin conexión no reintenta solo y el reintento a mano reusa la misma clave', async () => {
    await conLectura()
    let n = 0
    const cliente = clienteCon(async (p) => {
      n++
      if (n === 1) throw sinConexion()
      return compraDe(p)
    })
    await confirmarBoleta(cliente)
    expect(cliente.confirmar).toHaveBeenCalledTimes(1)
    expect(boletaEnCurso.avisoGuardar).toMatchObject({ tipo: 'error', mensaje: 'Sin conexión con el sistema.' })
    expect(boletaEnCurso.estado).not.toBeNull()
    expect(boletaEnCurso.guardando).toBe(false)
    await confirmarBoleta(cliente)
    expect(cliente.confirmar).toHaveBeenCalledTimes(2)
    const [a, b] = cliente.confirmar.mock.calls.map((c) => c[0] as Pedido)
    expect(b.clave_solicitud).toBe(a.clave_solicitud)
    expect(b.boleta_token).toBe(a.boleta_token)
    expect(compraGuardada.actual?.id).toBe(90)
  })

  // RF-72, HU-20: un 5xx también deja la confirmación incierta; el reintento arma las tarjetas con las revisiones.
  it('un 500 y luego un 200 de repetición (alertas_costo vacío) arma las tarjetas con las revisiones del store', async () => {
    await conLectura()
    tildar(boletaEnCurso.estado!, 2)
    let n = 0
    const cliente = clienteCon(async (p) => {
      if (++n === 1) throw new ErrorApi('error_interno', 'Algo falló.', 500)
      return compraDe(p)
    })
    await confirmarBoleta(cliente)
    expect(boletaEnCurso.confirmacionIncierta).toBe(true)
    await confirmarBoleta(cliente)
    expect(compraGuardada.actual?.alertasNoDisponibles).toBe(false)
    expect(compraGuardada.actual?.alertasCosto.map((a) => [a.productoId, a.variacionPb])).toEqual([[13, 1500]])
  })

  it('un 200 de repetición (alertas_costo vacío) arma las tarjetas con las revisiones del store', async () => {
    await conLectura()
    tildar(boletaEnCurso.estado!, 2) // el aceite: 100000 → 115000, alerta de costo
    let n = 0
    const cliente = clienteCon(async (p) => {
      if (++n === 1) throw sinConexion()
      return compraDe(p) // alertasCosto: []
    })
    await confirmarBoleta(cliente)
    await confirmarBoleta(cliente)
    expect(compraGuardada.actual?.alertasNoDisponibles).toBe(false)
    expect(compraGuardada.actual?.alertasCosto.map((a) => [a.productoId, a.variacionPb])).toEqual([[13, 1500]])
  })

  it('un 200 de repetición con una revisión que falta avisa «no disponibles» y no arma tarjetas sueltas', async () => {
    await conLectura()
    tildar(boletaEnCurso.estado!, 2)
    boletaEnCurso.estado!.lineas[0].revision = null
    let n = 0
    const cliente = clienteCon(async (p) => {
      if (++n === 1) throw sinConexion()
      return compraDe(p)
    })
    await confirmarBoleta(cliente)
    await confirmarBoleta(cliente)
    expect(compraGuardada.actual).toMatchObject({ alertasCosto: [], alertasNoDisponibles: true })
  })

  it('un 201 sin alertas no inventa tarjetas con las revisiones viejas', async () => {
    await conLectura()
    tildar(boletaEnCurso.estado!, 2)
    await confirmarBoleta(clienteCon(async (p) => compraDe(p)))
    expect(compraGuardada.actual).toMatchObject({ alertasCosto: [], alertasNoDisponibles: false })
  })

  it('un 200 con otros datos no navega: avisa con «Ver compra» y conserva la boleta', async () => {
    await conLectura()
    const cliente = clienteCon(async (p) => ({ ...compraDe(p, 77), proveedorId: 99 }))
    await confirmarBoleta(cliente)
    expect(boletaEnCurso.avisoGuardar).toMatchObject({ tipo: 'distinta', compraId: 77 })
    expect(boletaEnCurso.guardadaId).toBeNull()
    expect(compraGuardada.actual).toBeNull()
    expect(boletaEnCurso.estado).not.toBeNull()
  })

  it('número repetido: «Guardar igual» manda aceptar_numero_repetido con la misma clave; cambiar el número lo reinicia', async () => {
    await conLectura()
    const msg = 'Ya cargaste una compra de ese proveedor con ese número.'
    let n = 0
    const cliente = clienteCon(async (p) => {
      if (++n === 1) throw new ErrorApi('numero_repetido', msg, 409)
      return compraDe(p)
    })
    cambiarNumero(boletaEnCurso.estado!, 'A-1')
    await confirmarBoleta(cliente)
    expect(boletaEnCurso.avisoGuardar).toEqual({ tipo: 'numero_repetido', mensaje: msg })
    await confirmarBoleta(cliente, 'numero')
    const [a, b] = cliente.confirmar.mock.calls.map((c) => c[0] as Pedido)
    expect(a.aceptar_numero_repetido).toBe(false)
    expect(b.aceptar_numero_repetido).toBe(true)
    expect(b.clave_solicitud).toBe(a.clave_solicitud)
  })

  it('cambiar el número, la fecha o el proveedor reinicia la aceptación; la de la foto se conserva', async () => {
    await conLectura()
    const e = boletaEnCurso.estado!
    const cliente = clienteCon(async () => {
      throw new ErrorApi('datos_invalidos', 'x', 400)
    })
    await confirmarBoleta(cliente, 'numero')
    await confirmarBoleta(cliente, 'foto')
    expect(e.aceptarNumeroRepetido).toBe(true)
    expect(e.aceptarBoletaRepetida).toBe(true)
    cambiarFecha(e, '2026-12-01')
    expect(e.aceptarNumeroRepetido).toBe(false)
    expect(e.aceptarBoletaRepetida).toBe(true)
  })

  it('foto repetida: «Guardar igual» manda aceptar_boleta_repetida y conserva la aceptación del número', async () => {
    await conLectura()
    let n = 0
    const cliente = clienteCon(async (p) => {
      if (++n === 1) throw new ErrorApi('boleta_repetida', 'Esa misma foto ya se cargó como compra. Confirmá si es otra compra.', 409)
      return compraDe(p)
    })
    await confirmarBoleta(cliente, 'numero')
    expect(boletaEnCurso.avisoGuardar).toMatchObject({ tipo: 'boleta_repetida' })
    await confirmarBoleta(cliente, 'foto')
    const b = cliente.confirmar.mock.calls[1][0] as Pedido
    expect(b.aceptar_boleta_repetida).toBe(true)
    expect(b.aceptar_numero_repetido).toBe(true)
  })

  it.each([
    [410, 'boleta_vencida', 'Pasaron más de 24 horas desde que leíste la boleta. Leela de nuevo.', 'vencida'],
    [404, 'boleta_no_existe', 'Esa boleta no existe. Leela de nuevo.', 'vencida'],
    [409, 'boleta_ya_cargada', 'Esa boleta ya se cargó como compra.', 'ya_cargada'],
    [400, 'datos_invalidos', 'Revisá los datos.', 'error'],
  ])('%i %s: aviso %s con el mensaje del backend', async (estado, codigo, mensaje, tipo) => {
    await conLectura()
    await confirmarBoleta(clienteCon(async () => {
      throw new ErrorApi(codigo, mensaje, estado)
    }))
    expect(boletaEnCurso.avisoGuardar).toEqual({ tipo, mensaje })
    expect(boletaEnCurso.estado).not.toBeNull()
  })

  it('sin tildadas no manda nada y muestra el texto de la revisión', async () => {
    await conLectura()
    boletaEnCurso.estado!.lineas.forEach((l) => (l.tildada = false))
    const cliente = clienteCon(async (p) => compraDe(p))
    await confirmarBoleta(cliente)
    expect(cliente.confirmar).not.toHaveBeenCalled()
    expect(boletaEnCurso.avisoGuardar).toEqual({ tipo: 'error', mensaje: 'Tildá al menos un producto.' })
  })

  it('no se descarta ni se vuelve a leer con un guardado en vuelo', async () => {
    await conLectura()
    let soltar!: () => void
    const espera = new Promise<void>((r) => (soltar = r))
    const cliente = clienteCon(async (p) => {
      await espera
      return compraDe(p)
    })
    const a = confirmarBoleta(cliente)
    descartarBoleta()
    expect(boletaEnCurso.estado).not.toBeNull()
    soltar()
    await a
    expect(boletaEnCurso.guardadaId).toBe(90)
  })
})


describe('abrirLectura (RF-83: la compra a revisar que dejó el asistente)', () => {
  const pendiente = () => ({ ...fixture.lectura, lectura_id: 5, leida_en: '2026-12-18T10:00:00Z', vence_en: '2026-12-19T10:00:00Z' })
  const clienteCon = (cuerpo: unknown, estado: number) =>
    crearClienteBoleta(crearApi({ fetch: (async () => new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })) as unknown as typeof fetch }))

  it('200: arma la revisión con la clave de esta lectura y guarda cuándo vence', async () => {
    await abrirLectura(clienteCon(pendiente(), 200), 5)
    expect(boletaEnCurso.estado).not.toBeNull()
    expect(boletaEnCurso.lecturaId).toBe(5)
    expect(boletaEnCurso.venceEn).toBe('2026-12-19T10:00:00Z')
    expect(boletaEnCurso.estado?.claveSolicitud).toBe(boletaEnCurso.claveSolicitud)
    expect(boletaEnCurso.error).toBeNull()
  })
  it('la misma lectura ya abierta no se vuelve a pedir ni pisa lo editado', async () => {
    await abrirLectura(clienteCon(pendiente(), 200), 5)
    const e = boletaEnCurso.estado
    const cliente = { lectura: vi.fn() } as unknown as ClienteBoleta
    await abrirLectura(cliente, 5)
    expect(cliente.lectura).not.toHaveBeenCalled()
    expect(boletaEnCurso.estado).toBe(e)
  })
  it('410: sin revisión y con el aviso de vencida', async () => {
    await abrirLectura(clienteCon({ error: { codigo: 'boleta_vencida', mensaje: 'Pasaron más de 24 horas.' } }, 410), 5)
    expect(boletaEnCurso.estado).toBeNull()
    expect(boletaEnCurso.error?.codigo).toBe('boleta_vencida')
  })
  it('409: aviso de ya cargada con el id de la compra', async () => {
    await abrirLectura(clienteCon({ error: { codigo: 'boleta_ya_cargada', mensaje: 'Esa boleta ya se cargó como compra.' }, compra_id: 41 }, 409), 5)
    expect(boletaEnCurso.estado).toBeNull()
    expect(boletaEnCurso.error?.codigo).toBe('boleta_ya_cargada')
    expect(boletaEnCurso.error?.compraId).toBe(41)
  })
})

describe('prepararBoleta (RF-78, RF-41: la hoja de una compra encargada)', () => {
  const lectura = () => crearClienteBoleta(crearApi({ fetch: (async () => new Response(JSON.stringify(fixture.lectura), { status: 200, headers: { 'Content-Type': 'application/json' } })) as unknown as typeof fetch }))
  const foto = (pedido?: { id: number; proveedorId: number }) => ({ blob: new Blob([new Uint8Array([1])], { type: 'image/png' }), nombre: 'Boleta de Ana', vista: 'data:image/png;base64,AA==', pedido })

  it('deja la foto y el proveedor sin leer, y al leer la compra queda en ese pedido', async () => {
    expect(prepararBoleta(foto({ id: 41, proveedorId: 7 }), 7)).toBe(true)
    expect([boletaEnCurso.leyendo, boletaEnCurso.estado, boletaEnCurso.proveedorId]).toEqual([false, null, 7])
    await leerBoleta(lectura())
    expect(boletaEnCurso.estado?.pedidoId).toBe(41)
  })

  it('leída para otro proveedor, no queda en el pedido', async () => {
    prepararBoleta(foto({ id: 41, proveedorId: 8 }), 7)
    await leerBoleta(lectura())
    expect(boletaEnCurso.estado?.pedidoId).toBeNull()
  })

  it('con una lectura en curso no la pisa', () => {
    boletaEnCurso.leyendo = true
    expect(prepararBoleta(foto({ id: 41, proveedorId: 7 }), 7)).toBe(false)
    expect(boletaEnCurso.foto).toBeNull()
    boletaEnCurso.leyendo = false
  })

  it('no pisa una boleta sin terminar', async () => {
    await conLectura()
    const antes = boletaEnCurso.estado
    expect(prepararBoleta(foto({ id: 41, proveedorId: 7 }), 7)).toBe(false)
    expect(boletaEnCurso.estado).toBe(antes)
    expect(boletaEnCurso.foto?.nombre).toBe('b.png')
  })
})
