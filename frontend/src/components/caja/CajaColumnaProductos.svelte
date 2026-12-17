<script lang="ts">
  // Columna izquierda de la caja (T-DIS-07, estilo Almacén): código y «Buscar» con los avisos arriba
  // (snippet `cabecera`), píldoras por rubro y grilla de productos, y al pie la franja de pagos que no
  // pasaron por la caja. Solo arma el lugar: ningún control toma el foco (RN-15).
  import type { Snippet } from 'svelte'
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
    mostrarCobros,
    cobrosPendientes,
    cobrosResaltados = 0,
    cobrosDeshabilitado,
    onSeleccionarPestana,
    onElegirProducto,
    onReintentar,
    onAbrirCobros,
    cabecera,
    cruzada,
  }: {
    datos: PanelLateral | null
    mapa?: MapaTeclas | null
    cargando?: boolean
    error?: string | null
    pestanaActiva?: number
    enviando?: boolean
    mostrarCobros: boolean
    cobrosPendientes: number
    /** Cobros resaltados (los 15 s de RESALTE_MS): iluminan el botón. */
    cobrosResaltados?: number
    cobrosDeshabilitado: boolean
    onSeleccionarPestana: (indice: number) => void
    onElegirProducto: (producto: ProductoPanel) => void
    onReintentar: () => void
    onAbrirCobros: () => void
    cabecera: Snippet
    /** Tarjeta de venta cruzada (RF-84), fija arriba de «Pagos que no pasaron por la caja». */
    cruzada?: Snippet
  } = $props()
</script>

<div class="flex min-h-0 min-w-0 flex-col gap-[0.85em]">
  {@render cabecera()}
  <PanelGenericos
    {datos}
    {mapa}
    {cargando}
    {error}
    {pestanaActiva}
    {enviando}
    {onSeleccionarPestana}
    {onElegirProducto}
    {onReintentar}
  />
  {#if cruzada}{@render cruzada()}{/if}
  {#if mostrarCobros}
    <BotonCobrosRecibidos pendientes={cobrosPendientes} resaltados={cobrosResaltados} deshabilitado={cobrosDeshabilitado} onAbrir={onAbrirCobros} />
  {/if}
</div>
