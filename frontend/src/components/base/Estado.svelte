<script lang="ts">
  // Estado con ícono y palabra (nunca solo color). Reglas de ícono: `espera` (reloj) solo para tiempo; `apagado`
  // (círculo tachado) para apagado, no, de baja, anulada o terminada.
  import Icono from './Icono.svelte'
  import type { NombreIcono } from './iconos'

  export type TonoEstado = 'listo' | 'atencion' | 'error' | 'apagado' | 'info' | 'espera'

  interface Props {
    tono: TonoEstado
    texto: string
    /** Otro ícono que el del tono. */
    icono?: NombreIcono
    testid?: string
    class?: string
  }
  let { tono, texto, icono, testid, class: clase = '' }: Props = $props()

  const TONOS: Record<TonoEstado, { icono: NombreIcono; color: string }> = {
    listo: { icono: 'listo', color: 'text-listo' },
    atencion: { icono: 'atencion', color: 'text-atencion' },
    error: { icono: 'atencion', color: 'text-error' },
    apagado: { icono: 'prohibido', color: 'text-apagado' },
    info: { icono: 'info', color: 'text-azul' },
    espera: { icono: 'reloj', color: 'text-atencion' },
  }
  const t = $derived(TONOS[tono])
</script>

<span class="inline-flex min-w-0 items-center gap-1 text-detalle font-semibold whitespace-nowrap {t.color} {clase}" data-testid={testid}>
  <Icono nombre={icono ?? t.icono} tamano={14} /><span class="truncate">{texto}</span>
</span>
