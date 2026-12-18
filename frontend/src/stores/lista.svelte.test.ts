// RF-17, CU-03, RN-24, CP-54: la lista en curso. Un solo pedido en vuelo, clave por lectura que no cambia en los
// reintentos, un caso por código de error de leer y de confirmar, y el bloqueo ante un doble clic. Plan T-PC6-01,
// tanda 1. Nunca la IA real: el cliente es falso.
import { beforeEach, describe, expect, it, vi } from 'vitest'
import fixture from '../lib/fixtures/listaLectura.json'
import { crearApi } from '../lib/api'
import { tildar } from '../lib/lista'
import { crearClienteListas, type ClienteListas } from '../lib/listasApi'
import { MENSAJE_LISTA_INVALIDA, MENSAJE_LISTA_PESADA } from '../lib/listaVista'
import {
  cerrarAvisoGuardarLista,
  confirmarLista,
  consumirGuardadaLista,
  descartarLista,
  elegirProductoLista,
  errorDeArchivoLocal,
  leerLista,
  limpiarErrorDeLectura,
  listaEnCurso,
  listoLista,
} from './lista.svelte'

const clonar = <T>(v: T): T => JSON.parse(JSON.stringify(v)) as T

function apiDe(responder: (ruta: string) => Response) {
  const fetch = vi.fn(async (ruta: string) => responder(ruta))
  return { fetch, cliente: crearClienteListas(crearApi({ fetch: fetch as unknown as typeof globalThis.fetch })) }
}
const ok = (cuerpo: unknown, estado = 200): Response => new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
const fallo = (estado: number, codigo: string, mensaje: string): Response => ok({ error: { codigo, mensaje } }, estado)

async function conLectura(): Promise<void> {
  descartarLista()
  listaEnCurso.proveedorId = 7
  listaEnCurso.archivo = { blob: new Blob([new Uint8Array([1])], { type: 'application/pdf' }), nombre: 'lista.pdf' }
  await leerLista(apiDe(() => ok(fixture.lectura)).cliente)
}

beforeEach(() => {
  descartarLista()
  consumirGuardadaLista()
})

describe('leer', () => {
  it('arma la revisión con la clave de la lectura y la fecha de hoy', async () => {
    await conLectura()
    const b = listaEnCurso
    expect(b.estado).not.toBeNull()
    expect(b.claveSolicitud).toMatch(/^[0-9a-f-]{36}$/)
    expect(b.estado?.claveSolicitud).toBe(b.claveSolicitud)
    expect(b.estado?.vigenciaDesde).toMatch(/^\d{4}-\d{2}-\d{2}$/)
    expect(b.estado?.lineas.map((l) => l.tildada)).toEqual([true, true, false, false, false, false, false, false])
    expect(b.leyendo).toBe(false)
  })

  it('otra lectura nace con otra clave', async () => {
    await conLectura()
    const a = listaEnCurso.claveSolicitud
    await leerLista(apiDe(() => ok(fixture.lectura)).cliente)
    expect(listaEnCurso.claveSolicitud).not.toBe(a)
  })

  it('sin proveedor o sin archivo no pide nada', async () => {
    const { cliente, fetch } = apiDe(() => ok(fixture.lectura))
    await leerLista(cliente)
    listaEnCurso.proveedorId = 7
    await leerLista(cliente)
    expect(fetch).not.toHaveBeenCalled()
  })

  it('un doble clic manda un solo pedido', async () => {
    descartarLista()
    listaEnCurso.proveedorId = 7
    listaEnCurso.archivo = { blob: new Blob([new Uint8Array([1])]), nombre: 'l.pdf' }
    let soltar!: () => void
    const espera = new Promise<void>((r) => (soltar = r))
    const fetch = vi.fn(async () => {
      await espera
      return ok(fixture.lectura)
    })
    const cliente = crearClienteListas(crearApi({ fetch: fetch as unknown as typeof globalThis.fetch }))
    const a = leerLista(cliente)
    const b = leerLista(cliente)
    expect(listaEnCurso.leyendo).toBe(true)
    soltar()
    await Promise.all([a, b])
    expect(fetch).toHaveBeenCalledTimes(1)
  })

  // Un caso por código de error de leer: se guarda el texto de la API; qué se conserva lo fija claseErrorLeerLista.
  it.each([
    [400, 'datos_invalidos', 'Elegí el proveedor.', true],
    [400, 'lista_invalida', 'Ese archivo no se puede leer. Subí un PDF o una foto JPG o PNG.', false],
    [413, 'lista_muy_grande', 'El archivo es muy pesado (hasta 10 MB).', false],
    [409, 'padre_inactivo', 'El proveedor está dado de baja.', true],
    [409, 'ia_desactivada', 'La IA está desactivada.', true],
    [409, 'ia_sin_clave', 'Falta cargar la clave de la IA.', true],
    [409, 'ia_clave_danada', 'Volvé a cargar la clave de la IA.', true],
    [409, 'leyendo_lista', 'Ya se está leyendo una lista. Esperá que termine.', true],
    [429, 'tope_lecturas', 'Llegaste al tope de lecturas de listas de hoy.', true],
    [502, 'ia_clave_rechazada', 'La IA rechazó la clave. Revisala en Configuración.', true],
    [502, 'ia_respuesta_invalida', 'La IA contestó algo que no se entendió. Probá de nuevo.', true],
    [503, 'ia_no_disponible', 'No se pudo conectar con la IA. Probá más tarde.', true],
  ])('leer %i %s: guarda el texto de la API y %s', async (estado, codigo, mensaje, conservaArchivo) => {
    descartarLista()
    listaEnCurso.proveedorId = 7
    listaEnCurso.archivo = { blob: new Blob([new Uint8Array([1])]), nombre: 'l.pdf' }
    const { cliente, fetch } = apiDe(() => fallo(estado, codigo, mensaje))
    await leerLista(cliente)
    expect(listaEnCurso.error).toEqual({ codigo, mensaje })
    expect(listaEnCurso.lectura).toBeNull()
    expect(listaEnCurso.estado).toBeNull()
    expect(listaEnCurso.archivo !== null).toBe(conservaArchivo)
    expect(listaEnCurso.leyendo).toBe(false)
    expect(fetch).toHaveBeenCalledTimes(1)
  })

  it('una respuesta inválida (dato hostil) da el mensaje genérico', async () => {
    descartarLista()
    listaEnCurso.proveedorId = 7
    listaEnCurso.archivo = { blob: new Blob([new Uint8Array([1])]), nombre: 'l.pdf' }
    await leerLista(apiDe(() => ok({ lineas: 'x' })).cliente)
    expect(listaEnCurso.error?.codigo).toBe('error_interno')
    expect(listaEnCurso.estado).toBeNull()
  })

  it('el reintento manual lee de nuevo con el mismo botón y el mismo archivo', async () => {
    descartarLista()
    listaEnCurso.proveedorId = 7
    listaEnCurso.archivo = { blob: new Blob([new Uint8Array([1])]), nombre: 'l.pdf' }
    await leerLista(apiDe(() => fallo(503, 'ia_no_disponible', 'No se pudo conectar con la IA. Probá más tarde.')).cliente)
    expect(listaEnCurso.error).not.toBeNull()
    await leerLista(apiDe(() => ok(fixture.lectura)).cliente)
    expect(listaEnCurso.error).toBeNull()
    expect(listaEnCurso.estado).not.toBeNull()
  })

  it('errores del archivo detectados en el cliente: se descarta y no se manda nada', () => {
    listaEnCurso.archivo = { blob: new Blob([new Uint8Array([1])]), nombre: 'x.gif' }
    errorDeArchivoLocal('lista_invalida', MENSAJE_LISTA_INVALIDA)
    expect(listaEnCurso.archivo).toBeNull()
    expect(listaEnCurso.error).toEqual({ codigo: 'lista_invalida', mensaje: MENSAJE_LISTA_INVALIDA })
    errorDeArchivoLocal('lista_muy_grande', MENSAJE_LISTA_PESADA)
    expect(listaEnCurso.error?.mensaje).toBe(MENSAJE_LISTA_PESADA)
    limpiarErrorDeLectura()
    expect(listaEnCurso.error).toBeNull()
  })

  it('descartarLista borra todo, salvo con un pedido en vuelo', async () => {
    await conLectura()
    listaEnCurso.leyendo = true
    descartarLista()
    expect(listaEnCurso.estado).not.toBeNull()
    listaEnCurso.leyendo = false
    descartarLista()
    expect(listaEnCurso.estado).toBeNull()
    expect(listaEnCurso.proveedorId).toBeNull()
  })
})

describe('editar la revisión', () => {
  it('elegir producto y «Listo» actúan sobre la línea sin pedidos al servidor', async () => {
    await conLectura()
    elegirProductoLista(7, { id: 40, nombre: 'Mermelada BC 390', tipo: 'NORMAL' })
    expect(listoLista(7, { modo: 'PACK', costo: '22800', unidadesPorPack: '12' })).toEqual({ ok: true })
    expect(listaEnCurso.estado!.lineas[7]!.producto?.id).toBe(40)
    expect(listoLista(7, { modo: 'PACK', costo: '22800', unidadesPorPack: '0' }).ok).toBe(false)
  })

  it('sin lista en curso no hace nada', () => {
    expect(listoLista(0, { modo: 'UNIDAD', costo: '1', unidadesPorPack: '' })).toEqual({ ok: false, error: 'No hay lista para editar.' })
    elegirProductoLista(0, { id: 1, nombre: 'x', tipo: 'NORMAL' })
  })
})

async function guardarCon(responder: (ruta: string) => Response, aceptar?: 'repetida') {
  const api = apiDe(responder)
  await confirmarLista(api.cliente, aceptar)
  return api
}

describe('confirmar', () => {
  it('guarda: manda el pedido, vuelve a la comparación con la carga y descarta la revisión', async () => {
    await conLectura()
    const { fetch } = await guardarCon(() => ok(fixture.carga, 201))
    const [ruta, init] = fetch.mock.calls[0] as unknown as [string, RequestInit]
    expect(ruta).toBe('/api/compras/listas/confirmar')
    const cuerpo = JSON.parse(init.body as string)
    expect(cuerpo.lista_token).toBe('tok-lista-0123')
    expect(cuerpo.lineas).toHaveLength(2)
    expect(listaEnCurso.estado).toBeNull()
    expect(listaEnCurso.guardando).toBe(false)
    const g = consumirGuardadaLista()
    expect(g?.itemsGuardados).toBe(2)
    expect(consumirGuardadaLista()).toBeNull()
  })

  it('con aviso_archivo la carga lo trae para mostrarlo', async () => {
    await conLectura()
    const c = clonar(fixture.carga) as Record<string, unknown>
    c.aviso_archivo = 'La lista quedó guardada, pero el archivo no se pudo archivar.'
    await guardarCon(() => ok(c, 201))
    expect(consumirGuardadaLista()?.avisoArchivo).toBe('La lista quedó guardada, pero el archivo no se pudo archivar.')
  })

  it('un doble clic manda un solo pedido', async () => {
    await conLectura()
    let soltar!: () => void
    const espera = new Promise<void>((r) => (soltar = r))
    const fetch = vi.fn(async () => {
      await espera
      return ok(fixture.carga, 201)
    })
    const cliente: ClienteListas = crearClienteListas(crearApi({ fetch: fetch as unknown as typeof globalThis.fetch }))
    const a = confirmarLista(cliente)
    const b = confirmarLista(cliente)
    expect(listaEnCurso.guardando).toBe(true)
    soltar()
    await Promise.all([a, b])
    expect(fetch).toHaveBeenCalledTimes(1)
  })

  it('el reintento manual lleva la misma clave_solicitud y el mismo token', async () => {
    await conLectura()
    const clave = listaEnCurso.claveSolicitud
    const a = await guardarCon(() => fallo(503, 'error_interno', 'Algo falló. Probá de nuevo.'))
    const b = await guardarCon(() => ok(fixture.carga, 201))
    const claves = [a, b].map((x) => JSON.parse(((x.fetch.mock.calls[0] as unknown as [string, RequestInit])[1].body as string)).clave_solicitud)
    expect(claves).toEqual([clave, clave])
  })

  it('sin tildadas ni fecha válida no manda nada y avisa con el texto de la API', async () => {
    await conLectura()
    tildar(listaEnCurso.estado!, 0, false)
    tildar(listaEnCurso.estado!, 1, false)
    const a = await guardarCon(() => ok(fixture.carga, 201))
    expect(a.fetch).not.toHaveBeenCalled()
    expect(listaEnCurso.avisoGuardar).toEqual({ tipo: 'error', mensaje: 'Confirmá al menos un producto de la lista.' })
    tildar(listaEnCurso.estado!, 0)
    listaEnCurso.estado!.vigenciaDesde = '2999-01-01'
    const b = await guardarCon(() => ok(fixture.carga, 201))
    expect(b.fetch).not.toHaveBeenCalled()
    expect(listaEnCurso.avisoGuardar).toEqual({ tipo: 'error', mensaje: 'Elegí una fecha de vigencia válida.' })
  })

  // Un caso por código de error de confirmar (contrato y Parada 1): tipo de aviso y texto de la API.
  it.each([
    [400, 'datos_invalidos', 'Elegí una fecha de vigencia válida.', 'error'],
    [400, 'datos_invalidos', 'Esa lista se leyó para otro proveedor.', 'error'],
    [400, 'datos_invalidos', 'El costo por unidad queda en menos de un centavo. Revisá el pack.', 'error'],
    [409, 'padre_inactivo', 'El proveedor está dado de baja.', 'error'],
    [404, 'lista_no_existe', 'Esa lista no existe. Subila de nuevo.', 'vencida'],
    [410, 'lista_vencida', 'Pasaron más de 24 horas desde que leíste la lista. Subila de nuevo.', 'vencida'],
    [409, 'lista_ya_cargada', 'Esa lista ya se guardó.', 'ya_cargada'],
    [409, 'lista_repetida', 'Ese mismo archivo ya se cargó como lista. Confirmá si querés guardarlo de nuevo.', 'lista_repetida'],
    [409, 'clave_repetida', 'Esa solicitud ya se usó con otros datos.', 'error'],
    [409, 'ia_desactivada', 'La IA está desactivada.', 'error'],
    [0, 'sin_conexion', 'Sin conexión con el sistema.', 'error'],
  ])('confirmar %i %s: aviso «%s» de tipo %s', async (estado, codigo, mensaje, tipo) => {
    await conLectura()
    const { fetch } = await guardarCon(() => (estado === 0 ? Promise.reject(new TypeError('x')) as never : fallo(estado, codigo, mensaje)))
    expect(listaEnCurso.avisoGuardar).toEqual({ tipo, mensaje: expect.any(String) })
    if (estado !== 0) expect(listaEnCurso.avisoGuardar?.mensaje).toBe(mensaje)
    expect(listaEnCurso.estado).not.toBeNull() // la revisión se conserva para reintentar
    expect(listaEnCurso.guardando).toBe(false)
    expect(consumirGuardadaLista()).toBeNull()
    expect(fetch).toHaveBeenCalledTimes(1)
  })

  it('lista_repetida: «Guardar igual» manda aceptar_lista_repetida con la misma clave', async () => {
    await conLectura()
    const clave = listaEnCurso.claveSolicitud
    const a = await guardarCon(() => fallo(409, 'lista_repetida', 'Ese mismo archivo ya se cargó como lista. Confirmá si querés guardarlo de nuevo.'))
    expect(JSON.parse((a.fetch.mock.calls[0] as unknown as [string, RequestInit])[1].body as string).aceptar_lista_repetida).toBe(false)
    const b = await guardarCon(() => ok(fixture.carga, 201), 'repetida')
    const cuerpo = JSON.parse((b.fetch.mock.calls[0] as unknown as [string, RequestInit])[1].body as string)
    expect(cuerpo.aceptar_lista_repetida).toBe(true)
    expect(cuerpo.clave_solicitud).toBe(clave)
    expect(consumirGuardadaLista()).not.toBeNull()
  })

  it('«Volver» del modal cierra el aviso y no manda nada', async () => {
    await conLectura()
    await guardarCon(() => fallo(409, 'lista_repetida', 'x'))
    cerrarAvisoGuardarLista()
    expect(listaEnCurso.avisoGuardar).toBeNull()
  })

  it('no confirma mientras se lee ni sin revisión', async () => {
    descartarLista()
    const a = await guardarCon(() => ok(fixture.carga, 201))
    expect(a.fetch).not.toHaveBeenCalled()
  })
})
