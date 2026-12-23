<script lang="ts">
  // «Cliente de la venta» (W; RF-21, RF-71, RN-15; plan T-PC1-15). Desde T-DIS-04 (carril A) es el lienzo
  // Cliente: marco común de 840×640, buscador con lupa (nombre, DNI/CUIT o teléfono: GET /api/clientes?q=),
  // filas de 72 px con avatar de iniciales, límite de fiado e insignia «Debe $X» / «✓ Al día», deudores primero
  // (decisión 9), «+ Nuevo cliente» con un mini formulario (POST /api/clientes) que deja al cliente elegido, y
  // el pie «Vender sin cliente» / «Asignar a <nombre>». Modo MODAL (el lector se ignora). ↑/↓ eligen, Enter o
  // clic asignan, Esc / Alt+V cierran (o vuelven del alta a la lista, `volver()`).
  import EstadoVacio from './gestion/EstadoVacio.svelte'
  import { onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearClienteClientesApi, type Cliente } from '../lib/clientesApi'
  import { textoAvisoVencido } from '../lib/clientesVista'
  import { formatearPantalla } from '../lib/dinero'
  import { iniciales, insigniaCliente, ordenarDeudoresPrimero, textoLimiteFiado } from '../lib/iniciales'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { api } from '../stores/sesion.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import MarcoModal from './marco/MarcoModal.svelte'

  let {
    clienteActualId = null,
    enviando = false,
    error = null,
    onAsignar,
    onCerrar,
  }: {
    clienteActualId?: number | null
    enviando?: boolean
    error?: string | null
    onAsignar: (clienteId: number | null) => void
    onCerrar: () => void
  } = $props()

  const clientesApi = crearClienteClientesApi(api)

  let campoBuscar: HTMLInputElement | undefined = $state()
  let campoNuevoNombre: HTMLInputElement | undefined = $state()
  let lista: HTMLDivElement | undefined = $state()

  let texto = $state('')
  let clientes = $state<Cliente[]>([])
  let seleccion = $state(-1)
  let cargando = $state(false)
  let errorLocal = $state<string | null>(null)
  let secuencia = 0
  let promesaVuelo: Promise<void> | null = null

  // Alta de cliente dentro del modal.
  let creando = $state(false)
  let nuevoNombre = $state('')
  let nuevoTelefono = $state('')
  let guardandoNuevo = $state(false)

  // RN-15: una ráfaga del lector en el alta (nombre o teléfono) se deshace, con el error que había.
  const guarda = crearGuardaRafaga<{ nombre: string; telefono: string; error: string | null }>({
    capturar: () => ({ nombre: nuevoNombre, telefono: nuevoTelefono, error: errorLocal }),
    aplicar: (p) => {
      nuevoNombre = p.nombre
      nuevoTelefono = p.telefono
      errorLocal = p.error
    },
    esDeRafaga,
  })

  const errorVisible = $derived(errorLocal ?? error)
  const elegido = $derived(seleccion >= 0 && seleccion < clientes.length ? clientes[seleccion] : null)

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) {
      return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    }
    return MENSAJE_GENERICO
  }

  function cargar(q: string, elegirId: number | null = null): Promise<void> {
    const mia = ++secuencia
    cargando = true
    errorLocal = null
    const p = (async () => {
      try {
        const res = ordenarDeudoresPrimero(await clientesApi.listar({ q: q.trim() || undefined }))
        if (mia !== secuencia) return
        clientes = res
        const preferido = elegirId ?? (q.trim() === '' ? clienteActualId : null)
        const idx = preferido === null ? -1 : res.findIndex((c) => c.id === preferido)
        seleccion = res.length === 0 ? -1 : Math.max(0, idx)
      } catch (e) {
        if (mia !== secuencia) return
        clientes = []
        seleccion = -1
        errorLocal = mensajeError(e)
      } finally {
        if (mia === secuencia) cargando = false
      }
    })()
    promesaVuelo = p
    void p.finally(() => {
      if (promesaVuelo === p) promesaVuelo = null
    })
    return p
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    campoBuscar?.focus()
    void cargar('')
    return () => {
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  $effect(() => {
    void error
    void errorLocal
    void enviando
    if (creando) return
    if (document.activeElement !== campoBuscar) campoBuscar?.focus()
  })

  $effect(() => {
    if (seleccion < 0 || !lista) return
    const el = lista.querySelectorAll('[data-testid="cliente-opcion"]')[seleccion] as HTMLElement | undefined
    el?.scrollIntoView?.({ block: 'nearest' })
  })

  function retenerFoco(ev: Event): void {
    const t = ev.target
    if (!(t instanceof HTMLInputElement)) ev.preventDefault()
  }

  function alEscribir(ev: Event): void {
    const val = (ev.currentTarget as HTMLInputElement).value
    if (val === texto) return
    texto = val
    void cargar(val)
  }

  export function moverSeleccion(delta: -1 | 1): void {
    if (creando) return
    if (clientes.length === 0) {
      seleccion = -1
      return
    }
    if (seleccion < 0 || seleccion >= clientes.length) {
      seleccion = 0
      return
    }
    seleccion = Math.max(0, Math.min(clientes.length - 1, seleccion + delta))
  }

  async function abrirAlta(): Promise<void> {
    if (enviando) return
    creando = true
    errorLocal = null
    // Si lo buscado no parece un teléfono, va como nombre.
    nuevoNombre = /\d/.test(texto) ? '' : texto.trim()
    nuevoTelefono = /\d/.test(texto) ? texto.trim() : ''
    await tick()
    campoNuevoNombre?.focus()
  }

  /** Esc / Alt+V con el alta abierta vuelven a la lista (el modal sigue abierto). */
  export function volver(): boolean {
    if (!creando) return false
    if (guardandoNuevo) return true // Esc mientras guarda: se ignora, el cliente se asigna al terminar
    creando = false
    errorLocal = null
    void tick().then(() => campoBuscar?.focus())
    return true
  }

  async function guardarNuevo(): Promise<void> {
    if (guardandoNuevo) return
    const nombre = nuevoNombre.trim()
    if (nombre === '') {
      errorLocal = 'Escribí el nombre del cliente.'
      campoNuevoNombre?.focus()
      return
    }
    guardandoNuevo = true
    errorLocal = null
    try {
      const c = await clientesApi.crear({ nombre, telefono: nuevoTelefono.trim() || null, limiteCentavos: 0 })
      creando = false
      texto = c.nombre
      await cargar(c.nombre, c.id)
      await tick()
      campoBuscar?.focus()
    } catch (e) {
      errorLocal = mensajeError(e)
    } finally {
      guardandoNuevo = false
    }
  }

  export async function confirmar(): Promise<void> {
    if (enviando) return
    if (creando) {
      await guardarNuevo()
      return
    }
    if (promesaVuelo !== null) await promesaVuelo
    const c = seleccion >= 0 && seleccion < clientes.length ? clientes[seleccion] : null
    if (c === null) {
      errorLocal = 'Elegí un cliente de la lista.'
      return
    }
    errorLocal = null
    onAsignar(c.id)
  }

  const CLASE_INSIGNIA = {
    deuda: 'bg-aviso-fondo text-aviso-texto',
    superado: 'bg-error-fondo text-error-texto',
    al_dia: 'bg-exito-fondo text-exito-texto',
  } as const
</script>

<MarcoModal
  titulo="Cliente de la venta"
  {onCerrar}
  idTitulo="titulo-asignar-cliente"
  tamano="h-[40em] max-w-[52.5em]"
  cerrarDeshabilitado={enviando}
  testid="modal-cliente"
  alinearPie="libre"
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="flex min-h-0 flex-1 flex-col gap-[0.875em]" onmousedown={retenerFoco}>
    {#if creando}
      <form
        class="flex flex-col gap-[0.875em]"
        data-testid="cliente-alta"
        onsubmit={(ev) => {
          ev.preventDefault()
          void guardarNuevo()
        }}
      >
        <p class="text-[1.125em] font-bold">Nuevo cliente</p>
        <div class="flex flex-col">
          <label class="etiqueta-campo" for="cliente-nuevo-nombre">Nombre</label>
          <input
            id="cliente-nuevo-nombre"
            bind:this={campoNuevoNombre}
            value={nuevoNombre}
            oninput={(ev) => {
              const v = ev.currentTarget.value
              if (guarda.restaurarSi(ev, (p) => v === p.nombre)) return
              nuevoNombre = v
              errorLocal = null
            }}
            class="campo-chico"
            type="text"
            autocomplete="off"
            spellcheck="false"
            disabled={guardandoNuevo}
          />
        </div>
        <div class="flex flex-col">
          <label class="etiqueta-campo" for="cliente-nuevo-telefono">Teléfono (opcional)</label>
          <input
            id="cliente-nuevo-telefono"
            value={nuevoTelefono}
            oninput={(ev) => {
              const v = ev.currentTarget.value
              if (guarda.restaurarSi(ev, (p) => v === p.telefono)) return
              nuevoTelefono = v
              errorLocal = null
            }}
            class="campo-chico"
            type="tel"
            inputmode="tel"
            autocomplete="off"
            spellcheck="false"
            disabled={guardandoNuevo}
          />
        </div>
        {#if errorVisible}
          <p class="font-semibold text-error" role="alert">{errorVisible}</p>
        {/if}
        <p class="nota-modal">El límite de fiado y los demás datos se cargan después en Clientes.</p>
        <div class="flex gap-[0.75em]">
          <button type="button" class="boton-secundario" tabindex="-1" disabled={guardandoNuevo} onclick={() => volver()}>Volver a la lista</button>
          <button type="submit" class="boton-primario boton-18" tabindex="-1" disabled={guardandoNuevo}>
            {guardandoNuevo ? 'Guardando…' : 'Guardar cliente'}
          </button>
        </div>
      </form>
    {:else}
      <label
        class="flex h-[3.5em] shrink-0 items-center gap-[0.6em] rounded-[0.75em] border-[2.5px] border-borde-fuerte px-[1em] focus-within:border-foco focus-within:shadow-[0_0_0_4px_var(--color-foco-halo)]"
      >
        <svg class="h-[1.375em] w-[1.375em] shrink-0 text-tinta-2" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true">
          <circle cx="11" cy="11" r="7"></circle>
          <path d="m20 20-3.5-3.5"></path>
        </svg>
        <span class="text-[0.8125em] font-bold tracking-[0.05em] whitespace-nowrap text-tinta-2 uppercase">Buscar cliente</span>
        <input
          id="campo-buscar-cliente"
          bind:this={campoBuscar}
          value={texto}
          oninput={alEscribir}
          class="sin-aro min-w-0 flex-1 border-0 bg-transparent text-[1.125em] text-tinta outline-0"
          type="text"
          autocomplete="off"
          spellcheck="false"
          placeholder="Buscá por nombre o teléfono"
        />
      </label>

      {#if errorVisible}
        <p class="font-semibold text-error" role="alert">{errorVisible}</p>
      {/if}

      <div bind:this={lista} class="flex min-h-0 flex-1 flex-col gap-[0.375em] overflow-y-auto">
        {#if cargando && clientes.length === 0}
          <p class="py-[1em] text-center text-tinta-2">Cargando clientes…</p>
        {:else if clientes.length === 0 && !errorVisible}
          <!-- Sin buscar nada, la lista vacía es «todavía no hay»; «no coinciden» solo con algo escrito. -->
          {#if texto.trim() === ''}
            <EstadoVacio icono="persona" texto="Todavía no hay clientes." ayuda="Creá el primero con «+ Nuevo cliente»." testid="clientes-vacio" />
          {:else}
            <EstadoVacio icono="lupa" texto="No hay clientes que coincidan." ayuda="Probá con otro nombre o teléfono." testid="clientes-sin-coincidencias" />
          {/if}
        {:else}
          <div class="flex flex-col gap-[0.375em]" role="listbox" aria-label="Clientes disponibles">
            {#each clientes as c, i (c.id)}
              {@const marcada = i === seleccion}
              {@const ins = insigniaCliente(c)}
              {@const vencido = textoAvisoVencido(c.antiguedad, c.saldoCentavos)}
              <div
                data-testid="cliente-opcion"
                role="option"
                aria-selected={marcada}
                tabindex="-1"
                class="flex h-[4.5em] shrink-0 cursor-pointer items-center gap-[0.875em] rounded-[0.75em] px-[1em] {marcada
                  ? 'border-[2.5px] border-foco bg-seleccion'
                  : 'border border-borde bg-white hover:bg-fondo'}"
                onclick={() => {
                  seleccion = i
                  if (!enviando) onAsignar(c.id)
                }}
                onkeydown={() => {}}
              >
                <span
                  class="flex h-[2.75em] w-[2.75em] shrink-0 items-center justify-center rounded-full font-extrabold {marcada
                    ? 'bg-foco text-white'
                    : 'bg-superficie-2 text-tinta-suave'}"
                  aria-hidden="true">{iniciales(c.nombre)}</span
                >
                <span class="flex min-w-0 flex-1 flex-col items-start gap-[0.125em]">
                  <span class="flex max-w-full items-center gap-[0.5em]">
                    <span class="truncate text-[1.125em] font-bold leading-[normal]">{c.nombre}</span>
                    {#if c.id === clienteActualId}
                      <span class="shrink-0 rounded-[0.5em] bg-superficie-2 px-[0.5em] py-[0.125em] text-[0.8125em] font-semibold text-tinta-suave">Actual</span>
                    {/if}
                  </span>
                  <span class="text-[0.875em] leading-[normal] tabular-nums text-tinta-2">{textoLimiteFiado(c.limiteCentavos)}</span>
                </span>
                <!-- Lienzo 00f4 (CajaClienteModal): una sola insignia, «Debe $12.500 · $4.000 vencido». -->
                <span class="shrink-0 rounded-full px-[0.8em] py-[0.35em] text-[0.875em] font-bold tabular-nums {CLASE_INSIGNIA[ins.tono]} {marcada && ins.tono === 'deuda' ? 'border border-aviso-borde-suave' : ''}"
                  >{ins.texto}{#if vencido !== null && c.antiguedad !== null}<span data-testid="insignia-vencido">&nbsp;· {formatearPantalla(c.antiguedad.vencidoCentavos)} vencido</span>{/if}</span
                >
              </div>
            {/each}
          </div>
        {/if}
        <button
          type="button"
          tabindex="-1"
          disabled={enviando}
          class="h-[3.5em] shrink-0 rounded-[0.75em] border border-dashed border-borde-fuerte bg-suave font-bold text-tinta hover:bg-fondo disabled:opacity-60"
          onclick={() => void abrirAlta()}>+ Nuevo cliente</button
        >
      </div>
    {/if}
  </div>

  {#snippet pie()}
    <button
      type="button"
      tabindex="-1"
      disabled={enviando || creando}
      class="boton-secundario"
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => (clienteActualId === null ? onCerrar() : onAsignar(null))}>Vender sin cliente</button
    >
    <div class="flex-1"></div>
    <button
      type="button"
      class="boton-primario boton-18"
      tabindex="-1"
      disabled={enviando || creando || elegido === null}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => void confirmar()}
    >
      {enviando ? 'Asignando…' : elegido ? `Asignar a ${elegido.nombre}` : 'Asignar'}
    </button>
  {/snippet}
</MarcoModal>
