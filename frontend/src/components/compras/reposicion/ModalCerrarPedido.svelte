<script lang="ts">
  // Cerrar un pedido enviado (RF-90, HU-14; T-PC6-03, dibujos PedidoRecibir y PedidoAnular). Sin PIN. «Recibir» avisa
  // cuántos productos quedaron con faltantes (la línea la arma `textoFaltantes`; sin faltantes no hay línea).
  import Aviso from '../../base/Aviso.svelte'
  import Boton from '../../base/Boton.svelte'
  import Ventana from '../../base/Ventana.svelte'

  interface Props {
    modo: 'recibir' | 'anular'
    /** «Quedan 2 productos con faltantes.» o null (solo al recibir). */
    faltantes?: string | null
    ocupado: boolean
    alConfirmar: () => void
    alCerrar: () => void
  }
  let { modo, faltantes = null, ocupado, alConfirmar, alCerrar }: Props = $props()
</script>

<Ventana
  titulo={modo === 'recibir' ? 'Marcar el pedido como recibido' : 'Anular el pedido'}
  onCerrar={alCerrar}
  cerrarDeshabilitado={ocupado}
  testid={modo === 'recibir' ? 'modal-recibir-pedido' : 'modal-anular-pedido'}
>
  <Aviso tipo={modo === 'recibir' ? 'info' : 'atencion'} titulo="No se puede deshacer." texto={modo === 'recibir' ? 'El pedido se cierra sin cargar la compra.' : 'El pedido queda anulado.'} />
  {#if modo === 'recibir' && faltantes}<p class="m-0" data-testid="recibir-faltantes">{faltantes}</p>{/if}
  {#snippet pie()}
    <Boton data-foco-inicial data-testid="cerrar-pedido-volver" disabled={ocupado} onclick={alCerrar}>Volver</Boton>
    <Boton variante={modo === 'recibir' ? 'principal' : 'peligro-lleno'} data-testid="cerrar-pedido-confirmar" disabled={ocupado} onclick={alConfirmar}
      >{modo === 'recibir' ? 'Marcar recibido' : 'Anular pedido'}</Boton
    >
  {/snippet}
</Ventana>
