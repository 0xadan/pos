// Modelo «Lista de todas» de «Carteles de oferta» (RF-16, ADR 0068; antes el botón «Imprimir lista de ofertas»): un
// ticket largo con todas las ofertas vigentes para la Epson de 80 mm. Es un modelo más de la galería: al elegirlo, la
// vista previa muestra la lista y el botón principal dice «Imprimir la lista». Se pide la lista al elegirlo y de nuevo
// al imprimir, y se imprime sin `oferta_id` con la `version` de la lista.
import { tick } from 'svelte'
import type { ClienteCarteles, Partes } from './cartelesApi'
import { medidasDeSvg, svgAPng } from './cartelesImprimir'
import { clasificarErrorImprimir, PIE_VACIO, pieDeCartel, type PieCartelEstado } from './cartelesModal'
import { tamanoDestino } from './cartelesModelos'

export class ModoLista {
  activa = $state(false)
  lista = $state<Partes[]>([])
  pie = $state<PieCartelEstado>(PIE_VACIO)
  cargando = $state(false)
  ocupado = $state(false)
  apagado = $state(false)
  /** El contenedor de la vista previa (lo pone `VistaLista`). */
  contenedor: HTMLElement | undefined = undefined

  readonly #api: ClienteCarteles
  readonly #alImprimir: (() => void) | undefined

  constructor(api: ClienteCarteles, alImprimir?: () => void) {
    this.#api = api
    this.#alImprimir = alImprimir
  }

  get puedeImprimir(): boolean {
    return this.activa && !this.ocupado && !this.apagado && !this.cargando && this.lista.length > 0
  }

  elegir(): void {
    if (this.activa) return
    this.activa = true
    this.pie = PIE_VACIO
    void this.cargar()
  }

  salir(): void {
    if (!this.activa) return
    this.activa = false
    this.pie = PIE_VACIO
  }

  async cargar(): Promise<void> {
    this.cargando = true
    try {
      const l = await this.#api.vigentes()
      this.lista = l.carteles
      if (l.carteles.length === 0) this.pie = { tipo: 'error', mensaje: 'No hay ofertas vigentes.' }
    } catch (e) {
      this.lista = []
      this.pie = { tipo: 'error', mensaje: clasificarErrorImprimir(e).mensaje }
    } finally {
      this.cargando = false
    }
  }

  async imprimir(): Promise<void> {
    if (this.ocupado || this.apagado) return
    this.ocupado = true
    this.pie = PIE_VACIO
    try {
      const l = await this.#api.vigentes()
      this.lista = l.carteles
      if (l.carteles.length === 0) {
        this.pie = { tipo: 'error', mensaje: 'No hay ofertas vigentes.' }
        return
      }
      if (l.version === undefined) {
        this.pie = { tipo: 'error', mensaje: 'Algo falló. Probá de nuevo.' }
        return
      }
      await tick()
      const svg = this.contenedor?.querySelector('svg')
      if (!svg) throw new Error('No se dibujó la lista.')
      const tamano = tamanoDestino({ tipo: 'epson', ...medidasDeSvg(svg), sinGirar: true })
      if (tamano.error !== null) {
        this.pie = { tipo: 'error', mensaje: tamano.error }
        return
      }
      const png = await svgAPng(svg, tamano)
      this.pie = pieDeCartel(await this.#api.imprimir(png, { copias: 1, version: l.version }))
      this.#alImprimir?.()
    } catch (e) {
      const r = clasificarErrorImprimir(e)
      this.pie = { tipo: 'error', mensaje: r.mensaje }
      if (r.apagaImprimir) this.apagado = true
    } finally {
      this.ocupado = false
    }
  }
}
