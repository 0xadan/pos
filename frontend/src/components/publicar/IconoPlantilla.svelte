<script lang="ts">
  // Icono de 36×40 de cada plantilla (dibujo Publicar, Almacén). `trazo` y `relleno` siguen el estado del botón.
  import type { Plantilla } from '../../lib/publicar/plantillas'

  let { id, activa }: { id: Plantilla; activa: boolean } = $props()
  const trazo = $derived(activa ? '#20251F' : '#656B61')
</script>

<svg width="36" height="40" viewBox="0 0 36 40" aria-hidden="true" class="shrink-0">
  {#if id === 'finde'}
    <rect x="4.5" y="3.5" width="27" height="33" rx="2" fill="#20251F" stroke="#20251F" />
    <rect x="9" y="8" width="18" height="15" fill="#FFF" />
    <line x1="9" y1="29" x2="22" y2="29" stroke="#FFF" stroke-width="3" />
  {:else}
    <rect x="4.5" y="3.5" width="27" height="33" rx="2" fill="#FFF" stroke={trazo} />
    {#if id === 'unica'}
      <rect x="9" y="8" width="18" height="15" fill="none" stroke={trazo} />
      <line x1="9" y1="29" x2="22" y2="29" stroke={trazo} stroke-width="3" />
    {:else if id === 'combo'}
      <rect x="8" y="9" width="9" height="13" fill="none" stroke={trazo} />
      <rect x="19" y="9" width="9" height="13" fill="none" stroke={trazo} />
      <line x1="9" y1="29" x2="22" y2="29" stroke={trazo} stroke-width="3" />
    {:else}
      <rect x="8" y="7" width="9" height="8" fill="none" stroke={trazo} />
      <rect x="8" y="17" width="9" height="8" fill="none" stroke={trazo} />
      <rect x="19" y="7" width="9" height="8" fill="none" stroke={trazo} />
      <rect x="19" y="17" width="9" height="8" fill="none" stroke={trazo} />
      <line x1="9" y1="31" x2="22" y2="31" stroke={trazo} stroke-width="3" />
    {/if}
  {/if}
</svg>
