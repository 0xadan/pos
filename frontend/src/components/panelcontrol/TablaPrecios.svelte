<script lang="ts">
  // Pestaña «Precios desactualizados» del panel Control (RF-45, HU-15; dibujos Almacén ControlPrecios y
  // ControlPreciosVacia): Producto · Categoría (con el punto del rubro; el nombre siempre acompaña) · Precio ·
  // Sin cambio · «Cambiar precio ›», que abre la ficha. Orden de la API (el más viejo primero). «Ver más» al pie.
  import { hayMas, textoDias, textoPrecioFila, textoVacioPrecios } from '../../lib/panelControl'
  import type { ProductoDesactualizado } from '../../lib/preciosDesactualizadosApi'
  import { claveRubro, clasesRubro } from '../../lib/rubros'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'

  interface Props {
    filas: readonly ProductoDesactualizado[]
    total: number
    dias: number
    cargandoMas: boolean
    alCambiar: (productoId: number) => void
    alVerMas: () => void
  }
  let { filas, total, dias, cargandoMas, alCambiar, alVerMas }: Props = $props()

  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_11.25em_7.5em_7.5em_10.25em]'
  const ENCABEZADOS = [
    { texto: 'Producto' },
    { texto: 'Categoría' },
    { texto: 'Precio', alinear: 'derecha' as const },
    { texto: 'Sin cambio', alinear: 'derecha' as const },
    { texto: '' },
  ]
</script>

<TablaGestion columnas={COLUMNAS} encabezados={ENCABEZADOS} etiqueta="Precios desactualizados" vacia={filas.length === 0} testid="tabla-precios">
  {#snippet vacio()}
    <EstadoVacio icono="check" texto={textoVacioPrecios(dias)} testid="precios-vacio" />
  {/snippet}
  {#each filas as p (p.productoId)}
    <FilaGestion columnas={COLUMNAS} testid="fila-precio" datos={{ 'data-id': String(p.productoId) }}>
      <span role="cell" class="celda-gestion font-bold">{p.nombre}</span>
      <span role="cell" class="celda-gestion flex items-center gap-[0.5em] text-tinta-2">
        {#if claveRubro(p.rubroNombre) !== 'neutro'}<span aria-hidden="true" class="size-[0.625em] shrink-0 rounded-[0.1875em] {clasesRubro(p.rubroNombre).punto}"></span>{/if}
        <span class="truncate">{p.categoriaNombre}</span>
      </span>
      <span role="cell" class="celda-gestion text-right tabular-nums" data-testid="precio-fila">{textoPrecioFila(p)}</span>
      <span role="cell" class="celda-gestion text-right font-bold tabular-nums" data-testid="dias-fila">{textoDias(p.diasSinCambio)}</span>
      <span role="cell" class="flex justify-end">
        <button type="button" class="boton-fila" data-testid="cambiar-precio" onclick={() => alCambiar(p.productoId)}>
          Cambiar precio<svg class="size-[1.1429em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m9 6 6 6-6 6"></path></svg>
        </button>
      </span>
    </FilaGestion>
  {/each}
  {#if hayMas(filas.length, total)}
    <div class="flex justify-center px-[1.125em] py-[0.875em]">
      <button type="button" class="boton-gestion" data-testid="precios-ver-mas" disabled={cargandoMas} onclick={alVerMas}>Ver más</button>
    </div>
  {/if}
</TablaGestion>
