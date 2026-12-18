<script lang="ts">
  // Cuerpo del mapa de productos (RF-22, HU-12; T-PC5-06): cuatro tarjetas que se tocan (nombre, cantidad y dos frases)
  // y abajo la tabla del grupo elegido. Dibujos MapaProductos, MapaProductosARevisar y MapaProductosGrupoVacio
  // (px ÷ 16), sin style (CSP). `SIN_CLASIFICAR` no se muestra.
  import { ANCHOS_BARRA } from '../../lib/barras'
  import { filasGrupo, gruposMapa, MENSAJE_VACIO_GRUPO, type EstadoMapa, type GrupoMapa } from '../../lib/rentabilidad'
  import AvisosRentabilidad from './AvisosRentabilidad.svelte'
  import CeldaImporte from './CeldaImporte.svelte'
  import PanelErrorRentabilidad from './PanelErrorRentabilidad.svelte'

  interface Props {
    estado: EstadoMapa
    grupo: GrupoMapa
    onGrupo: (g: GrupoMapa) => void
    onReintentar: () => void
    onCargarComisiones: () => void
    /** Control de stock global (RF-19, RN-05): apagado, la columna de capital parado no sale. */
    controlStock?: boolean
  }
  let { estado, grupo, onGrupo, onReintentar, onCargarComisiones, controlStock = false }: Props = $props()

  const mapa = $derived(estado.tipo === 'listo' ? estado.mapa : null)
  const grupos = $derived(gruposMapa(mapa?.productos ?? []))
  const filas = $derived(mapa === null ? [] : filasGrupo(mapa.productos, grupo))

  // «Capital parado» (RF-22, RN-17; MapaProductosInmovilizado): solo en Inmovilizado, con control de stock y
  // si alguna fila trae importe. Sin total.
  const conCapital = $derived(controlStock && grupo === 'INMOVILIZADO' && filas.some((f) => f.capital !== null))

  // Columnas del dibujo (px ÷ 16): 1fr·110·140·140·110 (+150 de capital parado).
  const GRILLA = $derived(
    conCapital ? 'grid-cols-[minmax(0,1fr)_6.875em_8.75em_8.75em_6.875em_9.375em]' : 'grid-cols-[minmax(0,1fr)_6.875em_8.75em_8.75em_6.875em]',
  )
  const CABECERA = $derived(conCapital ? ['Producto', 'Tickets', 'Vendido', 'Neta', 'Margen', 'Capital parado'] : ['Producto', 'Tickets', 'Vendido', 'Neta', 'Margen'])
  const FILA = 'relative grid min-h-[3.8125em] items-center gap-[0.75em] border-b border-superficie-2 px-[0.875em] pb-[0.5em]'
  const CELDA = 'truncate tabular-nums text-right'
</script>

{#if estado.tipo === 'error' || estado.tipo === 'fecha'}
  <PanelErrorRentabilidad {onReintentar} mensaje={estado.tipo === 'fecha' ? estado.mensaje : undefined} testid="mapa-error" />
{:else}
  <div class="grid shrink-0 grid-cols-4 gap-[0.75em]" role="group" aria-label="Grupos del mapa">
    {#each grupos as g (g.id)}
      {@const elegido = g.id === grupo}
      <button
        type="button"
        tabindex="-1"
        aria-pressed={elegido}
        data-testid="mapa-grupo-{g.id}"
        class="flex flex-col gap-[0.25em] rounded-[0.75em] text-left leading-[normal] {elegido
          ? 'border-2 border-foco bg-seleccion px-[0.9375em] py-[0.6875em] text-info-texto'
          : 'border border-borde bg-white px-[1em] py-[0.75em] text-tinta hover:bg-suave'}"
        onmousedown={(ev) => ev.preventDefault()}
        onclick={() => onGrupo(g.id)}
      >
        <span class="flex w-full items-baseline justify-between gap-[0.5em]">
          <span class="text-[1.125em] font-bold">{g.nombre}</span>
          <span class="text-[1.75em] font-extrabold tabular-nums">{g.cantidad}</span>
        </span>
        <span class="flex flex-col text-[0.875em] {elegido ? 'text-info-texto' : 'text-tinta-2'}">
          <span>{g.frases[0]}</span><span>{g.frases[1]}</span>
        </span>
      </button>
    {/each}
  </div>

  {#if mapa !== null && mapa.avisos.length > 0}
    <AvisosRentabilidad avisos={mapa.avisos} {onCargarComisiones} />
  {/if}

  <div class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-[0.75em] border border-borde" role="tabpanel" aria-label="Productos del grupo" data-testid="mapa-tabla">
    <div class="grid shrink-0 {GRILLA} gap-[0.75em] border-b border-borde bg-suave px-[0.875em] py-[0.625em]">
      {#each CABECERA as c, i (c)}
        <span class="truncate text-[0.8125em] font-bold tracking-[0.04em] text-tinta-2 uppercase {i === 0 ? 'text-left' : 'text-right'}">{c}</span>
      {/each}
    </div>
    {#if mapa === null}
      <p class="px-[1em] py-[1.5em] text-center text-tinta-2" data-testid="mapa-cargando">Cargando informe…</p>
    {:else if filas.length === 0}
      <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.5556em] text-[1.125em] text-tinta-2" data-testid="mapa-vacio">
        <svg class="size-[1.5556em] text-tinta-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"
          ><path d="M4 7h16M4 12h16M4 17h16" /></svg
        >
        {MENSAJE_VACIO_GRUPO}
      </div>
    {:else}
      <div class="min-h-0 flex-1 overflow-y-auto">
        {#each filas as f (`${f.indice}-${f.id}`)}
          <div class="{FILA} {GRILLA}" data-testid="mapa-fila" data-producto-id={f.id}>
            <span class="truncate text-left font-semibold tabular-nums" title={f.nombre}>{f.nombre}</span>
            <span class={CELDA} data-testid="mapa-celda-tickets">{f.tickets}</span>
            <span class={CELDA} data-testid="mapa-celda-vendido">{f.vendido}</span>
            <span class="{CELDA} font-bold" data-testid="mapa-celda-neta"><CeldaImporte celda={f.neta} /></span>
            <span class={CELDA} data-testid="mapa-celda-margen">{f.margen}</span>
            {#if conCapital}
              <span class={CELDA} data-testid="mapa-celda-capital">{#if f.capital === null}—{:else}<CeldaImporte celda={f.capital} />{/if}</span>
            {/if}
            <i aria-hidden="true" class="absolute right-[0.875em] bottom-[0.1875em] left-[0.875em] h-[0.3125em] rounded-[0.5625em] bg-fondo">
              <i class="block h-full rounded-[0.5625em] bg-cobrar {ANCHOS_BARRA[f.paso]}"></i>
            </i>
          </div>
        {/each}
      </div>
    {/if}
  </div>
{/if}
