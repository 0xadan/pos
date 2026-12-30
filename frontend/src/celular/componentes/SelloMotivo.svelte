<script lang="ts">
  // Por qué está en el pedido (láminas 04 y 04m): ícono y palabra.
  import type { NombreIcono } from '../iconos'
  import type { Motivo } from '../lib/compra'
  import Icono from './Icono.svelte'

  let { motivo }: { motivo: Motivo } = $props()

  const SELLOS: Record<Motivo, { clase: string; icono: NombreIcono; texto: string }> = {
    SE_ACABO: { clase: 'error', icono: 'falta', texto: 'Se acabó' },
    QUEDA_POCO: { clase: 'aten', icono: 'alerta', texto: 'Queda poco' },
    SE_VENDE: { clase: 'apagado', icono: 'ok', texto: 'Se vende' },
  }
  const s = $derived(SELLOS[motivo])
</script>

<span class="sello {s.clase}"><Icono nombre={s.icono} />{s.texto}</span>
