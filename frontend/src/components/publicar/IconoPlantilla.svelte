<script lang="ts">
  // Icono de 36×40 de cada plantilla (dibujo Publicar, Almacén). el color sigue el estado del botón (currentColor).
  import type { Plantilla } from '../../lib/publicar/plantillas'

  let { id, activa }: { id: Plantilla; activa: boolean } = $props()
</script>

<svg width="36" height="40" viewBox="0 0 36 40" aria-hidden="true" class="shrink-0 {activa ? 'text-tinta' : 'text-tinta-3'}">
  {#if id === 'finde'}
    <rect x="4.5" y="3.5" width="27" height="33" rx="2" fill="currentColor" stroke="currentColor" />
    <rect x="9" y="8" width="18" height="15" fill="white" />
    <line x1="9" y1="29" x2="22" y2="29" stroke="white" stroke-width="3" />
  {:else}
    <rect x="4.5" y="3.5" width="27" height="33" rx="2" fill="white" stroke="currentColor" />
    {#if id === 'unica'}
      <rect x="9" y="8" width="18" height="15" fill="none" stroke="currentColor" />
      <line x1="9" y1="29" x2="22" y2="29" stroke="currentColor" stroke-width="3" />
    {:else if id === 'combo'}
      <rect x="8" y="9" width="9" height="13" fill="none" stroke="currentColor" />
      <rect x="19" y="9" width="9" height="13" fill="none" stroke="currentColor" />
      <line x1="9" y1="29" x2="22" y2="29" stroke="currentColor" stroke-width="3" />
    {:else}
      <rect x="8" y="7" width="9" height="8" fill="none" stroke="currentColor" />
      <rect x="8" y="17" width="9" height="8" fill="none" stroke="currentColor" />
      <rect x="19" y="7" width="9" height="8" fill="none" stroke="currentColor" />
      <rect x="19" y="17" width="9" height="8" fill="none" stroke="currentColor" />
      <line x1="9" y1="31" x2="22" y2="31" stroke="currentColor" stroke-width="3" />
    {/if}
  {/if}
</svg>
