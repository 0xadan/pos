<script lang="ts">
  // Movimientos de stock de un producto (RF-19, CP-94, T-NUE-137, propuesta 0133; #/productos/<id>/movimientos): cómo se
  // llegó al stock de ahora, del más nuevo al más viejo. Mismo marco que el historial completo de precios. Solo el
  // Dueño y solo lectura: se corrige con «Ajustar» en la ficha.
  import { onMount } from 'svelte'
  import { textoCantidadVendida } from '../../lib/fichaProductoVista'
  import { hrefGestion } from '../../lib/gestion'
  import { cambioMovimiento, crearCargaMovimientos, quedoMovimiento, quePaso } from '../../lib/movimientosStock.svelte'
  import { fechaHistorial } from '../../lib/productosVista'
  import { crearClienteStock, type ClienteStock } from '../../lib/stockApi'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import Tabla from '../base/Tabla.svelte'
  import Cargando from '../base/Cargando.svelte'

  interface Props {
    productoId: number
    cliente?: Pick<ClienteStock, 'movimientos'>
  }
  let { productoId, cliente = crearClienteStock(api) }: Props = $props()

  // La pantalla se monta de nuevo por producto ({#key} en Productos).
  // svelte-ignore state_referenced_locally
  const carga = crearCargaMovimientos(productoId, cliente)
  const v = carga.vista

  const COLUMNAS = [
    { id: 'cuando', titulo: 'Cuándo', ancho: 100 },
    { id: 'que', titulo: 'Qué pasó' },
    { id: 'cantidad', titulo: 'Cantidad', ancho: 110, derecha: true },
    { id: 'quedo', titulo: 'Quedó', ancho: 110, derecha: true },
    { id: 'quien', titulo: 'Quién', ancho: 140 },
  ]

  onMount(() => {
    void carga.recargar()
    return () => carga.cerrar()
  })
</script>

<section class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-bloque border border-linea bg-superficie text-texto" aria-label="Movimientos de stock" data-testid="movimientos-stock">
  <header class="flex shrink-0 items-center justify-between gap-3 border-b border-linea px-3 py-2.5">
    <div class="flex min-w-0 items-baseline gap-3">
      <h2 class="m-0 truncate text-pantalla font-extrabold">{v.nombre === '' ? 'Movimientos de stock' : `${v.nombre} · movimientos de stock`}</h2>
      {#if v.nombre !== ''}
        <span class="shrink-0 text-control text-tinta-suave" data-testid="movimientos-stock-ahora">
          {#if v.stockMilesimas === null}Hoy no se controla el stock{:else}Hay ahora <b class="text-tinta">{textoCantidadVendida(v.stockMilesimas, v.pesable)}</b>{/if}
        </span>
      {/if}
    </div>
    <a class="shrink-0 text-control font-bold text-azul" href={hrefGestion('productos', productoId)} data-testid="movimientos-volver">Volver a la ficha</a>
  </header>
  <div class="flex min-h-0 flex-1 flex-col gap-3 p-3">
    <div class="flex shrink-0 flex-wrap items-center gap-3">
      <FilaBotones
        opciones={[{ id: 'todo', nombre: 'Todo' }, { id: 'sin-ventas', nombre: 'Sin las ventas' }]}
        elegido={v.filtro}
        etiqueta="Qué movimientos ver"
        testid="movimientos-filtro"
        onElegir={(f) => void carga.filtrar(f as 'todo' | 'sin-ventas')}
      />
      <p class="m-0 text-detalle text-tinta-suave">Se anota solo lo que pasa con el control de stock prendido.</p>
    </div>
    {#if v.estado === 'error'}
      <Aviso tipo="error" titulo={v.mensaje} rol="alert" testid="movimientos-error" accion={{ texto: 'Reintentar', onclick: () => void carga.recargar(), testid: 'movimientos-reintentar' }} />
    {:else if v.estado === 'cargando'}
      <Cargando role="status" />
    {:else}
      <Tabla columnas={COLUMNAS} filas={v.movimientos} clave={(m) => m.id} etiqueta="Movimientos de stock" testid="movimientos-tabla" testidFila={() => 'movimiento-fila'}>
        {#snippet celda(m, c)}
          {#if c.id === 'cuando'}{fechaHistorial(m.fechaHora)}
          {:else if c.id === 'que'}<span class="block py-1.5 whitespace-normal wrap-anywhere">{quePaso(m)}</span>
          {:else if c.id === 'cantidad'}<b>{cambioMovimiento(m, v.pesable)}</b>
          {:else if c.id === 'quedo'}{quedoMovimiento(m, v.pesable)}
          {:else}<span title={m.usuario}>{m.usuario}</span>{/if}
        {/snippet}
        {#snippet vacio()}
          <EstadoVacio titulo={v.filtro === 'todo' ? 'Todavía no hay movimientos.' : 'Sin contar las ventas, todavía no hay movimientos.'} class="border-0" testid="movimientos-vacio" />
        {/snippet}
      </Tabla>
      {#if v.siguiente !== null}
        <div class="flex shrink-0 items-center gap-2.5">
          <Boton tamano="encabezado" disabled={v.masCargando} data-testid="movimientos-ver-mas" onclick={() => void carga.verMas()}>{v.masCargando ? 'Cargando…' : 'Ver más'}</Boton>
          {#if v.errorMas}<span role="alert" class="text-control font-semibold text-error">✕ {v.errorMas}</span>{/if}
        </div>
      {/if}
    {/if}
  </div>
</section>
