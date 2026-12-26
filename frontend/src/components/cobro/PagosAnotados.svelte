<script lang="ts">
  // Renglón de pagos del cobro (una sola pantalla, decisión del Dueño 2026-12-26): lo ya cobrado con ✓ y lo anotado
  // con su ✕. Tocar uno anotado lo trae al panel. No toma el foco (RN-15).
  import type { MedioPago } from '../../lib/cobro'
  import Icono from '../base/Icono.svelte'
  import type { NombreIcono } from '../base/iconos'

  export interface PagoAnotado {
    clave: string
    medio: MedioPago
    etiqueta: string
    monto: string
    /** null: ya cobrado, no se toca. */
    tramoId: number | null
  }
  interface Props {
    pagos: PagoAnotado[]
    enviando: boolean
    onVer: (tramoId: number) => void
    onQuitar: (tramoId: number) => void
  }
  const { pagos, enviando, onVer, onQuitar }: Props = $props()
  const ICONOS: Record<MedioPago, NombreIcono> = { EFECTIVO: 'efectivo', TRANSFERENCIA: 'transferencia', QR: 'qr', TARJETA: 'tarjeta', FIADO: 'fiado' }
  const sinFoco = (ev: MouseEvent): void => ev.preventDefault()
</script>

<div class="flex shrink-0 flex-wrap gap-2" role="group" aria-label="Pagos anotados" data-testid="cobro-pagos">
  {#each pagos as p (p.clave)}
    <div class="flex h-9.5 min-w-55 flex-1 items-center rounded-control border border-linea" data-testid="cobro-parte">
      {#if p.tramoId === null}
        <span class="flex min-w-0 flex-1 items-center gap-2 px-3"><Icono nombre={ICONOS[p.medio]} tamano={15} />{p.etiqueta}</span>
        <b>{p.monto}</b>
        <span class="flex items-center gap-1 px-3 text-detalle font-bold text-listo"><Icono nombre="listo" tamano={14} />Cobrado</span>
      {:else}
        {@const id = p.tramoId}
        <button
          type="button"
          tabindex="-1"
          disabled={enviando}
          onmousedown={sinFoco}
          onclick={() => onVer(id)}
          class="flex h-full min-w-0 flex-1 cursor-pointer items-center gap-2 rounded-control px-3 text-left enabled:hover:bg-azul-muy-claro disabled:cursor-default"
        >
          <Icono nombre={ICONOS[p.medio]} tamano={15} /><span class="flex-1">{p.etiqueta}</span><b>{p.monto}</b>
        </button>
        <button
          type="button"
          tabindex="-1"
          aria-label="Quitar {p.etiqueta} {p.monto}"
          disabled={enviando}
          onmousedown={sinFoco}
          onclick={() => onQuitar(id)}
          class="flex h-full w-9.5 shrink-0 cursor-pointer items-center justify-center rounded-control text-error enabled:hover:bg-error-fondo disabled:cursor-default"
          data-testid="cobro-quitar-pago"
        >
          <Icono nombre="cerrar" tamano={15} />
        </button>
      {/if}
    </div>
  {/each}
</div>
