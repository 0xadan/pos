<script lang="ts">
  // Lámina 04e «producto por peso» (y precio libre, con el campo «Importe»). El importe de acá es la vista previa.
  import { formatearKg, gramosPorImporte, importeLinea, parsearCentavos, parsearGramosEnteros } from '../../lib/dinero'
  import { plata } from '../lib/fichaCelular'
  import type { TicketCelular } from '../lib/ticketCelular'
  import type { ProductoParaPesar } from '../stores/venta.svelte'
  import Hoja from './Hoja.svelte'
  import Icono from './Icono.svelte'

  let {
    producto,
    codigo,
    venta,
    cerrar,
    agregado = cerrar,
  }: {
    producto: ProductoParaPesar
    codigo: string
    venta: TicketCelular
    cerrar: () => void
    agregado?: () => void
  } = $props()

  const pesable = $derived(producto.tipo === 'PESABLE')
  /** Lámina 04h: «$4.000 de jamón». */
  let porImporte = $state(false)
  const enPeso = $derived(pesable && !porImporte)
  let texto = $state('')
  const valor = $derived(enPeso ? parsearGramosEnteros(texto) : parsearCentavos(texto))
  // Sin sistema la cuenta es la del ticket, con la oferta por kilo.
  const importe = $derived(
    enPeso && valor !== null && valor > 0 && producto.precioKgCentavos !== null
      ? (venta.vistaPesable?.(producto.productoId, { gramos: valor })?.importeCentavos ?? importeLinea(producto.precioKgCentavos, valor))
      : null,
  )
  const gramos = $derived(
    pesable && porImporte && valor !== null && valor > 0 && producto.precioKgCentavos !== null && producto.precioKgCentavos > 0
      ? (venta.vistaPesable?.(producto.productoId, { importeCentavos: valor })?.gramos ?? gramosPorImporte(valor, producto.precioKgCentavos))
      : null,
  )

  async function agregar(): Promise<void> {
    if (valor === null || valor <= 0) return
    const bien = enPeso
      ? await venta.pesar(producto.productoId, valor)
      : pesable
        ? await venta.pesarPorImporte!(producto.productoId, valor)
        : await venta.libre(codigo, valor)
    if (bien) agregado()
  }
</script>

<Hoja titulo={producto.nombre} {cerrar}>
  {#if pesable && venta.pesarPorImporte}
    <div class="opciones" role="group" aria-label="Cómo se carga">
      {#each [false, true] as m (m)}
        <button
          type="button"
          class="btn {porImporte === m ? 'tonal' : 'borde'}"
          aria-pressed={porImporte === m}
          onclick={() => {
            porImporte = m
            texto = ''
          }}>{#if porImporte === m}<Icono nombre="tilde" />{/if}{m ? 'Por importe' : 'Por peso'}</button
        >
      {/each}
    </div>
  {/if}
  <form
    onsubmit={(e) => {
      e.preventDefault()
      void agregar()
    }}
  >
    <label class="campo importe">
      <span>{enPeso ? 'Peso' : 'Importe'}</span>
      <span class="caja">
        {#if !enPeso}<span class="u" aria-hidden="true">$</span>{/if}
        <!-- svelte-ignore a11y_autofocus -->
        <input type="text" inputmode={enPeso ? 'numeric' : 'decimal'} name={enPeso ? 'gramos' : 'importe'} autocomplete="off" autofocus bind:value={texto} />
        {#if enPeso}<span class="u" aria-hidden="true">g</span>{/if}
      </span>
    </label>
  </form>
  {#if pesable && producto.precioKgCentavos !== null}
    <div class="panel datos">
      <div class="dato"><span>Precio</span><b>{plata(producto.precioKgCentavos)} el kilo</b></div>
      {#if enPeso}
        <div class="dato"><span>Importe</span><b>{importe === null ? '' : plata(importe)}</b></div>
      {:else}
        <div class="dato"><span>Peso</span><b>{gramos === null ? '' : formatearKg(gramos)}</b></div>
      {/if}
    </div>
  {/if}
  {#if venta.error}<p class="fallo" role="alert"><Icono nombre="error" />{venta.error}</p>{/if}
  {#snippet pie()}
    <button type="button" class="btn texto" onclick={cerrar}>Cancelar</button>
    <button type="button" class="btn lleno principal" disabled={venta.ocupado || valor === null || valor <= 0} onclick={() => void agregar()}>Agregar</button>
  {/snippet}
</Hoja>
