<script lang="ts">
  // Cerrar un pedido enviado (RF-90, HU-14; T-PC6-03, dibujos PedidoRecibir y PedidoAnular). Sin PIN. «Recibir» avisa
  // cuántos productos quedaron con faltantes (la línea la arma `textoFaltantes`; sin faltantes no hay línea).
  import MarcoModal from '../../marco/MarcoModal.svelte'

  interface Props {
    modo: 'recibir' | 'anular'
    /** «Quedan 2 productos con faltantes.» o null (solo al recibir). */
    faltantes?: string | null
    ocupado: boolean
    alConfirmar: () => void
    alCerrar: () => void
  }
  let { modo, faltantes = null, ocupado, alConfirmar, alCerrar }: Props = $props()

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Escape' && !ev.defaultPrevented) {
      ev.preventDefault()
      if (!ocupado) alCerrar()
    }
  }
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal
  titulo={modo === 'recibir' ? '¿Marcar el pedido como recibido?' : '¿Anular el pedido?'}
  onCerrar={alCerrar}
  cerrarDeshabilitado={ocupado}
  tamano="h-[28.75em] max-w-[40em]"
  ariaCerrar="Cerrar"
  testid={modo === 'recibir' ? 'modal-recibir-pedido' : 'modal-anular-pedido'}
  alinearPie="libre"
>
  <div class="text-[1.25em] font-bold">No se puede deshacer.</div>
  {#if modo === 'recibir' && faltantes}<div class="text-tinta-suave" data-testid="recibir-faltantes">{faltantes}</div>{/if}

  {#snippet pie()}
    <button type="button" class="boton-secundario" data-foco-inicial data-testid="cerrar-pedido-volver" disabled={ocupado} onclick={alCerrar}>Volver</button>
    <span class="flex-1"></span>
    {#if modo === 'recibir'}
      <button type="button" class="boton-primario" disabled={ocupado} data-testid="cerrar-pedido-confirmar" onclick={alConfirmar}>Marcar recibido</button>
    {:else}
      <button type="button" class="boton-peligro" disabled={ocupado} data-testid="cerrar-pedido-confirmar" onclick={alConfirmar}>Anular pedido</button>
    {/if}
  {/snippet}
</MarcoModal>
