<script lang="ts">
  // Descartar el borrador (RF-90; T-PC6-02, dibujo PedidoDescartar). Sin PIN: es un borrador que nunca se mandó.
  import Aviso from '../../base/Aviso.svelte'
  import Boton from '../../base/Boton.svelte'
  import Ventana from '../../base/Ventana.svelte'

  interface Props {
    ocupado: boolean
    alConfirmar: () => void
    alCerrar: () => void
  }
  let { ocupado, alConfirmar, alCerrar }: Props = $props()
</script>

<Ventana titulo="Descartar el pedido" onCerrar={alCerrar} cerrarDeshabilitado={ocupado} testid="modal-descartar-pedido">
  <Aviso tipo="atencion" titulo="No se puede deshacer." texto="El borrador se borra; no se mandó nada." />
  {#snippet pie()}
    <Boton data-foco-inicial data-testid="descartar-volver" disabled={ocupado} onclick={alCerrar}>Volver</Boton>
    <Boton variante="peligro-lleno" data-testid="descartar-confirmar" disabled={ocupado} onclick={alConfirmar}>Descartar pedido</Boton>
  {/snippet}
</Ventana>
