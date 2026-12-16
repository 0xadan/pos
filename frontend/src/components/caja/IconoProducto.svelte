<script lang="ts">
  // Ícono de un producto del panel (T-DIS-07 D4): trazos del lienzo Almacén, 24×24, en el color del
  // rubro (`currentColor`). Solo presentación.
  import type { NombreIcono } from '../../lib/iconoProducto'

  let { nombre, tamano = 30 }: { nombre: NombreIcono; tamano?: number } = $props()
</script>

<svg width={tamano} height={tamano} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" class="flex-none">
  {#if nombre === 'fiambre'}
    <ellipse cx="9" cy="12" rx="6" ry="7"></ellipse><path d="M9 5h7c3 0 5 3 5 7s-2 7-5 7H9"></path><path d="M8 10h.01M10 14h.01"></path>
  {:else if nombre === 'pan'}
    <path d="M4 18c-2-1-2-5 0-6 0-4 4-6 8-6s8 2 8 6c2 1 2 5 0 6z"></path><path d="m8 9 2 3M13 8l2 3"></path>
  {:else if nombre === 'facturas'}
    <path d="M3 16c0-6 4-10 9-10s9 4 9 10c-2 1-4 0-5-2-1-2-2-2-4-2s-3 0-4 2c-1 2-3 3-5 2z"></path><path d="m9 7 1 5M15 7l-1 5"></path>
  {:else if nombre === 'verdura'}
    <path d="M12 8c-3-2-7 0-7 5s3 8 5 8c1 0 1-.5 2-.5s1 .5 2 .5c2 0 5-3 5-8s-4-7-7-5z"></path><path d="M12 8c0-3 1-5 4-5"></path>
  {:else if nombre === 'huevos'}
    <path d="M12 3c4 0 7 6 7 11a7 7 0 0 1-14 0c0-5 3-11 7-11z"></path>
  {:else if nombre === 'oferta'}
    <path d="M3 12V3h9l9 9-9 9z"></path><circle cx="8" cy="8" r="1.5"></circle>
  {:else if nombre === 'almacen'}
    <path d="M5 9h14l-1.5 10h-11z"></path><path d="m9 9 3-5 3 5"></path>
  {:else if nombre === 'bebida'}
    <path d="M10 3h4"></path><path d="M10 3v4l-2 3v10a1 1 0 0 0 1 1h6a1 1 0 0 0 1-1V10l-2-3V3"></path>
  {:else if nombre === 'lacteo'}
    <path d="M8 3h8l2 5v13H6V8z"></path><path d="M6 8h12"></path>
  {:else if nombre === 'perfumeria'}
    <path d="M9 10h6v11H9z"></path><path d="M10 10V7h4v3"></path><path d="M12 4v3M14 4h2"></path>
  {:else if nombre === 'balanza'}
    <path d="M12 4v16M6 20h12M5 8h14"></path><path d="m5 8-2.5 6a3 3 0 0 0 5 0zM19 8l-2.5 6a3 3 0 0 0 5 0z"></path>
  {:else}
    <path d="M6 3h12v18l-3-2-3 2-3-2-3 2z"></path><path d="M9 8h6M9 12h6"></path>
  {/if}
</svg>
