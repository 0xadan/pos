<script lang="ts">
  // Vacío de una lista de gestión (guía §3.10 y §9; bocetos PendienteVacia, CobrosRecibidosVacia): centrado dentro
  // del mismo contenedor; el ícono de trazo de 28 px tinta-3 a la izquierda de la frase de 18 px tinta-2 (separación
  // 10) y, debajo, la ayuda de 15; si hace falta, el botón punteado (`.boton-agregar`). Con `tarjeta` el vacío es
  // la tarjeta blanca (PendienteVacia); dentro de una tabla, no (CobrosRecibidosVacia). Sin ilustraciones.
  import type { Snippet } from 'svelte'

  interface Props {
    texto: string
    ayuda?: string
    /** 'lista' (renglones), 'check' (tilde en círculo: todo en orden), 'tarjeta' (cobros), 'persona' (persona con «+», UsuariosVacia: el ícono va arriba del texto), 'etiqueta', 'rayas', 'lupa' o 'ninguno' (solo la frase: un estado de configuración, no un resultado; ConciliacionCuentasVacia). */
    icono?: 'lista' | 'check' | 'tarjeta' | 'persona' | 'etiqueta' | 'rayas' | 'lupa' | 'documento' | 'tilde' | 'ninguno'
    /** El vacío va en su propia tarjeta (blanca, borde, radio 12) que ocupa el lugar de la lista. */
    tarjeta?: boolean
    children?: Snippet
    testid?: string
    /** El ícono va arriba de la frase (RentabilidadVacia, ComisionesVacia), no a la izquierda. */
    vertical?: boolean
  }
  let { texto, ayuda, icono = 'lista', tarjeta = false, children, testid, vertical = false }: Props = $props()
</script>

<div
  class="flex flex-1 flex-col items-center justify-center gap-[0.75em] px-[1.5em] py-[2.5em] text-center leading-[normal] text-tinta-2 {tarjeta
    ? 'min-h-0 rounded-[0.75em] border border-borde bg-superficie'
    : ''}"
  data-testid={testid}
>
  {#if icono === 'persona'}
    <!-- UsuariosVacia: ícono de 28 arriba de la frase de 18, separación 10. -->
    <svg class="size-[1.6471em] shrink-0 text-tinta-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"
      ><circle cx="10" cy="8" r="4"></circle><path d="M2 20c0-3.5 3.6-6 8-6 1.5 0 2.9.3 4.1.8M19 14v6M16 17h6"></path></svg
    >
    <p class="m-0 text-[1.0588em]" data-testid="vacio-titulo">{texto}</p>
  {:else}
  <p class="m-0 flex items-center gap-[0.5556em] text-[1.125em] {vertical ? 'flex-col' : ''}" data-testid="vacio-titulo">
    {#if icono !== 'ninguno'}
    <svg
      class="size-[1.5556em] shrink-0 text-tinta-3"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width={icono === 'tilde' ? 2.5 : 1.8}
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
    >
      {#if icono === 'tilde'}<path d="M5 12l5 5L20 7"></path>{:else if icono === 'check'}<circle cx="12" cy="12" r="9"></circle><path d="m8 12 3 3 5-6"></path>{:else if icono === 'etiqueta'}<path d="M3 12V3h9l9 9-9 9z"></path><circle cx="8" cy="8" r="1.5"></circle>{:else if icono === 'tarjeta'}<rect
          x="3"
          y="6"
          width="18"
          height="13"
          rx="2"
        ></rect><path d="M3 10h18M7 15h4"></path>{:else if icono === 'lupa'}<circle cx="11" cy="11" r="7"></circle><path d="m20 20-4-4"></path>{:else if icono === 'documento'}<path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z"></path><path d="M14 3v5h5M9 13h6M9 17h6"></path>{:else if icono === 'rayas'}<path d="M4 7h16M4 12h16M4 17h16"></path>{:else}<path d="M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01"></path>{/if}
    </svg>
    {/if}
    {texto}
  </p>
  {/if}
  {#if ayuda}<p class="m-0 text-[0.9375em]">{ayuda}</p>{/if}
  {#if children}{@render children()}{/if}
</div>
