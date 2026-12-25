// Entrada de la caja: texto del campo Código y multiplicador N*, genérico con importe, pesable y alta
// rápida de producto con sus categorías (RF-12, RF-63, RN-15, CP-02, CP-40). T-DIS-01 Tanda 4c.
// Es una fábrica: se instancia UNA vez en CajaPC.svelte. Se usa el objeto devuelto con sus getters;
// nunca se desestructura. El campo Código (`bind:this`) y el foco quedan en la vista: entran por `deps`.
import { MENSAJE_GENERICO } from '../lib/api'
import type { ProductoPanel } from '../lib/panel'
import type { CategoriaActiva, PedidoAgregarPesable } from '../lib/ticket'
import { esCaracterCodigoValido, esCodigoPLU, filtrarEntradaCodigo, parsearEntradaCodigo } from '../teclado/caja'
import {
  AVISO_PESABLE_SIN_PRECIO,
  categoriaPorDefecto,
  mensajeErrorApi,
  multiplicadorTipeado,
  precioKgValido,
  validarAltaRapida,
  validarImporteGenerico,
} from '../lib/entradaCajaPuro'
import type { ModalesCaja } from './modalesCaja.svelte'
import { operador } from './operador.svelte'
import { clientePanel } from './panel.svelte'
import { clienteTicket, ticket } from './ticket.svelte'
import { productoRapidoExtras } from './productoRapidoExtras.svelte'

export interface PesablePendiente {
  productoId: number
  nombre: string
  plu: number | null
  precioKgCentavos: number
  /** Precio por kilo de la oferta vigente; null sin oferta (propuesta 0130). */
  precioOfertaCentavos?: number | null
  rubroNombre: string
  /** Gramos con los que arranca el recuadro (complemento de una venta cruzada, RF-84). */
  gramosIniciales?: number
}

export interface DepsEntradaCaja {
  audio: { error(): void }
  modales: ModalesCaja
  /** Foco en Código (o Buscar) solo si no hay modal. */
  enfocarCampo(): void
}

export function crearEntradaCaja(deps: DepsEntradaCaja) {
  const { audio, modales } = deps

  let entradaCodigo = $state('')

  let genericoPendiente: string | null = $state(null)
  let genericoNombre: string | null = $state(null)
  let genericoTexto = $state('')
  let genericoError: string | null = $state(null)
  /** Multiplicador con que se abrió el importe libre: el campo Cantidad lo cambia y cancelar lo repone. */
  let multiplicadorAlAbrir = 1

  let pesablePendiente: PesablePendiente | null = $state(null)
  let pesableError: string | null = $state(null)

  let modalRapidoAbierto = $state(false)
  let rapidoCodigo = $state('')
  let rapidoNombre = $state('')
  let rapidoPrecio = $state('')
  let rapidoCategoriaId: number | null = $state(null)
  let rapidoMarca = $state('')
  let rapidoCosto = $state('')
  let rapidoError: string | null = $state(null)
  let categorias = $state<CategoriaActiva[]>([])
  let cargandoCategorias = $state(false)

  function abrirGenerico(codigo: string, nombre: string | null): void {
    genericoPendiente = codigo
    genericoNombre = nombre
    genericoTexto = ''
    genericoError = null
    multiplicadorAlAbrir = ticket.estado.multiplicador
  }

  /** Rechaza un pesable sin precio por kilo (suena error y avisa). true = se rechazó. */
  function rechazarPesableSinPrecio(precioKgCentavos: number | null): boolean {
    if (precioKgValido(precioKgCentavos)) return false
    audio.error()
    modales.avisoCaja = AVISO_PESABLE_SIN_PRECIO
    return true
  }

  /** Abre el recuadro del pesable; validar antes el precio con `rechazarPesableSinPrecio`. */
  function abrirPesable(p: Omit<PesablePendiente, 'precioKgCentavos'> & { precioKgCentavos: number | null }): void {
    pesablePendiente = {
      productoId: p.productoId,
      nombre: p.nombre,
      plu: p.plu,
      precioKgCentavos: p.precioKgCentavos ?? 0,
      precioOfertaCentavos: p.precioOfertaCentavos ?? null,
      rubroNombre: p.rubroNombre,
      ...(p.gramosIniciales !== undefined ? { gramosIniciales: p.gramosIniciales } : {}),
    }
    pesableError = null
  }

  /**
   * El panel guarda los precios de cuando se cargó: al abrir el recuadro se pide el que rige ahora, por si una oferta
   * empezó o terminó. Si no se puede, sigue el del botón; el importe final siempre lo pone el backend.
   */
  async function actualizarPrecioPesable(productoId: number, plu: number | null): Promise<void> {
    if (plu === null || !esCodigoPLU(String(plu))) return
    const p = await clientePanel.consultarCodigo(String(plu)).catch(() => null)
    if (p === null || p.productoId !== productoId || p.tipo !== 'PESABLE' || !precioKgValido(p.precioKgCentavos)) return
    if (pesablePendiente?.productoId !== productoId) return
    pesablePendiente = { ...pesablePendiente, precioKgCentavos: p.precioKgCentavos ?? 0, precioOfertaCentavos: p.precioOfertaCentavos ?? null }
  }

  async function enviarCodigoActual(): Promise<void> {
    const entrada = entradaCodigo.trim()
    if (entrada === '' || ticket.estado.enviando) return
    const parsed = parsearEntradaCodigo(entrada)
    if (parsed !== null && (parsed.esGenerico || parsed.esPLU)) {
      const res = await ticket.consultarCodigo(entrada)
      if (modales.abierto) return // mientras consultaba se abrió otro modal: no se apila otro
      if (res.tipo === 'generico') {
        abrirGenerico(res.producto.codigoGenerico ?? parsed.codigo, res.producto.nombre)
        entradaCodigo = ''
      } else if (res.tipo === 'pesable') {
        if (!rechazarPesableSinPrecio(res.producto.precioKgCentavos)) abrirPesable(res.producto)
        entradaCodigo = ''
      } else if (res.tipo === 'aviso' || res.tipo === 'error') {
        entradaCodigo = ''
      }
      return
    }

    const res = await ticket.escanear(entrada, 'teclado')
    if (res === 'pedir_importe' && parsed !== null) {
      if (modales.abierto) return
      abrirGenerico(parsed.codigo, null)
      entradaCodigo = ''
    } else if (res === 'agregado' || res === 'inexistente' || res === 'aviso') {
      entradaCodigo = ''
    }
  }

  function cerrarModalGenerico(): void {
    if (ticket.estado.enviando) return
    if (genericoPendiente !== null && ticket.estado.multiplicador !== multiplicadorAlAbrir) {
      ticket.fijarMultiplicador(multiplicadorAlAbrir)
    }
    genericoPendiente = null
    genericoNombre = null
    genericoError = null
  }

  async function confirmarGenerico(): Promise<void> {
    if (genericoPendiente === null || ticket.estado.enviando) return
    const v = validarImporteGenerico(genericoTexto)
    if (!v.ok) {
      genericoError = v.mensaje
      return
    }
    genericoError = null
    const res = await ticket.escanear(genericoPendiente, 'teclado', v.centavos)
    if (res === 'agregado' || res === 'inexistente') {
      genericoPendiente = null
      genericoNombre = null
      genericoTexto = ''
    } else {
      if (res === 'aviso') multiplicadorAlAbrir = ticket.estado.multiplicador // la caja ya lo soltó: cancelar no lo revive
      genericoError = ticket.estado.error ?? ticket.estado.aviso ?? MENSAJE_GENERICO
    }
  }

  function cerrarModalPesable(): void {
    if (ticket.estado.enviando) return
    pesablePendiente = null
    pesableError = null
  }

  async function confirmarPesable(pedido: PedidoAgregarPesable): Promise<void> {
    if (ticket.estado.enviando) return
    pesableError = null
    const ok = await ticket.agregarPesable(pedido)
    if (ok) {
      pesablePendiente = null
      pesableError = null
    } else {
      pesableError = ticket.estado.error ?? MENSAJE_GENERICO
    }
  }

  function alElegirProductoPanel(prod: ProductoPanel): void {
    if (!prod.activo || ticket.estado.enviando) return
    if (prod.tipo === 'PESABLE') {
      if (ticket.estado.multiplicador > 1) {
        ticket.rechazarMultiplicadorPesable()
        deps.enfocarCampo()
        return
      }
      if (rechazarPesableSinPrecio(prod.precioKgCentavos)) {
        deps.enfocarCampo()
        return
      }
      abrirPesable(prod)
      void actualizarPrecioPesable(prod.productoId, prod.plu)
      return
    }
    if (prod.tipo === 'PRECIO_LIBRE') {
      if (prod.codigoGenerico === null) return
      abrirGenerico(prod.codigoGenerico, prod.nombre)
      return
    }
    void ticket.agregarProductoPanel(prod.productoId).finally(() => deps.enfocarCampo())
  }

  async function cargarCategoriasParaRapido(): Promise<void> {
    if (categorias.length > 0 || cargandoCategorias) return
    cargandoCategorias = true
    try {
      categorias = await clienteTicket.listarCategoriasActivas()
      const general = categoriaPorDefecto(categorias)
      if (rapidoCategoriaId === null && general !== null) rapidoCategoriaId = general
    } catch (e) {
      rapidoError = mensajeErrorApi(e)
    } finally {
      cargandoCategorias = false
    }
  }

  function abrirModalRapido(): void {
    rapidoCodigo = ticket.estado.codigoInexistente ?? ''
    rapidoNombre = ''
    rapidoPrecio = ''
    rapidoMarca = ''
    rapidoCosto = ''
    rapidoError = null
    productoRapidoExtras.limpiar()
    rapidoCategoriaId = categoriaPorDefecto(categorias)
    modalRapidoAbierto = true
    void cargarCategoriasParaRapido()
  }

  function cerrarModalRapido(): void {
    if (ticket.estado.enviando) return
    modalRapidoAbierto = false
    rapidoError = null
  }

  async function confirmarProductoRapido(): Promise<void> {
    if (ticket.estado.enviando) return
    const v = validarAltaRapida({
      codigo: rapidoCodigo,
      nombre: rapidoNombre,
      precio: rapidoPrecio,
      categoriaId: rapidoCategoriaId,
      marca: rapidoMarca,
      costo: rapidoCosto,
    }, operador.estado.rol === 'DUENO')
    if (!v.ok) {
      rapidoError = v.mensaje
      return
    }
    rapidoError = null
    // IVA del costo y grupo de precio (solo el Dueño; los elige la ventana).
    const extras = operador.estado.rol === 'DUENO' ? productoRapidoExtras.pedido(v.pedido.costoCentavos ?? 0) : {}
    const ok = await ticket.crearProductoRapido({ ...v.pedido, ...extras })
    if (ok) {
      modalRapidoAbierto = false
      rapidoError = null
    } else {
      rapidoError = ticket.estado.error ?? MENSAJE_GENERICO
    }
  }

  function limpiarTodoEntrada(): void {
    entradaCodigo = ''
    ticket.limpiarEntrada()
    deps.enfocarCampo()
  }

  function alTeclearCodigo(ev: KeyboardEvent): void {
    if (!ev.ctrlKey && !ev.altKey && !ev.metaKey && ev.key.length === 1 && !esCaracterCodigoValido(ev.key)) {
      ev.preventDefault()
    }
  }

  function alEditarCodigo(ev: Event): void {
    const input = ev.currentTarget as HTMLInputElement
    const filtrado = filtrarEntradaCodigo(input.value)
    const mult = multiplicadorTipeado(filtrado)
    if (mult !== null) {
      ticket.fijarMultiplicador(mult)
      entradaCodigo = ''
      input.value = ''
      return
    }
    entradaCodigo = filtrado
    if (input.value !== filtrado) input.value = filtrado
  }

  return {
    get entradaCodigo() { return entradaCodigo },
    set entradaCodigo(v: string) { entradaCodigo = v },
    get genericoPendiente() { return genericoPendiente },
    get genericoNombre() { return genericoNombre },
    get genericoTexto() { return genericoTexto },
    set genericoTexto(v: string) { genericoTexto = v },
    get genericoError() { return genericoError },
    set genericoError(v: string | null) { genericoError = v },
    get pesablePendiente() { return pesablePendiente },
    get pesableError() { return pesableError },
    set pesableError(v: string | null) { pesableError = v },
    get modalRapidoAbierto() { return modalRapidoAbierto },
    get rapidoCodigo() { return rapidoCodigo },
    set rapidoCodigo(v: string) { rapidoCodigo = v },
    get rapidoNombre() { return rapidoNombre },
    set rapidoNombre(v: string) { rapidoNombre = v },
    get rapidoPrecio() { return rapidoPrecio },
    set rapidoPrecio(v: string) { rapidoPrecio = v },
    get rapidoCategoriaId() { return rapidoCategoriaId },
    set rapidoCategoriaId(v: number | null) { rapidoCategoriaId = v },
    get rapidoMarca() { return rapidoMarca },
    set rapidoMarca(v: string) { rapidoMarca = v },
    get rapidoCosto() { return rapidoCosto },
    set rapidoCosto(v: string) { rapidoCosto = v },
    get rapidoError() { return rapidoError },
    set rapidoError(v: string | null) { rapidoError = v },
    get categorias() { return categorias },
    get cargandoCategorias() { return cargandoCategorias },
    abrirGenerico,
    rechazarPesableSinPrecio,
    abrirPesable,
    enviarCodigoActual,
    cerrarModalGenerico,
    confirmarGenerico,
    cerrarModalPesable,
    confirmarPesable,
    alElegirProductoPanel,
    abrirModalRapido,
    cerrarModalRapido,
    confirmarProductoRapido,
    limpiarTodoEntrada,
    alTeclearCodigo,
    alEditarCodigo,
  }
}

export type EntradaCaja = ReturnType<typeof crearEntradaCaja>
