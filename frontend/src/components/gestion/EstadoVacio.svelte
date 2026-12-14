<script lang="ts">
  // Vacío de una lista de gestión (guía §3.10 y §9; bocetos PendienteVacia, CobrosRecibidosVacia): centrado dentro
  // del mismo contenedor, ícono de trazo de 28 px tinta-3, frase de 18 px tinta-2 y ayuda de 15; debajo, si hace
  // falta, el botón punteado (`.boton-agregar`). Sin ilustraciones.
  import type { Snippet } from 'svelte'

  interface Props {
    texto: string
    ayuda?: string
    /** 'lista' (renglones) o 'check' (todo en orden). */
    icono?: 'lista' | 'check'
    children?: Snippet
    testid?: string
  }
  let { texto, ayuda, icono = 'lista', children, testid }: Props = $props()
</script>

<div class="flex flex-1 flex-col items-center justify-center gap-[0.75em] px-[1.5em] py-[2.5em] text-center leading-[normal]" data-testid={testid}>
  <svg class="size-[1.75em] text-tinta-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
    {#if icono === 'check'}<path d="M20 6 9 17l-5-5"></path>{:else}<path d="M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01"></path>{/if}
  </svg>
  <p class="m-0 text-[1.125em] text-tinta-2">{texto}</p>
  {#if ayuda}<p class="nota-gestion m-0">{ayuda}</p>{/if}
  {#if children}{@render children()}{/if}
</div>
