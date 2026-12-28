<script lang="ts">
  // Modo Búsqueda (A, M, B; RF-01, RF-27, RN-15, CP-25): las letras escriben
  // en el campo y no son comandos. Los resultados llegan mientras se escribe
  // (stores/busqueda.svelte.ts); ↑/↓ y Enter los resuelve la caja con
  // teclado/caja.ts; un clic o toque en una fila la agrega. Esc o Alt+V
  // vuelven a Escaneo. Una lectura del lector va al ticket y la búsqueda sigue
  // abierta. T-PC1-11 / T-PC1-13. Sin resultados, el Dueño tiene «Crear producto»
  // (U-084): solo con clic o Tab + Enter; el Enter de Buscar no crea nada (RF-31).
  import { onMount } from 'svelte'
  import { textoPack, type FilaBusqueda } from '../lib/busqueda'
  import { formatearPantalla, precioElKilo } from '../lib/dinero'
  import { enOferta, textoPorCantidad } from '../lib/precioOferta'
  import { formatearStock } from '../lib/stock'
  import type { EstadoBusquedaDatos } from '../stores/busqueda.svelte'
  import Boton from './base/Boton.svelte'
  import ErrorCarga from './base/ErrorCarga.svelte'
  import EtiquetaRubro from './base/EtiquetaRubro.svelte'
  import Icono from './base/Icono.svelte'
  import Tecla from './base/Tecla.svelte'

  let {
    estado,
    onEscribir,
    onElegir,
    verStock = false,
    onAlternarStock = () => {},
    teclaStock = null,
    onCerrar,
    soloLectura = false,
    onCrearProducto = null,
  }: {
    estado: EstadoBusquedaDatos
    onEscribir: (texto: string) => void
    onElegir: (indice: number) => void
    /** RF-19: «Stock» apretado (Alt+S); lo guarda la caja y se apaga al cerrar la búsqueda. */
    verStock?: boolean
    onAlternarStock?: () => void
    /** Tecla de «Stock» según `config/atajos.json` (`stock_articulo`). */
    teclaStock?: string | null
    /** Cerrar la búsqueda con el mouse (ADR 0028): como Esc. */
    onCerrar: () => void
    /** Sin turno: solo consulta, sin «agregar al ticket». */
    soloLectura?: boolean
    /** Alta rápida desde «No hay resultados»; null si quien opera no es el Dueño. */
    onCrearProducto?: (() => void) | null
  } = $props()

  let campo: HTMLInputElement | undefined = $state()
  let lista: HTMLUListElement | undefined = $state()

  const titulo = $derived(
    estado.tipo === 'articulo'
      ? 'Buscar artículo'
      : estado.tipo === 'nombre'
        ? 'Buscar por nombre'
        : 'Buscar por código de referencia',
  )

  const sinResultados = $derived(
    estado.buscado && !estado.cargando && estado.error === null && estado.resultados.length === 0,
  )

  /** La caja devuelve el foco a Buscar (tras un modal, al tocar el ticket…; hallazgo 3). */
  export function enfocar(): void {
    campo?.focus()
  }

  onMount(() => {
    campo?.focus()
  })

  // La fila resaltada siempre a la vista.
  $effect(() => {
    const i = estado.seleccion
    if (i < 0 || !lista) return
    const el = lista.children[i] as HTMLElement | undefined
    el?.scrollIntoView?.({ block: 'nearest' })
  })

  function precio(f: FilaBusqueda): string {
    if (f.tipo === 'PRECIO_LIBRE') return 'Importe libre'
    if (f.tipo === 'PESABLE') {
      return f.precioKgCentavos !== null && f.precioKgCentavos > 0
        ? precioElKilo(f.precioKgCentavos)
        : 'Sin precio por kilo'
    }
    // Con el código exacto de un pack se agrega el pack (RF-34).
    const pack = f.codigoExacto ? textoPack(f) : null
    if (pack !== null) return pack
    return f.precioVentaCentavos !== null ? formatearPantalla(f.precioVentaCentavos) : 'Sin precio'
  }

  // El botón «Stock» solo existe si el elegido controla stock (RF-19); sin control la búsqueda queda igual.
  const filaElegida = $derived(estado.seleccion >= 0 ? (estado.resultados[estado.seleccion] ?? null) : null)
  const hayBotonStock = $derived(filaElegida !== null && filaElegida.controlaStockEfectivo && filaElegida.stockMilesimas !== null)

  /** Saldo de la columna «Stock»; vacío si no se controla. */
  function stockDe(f: FilaBusqueda): string {
    if (!f.controlaStockEfectivo || f.stockMilesimas === null) return ''
    if (f.stockMilesimas === 0) return 'Sin stock'
    return `${formatearStock(f.stockMilesimas, f.tipo === 'PESABLE').replace(/ unidad(es)?$/, '')} en stock`
  }
  const hayPanel = $derived(estado.error !== null || sinResultados || estado.resultados.length > 0)
  // La columna solo se titula si alguna fila tiene stock para mostrar.
  const hayStock = $derived(estado.resultados.some((f) => stockDe(f) !== ''))

  /** Con el botón enfocado, Enter y Espacio son suyos: que la caja no los tome como «agregar». */
  function teclaEnBoton(ev: KeyboardEvent): void {
    if (ev.key === 'Enter' || ev.key === ' ') ev.stopPropagation()
  }

  /** El clic no se lleva el foco de Buscar. */
  function retenerFoco(ev: Event): void {
    ev.preventDefault()
  }
</script>

<!--
  C-Busqueda: el campo de código pasa a buscar y los resultados ocupan el lugar del ticket. Se superpone a la
  grilla de la caja (subgrilla: campo y botones arriba, ticket abajo) y no atrapa toques fuera de lo que dibuja.
-->
<section class="pointer-events-none z-20 col-span-2 col-start-1 row-span-2 row-start-1 grid min-h-0 grid-cols-subgrid grid-rows-subgrid" data-testid="panel-busqueda">
  <h2 class="sr-only">{titulo}</h2>
  <div class="col-start-1 row-start-1 min-w-0 self-center pr-2 pl-3">
    <div class="pointer-events-auto flex h-10 items-center gap-2 rounded-control border-2 border-azul bg-superficie px-3" data-testid="campo-busqueda-caja">
      <Icono nombre="buscar" tamano={18} class="text-azul" />
      <label class="sr-only" for="campo-busqueda">Buscar</label>
      <input
        id="campo-busqueda"
        bind:this={campo}
        value={estado.texto}
        oninput={(ev) => onEscribir(ev.currentTarget.value)}
        class="sin-aro min-w-0 flex-1 border-0 bg-transparent p-0 text-panel outline-none placeholder:text-tinta-suave focus:outline-none"
        type="text"
        autocomplete="off"
        spellcheck="false"
        placeholder={estado.tipo === 'referencia' ? 'Código de referencia' : estado.tipo === 'nombre' ? 'Buscá por nombre' : 'Nombre, marca o código'}
        role="combobox"
        aria-expanded={estado.resultados.length > 0}
        aria-controls="lista-busqueda"
        aria-activedescendant={estado.seleccion >= 0 ? `resultado-busqueda-${estado.seleccion}` : undefined}
      />
      <button
        type="button"
        tabindex="-1"
        class="flex size-7 shrink-0 cursor-pointer items-center justify-center rounded-control border-0 bg-transparent text-tinta-suave hover:bg-azul-muy-claro"
        aria-label="Cerrar la búsqueda"
        data-testid="cerrar-busqueda"
        onmousedown={retenerFoco}
        onclick={onCerrar}><Icono nombre="cerrar" tamano={16} /></button
      >
    </div>
  </div>

  {#if hayPanel}
    <div class="pointer-events-auto col-span-2 row-start-2 flex min-h-0 flex-col border-t border-linea bg-superficie" data-testid="lista-busqueda">
      <div class="sobre-azul flex h-6.5 shrink-0 items-center gap-2.5 bg-azul px-4 text-minimo font-bold text-white" aria-hidden="true">
        <span class="w-5 shrink-0"></span>
        <span class="min-w-0 flex-1">Producto</span>
        <span class="w-21 shrink-0" data-testid="cabecera-stock">{hayStock ? 'Stock' : ''}</span>
        <span class="w-21 shrink-0 text-right">Precio</span>
      </div>
      <div class="min-h-0 flex-1 overflow-y-auto">
        {#if estado.error}
          <div class="p-3">
            <ErrorCarga
              sinFoco
              testid="busqueda-error"
              mensaje={estado.error}
              texto={estado.resultados.length > 0 ? 'Se muestra lo último que se supo.' : undefined}
              onReintentar={() => onEscribir(estado.texto)}
            />
          </div>
        {:else if sinResultados}
          <div class="flex flex-wrap items-center gap-3 px-4 py-3">
            <p class="m-0 text-texto text-tinta-suave">No hay resultados</p>
            {#if onCrearProducto && !soloLectura}
              <Boton tamano="chico" data-testid="crear-desde-busqueda" onmousedown={retenerFoco} onkeydown={teclaEnBoton} onclick={onCrearProducto}>Crear producto</Boton>
            {/if}
          </div>
        {/if}

        {#if estado.resultados.length > 0}
          <ul id="lista-busqueda" bind:this={lista} class="m-0 list-none p-0" role="listbox" aria-label="Resultados">
            {#each estado.resultados as f, i (`${f.productoId}-${f.codigo ?? ''}`)}
              {@const elegida = i === estado.seleccion}
              {@const oferta = enOferta(f)}
              {@const lleva = textoPorCantidad(f)}
              {@const texto = precio(oferta ?? f)}
              <li
                id="resultado-busqueda-{i}"
                data-testid="resultado-busqueda"
                role="option"
                aria-selected={elegida}
                tabindex="-1"
                class="flex min-h-10 {soloLectura ? '' : 'cursor-pointer'} items-center gap-2.5 border-b border-linea-renglon px-4 {elegida
                  ? 'bg-azul-claro shadow-[inset_0.25rem_0_0_var(--color-azul)]'
                  : 'hover:bg-azul-muy-claro'}"
                onmousedown={retenerFoco}
                onclick={() => onElegir(i)}
                onkeydown={() => {}}
              >
                <span class="w-5 shrink-0"><EtiquetaRubro rubro={f.rubroNombre} /></span>
                <span class="min-w-0 flex-1 truncate {elegida ? 'font-bold' : 'font-medium'}">
                  {f.nombre}
                  {#if f.marca}<span class="text-detalle font-normal text-tinta-suave">· {f.marca}</span>{/if}
                </span>
                {#if lleva !== null}<b class="shrink-0 text-detalle text-azul tabular-nums" data-testid="resultado-por-cantidad">{lleva}</b>{/if}
                {#if oferta !== null}<span class="shrink-0 text-detalle text-tinta-suave tabular-nums" data-testid="resultado-oferta"><b class="text-azul">Oferta</b> <s>{precio(f)}</s></span>{/if}
                <span class="min-w-21 shrink-0 text-detalle whitespace-nowrap tabular-nums {stockDe(f) === 'Sin stock' ? 'text-atencion' : 'text-tinta-suave'}">
                  {#if elegida && verStock && f.controlaStockEfectivo && f.stockMilesimas !== null}
                    <span class="rounded-etiqueta border border-borde-control bg-superficie px-1 font-bold text-tinta" data-testid="insignia-stock">Stock {formatearStock(f.stockMilesimas, f.tipo === 'PESABLE')}</span>
                  {:else}
                    {stockDe(f)}
                  {/if}
                </span>
                <span class="min-w-21 shrink-0 text-right font-bold tabular-nums {texto.startsWith('Sin precio') ? 'text-atencion' : ''}">{texto}</span>
              </li>
            {/each}
          </ul>
        {/if}

        {#if estado.hayMas}
          <p class="m-0 px-4 py-2.5 text-detalle text-tinta-suave">Hay más resultados: escribí más para afinar.</p>
        {/if}
      </div>
      <!-- Solo «Enter» se dice, y con Alt: el resto está en la ayuda H. Sin otra cosa que mostrar, el pie aparece con Alt. -->
      <div
        class="shrink-0 flex-wrap items-center gap-x-4 gap-y-1 border-t border-linea px-4 py-1.5 text-detalle text-tinta-suave {soloLectura || hayBotonStock ? 'flex' : 'hidden [.con-teclas_&]:flex'}"
        data-testid="pie-busqueda"
      >
        {#if soloLectura}
          <span>Con la caja cerrada solo podés consultar.</span>
        {:else}
          <span class="invisible flex items-center gap-1 [.con-teclas_&]:visible"><Tecla tecla="Enter" /> agregar al ticket</span>
        {/if}
        {#if hayBotonStock}
          <Boton tamano="renglon" data-testid="boton-stock" aria-pressed={verStock} class="ml-auto {verStock ? 'bg-azul-claro!' : ''}" onmousedown={retenerFoco} onclick={onAlternarStock}>Stock {#if teclaStock}<kbd>{teclaStock}</kbd>{/if}</Boton>
        {/if}
      </div>
    </div>
  {/if}
</section>
