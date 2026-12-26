<script lang="ts">
  // «El precio es distinto» (P-Grupo-precio-distinto; RF-93, CP-79): lo que cambia del producto al sumarlo, antes y
  // después. Toma el precio y el costo del grupo; lo que vale lo decide el servidor al confirmar.
  import { formatearPantalla } from '../../lib/dinero'
  import { diferenciaConGrupo, type PrecioYCosto } from '../../lib/grupoPrecio'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Casilla from '../base/Casilla.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    nombreGrupo: string
    /** Nombre del producto que se suma. */
    nombreProducto?: string
    productoPrecioCentavos: number | null
    productoCostoCentavos: number | null
    grupoPrecioCentavos: number | null
    grupoCostoCentavos: number | null
    alConfirmar: (mandarEtiquetas: boolean) => void
    alCancelar: () => void
    ocupado?: boolean
    error?: string | null
  }
  let { nombreGrupo, nombreProducto = 'Este producto', productoPrecioCentavos, productoCostoCentavos, grupoPrecioCentavos, grupoCostoCentavos, alConfirmar, alCancelar, ocupado = false, error = null }: Props = $props()

  let mandar = $state(true)

  const producto = $derived<PrecioYCosto>({ precioCentavos: productoPrecioCentavos, costoCentavos: productoCostoCentavos })
  const grupo = $derived<PrecioYCosto>({ precioCentavos: grupoPrecioCentavos, costoCentavos: grupoCostoCentavos })
  const d = $derived(diferenciaConGrupo(producto, grupo))
  const importe = (c: number | null): string => (c === null || c === 0 ? '—' : formatearPantalla(c))
</script>

<Ventana titulo={d.precioDistinto ? 'El precio es distinto' : 'El costo es distinto'} onCerrar={alCancelar} tamano="max-w-125" testid="modal-precio-distinto" cerrarDeshabilitado={ocupado}>
  <p class="m-0">
    {#if d.precioDistinto}
      <b>{nombreProducto}</b> hoy vale <b>{importe(producto.precioCentavos)}</b> y el grupo <b>{importe(grupo.precioCentavos)}</b>. Al sumarlo toma el precio y el costo del grupo.
    {:else}
      <b>{nombreProducto}</b> tiene el costo en <b>{importe(producto.costoCentavos)}</b> y el grupo «{nombreGrupo}» en <b>{importe(grupo.costoCentavos)}</b>. Al sumarlo toma el costo del grupo.
    {/if}
  </p>
  <dl class="m-0 overflow-hidden rounded-control border border-linea text-control">
    {#if d.precioDistinto}
      <div class="flex h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-3 last:border-b-0">
        <dt class="min-w-0 truncate">Precio de {nombreProducto}</dt>
        <dd class="m-0 shrink-0 font-bold"><span data-testid="precio-producto">{importe(producto.precioCentavos)}</span> → <span data-testid="precio-grupo">{importe(grupo.precioCentavos)}</span></dd>
      </div>
    {/if}
    {#if d.costoDistinto}
      <div class="flex h-7.5 items-center justify-between gap-2 px-3">
        <dt>Costo</dt>
        <dd class="m-0 font-bold">
          <span data-testid={d.precioDistinto ? undefined : 'precio-producto'}>{importe(producto.costoCentavos)}</span> →
          <span data-testid={d.precioDistinto ? undefined : 'precio-grupo'}>{importe(grupo.costoCentavos)}</span>
        </dd>
      </div>
    {/if}
  </dl>
  {#if d.precioDistinto}<Casilla bind:checked={mandar} data-testid="mandar-etiquetas" texto="Mandar su etiqueta a la cola de impresión" />{/if}
  {#if error}<Aviso tipo="error" texto={error} rol="alert" />{/if}
  {#snippet pie()}
    <Boton tamano="codigo" data-foco-inicial onclick={alCancelar}>No sumarlo</Boton>
    <Boton variante="principal" tamano="codigo" icono="listo" disabled={ocupado} data-testid="sumar-al-grupo" onclick={() => alConfirmar(mandar)}>Sumar con el precio del grupo</Boton>
  {/snippet}
</Ventana>
