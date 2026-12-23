<script lang="ts">
  // Columna derecha de la caja (C-Venta): productos rápidos por rubro y, al pie, «Cobros recibidos». Ningún
  // control toma el foco (RN-15).
  import type { PanelLateral, ProductoPanel } from '../../lib/panel'
  import type { MapaTeclas } from '../../teclado/mapa'
  import PanelGenericos from '../PanelGenericos.svelte'
  import BotonCobrosRecibidos from './BotonCobrosRecibidos.svelte'

  let {
    datos,
    mapa = null,
    cargando = false,
    error = null,
    pestanaActiva = 0,
    enviando = false,
    apagada = false,
    mostrarCobros,
    cobrosPendientes,
    cobrosResaltados = 0,
    cobrosDeshabilitado,
    onSeleccionarPestana,
    onElegirProducto,
    onReintentar,
    onAbrirCobros,
  }: {
    datos: PanelLateral | null
    mapa?: MapaTeclas | null
    cargando?: boolean
    error?: string | null
    pestanaActiva?: number
    enviando?: boolean
    /** Caja cerrada: los rápidos no se pueden usar. */
    apagada?: boolean
    mostrarCobros: boolean
    cobrosPendientes: number
    /** Cobros resaltados (los 15 s de RESALTE_MS): iluminan el botón. */
    cobrosResaltados?: number
    cobrosDeshabilitado: boolean
    onSeleccionarPestana: (indice: number) => void
    onElegirProducto: (producto: ProductoPanel) => void
    onReintentar: () => void
    onAbrirCobros: () => void
  } = $props()
</script>

<div class="flex min-h-0 w-73 shrink-0 flex-col overflow-hidden rounded-bloque border border-linea bg-superficie xl:w-120">
  <PanelGenericos
    {datos}
    {mapa}
    {cargando}
    {error}
    {pestanaActiva}
    enviando={enviando || apagada}
    {onSeleccionarPestana}
    {onElegirProducto}
    {onReintentar}
  />
  {#if apagada && datos === null}
    <p class="m-0 flex-1 px-4 py-6 text-center text-control text-tinta-suave">Los productos rápidos aparecen con el turno abierto.</p>
  {/if}
  {#if mostrarCobros}
    <BotonCobrosRecibidos pendientes={cobrosPendientes} resaltados={cobrosResaltados} deshabilitado={cobrosDeshabilitado} onAbrir={onAbrirCobros} />
  {/if}
</div>
