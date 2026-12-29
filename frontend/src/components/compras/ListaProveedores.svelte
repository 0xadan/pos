<script lang="ts">
  // Columna izquierda de Proveedores (lámina Q-Proveedores): buscador y una fila por proveedor (nombre, rubro y, a la
  // derecha, lo que le debés o «al día»). La fila abre la ficha al lado (#/compras/proveedores/<id>). Los dados de baja,
  // que la lámina no dibuja, se ven desde un enlace al final (solo si hay alguno).
  import { formatearPantalla } from '../../lib/dinero'
  import { hrefGestion } from '../../lib/gestion'
  import type { FichaProveedor } from '../../lib/proveedores'
  import { filtrarProveedores, type DeudaProveedor } from '../../lib/proveedoresVista'
  import Boton from '../base/Boton.svelte'
  import Buscador from '../base/Buscador.svelte'
  import Estado from '../base/Estado.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import ItemLista from '../base/ItemLista.svelte'
  import Lista from '../base/Lista.svelte'

  interface Props {
    lista: FichaProveedor[]
    /** null: no se leyeron; no se dice «al día». */
    deudas: ReadonlyMap<number, DeudaProveedor> | null
    elegidoId: number | null
    hayNuevo: boolean
    cargando: boolean
  }
  let { lista, deudas, elegidoId, hayNuevo, cargando }: Props = $props()

  let texto = $state('')
  let bajas = $state(false)
  const cantidadBajas = $derived(lista.filter((p) => !p.activo).length)
  const visibles = $derived(filtrarProveedores(lista, bajas && cantidadBajas > 0 ? 'bajas' : 'todos', texto, deudas ?? new Map()))
</script>

<div class="flex shrink-0 flex-col gap-2 border-b border-linea p-2.5">
  <Buscador bind:value={texto} etiqueta="Buscar proveedor" placeholder="Buscar un proveedor" data-testid="buscar-proveedores" />
</div>
<nav aria-label="Proveedores" class="min-h-0 flex-1 overflow-y-auto" data-testid="lista-proveedores">
  <Lista etiqueta="Proveedores">
    {#each visibles as p (p.id)}
      {@const d = deudas?.get(p.id)}
      <ItemLista titulo={p.nombre} detalle={p.rubro ?? ''} href={hrefGestion('compras', 'proveedores', p.id)} elegido={elegidoId === p.id} testid="proveedor-fila">
        {#snippet fin()}
          {#if !p.activo}
            <Estado tono="apagado" texto="De baja" />
          {:else if d !== undefined && d.cantidad > 0}
            <span class="flex shrink-0 flex-col items-end" data-testid="proveedor-deuda">
              <b class="text-texto">{formatearPantalla(d.pendienteCentavos)}</b>
              <span class="text-minimo font-semibold text-atencion">le debés</span>
            </span>
          {:else if deudas !== null}
            <span class="shrink-0 text-minimo text-tinta-suave">al día</span>
          {/if}
        {/snippet}
      </ItemLista>
    {/each}
  </Lista>
  {#if visibles.length === 0 && !hayNuevo}
    <EstadoVacio
      titulo={cargando ? 'Cargando…' : lista.length === 0 ? 'Todavía no cargaste proveedores.' : 'No hay proveedores con esos filtros.'}
      testid="proveedores-vacio"
      class="border-0"
    />
  {/if}
  {#if cantidadBajas > 0}
    <Boton tamano="chico" class="m-2" data-testid="proveedores-ver-bajas" onclick={() => (bajas = !bajas)}>{bajas ? 'Volver a los activos' : `Ver dados de baja (${cantidadBajas})`}</Boton>
  {/if}
</nav>
