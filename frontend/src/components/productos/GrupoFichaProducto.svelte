<script lang="ts">
  // Grupo de precio en la ficha y en el alta (RF-93, bocetos 02, 06, 07, 07b y 08): la fila «Grupo de precio» y los modales
  // para elegir o crear un grupo (ModalElegirGrupo) y para avisar que el precio es distinto (ModalPrecioDistinto, CP-79).
  // En la ficha, sumar, crear y sacar van por la API y después se relee el producto (`alCambiar`); en el alta, la elección
  // espera en `eleccion` y se aplica al guardar el producto. El Cajero solo ve el nombre (RN-21).
  import { onMount } from 'svelte'
  import { diferenciaConGrupo, type EleccionGrupoAlta, type GrupoDeProducto, type PrecioYCosto } from '../../lib/grupoPrecio'
  import { formatearPantalla } from '../../lib/dinero'
  import { esPrecioDistinto, mensajeGrupo, type ClienteGruposPrecio, type GrupoConMuestra } from '../../lib/gruposPrecioApi'
  import { hrefGestion } from '../../lib/gestion'
  import { irA } from '../../stores/ruta.svelte'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import GrupoEnFicha from './GrupoEnFicha.svelte'
  import ModalElegirGrupo from './ModalElegirGrupo.svelte'
  import ModalPrecioDistinto from './ModalPrecioDistinto.svelte'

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
    /** El servidor cambió el grupo del producto: hay que releerlo. */
    alCambiar?: () => void
    alError?: (mensaje: string) => void
    ocupado?: boolean
    /** Ficha en el panel (lienzo 00f4). */
    panel?: boolean
  }
  let { gruposApi, productoId, grupo, puedeCambiar, producto, eleccion = null, alElegirAlta, alCambiar, alError, ocupado = false, panel = false }: Props = $props()

  const enAlta = $derived(productoId === null)

  // Variante panel (ficha nueva, P-Producto-nuevo): «Sin grupo / <grupos>» y «Crear grupo»; con grupo, el recuadro del
  // lienzo. Lo elegido o creado queda pendiente y se aplica con el «Guardar» de la ficha (`guardar()`); en el alta ya
  // funcionaba así (`eleccion`). Sacar del grupo se hace en la ficha del grupo (Grupos de precio).
  type Pendiente = { tipo: 'sumar'; g: GrupoConMuestra } | { tipo: 'crear'; nombre: string }
  let pendiente = $state<Pendiente | null>(null)
  let grupos = $state<GrupoConMuestra[]>([])
  let errorLista = $state<string | null>(null)

  const pendienteSumar = $derived(pendiente?.tipo === 'sumar' ? pendiente.g : null)
  const diferencia = $derived(
    pendienteSumar === null ? null : diferenciaConGrupo(producto, { precioCentavos: pendienteSumar.precioVentaCentavos, costoCentavos: pendienteSumar.costoCentavos }),
  )

  onMount(() => {
    if (!panel || !puedeCambiar) return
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

  function crearPanel(nombre: string): void {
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
  let distinto = $state<GrupoConMuestra | null>(null)
  let trabajando = $state(false)
  let error = $state<string | null>(null)

  const mostrado = $derived<GrupoDeProducto | null>(
    enAlta ? (eleccion === null ? null : { id: eleccion.id ?? 0, nombre: eleccion.nombre, cantidadProductos: eleccion.cantidadProductos }) : grupo,
  )
  const textoCrear = $derived(
    producto.precioCentavos === null
      ? 'El grupo arranca con el precio y el costo de este producto.'
      : `El grupo arranca con el precio y el costo de este producto: ${formatearPantalla(producto.precioCentavos)}.`,
  )

  function cerrar(): void {
    eligiendo = false
    distinto = null
    error = null
  }

  async function sumar(g: GrupoConMuestra, confirmar: boolean): Promise<void> {
    if (productoId === null || trabajando) return
    trabajando = true
    error = null
    try {
      await gruposApi.sumar(g.id, productoId, confirmar)
      cerrar()
      alCambiar?.()
    } catch (e) {
      if (!confirmar && esPrecioDistinto(e)) {
        eligiendo = false
        distinto = g
      } else error = mensajeGrupo(e)
    } finally {
      trabajando = false
    }
  }

  function elegir(g: GrupoConMuestra): void {
    if (enAlta) {
      alElegirAlta?.({ id: g.id, nombre: g.nombre, cantidadProductos: g.cantidadProductos, precioCentavos: g.precioVentaCentavos, costoCentavos: g.costoCentavos })
      cerrar()
    } else void sumar(g, false)
  }

  async function crear(nombre: string): Promise<void> {
    if (enAlta) {
      alElegirAlta?.({ id: null, nombre, cantidadProductos: 0, precioCentavos: null, costoCentavos: null })
      cerrar()
      return
    }
    if (productoId === null || trabajando) return
    trabajando = true
    error = null
    try {
      await gruposApi.crear(nombre, productoId)
      cerrar()
      alCambiar?.()
    } catch (e) {
      error = mensajeGrupo(e)
    } finally {
      trabajando = false
    }
  }

  async function sacar(): Promise<void> {
    if (enAlta) {
      alElegirAlta?.(null)
      return
    }
    if (productoId === null || grupo === null || trabajando) return
    trabajando = true
    try {
      await gruposApi.sacar(grupo.id, productoId)
      alCambiar?.()
    } catch (e) {
      alError?.(mensajeGrupo(e))
    } finally {
      trabajando = false
    }
  }
</script>

{#if panel}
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
{:else}
<GrupoEnFicha
  grupo={mostrado}
  soloLectura={!puedeCambiar}
  elegidoSinGuardar={enAlta}
  ocupado={ocupado || trabajando}
  {panel}
  alSumar={() => (eligiendo = true)}
  alVer={() => grupo !== null && irA(hrefGestion('productos', 'grupos', grupo.id))}
  alSacar={() => void sacar()}
/>
{/if}

{#if eligiendo}
  <ModalElegirGrupo {gruposApi} onElegir={(g) => (panel ? elegirDelDesplegable(String(g.id)) : elegir(g))} onCrear={(n) => (panel ? crearPanel(n) : void crear(n))} onCerrar={cerrar} {textoCrear} {error} ocupado={trabajando} />
{/if}
{#if distinto !== null}
  <ModalPrecioDistinto
    nombreGrupo={distinto.nombre}
    productoPrecioCentavos={producto.precioCentavos}
    productoCostoCentavos={producto.costoCentavos}
    grupoPrecioCentavos={distinto.precioVentaCentavos}
    grupoCostoCentavos={distinto.costoCentavos}
    alConfirmar={() => distinto !== null && void sumar(distinto, true)}
    alCancelar={cerrar}
    ocupado={trabajando}
    {error}
  />
{/if}
