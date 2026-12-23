<script lang="ts">
  // Ficha de un genérico en el panel de Productos (RF-59, RN-20, RN-21): reemplaza a Configuración › Genéricos. Un genérico
  // es un producto de precio libre con código 01 a 09: en la caja se cobra el importe que se escribe y se cuenta en su
  // categoría con el margen estimado. Cuatro campos: Código (solo al crearlo; después no cambia), Nombre en la caja,
  // Categoría (con su rubro) y Margen estimado. Guardar, crear y dar de baja piden el PIN (usa /api/configuracion/genericos).
  // El Cajero lo ve de solo lectura, sin margen.
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { crearClienteConfiguracion, type Generico } from '../../lib/configuracionApi'
  import { parsearMargenPb, pbAEntrada } from '../../lib/formProducto'
  import { crearClienteGestionPaneles } from '../../lib/gestionPanelesApi'
  import type { MotivoPin } from '../../lib/pinGestion'
  import type { Categoria, Rubro } from '../../lib/productosApi'
  import { rubroDeCategoria } from '../../lib/productosVista'
  import { clasesRubro } from '../../lib/rubros'
  import { api } from '../../stores/sesion.svelte'
  import ModalPIN from '../configuracion/ModalPIN.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import Desplegable from '../gestion/Desplegable.svelte'
  import MenuMas from '../gestion/MenuMas.svelte'
  import PanelFicha from '../gestion/PanelFicha.svelte'
  import CampoConUnidad from './CampoConUnidad.svelte'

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
  let error = $state<string | null>(null)
  let ok = $state<string | null>(null)
  let textoVentas = $state('')
  let pedido = $state<{ accion: (pin: string) => Promise<unknown>; motivo: MotivoPin; confirmar?: { titulo: string; texto: string; boton: string; peligro?: boolean }; alTerminar: (r: { hecho: boolean; error?: unknown }) => void } | null>(null)

  const actual = $derived(productoId === null ? null : (todos.find((g) => g.id === productoId) ?? null))
  const libres = $derived(CODIGOS.filter((c) => !todos.some((g) => g.codigo === c)))
  const rubro = $derived(rubroDeCategoria(categoriaId === '' ? null : Number(categoriaId), categorias, rubros))
  const cr = $derived(clasesRubro(rubro))
  const margenPb = $derived(parsearMargenPb(margen))
  const titulo = $derived(alta ? 'Nuevo genérico' : nombre.trim() || (actual?.nombre ?? 'Genérico'))
  /** «La venta se cuenta en Fiambrería con margen 35 %.» (sin margen para el Cajero). */
  const textoCuenta = $derived(rubro === '' ? '' : `La venta se cuenta en ${rubro}${!soloLectura && margenPb !== null ? ` con margen ${pbAEntrada(margenPb)} %` : ''}.`)
  const sub = $derived(alta ? 'Botón de importe libre en la caja' : `Genérico${rubro ? ` · ${rubro}` : ''}`)

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  function nombreCategoria(c: Categoria): string {
    const r = rubros.find((x) => x.id === c.rubroId)?.nombre
    return r && r !== c.nombre ? `${c.nombre} (${r})` : c.nombre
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

  // «Vendiste…» (solo el Dueño, en un genérico guardado; sin dato no se muestra).
  $effect(() => {
    const pid = productoId
    textoVentas = ''
    if (pid === null || soloLectura) return
    let vigente = true
    crearClienteGestionPaneles()
      .ventasYUltimaCompra(pid)
      .then((t) => {
        if (vigente) textoVentas = t
      })
      .catch(() => {})
    return () => {
      vigente = false
    }
  })

  function conPin(accion: (pin: string) => Promise<unknown>, motivo: MotivoPin, confirmar?: { titulo: string; texto: string; boton: string; peligro?: boolean }): Promise<boolean> {
    return new Promise((resolver) => {
      pedido = {
        accion,
        motivo,
        confirmar,
        alTerminar: (r) => {
          pedido = null
          if (r.error !== undefined) error = mensajeError(r.error)
          resolver(r.hecho)
        },
      }
    })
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
    error = null
    ok = null
    const problema = validar()
    if (problema !== null) {
      error = problema
      return
    }
    const datos = { nombre: nombre.trim(), categoriaId: Number(categoriaId), margenEstimadoPb: margenPb! }
    let creado: Generico | null = null
    const hecho = await conPin(
      async (pin) => {
        if (alta) creado = await cliente.crearGenerico({ codigo, ...datos }, pin)
        else await cliente.modificarGenerico(codigo, datos, pin)
      },
      { para: alta ? 'Para crear' : 'Para guardar', que: 'el genérico' },
    )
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
    error = null
    ok = null
    const hecho = await conPin(
      (pin) => cliente.bajaGenerico(codigo, pin),
      { para: 'Para dar de baja', que: 'el genérico' },
      { titulo: '¿Dar de baja este genérico?', texto: 'Su botón deja de aparecer en la caja. Las ventas ya hechas no cambian.', boton: 'Dar de baja', peligro: true },
    )
    if (hecho) alBaja()
  }
</script>

<PanelFicha etiqueta="Ficha del genérico" {titulo} idTitulo="titulo-generico" {sub} testid="ficha-generico">
  {#snippet icono()}
    <span class="num flex size-[3.5em] flex-none items-center justify-center rounded-[0.75em] text-[1.25em] font-extrabold {rubro ? cr.tinte : 'border-2 border-dashed border-borde-fuerte bg-suave text-tinta-3'}" aria-hidden="true">{codigo || '—'}</span>
  {/snippet}
  {#snippet acciones()}
    {#if !soloLectura}
      {#if !alta}
        <MenuMas soloIcono texto="Opciones del genérico" testid="generico-mas" items={[{ id: 'baja', texto: 'Dar de baja', peligro: true, onElegir: () => void darDeBaja() }]} />
      {/if}
      <button type="submit" form="form-generico" class="boton-gestion-primario !h-[2.75em] !px-[1.25em] !text-[1em]" disabled={!cargado || pedido !== null || (alta && libres.length === 0)}>{alta ? 'Crear' : 'Guardar'}</button>
    {/if}
  {/snippet}
  <div class="min-h-0 flex-1 overflow-y-auto px-[1.125em] pt-[0.75em] pb-[0.75em]">
    {#if error}<AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />{/if}
    {#if ok}<AvisoGestion tono="exito" texto={ok} onCerrar={() => (ok = null)} />{/if}
    <form id="form-generico" aria-labelledby="titulo-generico" class="flex flex-col gap-[0.75em]" onsubmit={(ev) => void guardar(ev)}>
      <fieldset disabled={soloLectura || !cargado} class="contents">
        <div class="grid grid-cols-[8em_minmax(0,1fr)] gap-[0.625em]">
          <CampoGestion etiqueta="Código" para="gen-codigo">
            {#if alta}
              <Desplegable id="gen-codigo" alto={44} bind:valor={codigo} deshabilitado={!cargado}>
                {#each libres as c (c)}<option value={c}>{c}</option>{/each}
                {#if libres.length === 0}<option value="">—</option>{/if}
              </Desplegable>
            {:else}
              <input id="gen-codigo" class="campo-gestion num !h-[2.75em]" value={codigo} readonly title="El código de un genérico no cambia" />
            {/if}
          </CampoGestion>
          <CampoGestion etiqueta="Nombre en la caja" para="gen-nombre">
            <input id="gen-nombre" class="campo-gestion !h-[2.75em]" bind:value={nombre} type="text" autocomplete="off" maxlength="100" placeholder="Ej.: Pollo" />
          </CampoGestion>
        </div>
        <div class="grid {soloLectura ? 'grid-cols-1' : 'grid-cols-[minmax(0,1fr)_10em]'} gap-[0.625em]">
          <CampoGestion etiqueta="Categoría" para="gen-categoria">
            <Desplegable id="gen-categoria" alto={44} bind:valor={categoriaId} deshabilitado={soloLectura || !cargado}>
              <option value="">Elegí una</option>
              {#each categorias as c (c.id)}<option value={String(c.id)}>{nombreCategoria(c)}</option>{/each}
            </Desplegable>
          </CampoGestion>
          {#if !soloLectura}
            <CampoGestion etiqueta="Margen estimado" para="gen-margen">
              <CampoConUnidad id="gen-margen" bind:valor={margen} sufijo="%" chico derecha />
            </CampoGestion>
          {/if}
        </div>
      </fieldset>
      <div class="flex gap-[0.625em] rounded-[0.75em] border border-superficie-2 bg-suave px-[0.875em] py-[0.625em] text-[0.9375em] leading-[1.45] text-tinta-2" data-testid="generico-ayuda">
        <svg class="mt-[0.125em] size-[1.125em] flex-none" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="12" cy="12" r="9" /><path d="M12 11v5M12 8h.01" /></svg>
        <p class="m-0">
          En la caja: escribí <b class="num text-tinta">{codigo || 'el código'}</b> + Enter o tocá {nombre.trim() ? `el botón «${nombre.trim()}»` : 'su botón'}, y cobrás el importe que digas.
          {textoCuenta}
        </p>
      </div>
      {#if !alta && textoVentas !== ''}
        <div class="flex flex-col border-t border-superficie-2 pt-[0.75em]">
          <span class="etiqueta-campo">Vendiste</span>
          <span class="num text-[0.9375em] text-tinta" data-testid="ventas-generico">{textoVentas}</span>
        </div>
      {/if}
      {#if soloLectura}
        <p class="m-0 text-[0.9375em] text-tinta-2">Solo el Dueño cambia los genéricos.</p>
      {/if}
    </form>
  </div>
</PanelFicha>

{#if pedido}
  <ModalPIN accion={pedido.accion} alTerminar={pedido.alTerminar} motivo={pedido.motivo} confirmar={pedido.confirmar} />
{/if}
