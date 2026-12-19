<script lang="ts">
  // Proveedores (RF-66; T-DIS-06 carril B, boceto Proveedores): subpantalla #/compras/proveedores con miga, lista de
  // tarjetas y la ficha en su propia página (ProveedorFicha). «Mostrar bajas» es una casilla en la cabecera, junto a la primaria.
  import { onMount } from 'svelte'
  import { detalleProveedor } from '../../lib/comprasVista'
  import { hrefGestion } from '../../lib/gestion'
  import type { ClienteProveedoresABM, FichaProveedor } from '../../lib/proveedores'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import TarjetaLista from '../gestion/TarjetaLista.svelte'
  import { mensajeError } from './errores'

  interface Props {
    proveedoresApi: ClienteProveedoresABM
    alCambiar: () => void
  }
  let { proveedoresApi, alCambiar }: Props = $props()

  let lista = $state<FichaProveedor[]>([])
  let mostrarBajas = $state(false)
  let ocupado = $state(false)
  let cargando = $state(true)
  let error = $state<string | null>(null)
  let consulta = 0

  async function cargar(): Promise<void> {
    const mia = ++consulta
    try {
      const r = await proveedoresApi.listarFichas(mostrarBajas)
      if (mia === consulta) lista = r
    } catch (e) {
      if (mia === consulta) error = mensajeError(e)
    } finally {
      if (mia === consulta) cargando = false
    }
  }

  async function bajaOAlta(p: FichaProveedor): Promise<void> {
    if (ocupado) return
    ocupado = true
    error = null
    try {
      await (p.activo ? proveedoresApi.baja(p.id) : proveedoresApi.reactivar(p.id))
      await cargar()
      alCambiar()
    } catch (e) {
      error = mensajeError(e)
    } finally {
      ocupado = false
    }
  }

  onMount(() => void cargar())
</script>

<CabeceraGestion titulo="Proveedores" miga={[{ texto: 'Compras', href: hrefGestion('compras') }, { texto: 'Proveedores' }]}>
  {#snippet acciones()}
    <label class="flex min-h-[2.75em] items-center gap-[0.75em] pr-[0.25em] text-[1em]">
      <input type="checkbox" class="size-[1.5em] accent-tinta" bind:checked={mostrarBajas} onchange={() => void cargar()} />Mostrar bajas
    </label>
    <a class="boton-gestion" href={hrefGestion('compras', 'listas')} data-testid="ir-listas-corredores">Listas de corredores</a>
    <a class="boton-gestion" href={hrefGestion('compras')}>Volver a Compras</a>
    <a class="boton-gestion-primario" href={hrefGestion('compras', 'proveedores', 'nuevo')}>+ Nuevo proveedor</a>
  {/snippet}
</CabeceraGestion>

{#if error}
  <AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />
{/if}

<div class="flex min-h-0 flex-1 flex-col gap-[0.625em] overflow-y-auto" data-testid="lista-proveedores">
  {#each lista as p (p.id)}
    <TarjetaLista titulo={p.nombre} detalle={detalleProveedor(p) || undefined} testid="proveedor-fila">
      {#snippet acciones()}
        {#if !p.activo}<Insignia tono="neutra" texto="De baja" />{/if}
        <!-- Boceto Proveedores: 15 entre «Editar» y «Dar de baja» (10 del contenedor + 5; relevamiento completo 70). -->
        <a class="boton-fila mr-[0.3571em]" href={hrefGestion('compras', 'proveedores', p.id)}>Editar</a>
        <button type="button" class="boton-fila" disabled={ocupado} onclick={() => void bajaOAlta(p)}>{p.activo ? 'Dar de baja' : 'Reactivar'}</button>
      {/snippet}
    </TarjetaLista>
  {:else}
    {#if !cargando}
      <div class="flex flex-1 flex-col rounded-[0.75em] border border-borde bg-superficie">
        <EstadoVacio texto="Todavía no hay proveedores." testid="proveedores-vacio">
          <a class="boton-agregar" href={hrefGestion('compras', 'proveedores', 'nuevo')}>+ Nuevo proveedor</a>
        </EstadoVacio>
      </div>
    {/if}
  {/each}
</div>

