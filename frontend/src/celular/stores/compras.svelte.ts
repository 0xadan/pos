// Las compras que le encargaron a quien está adentro (RF-78, CP-106, CP-107). Las reglas:
// 1. Quedan en el celular: se hacen sin conexión y siguen ahí si se cierra la app.
// 2. Cada respuesta va primero a la cola (RN-29) y después a la pantalla: si no se pudo guardar, falla y se dice.
// 3. Son de quien compra: al entrar otra persona se borran del celular. Lo que falta subir sigue en la cola.
import { aplicarAnotacion, combinar, gastado, leerCompra, olvidarAnotacion, sinResponder, type Compra, type CompraCruda, type RenglonCompra, type Resultado } from '../lib/compra'
import type { Anotacion } from '../lib/anotaciones'
import type { ApiCelular, Operador } from '../lib/apiCelular'
import type { AlmacenCompras } from '../lib/comprasIDB'
import type { Anotaciones } from './anotaciones.svelte'

/** Una lista de compras por una conexión lenta. */
const ESPERA_MS = 30_000

export interface NuevaRespuesta {
  resultado: Resultado
  /** Milésimas; sin ella, no se llevó. */
  cantidad?: number
  porBulto?: number
  precioBulto?: number | null
  reemplazo?: { id: number; nombre: string }
}

export function crearCompras(op: { api: Pick<ApiCelular, 'pedir'>; almacen: AlmacenCompras; anotaciones: Pick<Anotaciones, 'anotar' | 'todas'> }) {
  let lista = $state.raw<Compra[]>([])
  let lectura: Promise<void> = Promise.resolve()
  let escritura: Promise<void> = Promise.resolve()
  /** Cambia con la persona: lo que se pidió para otra no se guarda. */
  let generacion = 0
  let quien: number | null = null
  let leida = $state(false)
  let ultima = 0
  let enVuelo: Promise<void> | null = null

  function poner(cs: Compra[]): void {
    lista = cs
    // Si no se puede guardar anda igual hasta cerrar la app, y las respuestas ya están en la cola.
    escritura = escritura.then(() => op.almacen.guardar(cs)).catch(() => {})
  }
  const cola = (): readonly Anotacion[] => op.anotaciones.todas
  const una = (id: number): Compra => {
    const c = lista.find((x) => x.id === id)
    if (c === undefined) throw new Error('la compra ya no está')
    return c
  }

  async function anotar(c: Compra, n: Omit<Parameters<Anotaciones['anotar']>[0], 'quien'>): Promise<void> {
    const clave = await op.anotaciones.anotar({ ...n, quien: { id: c.compradorId, nombre: c.comprador } })
    const a = cola().find((x) => x.clave === clave)
    if (a === undefined) return // ya subió: vuelve con la próxima bajada
    poner(lista.map((x) => (x.id !== c.id ? x : a.tipo === 'COMPRA_FOTO' ? { ...x, fotos: x.fotos + 1 } : aplicarAnotacion(x, a))))
  }

  function responder(compraId: number, r: RenglonCompra, n: NuevaRespuesta, siguen = false): Promise<void> {
    const c = una(compraId)
    return anotar(c, {
      tipo: 'COMPRA_RESPUESTA',
      nombre: r.nombre,
      siguen,
      reemplazo: n.reemplazo?.nombre,
      datos: {
        pedido_id: c.id,
        item_id: r.id,
        resultado: n.resultado,
        cantidad_milesimas: n.cantidad ?? 0,
        unidades_por_bulto: n.porBulto ?? r.porBulto,
        ...(n.precioBulto == null ? {} : { precio_bulto_centavos: n.precioBulto }),
        ...(n.reemplazo === undefined ? {} : { reemplazo_producto_id: n.reemplazo.id }),
      },
    })
  }

  async function bajar(mia: number): Promise<void> {
    await lectura
    const { compras } = await op.api.pedir<{ compras: CompraCruda[] }>('GET', '/api/celular/copia/compras', undefined, { esperaMs: ESPERA_MS })
    if (mia === generacion) poner(combinar(compras.map(leerCompra), lista, cola()))
  }

  return {
    /** Las que faltan hacer, la más vieja primero. */
    get lista(): Compra[] {
      return lista.filter((c) => !c.terminada).sort((a, b) => a.mandadoEn.localeCompare(b.mandadoEn))
    },
    /** Ya se leyó lo guardado. */
    get leida(): boolean {
      return leida
    },
    ver: (id: number): Compra | null => lista.find((c) => c.id === id) ?? null,

    /** Al abrir la app, después de leer la cola. */
    abrir(cola_: Promise<void>): Promise<void> {
      lectura = Promise.all([op.almacen.leer().catch(() => []), cola_]).then(([l]) => {
        // Lo que haga salir o cambiar de persona mientras se lee corre después de esto.
        if (l.length > 0) lista = combinar(l, l, cola())
        // Ya se sabía quién está antes de empezar a leer.
        if (quien !== null && lista.some((c) => c.compradorId !== quien)) poner(lista.filter((c) => c.compradorId === quien))
        leida = true
      })
      return lectura
    },
    /** Quién está adentro. null: nadie (sin conexión sigue la compra del último). */
    fijarOperador(o: Operador | null): void {
      if (o === null) return
      const id = o.compras === true ? o.usuarioId : -1
      if (id === quien) return
      quien = id
      generacion++
      enVuelo = null
      void lectura.then(() => {
        const mias = lista.filter((c) => c.compradorId === id)
        if (mias.length !== lista.length) poner(mias)
      })
    },
    /** Se fue, o el celular se dio de baja: no queda ninguna acá. Lo respondido sigue en la cola. */
    salio(): void {
      quien = null
      generacion++
      enVuelo = null
      // Aunque no haya nada a la vista: puede haber quedado guardado.
      void lectura.then(() => poner([]))
    },
    /** No tira: si no se puede, queda lo que había. `minimo`: ms desde la anterior. */
    actualizar(minimo = 0): Promise<void> {
      if (quien === null || quien < 0 || Date.now() - ultima < minimo) return Promise.resolve()
      if (enVuelo !== null) return enVuelo
      ultima = Date.now()
      const fin: Promise<void> = bajar(generacion)
        .catch(() => {})
        .finally(() => {
          if (enVuelo === fin) enVuelo = null
        })
      enVuelo = fin
      return fin
    },

    responder,
    /** «Marcar como «No había»» lo que falta. */
    async faltantesNoHabia(compraId: number): Promise<void> {
      const faltan = sinResponder(una(compraId))
      for (const [i, r] of faltan.entries()) await responder(compraId, r, { resultado: 'NO_HABIA' }, i < faltan.length - 1)
    },
    terminar(compraId: number): Promise<void> {
      const c = una(compraId)
      return anotar(c, { tipo: 'COMPRA_TERMINADA', nombre: c.proveedor, datos: { pedido_id: c.id, gastado_centavos: gastado(c) } })
    },
    sacarFoto(compraId: number, foto: Blob): Promise<void> {
      const c = una(compraId)
      return anotar(c, { tipo: 'COMPRA_FOTO', nombre: c.proveedor, datos: { pedido_id: c.id }, foto })
    },
    /** Una rechazada que se descartó en «Datos en el celular». */
    alDescartar(a: Anotacion): void {
      if (lista.some((c) => c.id === a.datos.pedido_id)) poner(lista.map((c) => olvidarAnotacion(c, a)))
    },
  }
}

export type Compras = ReturnType<typeof crearCompras>
