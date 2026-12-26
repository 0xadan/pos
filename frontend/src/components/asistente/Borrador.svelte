<script lang="ts">
  // Recuadro de un borrador (RF-83, H-Asistente): qué quedó armado y el botón que abre la pantalla donde se decide.
  import type { Snippet } from 'svelte'

  interface Props {
    tipo: string
    titulo: string
    detalle: string
    /** Lo que todavía no pasó. */
    rotulo?: string
    estado?: Snippet
    boton: Snippet
    testid?: string
  }
  let { tipo, titulo, detalle, rotulo = 'BORRADOR · no se guardó nada todavía', estado, boton, testid = 'asistente-borrador' }: Props = $props()
</script>

<div class="flex w-[78%] shrink-0 items-center gap-3 self-start rounded-bloque border-[1.5px] border-azul bg-superficie px-3 py-2.5 max-[1279px]:w-full" data-testid={testid} data-tipo={tipo}>
  <div class="min-w-0 flex-1">
    <div class="text-minimo font-extrabold text-azul">{rotulo}</div>
    <div class="text-control font-bold" data-testid="asistente-borrador-titulo">{titulo}</div>
    <div class="text-detalle text-tinta-suave">{detalle}</div>
  </div>
  {#if estado}{@render estado()}{/if}
  {@render boton()}
</div>
