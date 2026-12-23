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
  <div bind:this={raiz} class="relative flex min-w-0 flex-col leading-[normal]" data-testid="grupo-precio-bloque" onfocusout={(ev) => !raiz?.contains(ev.relatedTarget as Node | null) && cerrarLista()}>
    <label class="etiqueta-campo" for="grupo-buscar">Grupo de precio</label>
    {#if mostrado !== null}
      <div class="flex h-[2.75em] items-center gap-[0.5em] rounded-[0.625em] border border-borde bg-superficie pr-[0.375em] pl-[0.75em]" data-testid="grupo-en-ficha">
        <span class="min-w-0 flex-1 truncate" data-testid="grupo-nombre"><b>{mostrado.nombre}</b><span class="num text-[0.875em] text-tinta-2" data-testid="grupo-cantidad"> · {textoCantidad(mostrado.cantidadProductos)}</span></span>
        {#if puedeCambiar}
          {#if !enAlta && pendiente === null && grupo !== null}
            <button type="button" class="boton-fila !h-[2.125em] shrink-0 whitespace-nowrap !px-[0.625em]" data-testid="grupo-ver" disabled={ocupado} onclick={() => grupo !== null && irA(hrefGestion('productos', 'grupos', grupo.id))}>Ver grupo</button>
          {/if}
          <button type="button" class="flex size-[2.125em] shrink-0 items-center justify-center rounded-[0.5em] border-0 bg-transparent text-tinta-2 hover:bg-suave" data-testid="grupo-sacar" aria-label="Sacar del grupo" title="Sacar del grupo" disabled={ocupado} onclick={sacarPanel}>
            <svg aria-hidden="true" class="size-[1em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18" /></svg>
          </button>
        {/if}
      </div>
    {:else if puedeCambiar}
      <span class="relative block">
        <svg class="pointer-events-none absolute top-1/2 left-[0.75em] size-[1.125em] -translate-y-1/2 text-tinta-2" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><circle cx="11" cy="11" r="7" /><path d="M20 20l-4-4" /></svg>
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
          class="campo-gestion !pl-[2.5em]"
          type="text"
          autocomplete="off"
          spellcheck="false"
          placeholder="Buscar o crear…"
          data-testid="grupo-buscar"
        />
      </span>
      {#if abierta}
        <div id="grupo-lista" role="listbox" aria-label="Grupos de precio" class="absolute top-full right-0 left-0 z-20 mt-[0.25em] max-h-[14em] overflow-y-auto rounded-[0.75em] border border-borde bg-superficie shadow-lg" data-testid="lista-grupos">
          {#each resultados as g, i (g.id)}
            <button type="button" id="grupo-op-{i}" role="option" tabindex="-1" aria-selected={activo === i} class="flex min-h-[2.75em] w-full items-center gap-[0.5em] border-0 px-[0.75em] py-[0.25em] text-left hover:bg-suave {activo === i ? 'bg-suave' : 'bg-transparent'}" data-testid="grupo-opcion" onmousedown={(ev) => ev.preventDefault()} onclick={() => elegirPanel(g)}>
              <span class="min-w-0 flex-1 truncate font-bold">{g.nombre}</span>
              <span class="num flex-none text-[0.875em] whitespace-nowrap text-tinta-2">{textoCantidad(g.cantidadProductos)}</span>
              <span class="num flex-none font-bold">{g.precioVentaCentavos === null ? '' : formatearPantalla(g.precioVentaCentavos)}</span>
            </button>
          {/each}
          {#if conCrear}
            <button type="button" id="grupo-op-{resultados.length}" role="option" tabindex="-1" aria-selected={activo === resultados.length} class="flex min-h-[2.75em] w-full items-center border-0 px-[0.75em] py-[0.25em] text-left font-bold text-marca hover:bg-suave {activo === resultados.length ? 'bg-suave' : 'bg-transparent'}" data-testid="grupo-crear-nuevo" onmousedown={(ev) => ev.preventDefault()} onclick={() => crearPanel(textoLimpio)}>+ Crear el grupo «{textoLimpio}»</button>
          {/if}
          {#if nOpciones === 0}<p class="m-0 px-[0.75em] py-[0.625em] text-tinta-2">Escribí el nombre del grupo.</p>{/if}
        </div>
      {/if}
      {#if errorLista}<p class="m-0 mt-[0.25em] text-[0.875em] font-semibold text-error" role="alert">✕ {errorLista}</p>{/if}
    {:else}
      <span class="flex h-[2.75em] items-center rounded-[0.625em] border border-superficie-2 bg-suave px-[0.75em] text-tinta-2" data-testid="grupo-nombre">Sin grupo</span>
    {/if}
    {#if !enAlta && pendiente?.tipo === 'sumar' && diferencia?.difiere && pendienteSumar !== null}
      <p class="m-0 mt-[0.375em] rounded-[0.625em] border border-aviso-borde bg-aviso-fondo px-[0.75em] py-[0.25em] text-[0.875em] leading-[1.4286] text-aviso-texto" role="status" data-testid="aviso-grupo-distinto">
        {#if diferencia.precioDistinto}El precio pasa a {formatearPantalla(pendienteSumar.precioVentaCentavos ?? 0)}, el del grupo.{/if}
        {#if diferencia.costoDistinto}El costo pasa a {formatearPantalla(pendienteSumar.costoCentavos ?? 0)}.{/if}
      </p>
    {:else if !enAlta && pendiente?.tipo === 'crear'}
      <p class="m-0 mt-[0.375em] text-[0.875em] leading-[1.4286] text-tinta-2">{textoCrear}</p>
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
