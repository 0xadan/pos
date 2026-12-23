<script lang="ts">
  // Alta y edición de una cuenta de cobro (RF-07, RN-21: todo con PIN del Dueño). T-PC1-24, T-PC2-02, T-PC2-09.
  // T-DIS-06 (relevamiento 7.2 y 7.7, lienzo Configuracion): «+ Conectar cuenta» abre el alta en un MarcoModal con los
  // mismos campos de antes y una sola acción en el pie («Agregar · PIN»). «Editar» abre la cuenta con sus formularios
  // independientes como tarjetas `bg-suave` con su botón arriba (LEEME-2, decisión 10; sin pie): datos, Mercado Pago
  // (abre ConexionMP), cobros recibidos (ver y sonido), facturación automática (rubro, activar, pausar, reanudar) y
  // «Dar de baja» (o «Reactivar» si ya está dada de baja: sus datos se siguen pudiendo cambiar, como antes). Los
  // borradores de cobros y facturación se resincronizan cuando la cuenta cambia tras recargar. El token nunca se
  // muestra (RNF-04); la terminal Point se ve por su id.
  import Candado from './Candado.svelte'
  import { onMount, untrack } from 'svelte'
  import { accionesCuenta, estadoFacturacionCuenta, type ClienteCobrosFacturacion } from '../../lib/cobrosFacturacion'
  import type { ClienteCobrosRecibidos } from '../../lib/cobrosRecibidos'
  import { insigniaCuenta, mismaCuenta } from '../../lib/configuracionVista'
  import type { crearAdminCuentas, CuentaCobro, CuitMonotributo, DatosCuenta } from '../../lib/cuentasApi'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import Desplegable from '../gestion/Desplegable.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import { CLASE_BOTON, CLASE_BOTON_SUAVE, GUARDADO, SIN_CAMBIOS, mensajeDe, type ConfirmarAccion, type PedirPin } from './comun'
  import { BOTON_PIE, recuperarFoco, teclaModal } from './foco'
  import Resultado from './Resultado.svelte'

  let {
    cuenta,
    cuits,
    admin,
    recargar,
    pedirPin,
    abrirMP,
    cobrosApi,
    facturacionApi,
    rubros,
    onCerrar,
    aviso = '',
  }: {
    /** null: alta. */
    cuenta: CuentaCobro | null
    cuits: CuitMonotributo[]
    admin: ReturnType<typeof crearAdminCuentas>
    recargar: () => Promise<void>
    pedirPin: PedirPin
    /** Cierra este modal y abre el de Mercado Pago de la cuenta. */
    abrirMP: (id: number) => void
    cobrosApi: ClienteCobrosRecibidos
    facturacionApi: ClienteCobrosFacturacion
    rubros: () => Promise<Array<{ id: number; nombre: string }>>
    onCerrar: () => void
    aviso?: string
  } = $props()

  const TARJETA = 'flex shrink-0 flex-col gap-[0.75em] rounded-[0.75em] border border-borde bg-suave px-[1.125em] py-[1em]'
  const CASILLA = 'm-0 size-[1.5em] flex-none accent-tinta'

  const alta = untrack(() => cuenta === null)
  let dialogo: HTMLDivElement | undefined = $state()
  let ocupado = $state(false)
  let estado = $state('')
  let error = $state('')

  function datosDe(c: CuentaCobro | null) {
    return {
      cuit: c?.cuit ?? '',
      tipo: c?.tipo ?? 'MANUAL',
      nombre: c?.nombre ?? '',
      alias: c?.alias ?? '',
      cvu: c?.cvu ?? '',
      terminalId: c?.terminalId ?? (null as string | null),
      admiteTransferencia: c?.admiteTransferencia ?? false,
      admiteQr: c?.admiteQr ?? false,
      admiteTarjeta: c?.admiteTarjeta ?? false,
    }
  }
  let form = $state(untrack(() => datosDe(cuenta)))
  let cobros = $state(untrack(() => ({ verCobros: cuenta?.verCobros ?? false, sonidoCobros: cuenta?.sonidoCobros ?? true })))
  let fact = $state(untrack(() => ({ activo: cuenta?.facturarAutomatico ?? false, rubroId: cuenta?.rubroId == null ? '' : String(cuenta.rubroId) })))
  let listaRubros = $state<Array<{ id: number; nombre: string }>>([])

  // Tras recargar llega otro objeto de la cuenta: solo vuelve a lo guardado el borrador de la tarjeta cuyo dato guardado cambió
  // (la que se acaba de guardar); lo que se estaba editando en las otras tarjetas queda como está.
  let guardadoCobros = untrack(() => JSON.stringify([cuenta?.verCobros ?? false, cuenta?.sonidoCobros ?? true]))
  let guardadoFact = untrack(() => JSON.stringify([cuenta?.facturarAutomatico ?? false, cuenta?.rubroId ?? null]))
  $effect(() => {
    const c = cuenta
    if (c === null) return
    const nuevoCobros = JSON.stringify([c.verCobros ?? false, c.sonidoCobros ?? true])
    const nuevoFact = JSON.stringify([c.facturarAutomatico ?? false, c.rubroId ?? null])
    untrack(() => {
      if (nuevoCobros !== guardadoCobros) {
        guardadoCobros = nuevoCobros
        cobros = { verCobros: c.verCobros ?? false, sonidoCobros: c.sonidoCobros ?? true }
      }
      if (nuevoFact !== guardadoFact) {
        guardadoFact = nuevoFact
        fact = { activo: c.facturarAutomatico ?? false, rubroId: c.rubroId == null ? '' : String(c.rubroId) }
      }
    })
  })

  const conectada = $derived(cuenta?.tieneToken === true)
  const insignia = $derived(cuenta ? insigniaCuenta(cuenta) : null)
  const fc = $derived({
    facturarAutomatico: cuenta?.facturarAutomatico ?? false,
    facturarDesde: cuenta?.facturarDesde ?? null,
    rubroId: cuenta?.rubroId ?? null,
    pausada: cuenta?.pausada ?? false,
  })
  const estadoFact = $derived(estadoFacturacionCuenta(fc))
  const accionesFact = $derived(accionesCuenta(fc))

  onMount(() => {
    if (alta) document.getElementById('cuenta-nombre')?.focus()
    else dialogo?.focus()
    if (!alta && cuenta?.activo && cuenta.tieneToken) {
      void rubros().then(
        (r) => (listaRubros = r),
        () => (listaRubros = []),
      )
    }
  })

  /** Pide el PIN, ejecuta y recarga; el mensaje queda en el modal. */
  async function conPin(accion: (pin: string) => Promise<unknown>, mensaje = GUARDADO, confirmar?: ConfirmarAccion): Promise<boolean> {
    if (ocupado) return false
    estado = ''
    error = ''
    ocupado = true
    try {
      if (!(await pedirPin(accion, undefined, confirmar))) return false
      await recargar()
      estado = mensaje
      return true
    } catch (e) {
      error = mensajeDe(e)
      return false
    } finally {
      ocupado = false
      void recuperarFoco(dialogo)
    }
  }

  async function guardarDatos(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    const d: DatosCuenta = { ...form, nombre: form.nombre.trim(), alias: form.alias.trim() || null, cvu: form.cvu.trim() || null }
    if (cuenta === null) {
      if (await conPin((pin) => admin.crearCuenta(d, pin))) onCerrar()
      return
    }
    if (mismaCuenta(cuenta, d)) {
      error = ''
      estado = SIN_CAMBIOS
      return
    }
    const id = cuenta.id
    await conPin((pin) => admin.modificarCuenta(id, d, pin))
  }

  async function guardarCobros(): Promise<void> {
    if (cuenta === null) return
    if (cobros.verCobros === (cuenta.verCobros ?? false) && cobros.sonidoCobros === (cuenta.sonidoCobros ?? true)) {
      error = ''
      estado = SIN_CAMBIOS
      return
    }
    const id = cuenta.id
    const d = { ...cobros }
    await conPin((pin) => cobrosApi.configurarCuenta(id, { ...d, pin }))
  }

  async function configurarFacturacion(activo: boolean, guardado = false): Promise<void> {
    if (cuenta === null) return
    // Pausar/reanudar usan el rubro ya guardado, no el borrador sin guardar.
    const rubroId = guardado ? (cuenta.rubroId ?? null) : fact.rubroId === '' ? null : Number(fact.rubroId)
    if (activo && rubroId === null) {
      estado = ''
      error = 'Elegí el rubro de facturación antes de activar.'
      return
    }
    const id = cuenta.id
    await conPin((pin) => facturacionApi.configurarFacturacion(id, { activo, rubroId, pin }))
  }

  async function darDeBaja(): Promise<void> {
    if (cuenta === null) return
    const id = cuenta.id
    const confirmar = { titulo: `¿Dar de baja ${cuenta.nombre}?`, texto: 'Deja de aparecer al cobrar. Lo ya cobrado y facturado queda guardado, y la podés reactivar.', boton: 'Dar de baja', peligro: true }
    if (await conPin((pin) => admin.activarCuenta(id, false, pin), GUARDADO, confirmar)) onCerrar()
  }

  async function reactivar(): Promise<void> {
    if (cuenta === null) return
    const id = cuenta.id
    await conPin((pin) => admin.activarCuenta(id, true, pin), 'Cuenta reactivada.')
  }

  const textoMP = $derived.by(() => {
    if (!cuenta?.tieneToken) return 'Sin conectar: los cobros se cargan a mano.'
    const caja = cuenta.mpExternalPosId ? 'QR con caja elegida' : 'QR sin caja elegida'
    return `${caja} · ${cuenta.terminalId ? `Terminal Point: ${cuenta.terminalId}` : 'sin terminal Point'}`
  })
</script>

{#snippet medios()}
  <fieldset class="m-0 flex flex-col border-0 p-0">
    <legend class="etiqueta-campo p-0">Medios</legend>
    <div class="flex flex-wrap gap-x-[1.5em] gap-y-[0.25em]">
      <label class="flex min-h-[2.75em] items-center gap-[0.75em]"><input type="checkbox" class={CASILLA} bind:checked={form.admiteTransferencia} />Transferencia</label>
      <label class="flex min-h-[2.75em] items-center gap-[0.75em]"><input type="checkbox" class={CASILLA} bind:checked={form.admiteQr} />QR</label>
      <label class="flex min-h-[2.75em] items-center gap-[0.75em]"><input type="checkbox" class={CASILLA} bind:checked={form.admiteTarjeta} />Tarjeta</label>
    </div>
  </fieldset>
{/snippet}

{#snippet campos()}
  <div class="grid grid-cols-2 gap-[0.75em]">
    <div class="col-span-2">
      <CampoGestion etiqueta="Nombre" para="cuenta-nombre">
        <input id="cuenta-nombre" class="campo-gestion h-[2.8235em]" bind:value={form.nombre} />
      </CampoGestion>
    </div>
    <div class="col-span-2">
      <CampoGestion etiqueta="CUIT" para="cuenta-cuit" ayuda={alta ? undefined : 'Para cambiar el CUIT, dala de baja y creá otra.'}>
        <Desplegable alto={48} id="cuenta-cuit" bind:valor={form.cuit} deshabilitado={!alta}>
          <option value="">Elegí…</option>
          {#each cuits.filter((c) => c.activo || c.cuit === form.cuit) as c (c.cuit)}
            <option value={c.cuit}>{c.razonSocial} ({c.cuit})</option>
          {/each}
        </Desplegable>
      </CampoGestion>
    </div>
    <CampoGestion etiqueta="Alias" para="cuenta-alias">
      <input id="cuenta-alias" class="campo-gestion h-[2.8235em]" bind:value={form.alias} />
    </CampoGestion>
    <CampoGestion etiqueta="CVU" para="cuenta-cvu">
      <input id="cuenta-cvu" class="campo-gestion h-[2.8235em]" inputmode="numeric" bind:value={form.cvu} />
    </CampoGestion>
  </div>
  {@render medios()}
{/snippet}

{#if cuenta === null}
  <MarcoModal
    titulo="Nueva cuenta de cobro"
    onCerrar={() => (ocupado ? undefined : onCerrar())}
    bind:dialogo
    tamano="h-[35em] max-w-[47.5em]"
    ariaCerrar="Cerrar"
    cerrarDeshabilitado={ocupado}
    onkeydown={(ev) => teclaModal(ev, dialogo, onCerrar, ocupado)}
  >
    <Resultado {estado} error={error || aviso} />
    <form id="form-cuenta-alta" class="flex flex-col gap-[0.75em]" onsubmit={guardarDatos}>
      {@render campos()}
    </form>
    <p class="m-0 mt-auto rounded-[0.75em] bg-fondo px-[1.0667em] py-[0.6667em] text-[0.9375em] text-tinta-suave">
      Después de agregarla, «Editar» la conecta a Mercado Pago.
    </p>
    {#snippet pie()}
      <button type="submit" form="form-cuenta-alta" class={BOTON_PIE} disabled={ocupado} aria-label="Agregar · PIN"><Candado />Agregar</button>
    {/snippet}
  </MarcoModal>
{:else}
  <MarcoModal
    titulo="Cuenta: {cuenta.nombre}"
    onCerrar={() => (ocupado ? undefined : onCerrar())}
    bind:dialogo
    tamano="h-[40em] max-w-[61.25em]"
    ariaCerrar="Cerrar"
    cerrarDeshabilitado={ocupado}
    onkeydown={(ev) => teclaModal(ev, dialogo, onCerrar, ocupado)}
  >
    <Resultado {estado} error={error || aviso} />
    <div class="grid shrink-0 grid-cols-2 items-start gap-[1em]">
      <div class="flex min-w-0 flex-col gap-[1em]">
        <form class={TARJETA} aria-labelledby="titulo-cuenta-datos" onsubmit={guardarDatos}>
          <div class="flex items-center justify-between gap-[0.75em]">
            <h3 id="titulo-cuenta-datos" class="m-0 text-[1.125em] font-bold">Datos de la cuenta</h3>
            <button type="submit" class={CLASE_BOTON} disabled={ocupado} aria-label="Guardar datos · PIN"><Candado />Guardar datos</button>
          </div>
          {@render campos()}
        </form>
        {#if cuenta.activo}
          <div class="flex shrink-0 items-center justify-between gap-[0.75em] rounded-[0.75em] border border-error-borde px-[1.125em] py-[0.75em]">
            <span class="text-[0.9375em] text-tinta-suave">Deja de ofrecerse en la caja.</span>
            <button type="button" class="boton-fila-peligro" disabled={ocupado} onclick={() => void darDeBaja()} aria-label="Dar de baja · PIN"><Candado />Dar de baja</button>
          </div>
        {:else}
          <div class="flex shrink-0 items-center justify-between gap-[0.75em] rounded-[0.75em] border border-borde px-[1.125em] py-[0.75em]">
            <span class="text-[0.9375em] text-tinta-suave">Dada de baja: no se ofrece en la caja.</span>
            <button type="button" class={CLASE_BOTON_SUAVE} disabled={ocupado} onclick={() => void reactivar()} aria-label="Reactivar · PIN"><Candado />Reactivar</button>
          </div>
        {/if}
      </div>
      <div class="flex min-w-0 flex-col gap-[1em]">
        <div class={TARJETA} role="group" aria-labelledby="titulo-cuenta-mp">
          <div class="flex items-center justify-between gap-[0.75em]">
            <h3 id="titulo-cuenta-mp" class="m-0 text-[1.125em] font-bold">Mercado Pago</h3>
            {#if insignia}<Insignia tono={insignia.tono} texto={insignia.texto} testid="estado-mp" />{/if}
          </div>
          <div class="flex items-center justify-between gap-[0.75em]">
            <span class="min-w-0 text-[0.875em] text-tinta-2" data-testid="cuenta-mp-detalle">{textoMP}</span>
            {#if cuenta.activo}
              <button type="button" class={CLASE_BOTON_SUAVE} disabled={ocupado} onclick={() => abrirMP(cuenta.id)}>
                {conectada ? 'Configurar…' : 'Conectar…'}
              </button>
            {/if}
          </div>
        </div>
        {#if conectada && cuenta.activo}
          <div class={TARJETA} role="group" aria-labelledby="titulo-cuenta-cobros">
            <div class="flex items-center justify-between gap-[0.75em]">
              <h3 id="titulo-cuenta-cobros" class="m-0 text-[1.125em] font-bold">Cobros recibidos</h3>
              <button type="button" class={CLASE_BOTON} disabled={ocupado} onclick={() => void guardarCobros()} aria-label="Guardar cobros · PIN"><Candado />Guardar cobros</button>
            </div>
            <div class="flex flex-wrap gap-x-[1.5em]">
              <label class="flex min-h-[2.75em] items-center gap-[0.75em]"><input type="checkbox" class={CASILLA} bind:checked={cobros.verCobros} />Ver cobros</label>
              <label class="flex min-h-[2.75em] items-center gap-[0.75em]"><input type="checkbox" class={CASILLA} bind:checked={cobros.sonidoCobros} />Sonido</label>
            </div>
          </div>
          <div class={TARJETA} role="group" aria-labelledby="titulo-cuenta-fact" data-testid="facturacion-cuenta">
            <div class="flex items-center justify-between gap-[0.75em]">
              <h3 id="titulo-cuenta-fact" class="m-0 text-[1.125em] font-bold">Facturación automática</h3>
              {#if estadoFact !== 'PAUSADA'}
                <button type="button" class={CLASE_BOTON} disabled={ocupado} onclick={() => void configurarFacturacion(fact.activo)} aria-label="Guardar facturación · PIN"><Candado />Guardar facturación</button>
              {/if}
            </div>
            <div class="flex items-center justify-between gap-[0.75em]">
              <label class="flex min-h-[2.75em] items-center gap-[0.75em]">
                <input type="checkbox" class={CASILLA} bind:checked={fact.activo} disabled={estadoFact === 'PAUSADA'} />Facturar automáticamente
              </label>
              <span data-testid="facturacion-estado">
                <Insignia
                  tono={estadoFact === 'ACTIVA' ? 'exito' : estadoFact === 'PAUSADA' ? 'aviso' : 'neutra'}
                  texto={estadoFact === 'ACTIVA' ? 'Activa' : estadoFact === 'PAUSADA' ? 'Pausada' : 'Apagada'}
                />
              </span>
            </div>
            <div class="flex items-end gap-[0.75em]">
              <div class="min-w-0 flex-1">
                <CampoGestion etiqueta="Rubro de facturación" para="cuenta-rubro">
                  <Desplegable alto={44} id="cuenta-rubro" bind:valor={fact.rubroId}>
                    <option value="">Sin rubro</option>
                    {#each listaRubros as r (r.id)}
                      <option value={String(r.id)}>{r.nombre}</option>
                    {/each}
                  </Desplegable>
                </CampoGestion>
              </div>
              {#if accionesFact.pausar}
                <button type="button" class={CLASE_BOTON_SUAVE} disabled={ocupado} onclick={() => void configurarFacturacion(false, true)} aria-label="Pausar facturación · PIN"><Candado />Pausar facturación</button>
              {/if}
              {#if accionesFact.reanudar}
                <button type="button" class={CLASE_BOTON_SUAVE} disabled={ocupado} onclick={() => void configurarFacturacion(true, true)} aria-label="Reanudar facturación · PIN"><Candado />Reanudar facturación</button>
              {/if}
            </div>
          </div>
        {/if}
      </div>
    </div>
  </MarcoModal>
{/if}
