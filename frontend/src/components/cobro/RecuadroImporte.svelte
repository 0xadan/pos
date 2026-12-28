<script lang="ts">
  // El recuadro grande de abajo del cobro: «Vuelto $8.000», «Falta $11.000» o «Sobra $500», siempre igual.
  interface Props {
    etiqueta: string
    importe: string
    testid: string
    /** Texto en lugar de un importe («Enter: pagó justo», «—»). */
    suave?: boolean
  }
  const { etiqueta, importe, testid, suave = false }: Props = $props()
</script>

<div class="flex items-center gap-3 rounded-bloque border-2 border-azul bg-superficie px-4 py-2" role="status">
  <span class="text-control font-bold">{etiqueta}</span>
  <span class="flex-1"></span>
  <span
    class="whitespace-nowrap {suave
      ? 'flex min-h-12 items-center text-panel font-bold text-tinta-suave'
      : 'text-total leading-[1.1] font-black tracking-[-0.03em]'}"
    data-testid={testid}>{importe}</span
  >
</div>
