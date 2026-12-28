<script lang="ts">
  // «Stock de X» (RF-19, F-Impuestos-historial-y-stock, T-NUE-27): como diga la categoría, controlar siempre o no
  // controlar. «Guardar» lo guarda en el momento (lo hace la ficha). Solo el Dueño verificado.
  import { onMount, untrack } from 'svelte'
  import { stockGlobal } from '../../stores/stockGlobal.svelte'
  import Boton from '../base/Boton.svelte'
  import Circulos from '../base/Circulos.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { hrefGestion } from '../../lib/gestion'
  import type { ControlStock } from '../../lib/productosApi'

  interface Props {
    nombre: string
    control: ControlStock
    categoria: { nombre: string; controlaStock: boolean } | null
    onGuardar: (control: ControlStock) => void
    onCerrar: () => void
    ocupado?: boolean
  }
  let { nombre, control, categoria, onGuardar, onCerrar, ocupado = false }: Props = $props()
  let elegido = $state<ControlStock>(untrack(() => control))
  onMount(() => void stockGlobal.cargar())
</script>

<Ventana titulo="Stock de {nombre}" {onCerrar} tamano="max-w-100" testid="modal-control-stock">
  <Circulos
    rotulo="Control de stock"
    rotuloOculto
    testid="stock-controlar"
    opciones={[
      { id: 'categoria', nombre: 'Como diga su categoría', detalle: categoria === null ? undefined : `${categoria.nombre}: ${categoria.controlaStock ? 'se controla' : 'no se controla'}` },
      { id: 'siempre', nombre: 'Controlar siempre' },
      { id: 'no_controlar', nombre: 'No controlar', detalle: 'no descuenta ni avisa faltantes' },
    ]}
    {elegido}
    onElegir={(v) => (elegido = v as ControlStock)}
  />
  <p class="m-0 text-detalle text-tinta-suave">
    {#if stockGlobal.cargado && !stockGlobal.activo}
      El control de stock está apagado en <a class="font-semibold text-azul underline" href={hrefGestion('configuracion', 'fiado')}>Configuración</a>: esto no tiene efecto.
    {/if}
    La categoría se cambia en <a class="font-semibold text-azul underline" href={hrefGestion('productos', 'categorias')}>Categorías y rubros</a>.
  </p>
  {#snippet pie()}
    <Boton onclick={onCerrar}>Volver</Boton>
    <Boton variante="principal" icono="listo" data-testid="stock-usar" {ocupado} onclick={() => onGuardar(elegido)}>Guardar</Boton>
  {/snippet}
</Ventana>
