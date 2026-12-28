<script lang="ts">
  // Tarjeta de un pendiente que pide una decisión (hoy, elegir a qué transferencia corresponde un cobro): ícono y
  // palabra (nunca solo el color), título, frase y datos; `detalle` se despliega debajo.
  import type { Snippet } from 'svelte'
  import Icono from '../base/Icono.svelte'
  import type { NombreIcono } from '../base/iconos'

  type EstadoTarjeta = 'aviso' | 'error' | 'info'

  interface Props {
    estado: EstadoTarjeta
    titulo: string
    frase?: string
    datos?: string
    acciones?: Snippet
    detalle?: Snippet
    detalleAbierto?: boolean
    testid?: string
    /** Ya no se dibuja (lo reemplaza el ícono del estado). */
    simbolo?: string
  }
  let { estado, titulo, frase, datos, acciones, detalle, detalleAbierto = false, testid }: Props = $props()

  const ESTADOS: Record<EstadoTarjeta, { caja: string; color: string; icono: NombreIcono }> = {
    aviso: { caja: 'border-atencion-borde bg-atencion-fondo', color: 'text-atencion', icono: 'atencion' },
    error: { caja: 'border-error-borde bg-error-fondo', color: 'text-error', icono: 'atencion' },
    info: { caja: 'border-info-borde bg-azul-muy-claro', color: 'text-azul', icono: 'info' },
  }
  const e = $derived(ESTADOS[estado])
</script>

<li class="flex shrink-0 flex-col rounded-control border px-2.5 py-2 text-control {e.caja}" data-testid={testid} data-estado={estado}>
  <div class="flex items-center gap-2.5">
    <Icono nombre={e.icono} tamano={18} class={e.color} />
    <div class="min-w-0 flex-1">
      <p class="m-0 font-bold">{titulo}</p>
      {#if frase}<p class="m-0 text-tinta-suave">{frase}</p>{/if}
      {#if datos}<p class="m-0 text-detalle text-tinta-suave">{datos}</p>{/if}
    </div>
    {#if acciones}<div class="flex shrink-0 flex-wrap items-center justify-end gap-2">{@render acciones()}</div>{/if}
  </div>
  {#if detalle && detalleAbierto}
    <div class="mt-1 pl-7">{@render detalle()}</div>
  {/if}
</li>
