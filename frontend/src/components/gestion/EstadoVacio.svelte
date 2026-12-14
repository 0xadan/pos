<script lang="ts">
  // Vacío de una lista de gestión (guía §3.10 y §9; bocetos PendienteVacia, CobrosRecibidosVacia): centrado dentro
  // del mismo contenedor; el ícono de trazo de 28 px tinta-3 a la izquierda de la frase de 18 px tinta-2 (separación
  // 10) y, debajo, la ayuda de 15; si hace falta, el botón punteado (`.boton-agregar`). Con `tarjeta` el vacío es
  // la tarjeta blanca (PendienteVacia); dentro de una tabla, no (CobrosRecibidosVacia). Sin ilustraciones.
  import type { Snippet } from 'svelte'

  interface Props {
    texto: string
    ayuda?: string
    /** 'lista' (renglones), 'check' (tilde en círculo: todo en orden) o 'tarjeta' (cobros). */
    icono?: 'lista' | 'check' | 'tarjeta'
    /** El vacío va en su propia tarjeta (blanca, borde, radio 12) que ocupa el lugar de la lista. */
    tarjeta?: boolean
    children?: Snippet
    testid?: string
  }
  let { texto, ayuda, icono = 'lista', tarjeta = false, children, testid }: Props = $props()
</script>

<div
  class="flex flex-1 flex-col items-center justify-center gap-[0.75em] px-[1.5em] py-[2.5em] text-center leading-[normal] text-tinta-2 {tarjeta
    ? 'min-h-0 rounded-[0.75em] border border-borde bg-superficie'
    : ''}"
  data-testid={testid}
>
  <p class="m-0 flex items-center gap-[0.5556em] text-[1.125em]" data-testid="vacio-titulo">
    <svg
      class="size-[1.5556em] shrink-0 text-tinta-3"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width="1.8"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
    >
      {#if icono === 'check'}<circle cx="12" cy="12" r="9"></circle><path d="m8 12 3 3 5-6"></path>{:else if icono === 'tarjeta'}<rect
          x="3"
          y="6"
          width="18"
          height="13"
          rx="2"
        ></rect><path d="M3 10h18M7 15h4"></path>{:else}<path d="M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01"></path>{/if}
    </svg>
    {texto}
  </p>
  {#if ayuda}<p class="m-0 text-[0.9375em]">{ayuda}</p>{/if}
  {#if children}{@render children()}{/if}
</div>
