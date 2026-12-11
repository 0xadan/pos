<script lang="ts">
  // Diálogo de Mercado Pago de una cuenta de cobro (RF-07), con PIN (RN-21).
  // El campo del token no se enlaza al estado: se lee y se vacía al enviar, y
  // desaparece al cerrar (RNF-04). El lector lo ignora la vista y devuelve el
  // campo a como estaba (RN-15). T-PC2-02.
  import { onMount, tick } from 'svelte'
  import type { CuentaCobro } from '../../lib/cuentasApi'
  import {
    cajasDeSucursal,
    textosAvisos,
    type CajaMP,
    type crearClienteMP,
    type SucursalMP,
    type TerminalMP,
  } from '../../lib/cuentasMP'
  import { teclado } from '../../stores/teclado.svelte'
  import { idDeEvento } from '../../teclado/mapa'
  import { CLASE_BOTON, CLASE_BOTON_SUAVE, CLASE_CAMPO, mensajeDe, type PedirPin } from './comun'
  import Resultado from './Resultado.svelte'

  let {
    mp,
    cuenta,
    recargar,
    pedirPin,
    onCerrar,
    aviso = '',
  }: {
    mp: ReturnType<typeof crearClienteMP>
    cuenta: CuentaCobro
    recargar: () => Promise<void>
    pedirPin: PedirPin
    onCerrar: () => void
    aviso?: string
  } = $props()

  // Botones altos para táctil y con el deshabilitado a la vista.
  const TACTIL = 'min-h-12 disabled:cursor-not-allowed disabled:opacity-50!'
  const BOTON = `${CLASE_BOTON} ${TACTIL}`
  const SUAVE = `${CLASE_BOTON_SUAVE} ${TACTIL}`

  let dialogo: HTMLElement | undefined = $state()
  let campo: HTMLInputElement | undefined = $state()
  let botonReemplazar: HTMLButtonElement | undefined = $state()
  let cargando = $state(false)
  let listas = $state(false)
  let reemplazando = $state(false)
  let ocupado = $state(false)
  let estado = $state('')
  let error = $state('')
  let avisos = $state<string[]>([])
  let sucursales = $state<SucursalMP[]>([])
  let cajas = $state<CajaMP[]>([])
  let terminales = $state<TerminalMP[]>([])
  let terminalesFallo = $state(false)
  let sucursal = $state('')
  let caja = $state('')
  let terminal = $state('')

  const conectada = $derived(cuenta.tieneToken === true)

  async function cargarListas(): Promise<void> {
    sucursales = []
    cajas = []
    terminales = []
    terminalesFallo = false
    sucursal = cuenta.mpStoreId ?? ''
    caja = cuenta.mpExternalPosId ?? ''
    terminal = cuenta.terminalId ?? ''
    listas = false
    if (!conectada) return
    cargando = true
    try {
      ;[sucursales, cajas, terminales] = await Promise.all([
        mp.sucursales(cuenta.id),
        mp.cajas(cuenta.id),
        mp.listarTerminalesMP(cuenta.id).catch(() => {
          terminalesFallo = true
          return [] as TerminalMP[]
        }),
      ])
      listas = true
    } catch (e) {
      error = mensajeDe(e)
    } finally {
      cargando = false
    }
  }

  onMount(() => {
    ;(campo ?? dialogo)?.focus()
    void cargarListas()
  })

  async function reemplazar(): Promise<void> {
    reemplazando = true
    await tick()
    campo?.focus()
  }

  async function cancelarReemplazo(): Promise<void> {
    reemplazando = false
    error = ''
    await tick()
    botonReemplazar?.focus()
  }

  function empezar(): void {
    estado = ''
    error = ''
    avisos = []
    ocupado = true
  }

  /** Ejecuta una acción y refresca; la acción devuelve false si se canceló. */
  async function ejecutar(mensaje: string, accion: () => Promise<boolean>): Promise<void> {
    if (ocupado) return
    empezar()
    try {
      if (!(await accion())) return
      await recargar()
      reemplazando = false
      estado = mensaje
      await cargarListas()
    } catch (e) {
      error = mensajeDe(e)
    } finally {
      ocupado = false
      // El PIN y los botones deshabilitados dejan el foco afuera.
      await tick()
      if (dialogo && !dialogo.contains(document.activeElement)) dialogo.focus()
    }
  }

  function enviarToken(ev: SubmitEvent): void {
    ev.preventDefault()
    if (ocupado || !campo) return
    const token = campo.value.trim()
    campo.value = ''
    if (token === '') {
      estado = ''
      error = 'Pegá el token de Mercado Pago.'
      return
    }
    const mensaje = conectada ? 'Token reemplazado.' : 'Cuenta conectada.'
    void ejecutar(mensaje, () =>
      pedirPin(async (pin) => {
        avisos = (await mp.conectar(cuenta.id, token, pin)).avisos
      }),
    )
  }

  function verificar(): void {
    void ejecutar('Token verificado.', async () => {
      avisos = (await mp.verificar(cuenta.id)).avisos
      return true
    })
  }

  function guardarCaja(): void {
    void ejecutar('Caja guardada.', () =>
      pedirPin(async (pin) => {
        avisos = (await mp.elegirCaja(cuenta.id, sucursal, caja, pin)).avisos
      }),
    )
  }

  function guardarTerminal(): void {
    void ejecutar('Terminal guardada.', () =>
      pedirPin(async (pin) => {
        await mp.guardarTerminalMP(cuenta.id, terminal, pin)
      }),
    )
  }

  function quitar(): void {
    void ejecutar('Mercado Pago quitado.', () => pedirPin((pin) => mp.quitar(cuenta.id, pin)))
  }

  // Con el PIN abierto (ocupado), Esc es del modal del PIN.
  function alTeclear(ev: KeyboardEvent): void {
    const volver = teclado.estado.config?.atajos.find((a) => a.accion === 'volver')?.tecla ?? 'Alt+V'
    const id = idDeEvento(ev)
    if ((id === 'Esc' || id === volver) && !ocupado) {
      ev.preventDefault()
      onCerrar()
    }
  }
</script>

<svelte:window onkeydown={alTeclear} />

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    bind:this={dialogo}
    class="max-h-full w-full max-w-lg overflow-y-auto rounded-xl bg-white p-6 shadow-xl"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-conexion-mp"
    tabindex="-1"
  >
    <h2 id="titulo-conexion-mp" class="text-2xl font-bold text-slate-900">Mercado Pago: {cuenta.nombre}</h2>
    <Resultado {estado} error={error || aviso} />
    {#if avisos.length > 0}
      <ul class="mt-2 rounded-lg bg-amber-50 px-4 py-2 font-medium text-amber-800" data-testid="avisos-mp">
        {#each textosAvisos(avisos) as aviso (aviso)}
          <li>{aviso}</li>
        {/each}
      </ul>
    {/if}

    {#if conectada}
      <p class="mt-3 font-medium text-slate-900">Usuario {cuenta.mpUserId}</p>
      <div class="mt-3 flex flex-wrap gap-3">
        <button type="button" class={SUAVE} disabled={ocupado} onclick={verificar}>Verificar de nuevo</button>
        <button bind:this={botonReemplazar} type="button" class={SUAVE} disabled={ocupado} onclick={() => void reemplazar()}>Reemplazar token</button>
        <button type="button" class={SUAVE} disabled={ocupado} onclick={quitar}>Quitar Mercado Pago</button>
      </div>
    {/if}

    {#if !conectada || reemplazando}
      <form class="mt-4" onsubmit={enviarToken}>
        <label class="block font-medium text-slate-700">
          Token de Mercado Pago
          <input bind:this={campo} class={CLASE_CAMPO} type="password" autocomplete="off" />
        </label>
        <div class="mt-3 flex flex-wrap gap-3">
          <button type="submit" class={BOTON} disabled={ocupado}>{conectada ? 'Guardar token' : 'Conectar'}</button>
          {#if conectada}
            <button type="button" class={SUAVE} disabled={ocupado} onclick={() => void cancelarReemplazo()}>Cancelar</button>
          {/if}
        </div>
      </form>
    {/if}

    {#if conectada}
      <div class="mt-4 grid gap-3 md:grid-cols-2">
        <div class="font-medium text-slate-700">
          <label for="mp-sucursal">Sucursal</label>
          <select id="mp-sucursal" class={CLASE_CAMPO} bind:value={sucursal} disabled={!listas || sucursales.length === 0} onchange={() => (caja = '')}>
            <option value="">Elegí…</option>
            {#each sucursales as s (s.id)}
              <option value={s.id}>{s.nombre}</option>
            {/each}
          </select>
        </div>
        <div class="font-medium text-slate-700">
          <label for="mp-caja">Caja</label>
          <select id="mp-caja" class={CLASE_CAMPO} bind:value={caja} disabled={!listas || cajas.length === 0}>
            <option value="">Elegí…</option>
            {#each cajasDeSucursal(cajas, sucursal) as c (c.externalId)}
              <option value={c.externalId}>{c.nombre}</option>
            {/each}
          </select>
        </div>
      </div>
      {#if cargando}
        <p class="mt-2 text-slate-600">Cargando…</p>
      {:else if listas}
        {#if sucursales.length === 0}
          <p class="mt-2 text-slate-600">No hay sucursales. Creala en Mercado Pago.</p>
        {/if}
        {#if cajas.length === 0 || (sucursal && cajasDeSucursal(cajas, sucursal).length === 0)}
          <p class="mt-2 text-slate-600">No hay cajas. Creala en Mercado Pago.</p>
        {/if}
      {/if}
      <button type="button" class="{BOTON} mt-3" disabled={ocupado || !listas || !sucursal || !caja} onclick={guardarCaja}>Guardar caja</button>

      <div class="mt-4 border-t border-slate-200 pt-4">
        <div class="font-medium text-slate-700">
          <label for="mp-terminal">Terminal Point</label>
          <select id="mp-terminal" class={CLASE_CAMPO} bind:value={terminal} disabled={!listas || terminales.length === 0}>
            <option value="">Elegí…</option>
            {#each terminales as t (t.id)}
              <option value={t.id}>{t.id} ({t.modo})</option>
            {/each}
          </select>
        </div>
        {#if listas && terminalesFallo}
          <p class="mt-2 text-red-700" data-testid="mp-terminales-error">No pudimos traer las terminales. Probá de nuevo en un rato.</p>
        {:else if listas && terminales.length === 0}
          <p class="mt-2 text-slate-600">No hay terminales Point asociadas.</p>
        {/if}
        <button type="button" class="{BOTON} mt-3" disabled={ocupado || !listas || !terminal} onclick={guardarTerminal}>Guardar terminal</button>
      </div>
    {/if}

    <div class="mt-6 flex justify-end">
      <button type="button" class={SUAVE} disabled={ocupado} onclick={onCerrar}>Cerrar</button>
    </div>
  </div>
</div>
