<script lang="ts">
  // «Grupos sugeridos» al pie de la lista (P-Grupos): productos con el mismo nombre y precios parecidos. «Crear el grupo»
  // abre «Grupo nuevo» con esos productos. Sin sugeridos no se dibuja nada.
  import { onMount } from 'svelte'
  import type { ClienteGruposPrecio, GrupoSugerido } from '../../lib/gruposPrecioApi'
  import Boton from '../base/Boton.svelte'

  let { gruposApi, onCrear }: { gruposApi: ClienteGruposPrecio; onCrear?: (s: GrupoSugerido) => void } = $props()

  let sugeridos = $state<GrupoSugerido[]>([])

  export async function recargar(): Promise<void> {
    try {
      sugeridos = await gruposApi.sugeridos()
    } catch {
      // Los sugeridos son una ayuda: sin ellos queda la lista.
      sugeridos = []
    }
  }

  onMount(() => void recargar())
</script>

{#if sugeridos.length > 0}
  <div class="flex max-h-[45%] shrink-0 flex-col gap-1 overflow-y-auto border-t border-linea px-3 py-2.5" data-testid="grupos-sugeridos">
    <h2 class="m-0 flex h-6 shrink-0 items-center border-b border-linea text-detalle font-bold text-azul">Grupos sugeridos · {sugeridos.length}</h2>
    <div class="text-minimo text-tinta-suave">Productos con el mismo nombre y precios parecidos.</div>
    {#each sugeridos as s (s.nombre)}
      <div class="flex min-h-12 items-center gap-2.5 border-b border-linea-renglon py-1">
        <span class="min-w-0 flex-1">
          <span class="block truncate font-semibold">{s.nombre}</span>
          <span class="block truncate text-minimo text-tinta-suave">{s.detalle}</span>
        </span>
        <Boton tamano="renglon" data-testid="sugerido-crear" onclick={() => onCrear?.(s)}>Crear el grupo</Boton>
      </div>
    {/each}
  </div>
{/if}
