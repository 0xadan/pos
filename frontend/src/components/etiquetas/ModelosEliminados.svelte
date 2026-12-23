<script lang="ts">
  // Modelos del sistema eliminados, con «Volver a poner» (ADR 0082). Sin ninguno no se muestra. Solo presentación.
  interface Props {
    modelos: { clave: string; nombre: string }[]
    deshabilitado?: boolean
    onRestaurar: (clave: string) => void
    testid: string
  }
  let { modelos, deshabilitado = false, onRestaurar, testid }: Props = $props()
</script>

{#if modelos.length > 0}
  <div class="mt-[1em]" data-testid={testid}>
    <h3 class="m-0 mb-[0.5em] text-[0.875em] font-bold text-tinta-2">Eliminados</h3>
    <ul class="grid grid-cols-2 gap-[0.5em]">
      {#each modelos as m (m.clave)}
        <li class="flex items-center gap-[0.75em] rounded-[0.75em] border border-borde bg-superficie py-[0.375em] pr-[0.375em] pl-[1em]">
          <span class="min-w-0 flex-1 truncate font-semibold">{m.nombre}</span>
          <button type="button" class="boton-secundario shrink-0 font-semibold" disabled={deshabilitado} data-testid="{testid}-restaurar" onclick={() => onRestaurar(m.clave)}>Volver a poner</button>
        </li>
      {/each}
    </ul>
  </div>
{/if}
