<script lang="ts">
  // Marcar un pago como pagado o anularlo (RF-43; T-PC6-03, dibujos PagoPagado y PagoAnular). Confirmación sin PIN
  // (RN-21 no lo pide). «Pagado» no saca plata de la caja: el efectivo va aparte con «Pago a proveedor» (Y).
  import { textoDetallePago } from '../../../lib/agendaVista'
  import type { PagoPendiente } from '../../../lib/agendaApi'
  import { formatearPantalla } from '../../../lib/dinero'
  import MarcoModal from '../../marco/MarcoModal.svelte'

  interface Props {
    variante: 'pagado' | 'anular'
    pago: PagoPendiente
    ocupado: boolean
    /** Error de la llamada (un 404, un corte de red); los 409 los resuelve la agenda recargando. */
    error?: string | null
    alConfirmar: () => void
    alCerrar: () => void
  }
  let { variante, pago, ocupado, error = null, alConfirmar, alCerrar }: Props = $props()

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Escape' && !ev.defaultPrevented) {
      ev.preventDefault()
      if (!ocupado) alCerrar()
    }
  }
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal
  titulo={variante === 'pagado' ? '¿Marcar como pagado?' : '¿Anular el pago?'}
  onCerrar={alCerrar}
  cerrarDeshabilitado={ocupado}
  tamano="h-[28.75em] max-w-[40em]"
  ariaCerrar="Cerrar"
  testid={variante === 'pagado' ? 'modal-pago-pagado' : 'modal-pago-anular'}
  alinearPie="libre"
>
  <div class="flex shrink-0 items-center gap-[1em] rounded-[0.75em] bg-fondo px-[1.125em] py-[1em]">
    <div class="flex min-w-0 flex-1 flex-col gap-[0.125em]">
      <div class="truncate text-[1.25em] font-bold" data-testid="pago-confirmar-proveedor">{pago.proveedorNombre}</div>
      <div class="truncate text-[0.9375em] text-tinta-2" data-testid="pago-confirmar-detalle">{textoDetallePago(pago)}</div>
    </div>
    <span class="text-[1.75em] font-extrabold tabular-nums">{formatearPantalla(pago.montoCentavos)}</span>
  </div>
  <div>
    <p class="m-0 text-[1.25em] font-bold">No se puede deshacer.</p>
    <p class="m-0 mt-[0.25em] text-tinta-suave">Si fue un error, anotá otro pago.</p>
  </div>
  {#if variante === 'pagado'}
    <!-- Recuadro al pie del cuerpo (dibujo PagoPagado). -->
    <p class="m-0 mt-auto shrink-0 rounded-[0.75em] bg-fondo px-[1em] py-[0.75em] text-[0.9375em]">No saca plata de la caja: el efectivo va con «Pago a proveedor» (Y).</p>
  {/if}
  {#if error}<p class="m-0 text-[0.9375em] font-semibold text-error" role="alert" data-testid="pago-confirmar-error">{error}</p>{/if}

  {#snippet pie()}
    <button type="button" class="boton-secundario" data-foco-inicial data-testid="pago-confirmar-volver" disabled={ocupado} onclick={alCerrar}>Volver</button>
    <span class="flex-1"></span>
    <button type="button" class={variante === 'pagado' ? 'boton-primario' : 'boton-peligro'} disabled={ocupado} data-testid="pago-confirmar" onclick={alConfirmar}
      >{variante === 'pagado' ? 'Marcar pagado' : 'Anular pago'}</button
    >
  {/snippet}
</MarcoModal>
