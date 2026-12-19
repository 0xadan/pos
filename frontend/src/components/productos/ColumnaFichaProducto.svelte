<script lang="ts">
  // Columna derecha de la ficha (RF-56, RF-19, RF-12; bocetos 01, 02, 05, 06 y 13): tarjeta «Foto», tarjeta «Stock» (como
  // tarjeta propia desde T-DIS-23) e «Historial de precios». En el alta la foto elegida espera en memoria y no hay stock
  // ni historial. El Cajero ve la foto (sin «Quitar fondo» ni «Quitar foto») y el stock, nada más (RN-21).
  import type { FotoAlta } from '../../lib/fotoAlta.svelte'
  import type { AvisoFoto } from '../../lib/fotoProducto'
  import type { Producto, ClienteProductos } from '../../lib/productosApi'
  import type { VistaFilaStock } from '../../lib/stockFicha'
  import FilaStock from './FilaStock.svelte'
  import ModalAjustarStock from './ModalAjustarStock.svelte'
  import FotoProducto from './FotoProducto.svelte'
  import HistorialPrecio from './HistorialPrecio.svelte'

  interface Props {
    id: number | null
    producto: Producto | null
    esDueno: boolean
    puedeVerHistorial: boolean
    productosApi: ClienteProductos
    versionHistorial: number
    vistaStock: VistaFilaStock
    controla: boolean
    onControla: (v: boolean) => void
    /** El stock cambió (tras «Ajustar stock»): la ficha actualiza el producto sin tocar lo que se esté editando. */
    alStock: (p: Producto) => void
    /** Alta: la foto elegida o sugerida, que espera hasta crear el producto. */
    foto: FotoAlta
    alCambiarFoto: (url: string | null, conservaAtribucion?: boolean) => void
    alAvisoFoto: (a: AvisoFoto | null) => void
  }
  let {
    id,
    producto,
    esDueno,
    puedeVerHistorial,
    productosApi,
    versionHistorial,
    vistaStock,
    controla,
    onControla,
    alStock,
    foto,
    alCambiarFoto,
    alAvisoFoto,
  }: Props = $props()

  let ajustando = $state(false)

  async function releer(): Promise<number> {
    const p = await productosApi.ver(id!)
    if (producto !== null) alStock(p)
    return p.stockMilesimas ?? 0
  }
</script>

{#if id === null || producto !== null || puedeVerHistorial}
  <!-- Columna de 300 px: Foto (también para el Cajero, fuera del fieldset de solo lectura), Stock e Historial. -->
  <div class="flex min-h-0 w-[18.75em] shrink-0 flex-col gap-[0.75em] self-stretch" data-testid="columna-ficha">
    {#if id === null}
      <FotoProducto
        productoId={null}
        fotoUrl={foto.vista}
        {esDueno}
        alCambiar={() => {}}
        alAviso={alAvisoFoto}
        alElegirDiferida={(f, v) => foto.elegirDiferida(f, v)}
        sugerida={foto.sugerida}
        sugeridaElegida={foto.sugeridaElegida}
        atribucion={foto.sugeridaElegida ? foto.sugerida : null}
        alUsarSugerida={() => foto.usarSugerida()}
      />
    {:else if producto !== null}
      <FotoProducto
        productoId={id}
        fotoUrl={producto.fotoUrl}
        {esDueno}
        atribucion={producto.fotoAtribucion ?? null}
        alCambiar={alCambiarFoto}
        alAviso={alAvisoFoto}
      />
      <FilaStock vista={vistaStock} {controla} {onControla} onAjustar={() => (ajustando = true)} />
    {/if}
    {#if id !== null && puedeVerHistorial}
      <div class="flex min-h-0 flex-1 flex-col [&>section]:min-h-0 [&>section]:flex-1">
        <HistorialPrecio productoId={id} {productosApi} version={versionHistorial} />
      </div>
    {/if}
  </div>
{/if}
{#if ajustando && id !== null && producto !== null}
  <ModalAjustarStock
    productoId={id}
    nombre={producto.nombre}
    pesable={producto.tipo === 'PESABLE'}
    stockActualMilesimas={producto.stockMilesimas ?? 0}
    releerStock={releer}
    onCerrar={() => (ajustando = false)}
    onHecho={() => {
      ajustando = false
      void releer().catch(() => {})
    }}
  />
{/if}
