<script lang="ts">
  // Número repetido al guardar una boleta leída (RF-65): qué pasó y qué hacer. «Volver» recibe el foco (la salida
  // segura) y «Guardar igual» es la principal (no borra nada: no es irreversible). En la compra a mano es un aviso
  // arriba del formulario (lienzo Q-Factura-repetida).
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    mensaje: string
    proveedor: string
    numero: string
    alVolver: () => void
    alGuardarIgual: () => void
  }
  let { mensaje, proveedor, numero, alVolver, alGuardarIgual }: Props = $props()
</script>

<Ventana titulo="Número repetido" onCerrar={alVolver} ariaCerrar="Volver a la compra" testid="modal-numero-repetido">
  <p class="m-0 text-control font-bold">{mensaje}</p>
  <p class="m-0 text-detalle text-tinta-suave">{proveedor} · factura <b class="text-tinta">{numero}</b></p>

  {#snippet pie()}
    <Boton onclick={alVolver} data-foco-inicial>Volver</Boton>
    <Boton variante="principal" onclick={alGuardarIgual}>Guardar igual</Boton>
  {/snippet}
</Ventana>
