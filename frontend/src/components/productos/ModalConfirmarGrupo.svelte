<script lang="ts">
  // «¿Cambiar el precio del grupo?» (P-Cambiar-precio-del-grupo; RF-93, CP-77): antes de guardar se muestran los
  // productos que cambian, con su precio (o costo) de antes y de después. El servidor valida igual y pide la
  // confirmación.
  import { formatearPantalla } from '../../lib/dinero'
  import { textoCantidad } from '../../lib/grupoPrecio'
  import Boton from '../base/Boton.svelte'
  import Casilla from '../base/Casilla.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface FilaGrupo {
    /** Id del producto: es la clave de la fila (el nombre y el código se pueden repetir). */
    id?: number
    nombre: string
    codigo: string | null
    antesCentavos: number | null
    /** Costo de hoy, para cuando también cambia el costo. */
    antesCostoCentavos?: number | null
  }
  interface Props {
    nombreGrupo: string
    /** Precio nuevo; null si el cambio es solo del costo. */
    nuevoPrecioCentavos: number | null
    nuevoCostoCentavos?: number | null
    filas: FilaGrupo[]
    /** Cantidad de productos si no se pudo traer la lista (por defecto, la de `filas`). */
    cantidad?: number
    /** Producto desde cuya ficha se cambia (con `alSacarYCambiar` aparece el botón para cambiar solo ese). */
    nombreProducto?: string
    alSacarYCambiar?: () => void
    /** `mandarEtiquetas`: la casilla (ADR 0095); en un cambio solo de costo va `true` y no hay casilla. */
    alConfirmar: (mandarEtiquetas: boolean) => void
    alCancelar: () => void
    ocupado?: boolean
  }
  let { nombreGrupo, nuevoPrecioCentavos, nuevoCostoCentavos = null, filas, cantidad: total, nombreProducto, alSacarYCambiar, alConfirmar, alCancelar, ocupado = false }: Props = $props()

  let mandar = $state(true)

  const cantidad = $derived(total ?? filas.length)
  const cambiaPrecio = $derived(nuevoPrecioCentavos !== null)
  const importe = (c: number | null): string => (c === null ? '—' : formatearPantalla(c))
  const nuevo = $derived(cambiaPrecio ? nuevoPrecioCentavos : (nuevoCostoCentavos ?? null))
  const que = $derived(cambiaPrecio ? 'El precio nuevo' : 'El costo nuevo')
  const boton = $derived(cantidad === 1 ? (cambiaPrecio ? 'Cambiar el precio' : 'Cambiar el costo') : `Cambiar los ${cantidad}`)
</script>

<Ventana titulo="¿Cambiar {cambiaPrecio ? 'el precio' : 'el costo'} del grupo?" onCerrar={alCancelar} tamano="max-w-145" testid="modal-confirmar-grupo" cerrarDeshabilitado={ocupado}>
  <p class="m-0" data-testid="confirmar-grupo-texto">
    {#if nombreProducto}{nombreProducto} está en el grupo{:else}Grupo{/if} <b>«{nombreGrupo}»</b>. {que} vale para {cantidad === 1 ? textoCantidad(cantidad) : `los ${textoCantidad(cantidad)}`}:
    {#if cambiaPrecio && nuevoCostoCentavos !== null}<span class="text-tinta-suave">(el costo pasa a {importe(nuevoCostoCentavos)})</span>{/if}
  </p>
  {#if filas.length > 0}
    <div class="shrink-0 overflow-y-auto rounded-control border border-linea">
      <table class="w-full table-fixed border-collapse text-control" data-testid="confirmar-grupo-lista">
        <thead class="sobre-azul bg-azul text-minimo font-bold text-white">
          <tr class="h-6.5">
            <th class="pl-3 text-left">Producto</th>
            <th class="w-22 text-right">Antes</th>
            <th class="w-24 pr-3 text-right">Después</th>
          </tr>
        </thead>
        <tbody>
          {#each filas as f, i (f.id ?? `${i}-${f.codigo ?? f.nombre}`)}
            <tr class="h-9 border-b border-linea-renglon last:border-b-0" data-testid="confirmar-grupo-fila">
              <td class="truncate pl-3">{f.nombre}</td>
              <td class="text-right">{importe(cambiaPrecio ? f.antesCentavos : (f.antesCostoCentavos ?? null))}</td>
              <td class="pr-3 text-right font-bold">{importe(nuevo)}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}
  {#if cambiaPrecio}<Casilla bind:checked={mandar} data-testid="mandar-etiquetas" texto="Mandar {cantidad === 1 ? 'su etiqueta' : `las ${cantidad} etiquetas`} a la cola de impresión" />{/if}
  {#snippet pie()}
    {#if alSacarYCambiar}
      <Boton tamano="codigo" disabled={ocupado} onclick={alSacarYCambiar}>Sacarlo del grupo y cambiar solo este</Boton>
    {/if}
    <span class="flex-1"></span>
    <Boton tamano="codigo" data-foco-inicial onclick={alCancelar}>Volver</Boton>
    <Boton variante="principal" tamano="codigo" icono="listo" disabled={ocupado} data-testid="cambiar-grupo" onclick={() => alConfirmar(mandar)}>{boton}</Boton>
  {/snippet}
</Ventana>
