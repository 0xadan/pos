<script lang="ts">
  // Columna izquierda de la caja (T-DIS-07, estilo Almacén): código y «Buscar» con los avisos arriba
  // (snippet `cabecera`), píldoras por rubro y grilla de productos, y arriba la fila «Avisos» (sin facturar y
  // cobros recibidos). Solo arma el lugar: ningún control toma el foco (RN-15).
  import type { Snippet } from 'svelte'
  import type { PanelLateral, ProductoPanel } from '../../lib/panel'
  import type { MapaTeclas } from '../../teclado/mapa'
  import PanelGenericos from '../PanelGenericos.svelte'
  import IndicadorFacturacion from '../IndicadorFacturacion.svelte'
  import BotonCobrosRecibidos from './BotonCobrosRecibidos.svelte'
  import FilaAvisos from './FilaAvisos.svelte'
  import { onMount } from 'svelte'
  import { internet, observarInternet } from '../../lib/enLinea.svelte'

  onMount(() => observarInternet())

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
    /** Tarjeta de venta cruzada (RF-84), fija al pie de la grilla. */
    cruzada?: Snippet
  } = $props()
</script>

<div class="flex min-h-0 min-w-0 flex-col gap-[0.85em]">
  <FilaAvisos>
    {#if !internet.enLinea}
      <!-- Lienzo 64be (CajaSinConexion): lo que espera sin internet; efectivo y fiado se siguen cobrando. -->
      <span
        role="status"
        class="inline-flex min-h-[44px] items-center gap-[0.5em] rounded-[10px] border border-aviso-borde bg-aviso-fondo px-[1em] text-[0.9375em] font-semibold whitespace-nowrap text-aviso-texto"
        data-testid="aviso-sin-internet"
      ><b class="font-black" aria-hidden="true">!</b>Sin internet: QR, tarjeta y facturas esperan</span>
    {/if}
    <IndicadorFacturacion />
    {#if mostrarCobros}
      <BotonCobrosRecibidos pendientes={cobrosPendientes} resaltados={cobrosResaltados} deshabilitado={cobrosDeshabilitado} onAbrir={onAbrirCobros} />
    {/if}
  </FilaAvisos>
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
</div>
