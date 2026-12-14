<script lang="ts">
  // Insignia de estado (guía §3.8): radio 8, 4×10, 14/700. El texto lleva el símbolo o la palabra («✓ Al día»,
  // «… En trámite», «! Reintentando», «✕ Rechazada», «Manual»): nunca solo el color.
  export type TonoInsignia = 'exito' | 'info' | 'aviso' | 'error' | 'neutra' | 'factura'

  let { tono, texto, testid }: { tono: TonoInsignia; texto: string; testid?: string } = $props()
</script>

<span class="insignia insignia-{tono}" data-testid={testid} data-tono={tono}>{texto}</span>
