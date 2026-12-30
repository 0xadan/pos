<script lang="ts">
  // Lámina 04e «producto por peso» (y precio libre, con el campo «Importe»). El importe de acá es la vista previa.
  import type { ProductoConsultado } from '../../lib/busqueda'
  import { importeLinea, parsearCentavos, parsearGramosEnteros } from '../../lib/dinero'
  import { plata } from '../lib/fichaCelular'
  import type { VentaCelular } from '../stores/venta.svelte'
  import Hoja from './Hoja.svelte'
  import Icono from './Icono.svelte'

  let {
    producto,
    codigo,
    venta,
    cerrar,
    agregado = cerrar,
  }: {
    producto: Pick<ProductoConsultado, 'productoId' | 'nombre' | 'tipo' | 'precioKgCentavos'>
    codigo: string
    venta: VentaCelular
    cerrar: () => void
    agregado?: () => void
  } = $props()

  const pesable = $derived(producto.tipo === 'PESABLE')
  let texto = $state('')
  const valor = $derived(pesable ? parsearGramosEnteros(texto) : parsearCentavos(texto))
  const importe = $derived(pesable && valor !== null && valor > 0 && producto.precioKgCentavos !== null ? importeLinea(producto.precioKgCentavos, valor) : null)

  async function agregar(): Promise<void> {
    if (valor === null || valor <= 0) return
    const bien = pesable ? await venta.pesar(producto.productoId, valor) : await venta.libre(codigo, valor)
    if (bien) agregado()
  }
</script>

<Hoja titulo={producto.nombre} {cerrar}>
  <form
    onsubmit={(e) => {
      e.preventDefault()
      void agregar()
    }}
  >
    <label class="campo importe">
      <span>{pesable ? 'Peso' : 'Importe'}</span>
      <span class="caja">
        {#if !pesable}<span class="u" aria-hidden="true">$</span>{/if}
        <!-- svelte-ignore a11y_autofocus -->
        <input type="text" inputmode={pesable ? 'numeric' : 'decimal'} name={pesable ? 'gramos' : 'importe'} autocomplete="off" autofocus bind:value={texto} />
        {#if pesable}<span class="u" aria-hidden="true">g</span>{/if}
      </span>
    </label>
  </form>
  {#if pesable && producto.precioKgCentavos !== null}
    <div class="panel datos">
      <div class="dato"><span>Precio</span><b>{plata(producto.precioKgCentavos)} el kilo</b></div>
      <div class="dato"><span>Importe</span><b>{importe === null ? '' : plata(importe)}</b></div>
    </div>
  {/if}
  {#if venta.error}<p class="fallo" role="alert"><Icono nombre="error" />{venta.error}</p>{/if}
  {#snippet pie()}
    <button type="button" class="btn texto" onclick={cerrar}>Cancelar</button>
    <button type="button" class="btn lleno principal" disabled={venta.ocupado || valor === null || valor <= 0} onclick={() => void agregar()}>Agregar</button>
  {/snippet}
</Hoja>
