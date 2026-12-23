<script lang="ts">
  // Columna izquierda del cobro en partes (lienzo K-Mixto): una tarjeta por parte con su estado en palabras (cargada,
  // cobrada, por cobrar), «Agregar otro pago» y si las partes completan el ticket.
  import type { Snippet } from 'svelte'
  import type { MedioPago } from '../../lib/cobro'
  import Icono from '../base/Icono.svelte'
  import type { NombreIcono } from '../base/iconos'
  import type { FilaParte } from './vistaCobro'

  interface Props {
    filas: FilaParte[]
    /** Lo que falta para completar, formateado; null si está completo. */
    falta: string | null
    enviando: boolean
    onVer: (tramoId: number) => void
    sumar: Snippet
  }
  const { filas, falta, enviando, onVer, sumar }: Props = $props()
  const ICONOS: Record<MedioPago, NombreIcono> = { EFECTIVO: 'efectivo', TRANSFERENCIA: 'transferencia', QR: 'qr', TARJETA: 'tarjeta', FIADO: 'fiado' }
</script>

<div class="flex w-59 shrink-0 flex-col gap-1.5 max-xl:w-52" data-testid="cobro-partes">
  <h3 class="m-0 px-0.5 pb-0.5 text-detalle font-bold text-tinta-suave">Partes del pago</h3>
  {#each filas as f (f.clave)}
    <button
      type="button"
      tabindex="-1"
      aria-pressed={f.elegida}
      disabled={f.tramoId === null || enviando}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => f.tramoId !== null && onVer(f.tramoId)}
      class="flex min-h-14.5 shrink-0 cursor-pointer items-center gap-2.5 rounded-control border px-3 text-left disabled:cursor-default {f.elegida
        ? 'border-azul bg-azul text-white'
        : 'border-linea bg-superficie text-tinta enabled:hover:bg-azul-muy-claro'}"
      data-testid="cobro-fila-parte"
    >
      <Icono nombre={ICONOS[f.medio]} tamano={16} />
      <span class="min-w-0 flex-1">
        <span class="block truncate text-detalle">{f.titulo}</span>
        <span class="flex items-center gap-2">
          <b class="text-panel">{f.importe}</b>
          <span class="flex-1"></span>
          {#if f.estado}
            <span class="flex items-center gap-1 text-minimo font-bold {f.elegida ? '' : f.estado === 'Cobrada' ? 'text-listo' : 'text-tinta-suave'}">
              {#if f.estado === 'Cobrada'}<Icono nombre="listo" tamano={13} />{/if}{f.estado}
            </span>
          {/if}
        </span>
      </span>
    </button>
  {/each}
  {@render sumar()}
  <p class="m-0 flex items-center gap-1.5 px-0.5 pt-1.5 text-control font-bold {falta === null ? 'text-listo' : 'text-atencion'}">
    <Icono nombre={falta === null ? 'listo' : 'atencion'} tamano={15} />{falta === null ? 'Completo: no falta nada' : `Falta ${falta}`}
  </p>
</div>
