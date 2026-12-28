<script lang="ts">
  // Marcar un pago como pagado, anularlo o deshacer el «pagado» (lámina Q-Pago-marcar-y-anotar; RF-43, propuesta 0078).
  // Confirmación sin PIN (RN-21 no lo pide). Ninguna de las tres mueve la caja: el efectivo va con «Pago a proveedor».
  import { textoDetallePago } from '../../../lib/agendaVista'
  import type { PagoPendiente } from '../../../lib/agendaApi'
  import { formatearPantalla } from '../../../lib/dinero'
  import Aviso from '../../base/Aviso.svelte'
  import Boton from '../../base/Boton.svelte'
  import Ventana from '../../base/Ventana.svelte'

  interface Props {
    variante: 'pagado' | 'anular' | 'deshacer'
    pago: PagoPendiente
    ocupado: boolean
    /** Error de la llamada (un 404, un corte de red); los 409 los resuelve la agenda recargando. */
    error?: string | null
    alConfirmar: () => void
    alCerrar: () => void
  }
  let { variante, pago, ocupado, error = null, alConfirmar, alCerrar }: Props = $props()

  /** «compra A 0002-…» si nació de una compra con factura; si no, el concepto. */
  const detalleCorto = $derived.by(() => {
    const n = pago.compraId === null ? null : / · factura (.+)$/.exec(pago.concepto)
    return n === null ? pago.concepto : `compra ${n[1]}`
  })

  const TITULO = { pagado: 'Marcar como pagado', anular: 'Anular el pago', deshacer: 'Deshacer el pago' }
  const BOTON = { pagado: 'Marcar pagado', anular: 'Anular pago', deshacer: 'Deshacer el pago' }
  const TESTID = { pagado: 'modal-pago-pagado', anular: 'modal-pago-anular', deshacer: 'modal-pago-deshacer' }
</script>

<Ventana titulo={TITULO[variante]} onCerrar={alCerrar} cerrarDeshabilitado={ocupado} testid={TESTID[variante]}>
  <p class="m-0">
    <b data-testid="pago-confirmar-proveedor">{pago.proveedorNombre}</b>
    · <span data-testid="pago-confirmar-detalle">{variante === 'pagado' ? detalleCorto : textoDetallePago(pago)}</span>
    · <b>{formatearPantalla(pago.montoCentavos)}</b>
  </p>
  {#if variante === 'pagado'}
    <Aviso tipo="info" titulo="Esto no mueve la caja." texto="Si la plata sale del cajón, registralo en Caja con «Pago a proveedor»." />
  {:else if variante === 'anular'}
    <Aviso tipo="atencion" titulo="No se puede deshacer." texto="Si fue un error, anotá otro pago." />
  {:else}
    <Aviso tipo="info" titulo="Vuelve a la lista de pendientes." texto="Si lo pagaste desde la caja con «Pago a proveedor», ese movimiento de caja no se deshace." />
    {#if pago.repite}<p class="m-0 text-detalle text-tinta-suave">El pago del mes que viene queda como está.</p>{/if}
  {/if}
  {#if error}<Aviso tipo="error" titulo={error} rol="alert" testid="pago-confirmar-error" />{/if}

  {#snippet pie()}
    <Boton data-foco-inicial data-testid="pago-confirmar-volver" disabled={ocupado} onclick={alCerrar}>Volver</Boton>
    <Boton variante={variante === 'anular' ? 'peligro-lleno' : 'principal'} icono="listo" disabled={ocupado} data-testid="pago-confirmar" onclick={alConfirmar}>{BOTON[variante]}</Boton>
  {/snippet}
</Ventana>
