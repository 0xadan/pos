<script lang="ts">
  // Cuentas de cobro en modo Manual (RF-07), con PIN (RN-21). T-PC1-24.
  // Cada cuenta activa se puede conectar a Mercado Pago. T-PC2-02.
  import { accionesCuenta, estadoFacturacionCuenta, type ClienteCobrosFacturacion } from '../../lib/cobrosFacturacion'
  import type { ClienteCobrosRecibidos } from '../../lib/cobrosRecibidos'
  import { mismaCuenta } from '../../lib/configuracionVista'
  import type { crearAdminCuentas, CuentaCobro, CuitMonotributo, DatosCuenta } from '../../lib/cuentasApi'
  import { estadoMP, type crearClienteMP } from '../../lib/cuentasMP'
  import { CLASE_BOTON, CLASE_BOTON_SUAVE, CLASE_CAMPO, CLASE_SECCION, CLASE_TITULO, GUARDADO, SIN_CAMBIOS, mensajeDe, type PedirPin } from './comun'
  import Resultado from './Resultado.svelte'

  let {
    admin,
    cuentas,
    cuits,
    recargar,
    pedirPin,
    mp,
    abrirMP,
    cobrosApi,
    facturacionApi,
    rubros,
  }: {
    admin: ReturnType<typeof crearAdminCuentas>
    cuentas: CuentaCobro[]
    cuits: CuitMonotributo[]
    recargar: () => Promise<void>
    pedirPin: PedirPin
    mp: ReturnType<typeof crearClienteMP>
    abrirMP: (id: number, origen: HTMLElement) => void
    cobrosApi: ClienteCobrosRecibidos
    facturacionApi: ClienteCobrosFacturacion
    rubros: () => Promise<Array<{ id: number; nombre: string }>>
  } = $props()

  const vacia = () => ({
    cuit: '',
    tipo: 'MANUAL',
    nombre: '',
    alias: '',
    cvu: '',
    terminalId: null as string | null,
    admiteTransferencia: false,
    admiteQr: false,
    admiteTarjeta: false,
  })

  let editando = $state<number | null>(null)
  let form = $state(vacia())
  let estado = $state('')
  let error = $state('')
  let cobrosDraft = $state<Record<number, { verCobros: boolean; sonidoCobros: boolean }>>({})

  $effect(() => {
    const nuevo: Record<number, { verCobros: boolean; sonidoCobros: boolean }> = {}
    for (const c of cuentas) {
      if (c.activo && c.tieneToken) {
        nuevo[c.id] = {
          verCobros: c.verCobros ?? false,
          sonidoCobros: c.sonidoCobros ?? true,
        }
      }
    }
    cobrosDraft = nuevo
  })

  let listaRubros = $state<Array<{ id: number; nombre: string }>>([])
  let factDraft = $state<Record<number, { activo: boolean; rubroId: string }>>({})

  $effect(() => {
    void rubros().then((r) => (listaRubros = r)).catch(() => (listaRubros = []))
  })

  $effect(() => {
    const nuevo: Record<number, { activo: boolean; rubroId: string }> = {}
    for (const c of cuentas) {
      if (c.activo && c.tieneToken) {
        nuevo[c.id] = { activo: c.facturarAutomatico ?? false, rubroId: c.rubroId == null ? '' : String(c.rubroId) }
      }
    }
    factDraft = nuevo
  })

  function rubroDe(id: number): number | null {
    const t = factDraft[id]?.rubroId ?? ''
    return t === '' ? null : Number(t)
  }

  async function configurarFacturacion(c: CuentaCobro, activo: boolean, guardado = false): Promise<void> {
    // Pausar/reanudar usan el rubro ya guardado, no el borrador sin guardar.
    const rubroId = guardado ? (c.rubroId ?? null) : rubroDe(c.id)
    if (activo && rubroId === null) {
      estado = ''
      error = 'Elegí el rubro de facturación antes de activar.'
      return
    }
    await conPin((pin) => facturacionApi.configurarFacturacion(c.id, { activo, rubroId, pin }))
  }

  async function guardarCobros(c: CuentaCobro): Promise<void> {
    const draft = cobrosDraft[c.id]
    if (!draft) return
    if (draft.verCobros === (c.verCobros ?? false) && draft.sonidoCobros === (c.sonidoCobros ?? true)) {
      error = ''
      estado = SIN_CAMBIOS
      return
    }
    await conPin((pin) =>
      cobrosApi.configurarCuenta(c.id, {
        verCobros: draft.verCobros,
        sonidoCobros: draft.sonidoCobros,
        pin,
      }),
    )
  }

  function limpiarForm(): void {
    editando = null
    form = vacia()
  }

  function editar(c: CuentaCobro): void {
    editando = c.id
    form = {
      cuit: c.cuit,
      tipo: c.tipo,
      nombre: c.nombre,
      alias: c.alias ?? '',
      cvu: c.cvu ?? '',
      terminalId: c.terminalId ?? null,
      admiteTransferencia: c.admiteTransferencia,
      admiteQr: c.admiteQr,
      admiteTarjeta: c.admiteTarjeta,
    }
    estado = ''
    error = ''
  }

  async function conPin(accion: (pin: string) => Promise<unknown>): Promise<boolean> {
    estado = ''
    error = ''
    try {
      if (!(await pedirPin(accion))) return false
      await recargar()
      estado = GUARDADO
      return true
    } catch (e) {
      error = mensajeDe(e)
      return false
    }
  }

  async function enviar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    const d: DatosCuenta = {
      ...form,
      nombre: form.nombre.trim(),
      alias: form.alias.trim() || null,
      cvu: form.cvu.trim() || null,
    }
    const id = editando
    const original = cuentas.find((c) => c.id === id)
    if (original && mismaCuenta(original, d)) {
      error = ''
      estado = SIN_CAMBIOS
      return
    }
    if (await conPin((pin) => (id === null ? admin.crearCuenta(d, pin) : admin.modificarCuenta(id, d, pin)))) limpiarForm()
  }
</script>

<section class={CLASE_SECCION} aria-label="Cuentas de cobro">
  <h2 class={CLASE_TITULO}>Cuentas de cobro</h2>
  <ul class="mt-3 divide-y divide-slate-200">
    {#each cuentas as c (c.id)}
      {@const conexionMP = estadoMP(c)}
      <li class="flex flex-wrap items-center gap-3 py-2">
        <span class="flex-1 font-medium">
          {c.nombre}
          {#if conexionMP.conectada}<span class="block text-sm text-slate-600" data-testid="estado-mp">{conexionMP.texto}</span>{/if}
          {#if c.terminalId}<span class="block text-xs text-slate-500">Terminal Point: {c.terminalId}</span>{/if}
        </span>
        <span class="font-mono text-sm">{c.cuit}</span>
        {#if !c.activo}<span class="text-sm text-slate-500">dada de baja</span>{/if}
        {#if c.activo}
          <button type="button" class={CLASE_BOTON_SUAVE} onclick={(ev) => abrirMP(c.id, ev.currentTarget)}>
            {conexionMP.conectada ? 'Mercado Pago' : 'Conectar Mercado Pago'}
          </button>
        {:else if conexionMP.conectada}
          <button type="button" class={CLASE_BOTON_SUAVE} onclick={() => void conPin((pin) => mp.quitar(c.id, pin))}>Quitar Mercado Pago</button>
        {/if}
        <button type="button" class={CLASE_BOTON_SUAVE} onclick={() => editar(c)}>Editar</button>
        <button type="button" class={CLASE_BOTON_SUAVE} onclick={() => void conPin((pin) => admin.activarCuenta(c.id, !c.activo, pin))}>
          {c.activo ? 'Dar de baja' : 'Reactivar'}
        </button>
        {#if c.activo && conexionMP.conectada && cobrosDraft[c.id]}
          <div class="flex basis-full flex-wrap items-center gap-4 border-t border-slate-100 pt-2 text-sm">
            <label class="flex items-center gap-2 font-medium text-slate-700">
              <input type="checkbox" class="size-4" bind:checked={cobrosDraft[c.id].verCobros} />
              Ver cobros
            </label>
            <label class="flex items-center gap-2 font-medium text-slate-700">
              <input type="checkbox" class="size-4" bind:checked={cobrosDraft[c.id].sonidoCobros} />
              Sonido
            </label>
            <button type="button" class={CLASE_BOTON_SUAVE} onclick={() => void guardarCobros(c)}>
              Guardar cobros
            </button>
          </div>
        {/if}
        {#if c.activo && factDraft[c.id]}
          {@const fc = { facturarAutomatico: c.facturarAutomatico ?? false, facturarDesde: c.facturarDesde ?? null, rubroId: c.rubroId ?? null, pausada: c.pausada ?? false }}
          {@const est = estadoFacturacionCuenta(fc)}
          {@const acc = accionesCuenta(fc)}
          <div class="flex basis-full flex-wrap items-center gap-4 border-t border-slate-100 pt-2" data-testid="facturacion-cuenta">
            <label class="flex min-h-11 items-center gap-2 font-medium text-slate-700">
              <input type="checkbox" class="size-5" bind:checked={factDraft[c.id].activo} disabled={est === 'PAUSADA'} />
              Facturar automáticamente
            </label>
            <label class="flex items-center gap-2 font-medium text-slate-700">
              Rubro de facturación
              <select class="rounded-lg border border-slate-400 bg-white px-3 py-2" bind:value={factDraft[c.id].rubroId}>
                <option value="">Sin rubro</option>
                {#each listaRubros as r (r.id)}
                  <option value={String(r.id)}>{r.nombre}</option>
                {/each}
              </select>
            </label>
            <span class="rounded-full bg-slate-100 px-3 py-1 text-sm font-semibold text-slate-800" data-testid="facturacion-estado">
              {est === 'ACTIVA' ? 'Activa' : est === 'PAUSADA' ? 'Pausada' : 'Apagada'}
            </span>
            {#if est !== 'PAUSADA'}
              <button type="button" class="{CLASE_BOTON_SUAVE} px-4 py-2" onclick={() => void configurarFacturacion(c, factDraft[c.id].activo)}>
                Guardar facturación
              </button>
            {/if}
            {#if acc.pausar}
              <button type="button" class="{CLASE_BOTON_SUAVE} px-4 py-2" onclick={() => void configurarFacturacion(c, false, true)}>
                Pausar facturación
              </button>
            {/if}
            {#if acc.reanudar}
              <button type="button" class="{CLASE_BOTON_SUAVE} px-4 py-2" onclick={() => void configurarFacturacion(c, true, true)}>
                Reanudar facturación
              </button>
            {/if}
          </div>
        {/if}
      </li>
    {/each}
  </ul>
  <form class="mt-3" onsubmit={enviar}>
    <div class="grid gap-3 md:grid-cols-2">
      <label class="block font-medium text-slate-700">
        Nombre
        <input class={CLASE_CAMPO} bind:value={form.nombre} />
      </label>
      <!-- label aparte: envolviendo el select, las opciones entran en el nombre. -->
      <div class="font-medium text-slate-700">
        <label for="cuenta-cuit">CUIT</label>
        <select id="cuenta-cuit" class={CLASE_CAMPO} bind:value={form.cuit} disabled={editando !== null}>
          <option value="">Elegí…</option>
          {#each cuits.filter((c) => c.activo || c.cuit === form.cuit) as c (c.cuit)}
            <option value={c.cuit}>{c.razonSocial} ({c.cuit})</option>
          {/each}
        </select>
        {#if editando !== null}
          <p class="text-sm text-slate-600">Para cambiar el CUIT, dala de baja y creá otra.</p>
        {/if}
      </div>
      <label class="block font-medium text-slate-700">
        Alias
        <input class={CLASE_CAMPO} bind:value={form.alias} />
      </label>
      <label class="block font-medium text-slate-700">
        CVU
        <input class={CLASE_CAMPO} inputmode="numeric" bind:value={form.cvu} />
      </label>
    </div>
    <div class="mt-3 flex flex-wrap items-center gap-5">
      <label class="flex items-center gap-2"><input type="checkbox" class="size-5" bind:checked={form.admiteTransferencia} />Transferencia</label>
      <label class="flex items-center gap-2"><input type="checkbox" class="size-5" bind:checked={form.admiteQr} />QR</label>
      <label class="flex items-center gap-2"><input type="checkbox" class="size-5" bind:checked={form.admiteTarjeta} />Tarjeta</label>
      <button type="submit" class={CLASE_BOTON}>{editando === null ? 'Agregar' : 'Guardar'}</button>
      {#if editando !== null}
        <button type="button" class={CLASE_BOTON_SUAVE} onclick={limpiarForm}>Cancelar</button>
      {/if}
    </div>
  </form>
  <Resultado {estado} {error} />
</section>
