<script lang="ts">
  // Grupo de precio en la ficha y en el alta (RF-93, bocetos 02, 06, 07, 07b y 08): la fila «Grupo de precio» y los modales
  // para elegir o crear un grupo (ModalElegirGrupo) y para avisar que el precio es distinto (ModalPrecioDistinto, CP-79).
  // En la ficha, sumar, crear y sacar van por la API y después se relee el producto (`alCambiar`); en el alta, la elección
  // espera en `eleccion` y se aplica al guardar el producto. El Cajero solo ve el nombre (RN-21).
  import { onDestroy } from 'svelte'
  import { diferenciaConGrupo, textoCantidad, type EleccionGrupoAlta, type GrupoDeProducto, type PrecioYCosto } from '../../lib/grupoPrecio'
  import { usarTecla } from '../../lib/volver'
  import { formatearPantalla } from '../../lib/dinero'
  import { esPrecioDistinto, mensajeGrupo, type ClienteGruposPrecio, type GrupoConMuestra } from '../../lib/gruposPrecioApi'
  import { hrefGestion } from '../../lib/gestion'
  import { irA } from '../../stores/ruta.svelte'
  import Icono from '../base/Icono.svelte'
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

  // Variante panel (ficha nueva): un campo para buscar o crear el grupo, sin ventanas. Lo elegido, creado o sacado queda
  // pendiente y se aplica con el «Guardar» de la ficha (`guardar()`); en el alta ya funcionaba así (`eleccion`).
  type Pendiente = { tipo: 'sumar'; g: GrupoConMuestra } | { tipo: 'crear'; nombre: string } | { tipo: 'sacar' }
  let pendiente = $state<Pendiente | null>(null)
  let texto = $state('')
  let abierta = $state(false)
  let activo = $state(-1)
  let resultados = $state<GrupoConMuestra[]>([])
  let errorLista = $state<string | null>(null)
  let raiz = $state<HTMLDivElement>()
  let pedido = 0
  let espera: ReturnType<typeof setTimeout> | undefined
  onDestroy(() => clearTimeout(espera))

  const textoLimpio = $derived(texto.trim())
  const hayIgual = $derived(resultados.some((g) => g.nombre.trim().toLowerCase() === textoLimpio.toLowerCase()))
  const conCrear = $derived(textoLimpio !== '' && !hayIgual)
  const nOpciones = $derived(resultados.length + (conCrear ? 1 : 0))
  const pendienteSumar = $derived(pendiente?.tipo === 'sumar' ? pendiente.g : null)
  const diferencia = $derived(
    pendienteSumar === null ? null : diferenciaConGrupo(producto, { precioCentavos: pendienteSumar.precioVentaCentavos, costoCentavos: pendienteSumar.costoCentavos }),
  )

  async function buscarGrupos(): Promise<void> {
    const mio = ++pedido
    try {
      const l = await gruposApi.listar(textoLimpio)
      if (mio === pedido) {
        resultados = l
        errorLista = null
      }
    } catch (e) {
      if (mio === pedido) errorLista = mensajeGrupo(e)
    }
  }

  function alEscribirBusqueda(): void {
    abierta = true
    activo = -1
    clearTimeout(espera)
    espera = setTimeout(() => void buscarGrupos(), 200)
  }

  function alEnfocarBusqueda(): void {
    abierta = true
    void buscarGrupos()
  }

  function cerrarLista(): void {
    abierta = false
    activo = -1
  }

  function elegirOpcion(i: number): void {
    if (i < resultados.length) elegirPanel(resultados[i])
    else if (conCrear) crearPanel(textoLimpio)
  }

  function elegirPanel(g: GrupoConMuestra): void {
    if (enAlta) alElegirAlta?.({ id: g.id, nombre: g.nombre, cantidadProductos: g.cantidadProductos, precioCentavos: g.precioVentaCentavos, costoCentavos: g.costoCentavos })
    else pendiente = grupo !== null && grupo.id === g.id ? null : { tipo: 'sumar', g }
    texto = ''
    cerrarLista()
  }

  function crearPanel(nombre: string): void {
    if (enAlta) alElegirAlta?.({ id: null, nombre, cantidadProductos: 0, precioCentavos: null, costoCentavos: null })
    else pendiente = { tipo: 'crear', nombre }
    texto = ''
    cerrarLista()
  }

  function sacarPanel(): void {
    if (enAlta) alElegirAlta?.(null)
    else pendiente = grupo !== null ? { tipo: 'sacar' } : null
  }

  function alTeclearBusqueda(ev: KeyboardEvent): void {
    if (ev.key === 'Escape') {
      if (abierta) {
        usarTecla(ev)
        cerrarLista()
      }
    } else if (ev.key === 'ArrowDown' || ev.key === 'ArrowUp') {
      ev.preventDefault()
      if (!abierta) {
        alEnfocarBusqueda()
        return
      }
      if (nOpciones === 0) return
      activo = ev.key === 'ArrowDown' ? (activo + 1) % nOpciones : (activo - 1 + nOpciones) % nOpciones
    } else if (ev.key === 'Enter' && abierta) {
      ev.preventDefault()
      if (activo >= 0) elegirOpcion(activo)
    }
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
      else if (p.tipo === 'crear') await gruposApi.crear(p.nombre, productoId)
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

  const enAlta = $derived(productoId === null)
  const mostrado = $derived<GrupoDeProducto | null>(
    enAlta
      ? eleccion === null
        ? null
        : { id: eleccion.id ?? 0, nombre: eleccion.nombre, cantidadProductos: eleccion.cantidadProductos }
      : panel && pendiente !== null
        ? pendiente.tipo === 'sumar'
          ? { id: pendiente.g.id, nombre: pendiente.g.nombre, cantidadProductos: pendiente.g.cantidadProductos }
          : pendiente.tipo === 'crear'
            ? { id: 0, nombre: pendiente.nombre, cantidadProductos: 0 }
            : null
        : grupo,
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
  <div bind:this={raiz} class="relative flex min-w-0 flex-col gap-0.75 text-texto" data-testid="grupo-precio-bloque" onfocusout={(ev) => !raiz?.contains(ev.relatedTarget as Node | null) && cerrarLista()}>
    {#if mostrado !== null}
      <div class="flex items-start gap-2.5 rounded-control border border-info-borde bg-azul-muy-claro px-2.5 py-2 text-control" data-testid="grupo-en-ficha">
        <Icono nombre="grupo" tamano={18} class="mt-0.5 text-azul" />
        <span class="min-w-0 flex-1">
          <b data-testid="grupo-nombre">{enAlta || pendiente !== null ? `Grupo «${mostrado.nombre}»` : `Precio del grupo «${mostrado.nombre}».`}</b>
          <span class="text-tinta-suave" data-testid="grupo-cantidad">{textoCantidad(mostrado.cantidadProductos)}{enAlta || pendiente !== null ? '' : ': cambiarlo cambia todos.'}</span>
          {#if puedeCambiar}
            <span class="flex flex-wrap gap-3">
              {#if !enAlta && pendiente === null && grupo !== null}
                <button type="button" class="cursor-pointer border-0 bg-transparent p-0 font-bold text-azul underline" data-testid="grupo-ver" disabled={ocupado} onclick={() => grupo !== null && irA(hrefGestion('productos', 'grupos', grupo.id))}>Ver grupo</button>
              {/if}
              <button type="button" class="cursor-pointer border-0 bg-transparent p-0 font-bold text-azul underline" data-testid="grupo-sacar" disabled={ocupado} onclick={sacarPanel}>Sacar del grupo</button>
            </span>
          {/if}
        </span>
      </div>
    {:else if puedeCambiar}
      <label class="text-minimo font-semibold text-tinta-suave" for="grupo-buscar">Grupo de precio</label>
      <span class="flex h-8.5 items-center gap-1.5 rounded-control border border-borde-control bg-superficie px-2.5 focus-within:border-azul">
        <Icono nombre="buscar" tamano={15} class="text-tinta-suave" />
        <input
          id="grupo-buscar"
          bind:value={texto}
          oninput={alEscribirBusqueda}
          onfocus={alEnfocarBusqueda}
          onkeydown={alTeclearBusqueda}
          disabled={ocupado}
          role="combobox"
          aria-expanded={abierta}
          aria-controls="grupo-lista"
          aria-autocomplete="list"
          aria-activedescendant={activo >= 0 ? `grupo-op-${activo}` : undefined}
          class="sin-aro w-full min-w-0 border-0 bg-transparent p-0 text-texto outline-none"
          type="text"
          autocomplete="off"
          spellcheck="false"
          placeholder="Sin grupo · buscar o crear…"
          data-testid="grupo-buscar"
        />
      </span>
      {#if abierta}
        <div id="grupo-lista" role="listbox" aria-label="Grupos de precio" class="absolute top-full right-0 left-0 z-20 mt-1 max-h-56 overflow-y-auto rounded-control border border-borde-control bg-superficie" data-testid="lista-grupos">
          {#each resultados as g, i (g.id)}
            <button type="button" id="grupo-op-{i}" role="option" tabindex="-1" aria-selected={activo === i} class="flex min-h-9 w-full cursor-pointer items-center gap-2 border-0 px-2.5 py-1 text-left hover:bg-azul-muy-claro {activo === i ? 'bg-azul-claro' : 'bg-transparent'}" data-testid="grupo-opcion" onmousedown={(ev) => ev.preventDefault()} onclick={() => elegirPanel(g)}>
              <span class="min-w-0 flex-1 truncate font-bold">{g.nombre}</span>
              <span class="flex-none text-detalle whitespace-nowrap text-tinta-suave">{textoCantidad(g.cantidadProductos)}</span>
              <span class="flex-none font-bold">{g.precioVentaCentavos === null ? '' : formatearPantalla(g.precioVentaCentavos)}</span>
            </button>
          {/each}
          {#if conCrear}
            <button type="button" id="grupo-op-{resultados.length}" role="option" tabindex="-1" aria-selected={activo === resultados.length} class="flex min-h-9 w-full cursor-pointer items-center border-0 px-2.5 py-1 text-left font-bold text-azul hover:bg-azul-muy-claro {activo === resultados.length ? 'bg-azul-claro' : 'bg-transparent'}" data-testid="grupo-crear-nuevo" onmousedown={(ev) => ev.preventDefault()} onclick={() => crearPanel(textoLimpio)}>+ Crear el grupo «{textoLimpio}»</button>
          {/if}
          {#if nOpciones === 0}<p class="m-0 px-2.5 py-2 text-tinta-suave">Escribí el nombre del grupo.</p>{/if}
        </div>
      {/if}
      {#if errorLista}<p class="m-0 text-minimo font-semibold text-error" role="alert">✕ {errorLista}</p>{/if}
      {#if enAlta}<p class="m-0 text-detalle text-tinta-suave">En un grupo, el precio y el costo son los del grupo.</p>{/if}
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
  <ModalElegirGrupo {gruposApi} onElegir={elegir} onCrear={(n) => void crear(n)} onCerrar={cerrar} {textoCrear} {error} ocupado={trabajando} />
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
