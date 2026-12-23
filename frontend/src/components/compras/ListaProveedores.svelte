<script lang="ts">
  // Columna izquierda de Proveedores (lienzo 00f4, ProvListaPanel): buscador «Nombre o teléfono», chips «Todos · Por pagar N ·
  // Dados de baja» y una fila por proveedor (nombre, «días · contacto» y, a la derecha, el chip ámbar con lo que vence).
  // La fila abre la ficha en el panel (#/compras/proveedores/<id>); `hayNuevo` suma arriba «Proveedor nuevo».
  import { hrefGestion } from '../../lib/gestion'
  import type { FichaProveedor } from '../../lib/proveedores'
  import { CHIPS_PROVEEDORES, chipDeuda, filtrarProveedores, subProveedor, type ChipProveedores, type DeudaProveedor } from '../../lib/proveedoresVista'
  import Buscador from '../gestion/Buscador.svelte'
  import Chips from '../gestion/Chips.svelte'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaPanel from '../gestion/FilaPanel.svelte'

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
</script>

<Buscador fijo bind:valor={texto} indicacion="Nombre o teléfono" etiqueta="Buscar proveedor" testid="buscar-proveedores" />
<div class="shrink-0">
  <Chips opciones={CHIPS_PROVEEDORES} elegido={chip} onElegir={(c) => (chip = c)} etiqueta="Mostrar" testid="chips-proveedores" cuentas={{ 'por-pagar': porPagar }} />
</div>
<nav aria-label="Proveedores" class="min-h-0 flex-1 overflow-y-auto rounded-[1em] border border-borde bg-superficie" data-testid="lista-proveedores">
  {#each visibles as p (p.id)}
    {@const c = chipDeuda(deudas.get(p.id))}
    <FilaPanel href={hrefGestion('compras', 'proveedores', p.id)} actual={elegidoId === p.id} etiqueta={p.nombre} testid="proveedor-fila" datos={{ 'data-id': String(p.id) }}>
      <b class="truncate text-[1em] leading-tight font-bold {p.activo ? '' : 'text-tinta-2'}">{p.nombre}</b>
      <span class="truncate text-[0.875em] leading-[1.2857] text-tinta-suave">{subProveedor(p)}</span>
      {#snippet derecha()}
        {#if !p.activo}
          <span class="insignia insignia-neutra flex-none">De baja</span>
        {:else if c !== ''}
          <span class="num inline-flex h-[1.625em] flex-none items-center rounded-full border border-aviso-borde-suave bg-aviso-fondo px-[0.625em] text-[0.8125em] font-bold whitespace-nowrap text-aviso-texto" data-testid="proveedor-deuda">{c}</span>
        {/if}
      {/snippet}
    </FilaPanel>
  {:else}
    {#if !hayNuevo}
      <EstadoVacio texto={cargando ? 'Cargando…' : lista.length === 0 ? 'Todavía no hay proveedores.' : 'No hay proveedores con esos filtros.'} testid="proveedores-vacio" />
    {/if}
  {/each}
</nav>
