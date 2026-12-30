<script lang="ts">
  // El primer paso de armar un pedido (lámina 04f §7): a quién se le pide.
  import type { Proveedor } from '../lib/pedidosCelular'
  import Esqueleto from './Esqueleto.svelte'
  import Icono from './Icono.svelte'
  import PantallaSimple from './PantallaSimple.svelte'

  let {
    proveedores,
    franja,
    error,
    paso = 'Paso 1 de 2',
    reintentar,
    elegir,
  }: {
    /** null mientras carga. */
    proveedores: Proveedor[] | null
    franja: 'conectado' | 'sin_red'
    error: string | null
    paso?: string | null
    reintentar: () => void
    elegir: (p: Proveedor) => void
  } = $props()

  let filtro = $state('')
  const visibles = $derived((proveedores ?? []).filter((p) => p.nombre.toLowerCase().includes(filtro.trim().toLowerCase())))
</script>

<PantallaSimple titulo="Armar un pedido" {franja}>
  {#if paso}<p class="paso">{paso}</p>{/if}
  <h2 class="pregunta">¿A qué proveedor?</h2>
  {#if error}
    <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
    <button type="button" class="btn borde ancho" onclick={reintentar}>Probar de nuevo</button>
  {/if}
  {#if proveedores === null}
    {#if !error}<Esqueleto />{/if}
  {:else if proveedores.length === 0}
    <div class="vacio"><Icono nombre="camion" /><b>No hay proveedores cargados</b></div>
  {:else}
    {#if proveedores.length > 8}
      <label class="campo">
        <span>Buscar proveedor</span>
        <span class="caja"><input type="search" name="proveedor" autocomplete="off" bind:value={filtro} /></span>
      </label>
    {/if}
    <div class="panel">
      {#each visibles as p (p.id)}
        <button type="button" class="renglon" onclick={() => elegir(p)}>
          <Icono nombre="camion" /><span class="t"><b>{p.nombre}</b></span><Icono nombre="ir" clase="ir" />
        </button>
      {/each}
    </div>
  {/if}
</PantallaSimple>
