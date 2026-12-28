// Búsqueda de la caja (A/M/B, RF-01, RF-27): abrir, cerrar, elegir un resultado y agregarlo al ticket,
// más el cambio de pestaña del panel por tecla. Es la lógica que antes vivía en CajaPC.svelte,
// movida sin cambios (T-DIS-01 Tanda 4d). El foco y las refs (`bind:this`) siguen en la vista.
import type { FilaBusqueda, TipoBusqueda } from '../lib/busqueda'
import { pestanaDeAccion } from '../teclado/caja'
import { accionPara, idDeEvento } from '../teclado/mapa'
import { busqueda as buscador } from './busqueda.svelte'
import type { EntradaCaja } from './entradaCaja.svelte'
import { panel } from './panel.svelte'
import { teclado } from './teclado.svelte'
import { ticket } from './ticket.svelte'

const TIPO_BUSQUEDA: Readonly<Record<string, TipoBusqueda>> = {
  buscar_articulo: 'articulo',
  buscar_nombre: 'nombre',
  buscar_referencia: 'referencia',
}

export interface DepsBusquedaCaja {
  audio: { error(): void }
  entrada: EntradaCaja
  /** Foco en Código (o Buscar) solo si no hay modal. */
  enfocarCampo(): void
  /** Hay un modal abierto o una operación de espera en curso: «Buscar por nombre» no abre. */
  bloqueado(): boolean
  /** Sin turno abierto: se busca y se mira, sin agregar (RF-20). */
  soloLectura(): boolean
}

export function crearBusquedaCaja(deps: DepsBusquedaCaja) {
  const { audio, entrada, enfocarCampo } = deps
  const busquedaAbierta = (): boolean => buscador.estado.tipo !== null

  function abrirBusqueda(ev: KeyboardEvent): void {
    const mapa = teclado.estado.mapa
    const acc = mapa ? accionPara(mapa, idDeEvento(ev), 'escaneo') : null
    const tipo = acc ? TIPO_BUSQUEDA[acc] : undefined
    if (tipo === undefined) return
    buscador.abrir(tipo)
  }

  function cerrarBusqueda(): void {
    buscador.cerrar()
  }

  // Botón «Buscar» (ADR 0028; lienzo, T-DIS-05): abre la búsqueda de artículo
  // (nombre, marca, referencia o código) como la tecla A, para usarla sin teclado.
  function abrirBusquedaPorNombre(): void {
    if (deps.bloqueado() || busquedaAbierta()) return
    buscador.abrir('articulo')
  }

  // Enter en Búsqueda (RF-01, RF-27): espera la búsqueda pendiente y agrega la
  // fila resaltada. Sin resultados: sonido de error y la búsqueda sigue; Enter
  // no crea nada (el Dueño tiene el botón «Crear producto» del panel, U-084).
  async function elegirResultado(): Promise<void> {
    const habiaError = buscador.estado.error !== null
    const fila = await buscador.elegir()
    if (fila === null) {
      // Esc mientras esperaba la respuesta: no es un error (revisión F4).
      if (buscador.estado.tipo === null) return
      // Enter con la búsqueda en error la relanza; si volvió con filas, se ven.
      if (habiaError && buscador.estado.error === null && buscador.estado.resultados.length > 0) return
      audio.error()
      return
    }
    await agregarFila(fila)
  }

  async function elegirResultadoPorIndice(indice: number): Promise<void> {
    buscador.seleccionar(indice)
    const fila = buscador.estado.resultados[indice]
    if (fila !== undefined) await agregarFila(fila)
  }

  /**
   * Agrega una fila de la búsqueda (hueco 10 y 11). NORMAL: si se agrega, la
   * búsqueda se cierra; si falla, queda abierta con el error. Con el código
   * exacto de un pack, va como un código tecleado (RF-34). PESABLE y
   * PRECIO_LIBRE cierran la búsqueda y abren su recuadro. El N* pendiente se
   * conserva (RF-60).
   */
  async function agregarFila(f: FilaBusqueda): Promise<void> {
    if (ticket.estado.enviando) return
    if (deps.soloLectura()) {
      audio.error()
      return
    }
    if (f.tipo === 'PESABLE') {
      if (ticket.estado.multiplicador > 1) {
        ticket.rechazarMultiplicadorPesable()
        return
      }
      if (entrada.rechazarPesableSinPrecio(f.precioKgCentavos)) return
      cerrarBusqueda()
      entrada.abrirPesable(f)
      return
    }
    if (f.tipo === 'PRECIO_LIBRE') {
      if (f.codigoGenerico === null) {
        audio.error()
        return
      }
      cerrarBusqueda()
      entrada.abrirGenerico(f.codigoGenerico, f.nombre)
      return
    }
    const ok =
      f.codigoExacto && f.codigo !== null
        ? (await ticket.escanear(f.codigo, 'teclado')) === 'agregado'
        : await ticket.agregarProductoPanel(f.productoId)
    if (ok) cerrarBusqueda()
    enfocarCampo()
  }

  function cambiarPestanaDesdeTecla(ev: KeyboardEvent): void {
    const mapa = teclado.estado.mapa
    const acc = mapa ? accionPara(mapa, idDeEvento(ev), 'escaneo') : null
    const idx = acc ? pestanaDeAccion(acc) : null
    if (idx !== null) {
      panel.seleccionarPestana(idx)
      enfocarCampo()
    }
  }

  return {
    abrirBusqueda,
    cerrarBusqueda,
    abrirBusquedaPorNombre,
    elegirResultado,
    elegirResultadoPorIndice,
    cambiarPestanaDesdeTecla,
  }
}

export type BusquedaCaja = ReturnType<typeof crearBusquedaCaja>
