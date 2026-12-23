<script lang="ts">
  // «Stock de X» (RF-19, F-Impuestos-historial-y-stock): si el producto controla stock por su categoría o siempre. El
  // backend solo guarda la marca propia del producto (prendida o no): no existe «no controlar» contra su categoría. No
  // guarda nada: se guarda con el «Guardar» de la ficha.
  import { untrack } from 'svelte'
  import Boton from '../base/Boton.svelte'
  import Circulos from '../base/Circulos.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    nombre: string
    /** Marca propia del producto. */
    controla: boolean
    categoria: { nombre: string; controlaStock: boolean } | null
    onUsar: (controla: boolean) => void
    onCerrar: () => void
  }
  let { nombre, controla, categoria, onUsar, onCerrar }: Props = $props()
  let elegido = $state<'categoria' | 'siempre'>(untrack(() => (controla ? 'siempre' : 'categoria')))
</script>

<Ventana titulo="Stock de {nombre}" {onCerrar} tamano="max-w-105" testid="modal-control-stock">
  <Circulos
    rotulo="Control de stock"
    rotuloOculto
    testid="stock-controlar"
    opciones={[
      { id: 'categoria', nombre: 'Como diga su categoría', detalle: categoria === null ? undefined : `${categoria.nombre}: ${categoria.controlaStock ? 'se controla' : 'no se controla'}` },
      { id: 'siempre', nombre: 'Controlar siempre' },
    ]}
    {elegido}
    onElegir={(v) => (elegido = v as 'categoria' | 'siempre')}
  />
  <p class="m-0 text-detalle text-tinta-suave">Se guarda con «Guardar» de la ficha. Con el control de stock apagado en Configuración, no tiene efecto.</p>
  {#snippet pie()}
    <Boton onclick={onCerrar}>Volver</Boton>
    <Boton variante="principal" icono="listo" data-testid="stock-usar" onclick={() => onUsar(elegido === 'siempre')}>Usar</Boton>
  {/snippet}
</Ventana>
