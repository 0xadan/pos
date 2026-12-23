<script lang="ts">
  // Diálogo de Mercado Pago de una cuenta de cobro (RF-07), con PIN (RN-21).
  // El campo del token no se enlaza al estado: se lee al enviar y se vacía al
  // conectar bien o al cerrar; si se cancela el PIN o falla, queda para reintentar (RNF-04; revisión F4). El lector lo ignora la vista y devuelve el
  // campo a como estaba (RN-15). T-PC2-02.
  // T-DIS-06: bocetos ModalConexionMP (640×460, «Conectar · PIN» en el pie) y ModalConexionMPConectada (860×580,
  // tarjetas con su botón arriba, sin pie). La ✕ reemplaza «Cerrar» (mismo nombre accesible).
  import Candado from './Candado.svelte'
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
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import Desplegable from '../gestion/Desplegable.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import { CLASE_BOTON, CLASE_BOTON_SUAVE, confirmarQuitarMP, mensajeDe, type PedirPin } from './comun'
  import { BOTON_PIE, teclaModal } from './foco'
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

  // Tarjeta de un formulario dentro del modal (LEEME-2, decisión 10): bg-suave, título y su botón arriba a la derecha.
  const TARJETA = 'flex shrink-0 flex-col gap-[0.75em] rounded-[0.75em] border border-borde bg-suave px-[1.125em] py-[1em]'

  let dialogo: HTMLDivElement | undefined = $state()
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
    return vaciarToken
  })

  function vaciarToken(): void {
    if (campo) campo.value = ''
  }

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
    if (token === '') {
      campo.value = ''
      estado = ''
      error = 'Pegá el token de Mercado Pago.'
      return
    }
    const mensaje = conectada ? 'Token reemplazado.' : 'Cuenta conectada.'
    void ejecutar(mensaje, () =>
      pedirPin(async (pin) => {
        avisos = (await mp.conectar(cuenta.id, token, pin)).avisos
        vaciarToken()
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
    void ejecutar('Mercado Pago quitado.', () => pedirPin((pin) => mp.quitar(cuenta.id, pin), undefined, confirmarQuitarMP(cuenta.nombre)))
  }

</script>

{#snippet formToken(id: string)}
  <CampoGestion etiqueta="Token de Mercado Pago" para={id} ayuda="No se muestra después de guardarlo.">
    <input {id} bind:this={campo} class="campo-gestion h-[3.2941em]" type="password" autocomplete="off" placeholder="Pegalo acá" />
  </CampoGestion>
{/snippet}

{#snippet pieConectar()}
  <button type="submit" form="form-token-mp" class={BOTON_PIE} disabled={ocupado} aria-label="Conectar · PIN"><Candado />Conectar</button>
{/snippet}

<!-- Sin conectar, una sola acción en el pie; conectada, sin pie (cada tarjeta tiene su botón). -->
<MarcoModal
  titulo="Mercado Pago: {cuenta.nombre}"
  pie={conectada ? undefined : pieConectar}
  onCerrar={() => (ocupado ? undefined : onCerrar())}
  bind:dialogo
  tamano={conectada ? 'h-[36.25em] max-w-[53.75em]' : 'h-[28.75em] max-w-[40em]'}
  ariaCerrar="Cerrar"
  cerrarDeshabilitado={ocupado}
  onkeydown={(ev) => teclaModal(ev, dialogo, onCerrar, ocupado)}
>
  <Resultado {estado} error={error || aviso} />
  {#if avisos.length > 0}
    <ul class="m-0 flex shrink-0 list-none flex-col gap-[0.25em] rounded-[0.75em] border border-aviso-borde bg-aviso-fondo px-[1em] py-[0.75em] font-semibold text-aviso-texto" data-testid="avisos-mp">
      {#each textosAvisos(avisos) as texto (texto)}
        <li>! {texto}</li>
      {/each}
    </ul>
  {/if}

  {#if !conectada}
    <form id="form-token-mp" class="flex flex-1 flex-col" onsubmit={enviarToken}>
      {@render formToken('mp-token')}
      <p class="m-0 mt-auto rounded-[0.75em] bg-fondo px-[1.0667em] py-[0.6667em] text-[0.9375em] text-tinta-suave">Conectar pide el PIN del Dueño.</p>
    </form>
  {:else}
    <div class="flex shrink-0 items-center gap-[1em] rounded-[0.75em] border border-borde bg-suave px-[1.125em] py-[1em]">
      <span aria-hidden="true" class="flex size-[2.5em] shrink-0 items-center justify-center rounded-full bg-exito font-black text-white">✓</span>
      <div class="min-w-0 flex-1">
        <div class="text-[1.125em] font-bold">Conectada</div>
        <div class="text-[0.875em] text-tinta-2 tabular-nums">Usuario {cuenta.mpUserId}</div>
      </div>
      <button type="button" class={CLASE_BOTON_SUAVE} disabled={ocupado} onclick={verificar}>Verificar de nuevo</button>
      <button bind:this={botonReemplazar} type="button" class={CLASE_BOTON_SUAVE} disabled={ocupado || reemplazando} onclick={() => void reemplazar()}>Volver a vincular la cuenta</button>
      <button type="button" class="boton-fila-peligro" disabled={ocupado} onclick={quitar}>Quitar Mercado Pago</button>
    </div>

    {#if reemplazando}
      <form class={TARJETA} aria-labelledby="titulo-token-mp" onsubmit={enviarToken}>
        <div class="flex items-center justify-between gap-[0.75em]">
          <h3 id="titulo-token-mp" class="m-0 text-[1.125em] font-bold">Token nuevo</h3>
          <div class="flex gap-[0.75em]">
            <button type="button" class="boton-gestion" disabled={ocupado} onclick={() => void cancelarReemplazo()}>Cancelar</button>
            <button type="submit" class={CLASE_BOTON} disabled={ocupado} aria-label="Guardar token · PIN"><Candado />Guardar token</button>
          </div>
        </div>
        {@render formToken('mp-token-nuevo')}
      </form>
    {/if}

    <div class={TARJETA}>
      <div class="flex items-center justify-between gap-[0.75em]">
        <h3 id="titulo-caja-qr" class="m-0 text-[1.125em] font-bold">Caja del QR</h3>
        <button type="button" class={CLASE_BOTON} disabled={ocupado || !listas || !sucursal || !caja} onclick={guardarCaja} aria-label="Guardar caja · PIN"><Candado />Guardar caja</button>
      </div>
      <div class="grid grid-cols-2 gap-[0.75em]">
        <CampoGestion etiqueta="Sucursal" para="mp-sucursal">
          <Desplegable alto={44} id="mp-sucursal" bind:valor={sucursal} deshabilitado={!listas || sucursales.length === 0} onchange={() => (caja = '')}>
            <option value="">Elegí…</option>
            {#each sucursales as s (s.id)}
              <option value={s.id}>{s.nombre}</option>
            {/each}
          </Desplegable>
        </CampoGestion>
        <CampoGestion etiqueta="Caja" para="mp-caja">
          <Desplegable alto={44} id="mp-caja" bind:valor={caja} deshabilitado={!listas || cajas.length === 0}>
            <option value="">Elegí…</option>
            {#each cajasDeSucursal(cajas, sucursal) as c (c.externalId)}
              <option value={c.externalId}>{c.nombre}</option>
            {/each}
          </Desplegable>
        </CampoGestion>
      </div>
      {#if cargando}
        <p class="m-0 text-[0.875em] text-tinta-2">Cargando…</p>
      {:else if listas}
        {#if sucursales.length === 0}
          <p class="m-0 text-[0.875em] text-tinta-2">No hay sucursales. Creala en Mercado Pago.</p>
        {/if}
        {#if cajas.length === 0 || (sucursal && cajasDeSucursal(cajas, sucursal).length === 0)}
          <p class="m-0 text-[0.875em] text-tinta-2">No hay cajas. Creala en Mercado Pago.</p>
        {/if}
      {/if}
    </div>

    <div class={TARJETA}>
      <div class="flex items-center justify-between gap-[0.75em]">
        <h3 id="titulo-terminal-point" class="m-0 text-[1.125em] font-bold">Terminal Point</h3>
        <button type="button" class={CLASE_BOTON} disabled={ocupado || !listas || !terminal} onclick={guardarTerminal} aria-label="Guardar terminal · PIN"><Candado />Guardar terminal</button>
      </div>
      <div>
      <CampoGestion etiqueta="Terminal" para="mp-terminal">
        <Desplegable alto={44} id="mp-terminal" etiqueta="Terminal Point" bind:valor={terminal} deshabilitado={!listas || terminales.length === 0}>
          <option value="">Elegí…</option>
          {#each terminales as t (t.id)}
            <option value={t.id}>{t.id} ({t.modo})</option>
          {/each}
        </Desplegable>
      </CampoGestion>
      </div>
      {#if listas && terminalesFallo}
        <p class="m-0 text-[0.875em] font-semibold text-error" data-testid="mp-terminales-error">No pudimos traer las terminales. Probá de nuevo en un rato.</p>
      {:else if listas && terminales.length === 0}
        <p class="m-0 text-[0.875em] text-tinta-2">No hay terminales Point asociadas.</p>
      {/if}
    </div>
  {/if}

</MarcoModal>
