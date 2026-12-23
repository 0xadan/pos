<script lang="ts">
  // Ficha de un genérico (P-Genericos; RF-59, RN-20, RN-21): un producto de precio libre con código 01 a 09. Código (solo
  // al crearlo), Nombre en la caja, Categoría (con su rubro) y Margen estimado. Guardar, crear y dar de baja piden el PIN
  // del Dueño (campo en la misma ficha; con el Dueño ya verificado no hace falta). El Cajero la ve sin margen ni botones.
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { crearClienteConfiguracion, type Generico } from '../../lib/configuracionApi'
  import { parsearMargenPb, pbAEntrada } from '../../lib/formProducto'
  import type { Categoria, Rubro } from '../../lib/productosApi'
  import { pinDirecto } from '../../lib/ventanaPin'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import CampoPin from '../base/CampoPin.svelte'
  import Icono from '../base/Icono.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    /** Id del producto del genérico; null = genérico nuevo. */
    productoId: number | null
    /** Código propuesto para el nuevo (el primero libre). */
    codigoNuevo?: string
    categorias: Categoria[]
    rubros: Rubro[]
    soloLectura: boolean
    alCreado: (productoId: number) => void
    alGuardado: () => void
    alBaja: () => void
  }
  let { productoId, codigoNuevo = '', categorias, rubros, soloLectura, alCreado, alGuardado, alBaja }: Props = $props()

  const CODIGOS = ['01', '02', '03', '04', '05', '06', '07', '08', '09']
  const cliente = crearClienteConfiguracion(api)
  const alta = $derived(productoId === null)

  let todos = $state<Generico[]>([])
  let cargado = $state(false)
  let codigo = $state('')
  let nombre = $state('')
  let categoriaId = $state('')
  let margen = $state('')
  let pin = $state('')
  let pedirPin = $state(false)
  let error = $state<string | null>(null)
  let ok = $state<string | null>(null)
  let trabajando = $state(false)
  let confirmarBaja = $state(false)

  const conPin = $derived(pedirPin || !pinDirecto(operador.operador))
  const libres = $derived(CODIGOS.filter((c) => !todos.some((g) => g.codigo === c)))
  const margenPb = $derived(parsearMargenPb(margen))
  const titulo = $derived(alta ? 'Genérico nuevo' : `Genérico ${codigo}`)

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  function nombreCategoria(c: Categoria): string {
    const r = rubros.find((x) => x.id === c.rubroId)?.nombre
    return r && r !== c.nombre ? `${c.nombre} · ${r}` : c.nombre
  }

  $effect(() => {
    const pid = productoId
    let vigente = true
    cargado = false
    void cliente
      .genericos()
      .then((gs) => {
        if (!vigente) return
        todos = gs
        const g = pid === null ? null : gs.find((x) => x.id === pid)
        if (g) {
          codigo = g.codigo
          nombre = g.nombre
          categoriaId = String(g.categoriaId)
          margen = soloLectura ? '' : pbAEntrada(g.margenEstimadoPb)
        } else {
          const libresAhora = CODIGOS.filter((c) => !gs.some((x) => x.codigo === c))
          codigo = libresAhora.includes(codigoNuevo) ? codigoNuevo : (libresAhora[0] ?? '')
          nombre = ''
          categoriaId = ''
          margen = ''
        }
        cargado = true
      })
      .catch((e: unknown) => {
        if (vigente) error = mensajeError(e)
      })
    return () => {
      vigente = false
    }
  })

  /** Manda con el PIN escrito (o sin él, si el Dueño ya está verificado). Devuelve si salió bien. */
  async function enviar(accion: (pin: string) => Promise<unknown>): Promise<boolean> {
    if (trabajando) return false
    if (conPin && pin === '') {
      error = 'Escribí el PIN del Dueño.'
      return false
    }
    trabajando = true
    error = ok = null
    try {
      await accion(conPin ? pin : '')
      return true
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'pin_requerido') {
        pedirPin = true
        void operador.cargar?.()
      }
      error = mensajeError(e)
      return false
    } finally {
      pin = ''
      trabajando = false
    }
  }

  function validar(): string | null {
    if (alta && codigo === '') return 'Ya usaste los 9 códigos (01 a 09). Dá de baja uno para agregar otro.'
    if (nombre.trim() === '') return 'Escribí el nombre que va en la caja.'
    if (categoriaId === '') return 'Elegí la categoría.'
    if (margenPb === null) return 'Escribí el margen estimado (por ejemplo, 35).'
    return null
  }

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (soloLectura) return
    const problema = validar()
    if (problema !== null) {
      error = problema
      return
    }
    const datos = { nombre: nombre.trim(), categoriaId: Number(categoriaId), margenEstimadoPb: margenPb! }
    let creado: Generico | null = null
    const hecho = await enviar(async (p) => {
      if (alta) creado = await cliente.crearGenerico({ codigo, ...datos }, p)
      else await cliente.modificarGenerico(codigo, datos, p)
    })
    if (!hecho) return
    if (alta && creado !== null) {
      alCreado((creado as Generico).id)
      return
    }
    ok = 'Genérico guardado.'
    todos = await cliente.genericos().catch(() => todos)
    alGuardado()
  }

  async function darDeBaja(): Promise<void> {
    confirmarBaja = false
    if (await enviar((p) => cliente.bajaGenerico(codigo, p))) alBaja()
  }
</script>

<Panel titulo={titulo} class="min-h-0 w-full" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3" testid="ficha-generico">
  {#if error}<Aviso tipo="error" texto={error} rol="alert" onCerrar={() => (error = null)} />{/if}
  {#if ok}<Aviso tipo="listo" texto={ok} onCerrar={() => (ok = null)} />{/if}
  <form id="form-generico" class="flex flex-col gap-2.5" aria-label="Datos del genérico" onsubmit={(ev) => void guardar(ev)}>
    <fieldset disabled={soloLectura || !cargado} class="contents">
      {#if alta}
        <ListaElegir rotulo="Código" id="gen-codigo" bind:value={codigo} disabled={!cargado} opciones={libres.map((c) => ({ id: c, nombre: c }))} />
      {:else}
        <Campo rotulo="Código" id="gen-codigo" value={codigo} readonly title="El código de un genérico no cambia" />
      {/if}
      <Campo rotulo="Nombre en la caja" id="gen-nombre" bind:value={nombre} maxlength={100} placeholder="Ej.: Pollo" />
      <ListaElegir rotulo="Categoría" id="gen-categoria" bind:value={categoriaId} disabled={soloLectura || !cargado}>
        <option value="">Elegí una</option>
        {#each categorias as c (c.id)}<option value={String(c.id)}>{nombreCategoria(c)}</option>{/each}
      </ListaElegir>
      {#if !soloLectura}
        <Campo rotulo="Margen estimado" id="gen-margen" bind:value={margen} unidad="%" inputmode="decimal" />
      {/if}
    </fieldset>
    <p class="m-0 text-detalle text-tinta-suave" data-testid="generico-ayuda">
      El margen estimado sirve para calcular cuánto ganás con lo que se vende a importe libre. En la caja: escribí {codigo || 'el código'} y Enter.
    </p>
    {#if soloLectura}
      <p class="m-0 text-control text-tinta-suave">Solo el Dueño cambia los genéricos.</p>
    {:else}
      {#if conPin}
        <div class="flex items-center gap-2.5 rounded-control border border-linea bg-fondo p-3">
          <Icono nombre="candado" class="text-tinta-suave" />
          <span class="min-w-0 flex-1 text-detalle text-tinta-suave">Crear, cambiar o dar de baja un genérico pide el PIN del Dueño.</span>
          <CampoPin bind:value={pin} data-testid="generico-pin" />
        </div>
      {/if}
      <div class="flex items-center justify-between gap-2">
        {#if !alta}
          <Boton variante="peligro" tamano="codigo" data-testid="generico-baja" disabled={trabajando || !cargado} onclick={() => (confirmarBaja = true)}>Dar de baja</Boton>
        {/if}
        <span class="flex-1"></span>
        <Boton variante="principal" tamano="codigo" icono="listo" type="submit" disabled={!cargado || trabajando || (alta && libres.length === 0)}>{alta ? 'Crear' : 'Guardar'}</Boton>
      </div>
    {/if}
  </form>
</Panel>

{#if confirmarBaja}
  <Ventana titulo="¿Dar de baja este genérico?" onCerrar={() => (confirmarBaja = false)} testid="confirmar-accion">
    <p class="m-0">Su botón deja de aparecer en la caja. Las ventas ya hechas no cambian.</p>
    {#snippet pie()}
      <Boton tamano="codigo" data-foco-inicial onclick={() => (confirmarBaja = false)}>Cancelar</Boton>
      <Boton variante="peligro-lleno" tamano="codigo" onclick={() => void darDeBaja()}>Dar de baja</Boton>
    {/snippet}
  </Ventana>
{/if}
