<script lang="ts">
  // Ícono de la píldora de un rubro (lienzo CajaRubros, versión 00f4): 20 px, trazo 2, en el color del rubro
  // (`currentColor`; blanco en la píldora elegida). Un rubro sin ícono propio lleva el cuadradito de color.
  // Solo presentación.
  import { claveRubro } from '../../lib/rubros'

  let { rubro, clasePunto }: { rubro: string | 'mas'; clasePunto: string } = $props()
  const clave = $derived(rubro === 'mas' ? 'mas' : claveRubro(rubro))
</script>

{#if clave === 'mas' || clave === 'fiambreria' || clave === 'panaderia' || clave === 'verduleria' || clave === 'almacen'}
  <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" class="flex-none">
    {#if clave === 'mas'}
      <path d="M12 3.5l2.6 5.3 5.9.9-4.3 4.1 1 5.8-5.2-2.7-5.2 2.7 1-5.8L3.5 9.7l5.9-.9z"></path>
    {:else if clave === 'fiambreria'}
      <path d="M3 18h18v-6.5L9.5 6 3 10.5z"></path><path d="M3 10.5l18 1"></path><circle cx="8" cy="14.6" r="1.3"></circle><circle cx="14.5" cy="15.2" r="1.6"></circle><circle cx="18" cy="14" r=".6"></circle>
    {:else if clave === 'panaderia'}
      <path d="M5 18.5v-6.2A3.6 3.6 0 0 1 8.4 6.5h7.2a3.6 3.6 0 0 1 3.4 5.8v6.2z"></path><path d="M9.5 10l-1 2.5M13 10l-1 2.5M16.5 10l-1 2.5"></path>
    {:else if clave === 'verduleria'}
      <path d="M5.5 18.5C5.5 10 11 5 19 4.5 18.5 12.5 13.5 18 5.5 18.5z"></path><path d="M5.5 18.5 13 11"></path>
    {:else}
      <path d="M3.5 10h17l-1.8 9H5.3z"></path><path d="M8 10l4-5.5 4 5.5"></path><path d="M9.5 13.5v2.5M14.5 13.5v2.5"></path>
    {/if}
  </svg>
{:else}
  <span aria-hidden="true" class="inline-block h-[0.65em] w-[0.65em] flex-none rounded-[3px] {clasePunto}"></span>
{/if}
