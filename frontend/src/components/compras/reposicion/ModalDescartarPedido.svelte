<script lang="ts">
  // Descartar el borrador (RF-90; T-PC6-02, dibujo PedidoDescartar). Sin PIN: es un borrador que nunca se mandó.
  import MarcoModal from '../../marco/MarcoModal.svelte'

  interface Props {
    ocupado: boolean
    alConfirmar: () => void
    alCerrar: () => void
  }
  let { ocupado, alConfirmar, alCerrar }: Props = $props()

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Escape' && !ev.defaultPrevented) {
      ev.preventDefault()
      if (!ocupado) alCerrar()
    }
  }

</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal titulo="¿Descartar el pedido?" onCerrar={alCerrar} cerrarDeshabilitado={ocupado} tamano="h-[28.75em] max-w-[40em]" ariaCerrar="Cerrar" testid="modal-descartar-pedido" alinearPie="libre">
  <div class="text-[1.25em] font-bold">No se puede deshacer.</div>

  {#snippet pie()}
    <button type="button" class="boton-secundario" data-foco-inicial data-testid="descartar-volver" disabled={ocupado} onclick={alCerrar}>Volver</button>
    <span class="flex-1"></span>
    <button type="button" class="boton-peligro" disabled={ocupado} data-testid="descartar-confirmar" onclick={alConfirmar}>Descartar pedido</button>
  {/snippet}
</MarcoModal>
