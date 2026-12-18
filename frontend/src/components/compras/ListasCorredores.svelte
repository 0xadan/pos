<script lang="ts">
  // Listas de corredores, comparación (RF-17, CU-03, CP-17, RN-17, RN-24; dibujos Almacén Listas, ListasHayMas,
  // ListasBusqueda, ListasVacia, ListasSinResultados, ListasNoCarga, ListasGuardada y ListasGuardadaAvisoArchivo; plan
  // T-PC6-01, tanda 2). Una fila por producto con una línea por cotización (la mejor primero, «✓ Mejor»). Funciona
  // sin internet y sin IA: solo lee lo ya guardado. Lo que viene del archivo (descripciones, proveedores) es texto
  // (RN-24): nada de HTML. La diferencia en % sale de `diferencia_max_pb` entero.
  import { onDestroy, onMount } from 'svelte'
  import { hrefGestion } from '../../lib/gestion'
  import type { ClienteListas, ProductoComparado } from '../../lib/listasApi'
  import {
    TEXTO_HAY_MAS,
    TEXTO_LISTAS_VACIA,
    textoCostoActual,
    textoCotizacionesGuardadas,
    textoDiferenciaCentavos,
    textoDiferenciaPb,
    textoPorUnidad,
    textoPresentacion,
    textoSinResultados,
  } from '../../lib/listaVista'
  import { consumirGuardadaLista } from '../../stores/lista.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import Buscador from '../gestion/Buscador.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'
  import { mensajeError } from './errores'
  import { fechaCorta } from './fecha'

  interface Props {
    listasApi: ClienteListas
  }
  let { listasApi }: Props = $props()

  // Dibujo Listas: 1fr / 250 / 170 / 110 / 100 / 96 (px), separación 16.
  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_15.625em_10.625em_6.875em_6.25em_6em]'
  const ESPERA_BUSQUEDA_MS = 250

  let texto = $state('')
  let productos = $state<ProductoComparado[]>([])
  let hayMas = $state(false)
  let cargando = $state(true)
  let errorCarga = $state<string | null>(null)
  let guardada = $state<{ texto: string; archivo: boolean } | null>(null)
  let consulta = 0
  let espera: ReturnType<typeof setTimeout> | undefined

  // Hay un costo actual estimado en pantalla: se explica la marca «≈» (dibujo Listas).
  const hayEstimados = $derived(productos.some((p) => !p.costoActualReal))

  async function cargar(): Promise<void> {
    const mia = ++consulta
    try {
      const r = await listasApi.comparar(texto)
      if (mia !== consulta) return
      productos = r.productos
      hayMas = r.hayMas
      errorCarga = null
    } catch (e) {
      if (mia !== consulta) return
      productos = []
      hayMas = false
      errorCarga = mensajeError(e)
    } finally {
      if (mia === consulta) cargando = false
    }
  }

  function alEscribir(): void {
    clearTimeout(espera)
    espera = setTimeout(() => void cargar(), ESPERA_BUSQUEDA_MS)
  }

  function reintentar(): void {
    cargando = true
    void cargar()
  }

  onMount(() => {
    // Al volver de guardar: el aviso verde, o el ámbar si el archivo no se pudo archivar (la lista quedó guardada igual).
    const g = consumirGuardadaLista()
    if (g !== null) guardada = g.avisoArchivo !== null ? { texto: g.avisoArchivo, archivo: true } : { texto: textoCotizacionesGuardadas(g.itemsGuardados), archivo: false }
    void cargar()
  })
  onDestroy(() => clearTimeout(espera))
</script>

<CabeceraGestion
  titulo="Listas de corredores"
  miga={[{ texto: 'Compras', href: hrefGestion('compras') }, { texto: 'Proveedores', href: hrefGestion('compras', 'proveedores') }, { texto: 'Listas de corredores' }]}
>
  {#snippet acciones()}
    <a class="boton-gestion" href={hrefGestion('compras', 'proveedores')}>Volver a Proveedores</a>
    <a class="boton-gestion-primario" href={hrefGestion('compras', 'listas', 'subir')} data-testid="subir-lista">+ Subir lista</a>
  {/snippet}
</CabeceraGestion>

{#if guardada}
  <AvisoGestion tono={guardada.archivo ? 'aviso' : 'exito'} texto={guardada.texto} testid="lista-guardada" onCerrar={() => (guardada = null)} />
{/if}
{#if errorCarga}
  <AvisoGestion tono="error" texto={errorCarga} testid="listas-error">
    {#snippet accion()}
      <button type="button" class="boton-fila" data-testid="listas-reintentar" onclick={reintentar}>Reintentar</button>
    {/snippet}
  </AvisoGestion>
{:else if hayMas}
  <AvisoGestion tono="info" texto={TEXTO_HAY_MAS} testid="listas-hay-mas" />
{/if}

<div class="flex shrink-0 items-center gap-[1em]">
  <Buscador bind:valor={texto} indicacion="Nombre del producto" etiqueta="Buscar producto" testid="buscar-listas" oninput={alEscribir} />
  {#if hayEstimados && !errorCarga}<span class="shrink-0 text-[0.875em] text-tinta-2" data-testid="listas-estimado">≈ Estimado</span>{/if}
</div>

{#if !errorCarga}
  <TablaGestion
    columnas={COLUMNAS}
    encabezados={[
      { texto: 'Producto' },
      { texto: 'Proveedor' },
      { texto: 'Presentación' },
      { texto: 'Por unidad', alinear: 'derecha' },
      { texto: 'Desde', alinear: 'derecha' },
      { texto: 'Diferencia', alinear: 'derecha' },
    ]}
    etiqueta="Comparación de listas"
    testid="tabla-listas"
    vacia={!cargando && productos.length === 0}
  >
    {#each productos as p (p.productoId)}
      {@const n = p.cotizaciones.length}
      {@const dif = textoDiferenciaCentavos(p.diferenciaMaxCentavos, p.diferenciaMaxPb, p.cantidadProveedores)}
      <div
        role="row"
        class="grid {COLUMNAS} min-h-[3.5em] items-center gap-x-[1em] gap-y-[0.125em] border-b border-superficie-2 px-[1.125em] py-[0.625em] text-[1em]"
        data-testid="lista-producto"
      >
        <span role="cell" class="flex min-w-0 flex-col" style="grid-row: 1 / span {Math.max(n, 1)}">
          <span class="celda-gestion font-semibold" data-testid="lista-producto-nombre">{p.productoNombre}</span>
          <span class="celda-gestion text-[0.875em] text-tinta-2" data-testid="lista-costo-actual">{textoCostoActual(p)}</span>
        </span>
        {#each p.cotizaciones as c, i (c.id)}
          <span role="cell" class="flex min-h-[1.75em] min-w-0 items-center gap-[0.5em] {c.esMejor ? 'font-bold' : ''}" style="grid-column: 2; grid-row: {i + 1}" data-testid="lista-cotizacion">
            <span class="celda-gestion">{c.proveedorNombre}</span>
            {#if c.esMejor}<Insignia tono="exito" texto="✓ Mejor" />{/if}
          </span>
          <span role="cell" class="celda-gestion text-tinta-2" style="grid-column: 3; grid-row: {i + 1}">{textoPresentacion(c, p.productoTipo)}</span>
          <span role="cell" class="celda-gestion text-right {c.esMejor ? 'font-bold' : ''}" style="grid-column: 4; grid-row: {i + 1}" data-testid="lista-por-unidad">{textoPorUnidad(c.costoUnitarioCentavos, p.productoTipo)}</span>
          <span role="cell" class="celda-gestion text-right text-tinta-2" style="grid-column: 5; grid-row: {i + 1}" data-testid="lista-desde">{fechaCorta(c.vigenciaDesde)}</span>
        {/each}
        <span role="cell" class="flex min-w-0 flex-col text-right font-bold" style="grid-column: 6; grid-row: 1 / span {Math.max(n, 1)}" data-testid="lista-diferencia">
          {textoDiferenciaPb(p.diferenciaMaxPb, p.cantidadProveedores)}
          {#if dif !== null}<span class="text-[0.875em] font-normal text-tinta-2">{dif}</span>{/if}
        </span>
      </div>
    {/each}
    {#snippet vacio()}
      {#if texto.trim() !== ''}
        <EstadoVacio texto={textoSinResultados(texto)} icono="lupa" testid="listas-sin-resultados" />
      {:else}
        <EstadoVacio texto={TEXTO_LISTAS_VACIA} icono="documento" testid="listas-vacia">
          <a class="boton-agregar" href={hrefGestion('compras', 'listas', 'subir')}>+ Subir lista</a>
        </EstadoVacio>
      {/if}
    {/snippet}
  </TablaGestion>
{/if}
