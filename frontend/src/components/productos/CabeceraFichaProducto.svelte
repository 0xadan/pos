<script lang="ts">
  // Cabecera de la ficha de producto (T-DIS-13, T-DIS-23): título, miga «Productos › Ficha», la nota de vencimiento como
  // insignia y las acciones «Volver a la lista», «Imprimir etiqueta» (abre «Etiquetas y carteles» con el producto tildado)
  // y «Guardar» (no está para el Cajero, RN-21). Queda fija arriba aunque el contenido se desplace.
  import type { Producto } from '../../lib/productosApi'
  import { pedirEtiquetasDeProductos } from '../../stores/eleccionEtiquetas.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'

  interface Props {
    titulo: string
    id: number | null
    producto: Producto | null
    soloLectura: boolean
    guardando: boolean
    textoVolver: string
    alCerrar: () => void
  }
  let { titulo, id, producto, soloLectura, guardando, textoVolver, alCerrar }: Props = $props()
</script>

<!-- «Guardar» siempre a la vista (T-DIS-13): tapa también el margen superior del contenido. -->
<div class="sticky top-[-1.25em] z-10 -mt-[1.25em] bg-fondo pt-[1.25em]" data-testid="acciones-ficha">
  <CabeceraGestion {titulo} idTitulo="titulo-producto" miga={[{ texto: 'Productos', href: '#/productos' }, { texto: id === null ? 'Nuevo' : 'Ficha' }]}>
    {#snippet insigniaMiga()}
      {#if producto?.notaVencimiento}
        <span class="insignia insignia-aviso min-w-0 max-w-[28em] truncate" data-testid="insignia-nota-vencimiento" title={producto.notaVencimiento}>! {producto.notaVencimiento}</span>
      {/if}
    {/snippet}
    {#snippet acciones()}
      <button type="button" class="boton-gestion" onclick={alCerrar}>{textoVolver}</button>
      {#if id !== null && producto !== null}
        <button type="button" class="boton-gestion" onclick={() => pedirEtiquetasDeProductos([id])}>Imprimir etiqueta</button>
      {/if}
      {#if !soloLectura}
        <button type="submit" form="form-producto" class="boton-gestion-primario" disabled={guardando}>{guardando ? 'Guardando…' : 'Guardar'}</button>
      {/if}
    {/snippet}
  </CabeceraGestion>
</div>
