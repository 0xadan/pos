<script lang="ts">
  // «Cambiar categoría» de los productos marcados en la lista (RF-62). Cambia solo la categoría: ni precio, ni costo, ni
  // marca. Solo el Dueño.
  import { mensajeError } from '../../lib/api'
  import { cambiarCategoria } from '../../lib/categorizar'
  import type { Categoria, Producto, Rubro } from '../../lib/productosApi'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { miles } from '../../lib/dinero'

  interface Props {
    productos: Producto[]
    rubros: Rubro[]
    categorias: Categoria[]
    onCerrar: () => void
    onCambiados: (r: { ids: number[]; rechazados: number; categoria: string }) => void
  }
  let { productos, rubros, categorias, onCerrar, onCambiados }: Props = $props()

  let elegida = $state('')
  let guardando = $state(false)
  let error = $state<string | null>(null)
  const n = $derived(productos.length)

  async function guardar(): Promise<void> {
    const c = categorias.find((x) => String(x.id) === elegida)
    if (guardando || c === undefined) return
    if (productos.every((p) => p.categoriaId === c.id)) {
      error = 'Ya están en esa categoría.'
      return
    }
    guardando = true
    error = null
    try {
      const r = await cambiarCategoria(api, productos, c.id)
      onCambiados({ ids: r.aplicados, rechazados: r.rechazados, categoria: c.nombre })
    } catch (e) {
      error = mensajeError(e)
    } finally {
      guardando = false
    }
  }
</script>

<Ventana titulo="Cambiar categoría" {onCerrar} cerrarDeshabilitado={guardando} testid="modal-categoria-varios">
  <ListaElegir rotulo="Categoría" value={elegida} onchange={(v) => (elegida = v)}>
    <option value="">Elegí una categoría</option>
    {#each rubros as r (r.id)}
      <optgroup label={r.nombre}>
        {#each categorias.filter((c) => c.rubroId === r.id) as c (c.id)}<option value={String(c.id)}>{c.nombre}</option>{/each}
      </optgroup>
    {/each}
  </ListaElegir>
  <p class="m-0 text-detalle text-tinta-suave">Los precios y los costos no cambian.</p>
  {#if error}<Aviso tipo="error" texto={error} rol="alert" />{/if}
  {#snippet pie()}
    <Boton tamano="codigo" disabled={guardando} onclick={onCerrar}>Volver</Boton>
    <Boton variante="principal" tamano="codigo" icono="listo" ocupado={guardando} disabled={elegida === ''} onclick={() => void guardar()}
      >{guardando ? 'Guardando…' : `Cambiar ${miles(n)} ${n === 1 ? 'producto' : 'productos'}`}</Boton
    >
  {/snippet}
</Ventana>
