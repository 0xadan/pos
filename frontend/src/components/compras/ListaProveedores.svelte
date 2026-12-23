<script lang="ts">
  // Columna izquierda de Proveedores (lienzo Q-Proveedores): buscador, «Todos · Por pagar N · Dados de baja» y una fila
  // por proveedor (nombre, «días · contacto» y, a la derecha, lo que le debés o «al día»). La fila abre la ficha al lado
  // (#/compras/proveedores/<id>).
  import { formatearPantalla } from '../../lib/dinero'
  import { hrefGestion } from '../../lib/gestion'
  import type { FichaProveedor } from '../../lib/proveedores'
  import { CHIPS_PROVEEDORES, filtrarProveedores, subProveedor, type ChipProveedores, type DeudaProveedor } from '../../lib/proveedoresVista'
  import Buscador from '../base/Buscador.svelte'
  import Estado from '../base/Estado.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import ItemLista from '../base/ItemLista.svelte'
  import Lista from '../base/Lista.svelte'

  interface Props {
    lista: FichaProveedor[]
    deudas: ReadonlyMap<number, DeudaProveedor>
    elegidoId: number | null
    hayNuevo: boolean
    cargando: boolean
  }
  let { lista, deudas, elegidoId, hayNuevo, cargando }: Props = $props()

  let texto = $state('')
  let chip = $state<ChipProveedores>('todos')
  const visibles = $derived(filtrarProveedores(lista, chip, texto, deudas))
  const porPagar = $derived(lista.filter((p) => p.activo && (deudas.get(p.id)?.cantidad ?? 0) > 0).length)
  const chips = $derived(CHIPS_PROVEEDORES.map((c) => ({ id: c.id, nombre: c.id === 'por-pagar' && porPagar > 0 ? `${c.texto} ${porPagar}` : c.texto })))
</script>

<div class="flex shrink-0 flex-col gap-2 border-b border-linea p-2.5">
  <Buscador bind:value={texto} etiqueta="Buscar proveedor" placeholder="Buscar un proveedor" data-testid="buscar-proveedores" />
  <FilaBotones opciones={chips} elegido={chip} onElegir={(c) => (chip = c)} etiqueta="Mostrar" variante="pildoras" testid="chips-proveedores" />
</div>
<nav aria-label="Proveedores" class="min-h-0 flex-1 overflow-y-auto" data-testid="lista-proveedores">
  <Lista etiqueta="Proveedores">
    {#each visibles as p (p.id)}
      {@const d = deudas.get(p.id)}
      <ItemLista titulo={p.nombre} detalle={subProveedor(p)} href={hrefGestion('compras', 'proveedores', p.id)} elegido={elegidoId === p.id} testid="proveedor-fila">
        {#snippet fin()}
          {#if !p.activo}
            <Estado tono="apagado" texto="De baja" />
          {:else if d !== undefined && d.cantidad > 0}
            <span class="flex shrink-0 flex-col items-end" data-testid="proveedor-deuda">
              <b class="text-texto">{formatearPantalla(d.pendienteCentavos)}</b>
              {#if d.situacion === 'VENCIDO'}
                <Estado tono="error" texto="vencido" />
              {:else}
                <span class="text-minimo font-semibold text-atencion">le debés</span>
              {/if}
            </span>
          {:else}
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
</nav>
