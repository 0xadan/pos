<script lang="ts">
  // Genéricos (P-Genericos; RF-59): la lista de los 9 códigos y la ficha del elegido al lado. Son los productos «a importe
  // libre»: en la caja se elige el genérico y se escribe el importe.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import { crearClienteConfiguracion, type Generico } from '../../lib/configuracionApi'
  import { pbAEntrada } from '../../lib/formProducto'
  import { hrefGestion } from '../../lib/gestion'
  import type { Categoria, Rubro } from '../../lib/productosApi'
  import { irA } from '../../stores/ruta.svelte'
  import { api } from '../../stores/sesion.svelte'
  import Boton from '../base/Boton.svelte'
  import ErrorCarga from '../base/ErrorCarga.svelte'
  import Panel from '../base/Panel.svelte'
  import FichaGenerico from './FichaGenerico.svelte'

  interface Props {
    categorias: Categoria[]
    rubros: Rubro[]
    soloLectura: boolean
    /** Producto del genérico abierto (#/productos/genericos/<id>); null = el primero. */
    elegidoId?: number | null
    /** Alta en curso (#/productos/genericos/nuevo/<código>). */
    nuevo?: boolean
    codigoNuevo?: string
  }
  let { categorias, rubros, soloLectura, elegidoId = null, nuevo = false, codigoNuevo = '' }: Props = $props()

  const cliente = crearClienteConfiguracion(api)
  let lista = $state<Generico[]>([])
  let error = $state<string | null>(null)
  let cargando = $state(true)

  const abierto = $derived(nuevo ? null : (lista.find((g) => g.id === elegidoId) ?? lista[0] ?? null))

  async function cargar(): Promise<void> {
    cargando = true
    try {
      lista = [...(await cliente.genericos())].sort((a, b) => a.codigo.localeCompare(b.codigo))
      error = null
    } catch (e) {
      error = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    } finally {
      cargando = false
    }
  }

  /** La categoría se muestra con el nombre de su rubro. */
  function rubroDe(categoriaId: number): string {
    const c = categorias.find((x) => x.id === categoriaId)
    return rubros.find((r) => r.id === c?.rubroId)?.nombre ?? c?.nombre ?? '—'
  }

  onMount(() => void cargar())
</script>

<div class="flex min-h-0 flex-1 gap-3">
  <Panel titulo={error !== null || (cargando && lista.length === 0) ? 'Genéricos' : `${lista.length} de 9 lugares`} class="min-w-0 flex-1" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3" testid="genericos">
    {#if error}
      <ErrorCarga mensaje="No se pudieron leer los genéricos." texto={error} ocupado={cargando} onReintentar={() => void cargar()} />
    {:else}
    <div class="shrink-0 overflow-hidden rounded-control border border-linea">
      <table class="w-full table-fixed border-collapse text-control" aria-label="Genéricos" data-testid="tabla-genericos">
        <thead class="sobre-azul bg-azul text-minimo font-bold text-white">
          <tr class="h-6.5">
            <th class="w-20 pl-3 text-left">Código</th>
            <th class="text-left">Nombre en la caja</th>
            <th class="w-[25%] text-left">Categoría</th>
            <th class="w-28 text-right">Margen estimado</th>
            <th class="w-22"><span class="sr-only">Editar</span></th>
          </tr>
        </thead>
        <tbody>
          {#each lista as g (g.id)}
            {@const activo = abierto?.id === g.id}
            <tr class="h-10 border-b border-linea-renglon {activo ? 'bg-azul-claro font-bold' : ''}" data-testid="generico-fila">
              <td class="pl-3 font-bold {activo ? 'shadow-[inset_4px_0_0_var(--color-azul)]' : ''}">{g.codigo}</td>
              <td class="truncate">{g.nombre}</td>
              <td class="truncate">{rubroDe(g.categoriaId)}</td>
              <td class="text-right">{soloLectura ? '—' : `${pbAEntrada(g.margenEstimadoPb)} %`}</td>
              <td class="pr-3 text-right"><Boton tamano="renglon" aria-label="Editar {g.nombre}" href={hrefGestion('productos', 'genericos', g.id)}>Editar</Boton></td>
            </tr>
          {:else}
            <tr><td class="p-3 text-tinta-suave" colspan="5">{cargando ? 'Cargando…' : 'Todavía no hay genéricos.'}</td></tr>
          {/each}
        </tbody>
      </table>
    </div>
    {/if}
  </Panel>
  <div class="flex min-h-0 w-100 max-w-[40%] shrink-0">
    {#if nuevo || abierto !== null}
      {#key nuevo ? `nuevo-${codigoNuevo}` : abierto?.id}
        <FichaGenerico
          productoId={nuevo ? null : (abierto?.id ?? null)}
          {codigoNuevo}
          {categorias}
          {rubros}
          {soloLectura}
          alCreado={(id) => {
            void cargar()
            irA(hrefGestion('productos', 'genericos', id))
          }}
          alGuardado={() => void cargar()}
          alBaja={() => {
            void cargar()
            irA(hrefGestion('productos', 'genericos'))
          }}
        />
      {/key}
    {/if}
  </div>
</div>
