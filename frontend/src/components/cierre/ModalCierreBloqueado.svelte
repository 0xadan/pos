<script lang="ts">
  // Z con un ticket en curso (Z-Cierre-bloqueado): dice qué falta y lleva al ticket. Enter, Esc y «Volver» cierran (no
  // hay nada que confirmar). Modo MODAL: el lector se ignora.
  import { ticket } from '../../stores/ticket.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'

  let { onCerrar }: { onCerrar: () => void } = $props()

  const productos = $derived(ticket.estado.venta?.items.length ?? 0)

  export async function confirmar(): Promise<void> {
    onCerrar()
  }
</script>

<Ventana titulo="Todavía no se puede cerrar" idTitulo="titulo-cierre-bloqueado" tamano="max-w-140" testid="modal-cierre-bloqueado" {onCerrar}>
  <Aviso
    tipo="error"
    titulo="Hay un ticket abierto con {productos} {productos === 1 ? 'producto' : 'productos'}."
    texto="Cobralo, mandalo a espera o cancelalo."
    rol="alert"
    accion={{ texto: 'Ir al ticket', onclick: onCerrar }}
  />
  {#snippet pie()}
    <Boton variante="principal" sinFoco onclick={onCerrar}>Volver</Boton>
  {/snippet}
</Ventana>
