<script lang="ts">
  // «Precios que se quedaron viejos» (I-Precios-sin-cambiar; RF-45, HU-15): aviso, buscador y filtros sobre lo cargado y
  // la tabla en el orden de la API (el más viejo primero). «Cambiar el precio» aparece en el renglón elegido y abre la
  // ficha. «Ver más» al pie.
  import { filtrarPrecios, hayMas, textoDias, textoPrecioFila, textoSobreTabla, textoVacioPrecios, textoVariacionCosto, type FiltroPrecios } from '../../lib/panelControl'
  import type { ProductoDesactualizado } from '../../lib/preciosDesactualizadosApi'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Buscador from '../base/Buscador.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import Icono from '../base/Icono.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'
  import { MARCO_TABLA, TABLA, TD, TH, TR } from '../control/tabla'

  interface Props {
    filas: readonly ProductoDesactualizado[]
    total: number
    dias: number
    cargandoMas: boolean
    alCambiar: (productoId: number) => void
    alVerMas: () => void
    /** Un filtro pide mirar todo: la pantalla trae las páginas que falten. */
    alFiltrar?: () => void
  }
  let { filas, total, dias, cargandoMas, alCambiar, alVerMas, alFiltrar }: Props = $props()

  /** A partir de acá el atraso va en rojo. */
  const MUY_VIEJO_DIAS = 100
  const FILTROS: readonly { id: FiltroPrecios; nombre: string }[] = [
    { id: 'todos', nombre: 'Todos' },
    { id: 'subio', nombre: 'Donde subió el costo' },
    { id: 'sin_compras', nombre: 'Sin compras' },
  ]

  let texto = $state('')
  let rubro = $state('')
  let filtro = $state<FiltroPrecios>('todos')
  let elegido = $state<number | null>(null)

  const filtrando = $derived(texto.trim() !== '' || rubro !== '' || filtro !== 'todos')
  const visibles = $derived(filtrarPrecios(filas, { texto, rubro, filtro }))
  const marcado = $derived(visibles.some((p) => p.productoId === elegido) ? elegido : (visibles[0]?.productoId ?? null))
  const subieron = $derived(filas.length >= total ? filas.filter((p) => (p.costoVariacionPb ?? 0) > 0).length : null)
  const aviso = $derived(textoSobreTabla(dias, total, subieron))
  const rubros = $derived([
    { id: '', nombre: 'Todos los rubros' },
    ...[...new Set(filas.map((p) => p.rubroNombre))].sort((a, b) => a.localeCompare(b, 'es')).map((r) => ({ id: r, nombre: r })),
  ])

  $effect(() => {
    if (filtrando) alFiltrar?.()
  })
</script>

<Panel titulo="Precios que se quedaron viejos · {total}" class="min-h-0 flex-1" testid="tabla-precios" claseCuerpo="flex min-h-0 flex-col gap-2.5 p-3">
  {#if total === 0}
    <EstadoVacio icono="listo" titulo="Todos los precios se cambiaron hace poco." texto={textoVacioPrecios(dias)} testid="precios-vacio" />
  {:else}
    <Aviso tipo="atencion" titulo={aviso.titulo} testid="precios-sobre-tabla">
      <span class="text-tinta-suave">{aviso.resto}</span>
    </Aviso>
    <div class="flex shrink-0 flex-wrap items-center gap-2.5">
      <Buscador etiqueta="Buscar un producto" bind:value={texto} data-testid="precios-buscar" class="min-w-48 flex-1" />
      <FilaBotones variante="pildoras" opciones={FILTROS} elegido={filtro} onElegir={(f) => (filtro = f)} etiqueta="Qué precios ver" testid="precios-filtro" />
      <ListaElegir etiqueta="Rubro" bind:value={rubro} opciones={rubros} data-testid="precios-rubro" class="w-45" />
    </div>
    <div class={MARCO_TABLA}>
      <table class={TABLA} aria-label="Precios sin cambiar">
        <thead class="sobre-azul">
          <tr>
            <th scope="col" class={TH}>Producto</th>
            <th scope="col" class="{TH} w-28 xl:w-40">Rubro</th>
            <th scope="col" class="{TH} w-24 text-right xl:w-32">Precio</th>
            <th scope="col" class="{TH} w-28 pl-3 xl:w-40">Sin cambiar hace</th>
            <th scope="col" class="{TH} w-28 xl:w-44">Costo desde entonces</th>
            <th scope="col" class="{TH} w-37 xl:w-44"><span class="sr-only">Acción</span></th>
          </tr>
        </thead>
        <tbody>
          {#each visibles as p (p.productoId)}
            {@const si = p.productoId === marcado}
            <tr
              class="{TR} h-10 cursor-pointer {si ? 'bg-azul-claro font-bold' : 'hover:bg-azul-muy-claro'}"
              data-testid="fila-precio"
              data-id={p.productoId}
              aria-selected={si}
              onclick={() => (elegido = p.productoId)}
              onfocusin={() => (elegido = p.productoId)}
            >
              <td class={TD} title={p.nombre}>
                <button type="button" class="block w-full cursor-pointer truncate border-0 bg-transparent p-0 text-left" style:font-weight="inherit" onclick={() => (elegido = p.productoId)}>{p.nombre}</button>
              </td>
              <td class={TD} title={p.rubroNombre}>{p.rubroNombre}</td>
              <td class="{TD} text-right" data-testid="precio-fila">{textoPrecioFila(p)}</td>
              <td class="{TD} pl-3">
                <span class="inline-flex items-center gap-1 text-control font-semibold {p.diasSinCambio > MUY_VIEJO_DIAS ? 'text-error' : 'text-atencion'}">
                  <Icono nombre="atencion" tamano={13} /><span data-testid="dias-fila">{textoDias(p.diasSinCambio)}</span>
                </span>
              </td>
              <td class={TD} data-testid="costo-fila">{textoVariacionCosto(p.costoVariacionPb)}</td>
              <td class={TD}>
                {#if si}
                  <Boton tamano="chico" data-testid="cambiar-precio" onclick={() => alCambiar(p.productoId)}>Cambiar el precio</Boton>
                {/if}
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
      {#if visibles.length === 0}
        <EstadoVacio titulo="Ningún producto coincide." texto="Probá con otros filtros." class="border-0" testid="precios-sin-coincidencias" />
      {/if}
    </div>
    {#if hayMas(filas.length, total)}
      <div class="flex shrink-0 items-center gap-2.5">
        <Boton tamano="encabezado" data-testid="precios-ver-mas" disabled={cargandoMas} onclick={alVerMas}>Ver más</Boton>
      </div>
    {/if}
  {/if}
</Panel>
