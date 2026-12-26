<script lang="ts">
  // Grupo de precio en la ficha y en el alta de Productos (RF-93, P-Producto-nuevo): «Sin grupo / <grupos>» y «Crear
  // grupo»; con grupo, el recuadro del lienzo. Lo elegido o creado queda pendiente y se aplica con el «Guardar» de la
  // ficha (`guardar()`); en el alta espera en `eleccion`. Sacar del grupo se hace en la ficha del grupo (Grupos de
  // precio). El Cajero solo ve el nombre (RN-21).
  import { onMount } from 'svelte'
  import { diferenciaConGrupo, type EleccionGrupoAlta, type GrupoDeProducto, type PrecioYCosto } from '../../lib/grupoPrecio'
  import { formatearPantalla } from '../../lib/dinero'
  import { mensajeGrupo, type ClienteGruposPrecio, type GrupoConMuestra } from '../../lib/gruposPrecioApi'
  import { hrefGestion } from '../../lib/gestion'
  import { irA } from '../../stores/ruta.svelte'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import ModalElegirGrupo from './ModalElegirGrupo.svelte'

  interface Props {
    gruposApi: ClienteGruposPrecio
    /** null en el alta. */
    productoId: number | null
    /** Grupo guardado del producto (ficha). */
    grupo: GrupoDeProducto | null
    puedeCambiar: boolean
    /** Precio y costo del producto: los guardados en la ficha, los tipeados en el alta. */
    producto: PrecioYCosto
    /** Elección del alta (todavía sin guardar). */
    eleccion?: EleccionGrupoAlta | null
    alElegirAlta?: (e: EleccionGrupoAlta | null) => void
    ocupado?: boolean
  }
  let { gruposApi, productoId, grupo, puedeCambiar, producto, eleccion = null, alElegirAlta, ocupado = false }: Props = $props()

  const enAlta = $derived(productoId === null)

  type Pendiente = { tipo: 'sumar'; g: GrupoConMuestra } | { tipo: 'crear'; nombre: string }
  let pendiente = $state<Pendiente | null>(null)
  let grupos = $state<GrupoConMuestra[]>([])
  let errorLista = $state<string | null>(null)

  const pendienteSumar = $derived(pendiente?.tipo === 'sumar' ? pendiente.g : null)
  const diferencia = $derived(
    pendienteSumar === null ? null : diferenciaConGrupo(producto, { precioCentavos: pendienteSumar.precioVentaCentavos, costoCentavos: pendienteSumar.costoCentavos }),
  )

  onMount(() => {
    if (!puedeCambiar) return
    gruposApi.listar('').then(
      (l) => (grupos = l),
      (e) => (errorLista = mensajeGrupo(e)),
    )
  })

  /** Valor del desplegable: id del grupo, «nuevo» (uno por crear) o vacío. */
  const valor = $derived(
    enAlta ? (eleccion === null ? '' : eleccion.id === null ? 'nuevo' : String(eleccion.id)) : pendiente === null ? '' : pendiente.tipo === 'crear' ? 'nuevo' : String(pendiente.g.id),
  )

  function elegirDelDesplegable(v: string): void {
    const g = grupos.find((x) => String(x.id) === v)
    if (g === undefined) {
      if (enAlta) alElegirAlta?.(null)
      else pendiente = null
      return
    }
    if (enAlta) alElegirAlta?.({ id: g.id, nombre: g.nombre, cantidadProductos: g.cantidadProductos, precioCentavos: g.precioVentaCentavos, costoCentavos: g.costoCentavos })
    else pendiente = { tipo: 'sumar', g }
  }

  function crear(nombre: string): void {
    eligiendo = false
    if (enAlta) alElegirAlta?.({ id: null, nombre, cantidadProductos: 0, precioCentavos: null, costoCentavos: null })
    else pendiente = { tipo: 'crear', nombre }
  }

  /** Hay una elección sin guardar en la ficha de un producto existente. */
  export function haCambiado(): boolean {
    return pendiente !== null
  }

  /** Aplica lo elegido (sacar del grupo viejo, sumar o crear). null = bien; si no, el mensaje del error. */
  export async function guardar(): Promise<string | null> {
    const p = pendiente
    if (productoId === null || p === null) return null
    try {
      if (grupo !== null) await gruposApi.sacar(grupo.id, productoId)
      if (p.tipo === 'sumar') await gruposApi.sumar(p.g.id, productoId, diferencia?.difiere === true)
      else await gruposApi.crear(p.nombre, productoId)
      pendiente = null
      return null
    } catch (e) {
      return `El grupo no se guardó: ${mensajeGrupo(e)}`
    }
  }

  let eligiendo = $state(false)
  const textoCrear = $derived(
    producto.precioCentavos === null
      ? 'El grupo arranca con el precio y el costo de este producto.'
      : `El grupo arranca con el precio y el costo de este producto: ${formatearPantalla(producto.precioCentavos)}.`,
  )
</script>

<div class="flex min-w-0 flex-col gap-1.5 text-texto" data-testid="grupo-precio-bloque">
  {#if !enAlta && grupo !== null}
    <div class="flex items-start gap-2.5 rounded-control border border-info-borde bg-azul-muy-claro px-2.5 py-2 text-control" data-testid="grupo-en-ficha">
      <Icono nombre="grupo" tamano={18} class="mt-0.5 text-azul" />
      <span class="min-w-0 flex-1">
        <b data-testid="grupo-nombre">Precio del grupo «{grupo.nombre}».</b>
        <span class="text-tinta-suave" data-testid="grupo-cantidad">Cambiarlo cambia {grupo.cantidadProductos === 1 ? 'el producto' : `los ${grupo.cantidadProductos} productos`}.</span>
        <button type="button" class="cursor-pointer border-0 bg-transparent p-0 font-bold text-azul underline disabled:cursor-default disabled:opacity-60" data-testid="grupo-ver" disabled={ocupado || !puedeCambiar} onclick={() => irA(hrefGestion('productos', 'grupos', grupo.id))}>Ver grupo</button>
      </span>
    </div>
  {:else if puedeCambiar}
    <h4 class="m-0 border-b border-linea pb-1 text-control font-bold text-azul">Grupo de precio</h4>
    <div class="flex items-center gap-2.5">
      <ListaElegir etiqueta="Grupo de precio" class="min-w-0 flex-1" value={valor} onchange={elegirDelDesplegable} disabled={ocupado} data-testid="grupo-buscar">
        <option value="">Sin grupo</option>
        {#if valor === 'nuevo'}<option value="nuevo">{enAlta ? eleccion?.nombre : pendiente?.tipo === 'crear' ? pendiente.nombre : ''} (nuevo)</option>{/if}
        {#each grupos as g (g.id)}<option value={String(g.id)}>{g.nombre}</option>{/each}
      </ListaElegir>
      <Boton icono="mas" data-testid="grupo-nuevo-boton" disabled={ocupado} onclick={() => (eligiendo = true)}>Crear grupo</Boton>
    </div>
    <p class="m-0 text-detalle text-tinta-suave">En un grupo, el precio y el costo son los del grupo.</p>
    {#if errorLista}<p class="m-0 text-minimo font-semibold text-error" role="alert">✕ {errorLista}</p>{/if}
  {:else}
    <span class="text-detalle text-tinta-suave" data-testid="grupo-nombre">Sin grupo de precio</span>
  {/if}
  {#if !enAlta && pendiente?.tipo === 'sumar' && diferencia?.difiere && pendienteSumar !== null}
    <p class="m-0 rounded-control border border-atencion-borde bg-atencion-fondo px-2.5 py-1 text-detalle" role="status" data-testid="aviso-grupo-distinto">
      {#if diferencia.precioDistinto}El precio pasa a {formatearPantalla(pendienteSumar.precioVentaCentavos ?? 0)}, el del grupo.{/if}
      {#if diferencia.costoDistinto}El costo pasa a {formatearPantalla(pendienteSumar.costoCentavos ?? 0)}.{/if}
    </p>
  {:else if !enAlta && pendiente?.tipo === 'crear'}
    <p class="m-0 text-detalle text-tinta-suave">{textoCrear}</p>
  {/if}
</div>

{#if eligiendo}
  <ModalElegirGrupo {gruposApi} onElegir={(g) => elegirDelDesplegable(String(g.id))} onCrear={crear} onCerrar={() => (eligiendo = false)} {textoCrear} error={null} ocupado={false} />
{/if}
