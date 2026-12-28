<script lang="ts">
  // Modelos del sistema eliminados, con «Volver a poner» (ADR 0082). Sin ninguno no se muestra. Solo presentación.
  import Boton from '../base/Boton.svelte'

  interface Props {
    modelos: { clave: string; nombre: string }[]
    deshabilitado?: boolean
    onRestaurar: (clave: string) => void
    testid: string
  }
  let { modelos, deshabilitado = false, onRestaurar, testid }: Props = $props()
</script>

{#if modelos.length > 0}
  <div class="flex flex-wrap items-center gap-2" data-testid={testid}>
    <span class="text-detalle font-semibold text-tinta-suave">Eliminados:</span>
    {#each modelos as m (m.clave)}
      <span class="inline-flex items-center gap-2 rounded-control border border-linea py-0.5 pr-0.5 pl-2.5">
        <span class="text-control">{m.nombre}</span>
        <Boton tamano="renglon" disabled={deshabilitado} data-testid="{testid}-restaurar" onclick={() => onRestaurar(m.clave)}>Volver a poner</Boton>
      </span>
    {/each}
  </div>
{/if}
