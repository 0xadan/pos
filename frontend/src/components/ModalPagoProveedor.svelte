<script lang="ts">
  // Pago a proveedor (Y; RF-50, @PC-1 HU-20). Modo MODAL (el lector se
  // ignora). Tres pasos: buscar (filtro y lista de activos; ↑/↓ y Enter
  // eligen), alta rápida con solo el nombre ("Nuevo proveedor") y datos (monto
  // y concepto; Enter registra). Esc / Alt+V cierran. El backend valida, abre
  // el cajón e imprime el ticket interno. Plan T-PC1-18, tanda 3.
  import { onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type MovimientoCaja } from '../lib/cajaApi'
  import { parsearCentavos } from '../lib/dinero'
  import { crearClienteProveedores, type Proveedor } from '../lib/proveedores'
  import { api } from '../stores/sesion.svelte'

  let {
    onHecho,
    onEnviandoChange,
    onCerrar,
  }: {
    onHecho: (m: MovimientoCaja) => void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
  } = $props()

  const caja = crearClienteCaja(api)
  const proveedoresApi = crearClienteProveedores(api)
  const audio = crearAudioWeb()

  type Paso = 'buscar' | 'alta' | 'datos'
  let paso = $state<Paso>('buscar')
  let campoBuscar: HTMLInputElement | undefined = $state()
  let campoNombre: HTMLInputElement | undefined = $state()
  let campoMonto: HTMLInputElement | undefined = $state()
  let lista: HTMLUListElement | undefined = $state()

  let proveedores = $state<Proveedor[]>([])
  let cargando = $state(true)
  let filtro = $state('')
  let seleccion = $state(0)
  let elegido = $state<Proveedor | null>(null)
  let textoNombre = $state('')
  let textoMonto = $state('')
  let textoConcepto = $state('')
  let enviando = $state(false)
  let error = $state<string | null>(null)
  let errorCarga = $state(false)
  let carga: Promise<void> = Promise.resolve()

  function normalizar(s: string): string {
    return s
      .normalize('NFD')
      .replace(/[̀-ͯ]/g, '')
      .toLowerCase()
      .trim()
  }

  const filtrados = $derived.by(() => {
    const f = normalizar(filtro)
    return f === '' ? proveedores : proveedores.filter((p) => normalizar(p.nombre).includes(f))
  })

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  function marcarEnviando(v: boolean): void {
    enviando = v
    onEnviandoChange?.(v)
  }

  async function cargar(): Promise<void> {
    cargando = true
    error = null
    errorCarga = false
    try {
      proveedores = await proveedoresApi.listarActivos()
      seleccion = 0
    } catch (e) {
      audio.error()
      error = mensajeError(e)
      errorCarga = true
    } finally {
      cargando = false
    }
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    campoBuscar?.focus()
    carga = cargar()
    return () => {
      onEnviandoChange?.(false)
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  $effect(() => {
    if (seleccion < 0 || !lista) return
    const el = lista.children[seleccion] as HTMLElement | undefined
    el?.scrollIntoView?.({ block: 'nearest' })
  })

  async function irA(p: Paso): Promise<void> {
    paso = p
    await tick()
    if (p === 'buscar') campoBuscar?.focus()
    else if (p === 'alta') campoNombre?.focus()
    else campoMonto?.focus()
  }

  function elegir(p: Proveedor): void {
    elegido = p
    error = null
    void irA('datos')
  }

  function alFiltrar(ev: Event): void {
    filtro = (ev.currentTarget as HTMLInputElement).value
    seleccion = 0
    if (!errorCarga) error = null
  }

  function abrirAlta(): void {
    if (enviando) return
    error = null
    textoNombre = ''
    void irA('alta')
  }

  export function moverSeleccion(delta: -1 | 1): void {
    if (paso !== 'buscar' || filtrados.length === 0) return
    seleccion = Math.max(0, Math.min(filtrados.length - 1, seleccion + delta))
  }

  async function crearProveedor(): Promise<void> {
    marcarEnviando(true)
    error = null
    try {
      const p = await proveedoresApi.crear(textoNombre)
      proveedores = [...proveedores, p]
      elegir(p)
    } catch (e) {
      audio.error()
      error = mensajeError(e)
    } finally {
      marcarEnviando(false)
    }
  }

  async function registrar(): Promise<void> {
    if (elegido === null) {
      audio.error()
      error = 'Elegí un proveedor.'
      return
    }
    const monto = parsearCentavos(textoMonto)
    if (monto === null || monto <= 0) {
      audio.error()
      error = 'Ingresá un monto mayor a $0.'
      campoMonto?.focus()
      return
    }
    marcarEnviando(true)
    error = null
    try {
      const m = await caja.registrarMovimiento({
        tipo: 'PAGO_PROVEEDOR',
        montoCentavos: monto,
        concepto: textoConcepto,
        proveedorId: elegido.id,
      })
      onHecho(m)
    } catch (e) {
      audio.error()
      error = mensajeError(e)
    } finally {
      marcarEnviando(false)
    }
  }

  export async function confirmar(): Promise<void> {
    if (enviando) return
    if (paso === 'alta') {
      await crearProveedor()
      return
    }
    if (paso === 'buscar') {
      if (cargando) {
        await carga
        if (paso !== 'buscar' || errorCarga) return
      } else if (proveedores.length === 0 && errorCarga) {
        carga = cargar()
        await carga
        return
      }
      const p = filtrados[seleccion]
      if (p === undefined) {
        audio.error()
        error = proveedores.length === 0 ? 'No hay proveedores. Creá uno con «Nuevo proveedor».' : 'No hay proveedores que coincidan.'
        return
      }
      elegir(p)
      return
    }
    await registrar()
  }
</script>

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    class="flex max-h-full w-full max-w-2xl flex-col rounded-xl bg-white p-6 shadow-xl outline-none"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-pago-proveedor"
  >
    <div class="flex flex-wrap items-baseline justify-between gap-2">
      <h2 id="titulo-pago-proveedor" class="text-2xl font-bold">Pago a proveedor</h2>
      <span class="text-sm text-slate-500">
        {paso === 'buscar' ? '↑ ↓ elegir · Enter seguir · Esc cerrar' : paso === 'alta' ? 'Enter crear · Esc cerrar' : 'Enter registrar · Esc cerrar'}
      </span>
    </div>

    {#if error}
      <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
    {/if}

    {#if paso === 'buscar'}
      <label class="mt-4 block text-base font-medium text-slate-700" for="campo-buscar-proveedor">Buscar proveedor</label>
      <input
        id="campo-buscar-proveedor"
        bind:this={campoBuscar}
        value={filtro}
        oninput={alFiltrar}
        class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-3 text-xl"
        type="text"
        autocomplete="off"
        spellcheck="false"
        placeholder="Nombre del proveedor"
      />
      <div class="mt-4 min-h-0 max-h-72 flex-1 overflow-y-auto rounded-lg border border-slate-200">
        {#if cargando}
          <p class="px-4 py-6 text-center text-slate-500">Cargando proveedores…</p>
        {:else if errorCarga && proveedores.length === 0}
          <p class="px-4 py-6 text-center text-slate-600">No se pudieron cargar los proveedores.</p>
        {:else if filtrados.length === 0}
          <p class="px-4 py-6 text-center text-slate-600">No hay proveedores que coincidan.</p>
        {:else}
          <ul bind:this={lista} role="listbox" aria-label="Proveedores">
            {#each filtrados as p, i (p.id)}
              {@const resaltada = i === seleccion}
              <li
                data-testid="proveedor-fila"
                role="option"
                aria-selected={resaltada}
                tabindex="-1"
                class="cursor-pointer border-b border-slate-100 px-4 py-3 text-lg last:border-b-0 {resaltada
                  ? 'bg-amber-100 font-semibold'
                  : 'hover:bg-slate-50'}"
                onclick={() => elegir(p)}
                onkeydown={() => {}}
              >
                {p.nombre}
              </li>
            {/each}
          </ul>
        {/if}
      </div>
    {:else if paso === 'alta'}
      <label class="mt-4 block text-base font-medium text-slate-700" for="campo-nombre-proveedor">Nombre del proveedor</label>
      <input
        id="campo-nombre-proveedor"
        bind:this={campoNombre}
        bind:value={textoNombre}
        oninput={() => (error = null)}
        class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-3 text-xl"
        type="text"
        maxlength="100"
        autocomplete="off"
        spellcheck="false"
      />
    {:else}
      <div class="mt-4 flex items-center justify-between gap-3 rounded-lg bg-slate-50 px-4 py-3">
        <div>
          <p class="text-sm text-slate-500">Proveedor</p>
          <p class="text-xl font-bold text-slate-900" data-testid="proveedor-elegido">{elegido?.nombre ?? ''}</p>
        </div>
        <button
          type="button"
          class="rounded-lg px-3 py-1.5 text-sm font-medium text-slate-700 underline disabled:opacity-60"
          tabindex="-1"
          disabled={enviando}
          onclick={() => void irA('buscar')}
        >
          Cambiar
        </button>
      </div>
      <div class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div>
          <label class="block text-base font-medium text-slate-700" for="pago-monto">Monto</label>
          <input
            id="pago-monto"
            bind:this={campoMonto}
            bind:value={textoMonto}
            oninput={() => (error = null)}
            class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-2.5 text-right text-2xl"
            type="text"
            inputmode="decimal"
            autocomplete="off"
            spellcheck="false"
          />
        </div>
        <div>
          <label class="block text-base font-medium text-slate-700" for="pago-concepto">Concepto</label>
          <input
            id="pago-concepto"
            bind:value={textoConcepto}
            oninput={() => (error = null)}
            class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2.5 text-lg"
            type="text"
            maxlength="80"
            autocomplete="off"
            placeholder="Opcional"
          />
        </div>
      </div>
    {/if}

    <div class="mt-6 flex flex-wrap items-center justify-between gap-3">
      {#if paso !== 'alta'}
        <button
          type="button"
          class="rounded-lg border border-slate-300 px-4 py-2.5 text-base font-medium text-slate-700 disabled:opacity-50"
          tabindex="-1"
          disabled={enviando}
          onclick={abrirAlta}
        >
          Nuevo proveedor
        </button>
      {:else}
        <span></span>
      {/if}
      <div class="flex gap-3">
        <button type="button" class="rounded-lg px-4 py-2.5 text-lg disabled:opacity-60" tabindex="-1" disabled={enviando} onclick={onCerrar}>
          Cancelar (Esc)
        </button>
        <button
          type="button"
          class="rounded-lg bg-slate-900 px-4 py-2.5 text-lg font-semibold text-white disabled:opacity-60"
          tabindex="-1"
          disabled={enviando}
          onclick={() => void confirmar()}
        >
          {#if enviando}Enviando…{:else if paso === 'buscar'}{errorCarga && proveedores.length === 0 && !cargando ? 'Reintentar (Enter)' : 'Elegir (Enter)'}{:else if paso === 'alta'}Crear (Enter){:else}Registrar (Enter){/if}
        </button>
      </div>
    </div>
  </div>
</div>
