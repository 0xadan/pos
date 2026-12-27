<script module lang="ts">
  export interface Prueba {
    estado: 'ok' | 'fallo'
    /** «08:02». */
    hora: string
    /** Falló porque Mercado Pago rechazó la clave (no por falta de internet). */
    rechazada?: boolean
  }
</script>

<script lang="ts">
  // Ficha de una cuenta de cobro (RF-07, RF-53, RF-80, RN-21, RN-26; láminas H-Cuentas-de-cobro y H-Cuenta-para-revisar):
  // «Datos», «Mercado Pago», «Cobros recibidos y comisiones» y «Dar de baja la cuenta», todo a la vista. Lo cambiado se
  // guarda junto, desde el «Guardar» de la sección. Cada parte va en su
  // pedido de siempre: la que ya salió no se repite si el PIN se vuelve a pedir. La clave de Mercado Pago nunca se muestra.
  // Fuera de la lámina quedan, plegados: «Alias y CVU» y, detrás del campo de la comisión de QR y transferencia, todas las
  // comisiones (RN-26). El rubro de la factura está siempre a la vista: hace falta también para facturar a mano.
  import { onMount, tick, untrack } from 'svelte'
  import { avisoFacturarSolos, datosFacturacion, errorRubroFactura, estadoFacturacionCuenta, llavesAlFacturar, llavesAlVer, type ClienteCobrosFacturacion } from '../../lib/cobrosFacturacion'
  import type { ClienteCobrosRecibidos } from '../../lib/cobrosRecibidos'
  import { parsearComision, textoPb } from '../../lib/comisiones'
  import type { ClienteComisiones, Comision } from '../../lib/comisionesApi'
  import { ErrorApi } from '../../lib/api'
  import { llavesPorPrender } from '../../lib/cobroQR'
  import { cuitConGuiones } from '../../lib/conciliacionVista'
  import type { crearAdminCuentas, CuentaCobro, CuitMonotributo, DatosCuenta } from '../../lib/cuentasApi'
  import { AYUDA_TERMINALES, cajasDeSucursal, textosAvisos, type CajaMP, type crearClienteMP, type SucursalMP, type TerminalMP } from '../../lib/cuentasMP'
  import AjusteLlave from './AjusteLlave.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Casilla from '../base/Casilla.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import GuardarPanel from './GuardarPanel.svelte'
  import Panel from '../base/Panel.svelte'
  import { confirmarQuitarMP, mensajeDe, type ConfirmarAccion, type GuardarSeccion, type PedirPin, leerRubros } from './comun'
  import ConexionMP from './ConexionMP.svelte'

  let {
    cuenta,
    cuits,
    admin,
    mp,
    cobrosApi,
    facturacionApi,
    comisionesApi,
    rubros,
    pedirPin,
    llaves,
    guardarLlaves,
    recargar,
    abrirComisiones,
    versionComisiones = 0,
    prueba,
    onPrueba,
    onResultado,
    esCajero = false,
    aviso = '',
    cambios = $bindable(false),
  }: {
    cuenta: CuentaCobro
    cuits: CuitMonotributo[]
    admin: ReturnType<typeof crearAdminCuentas>
    mp: ReturnType<typeof crearClienteMP>
    cobrosApi: ClienteCobrosRecibidos
    facturacionApi: ClienteCobrosFacturacion
    comisionesApi: ClienteComisiones
    rubros: () => Promise<Array<{ id: number; nombre: string }>>
    pedirPin: PedirPin
    /** Valores de `flags`: si el cobro con Mercado Pago y el Point están prendidos en la caja. */
    llaves: Record<string, unknown>
    guardarLlaves: GuardarSeccion
    recargar: () => Promise<void>
    abrirComisiones: (id: number, origen: HTMLElement) => void
    /** Cambia al cerrar «Comisiones»: lo que se ve acá se vuelve a pedir. */
    versionComisiones?: number
    prueba?: Prueba
    onPrueba: (p: Prueba) => void
    /** Resultado de una acción: se muestra arriba de la sección. */
    onResultado: (r: { estado?: string; error?: string }) => void
    esCajero?: boolean
    aviso?: string
    cambios?: boolean
  } = $props()

  const conectada = $derived(cuenta.tieneToken === true)

  function datosDe(c: CuentaCobro) {
    return {
      nombre: c.nombre,
      alias: c.alias ?? '',
      cvu: c.cvu ?? '',
      transferencia: c.admiteTransferencia,
      qr: c.admiteQr,
      point: c.admitePoint ?? (c.admiteTarjeta && !!c.terminalId),
      manual: c.admiteTarjetaManual ?? (c.admiteTarjeta && !c.terminalId),
      verCobros: c.verCobros ?? false,
      sonidoCobros: c.sonidoCobros ?? true,
      facturar: c.facturarAutomatico ?? false,
      rubroId: c.rubroId == null ? '' : String(c.rubroId),
      caja: c.mpExternalPosId ?? '',
      terminal: c.terminalId ?? '',
      comision: '',
    }
  }
  let base = $state(untrack(() => datosDe(cuenta)))
  let b = $state(untrack(() => datosDe(cuenta)))

  let sucursales = $state<SucursalMP[]>([])
  let cajas = $state<CajaMP[]>([])
  let terminales = $state<TerminalMP[]>([])
  let listas = $state(false)
  let terminalesFallo = $state(false)
  let listaRubros = $state<Array<{ id: number; nombre: string }>>([])
  let errorRubros = $state('')
  let vigentes = $state<Comision[]>([])
  let avisosMP = $state<string[]>([])
  let ocupado = $state(false)
  let enMP = $state<{ paso: 'clave' | 'caja'; origen: HTMLElement } | null>(null)

  const nombreNegocio = $derived(cuits.find((c) => c.cuit === cuenta.cuit)?.razonSocial ?? '')
  const revisar = $derived(conectada && (cuenta.mpEstado === 'rechazada' || (prueba?.estado === 'fallo' && prueba.rechazada === true)))
  let verAlias = $state(false)

  const zona = 'America/Argentina/Buenos_Aires'
  const hhmm = (d: Date): string => d.toLocaleTimeString('es-AR', { timeZone: zona, hour: '2-digit', minute: '2-digit', hour12: false })
  const ddmm = (d: Date): string => d.toLocaleDateString('es-AR', { timeZone: zona, day: '2-digit', month: '2-digit' })
  const probada = $derived.by(() => {
    if (cuenta.probadaEn) {
      const d = new Date(cuenta.probadaEn)
      return ddmm(d) === ddmm(new Date()) ? `hoy ${hhmm(d)}` : `el ${ddmm(d)} ${hhmm(d)}`
    }
    return prueba?.estado === 'ok' ? `hoy ${prueba.hora}` : ''
  })
  const anduvo = $derived(cuenta.ultimaOkEn ? `${ddmm(new Date(cuenta.ultimaOkEn))} ${hhmm(new Date(cuenta.ultimaOkEn))}` : '—')
  const faltaCaja = $derived(conectada && b.qr && !b.caja)
  const porPrender = $derived(cuenta.activo && !revisar ? llavesPorPrender(llaves, cuenta) : null)
  // El «Guardar» de la sección guarda por partes (propuesta 0149). «Datos» y «Mercado Pago» van juntos: el QR necesita su caja y el
  // Point su terminal.
  type PanelCuenta = 'datos' | 'mp' | 'cobros'
  const CLAVES = {
    datos: ['nombre', 'alias', 'cvu', 'transferencia', 'qr', 'point', 'manual'],
    mp: ['caja', 'terminal'],
    cobros: ['verCobros', 'sonidoCobros', 'facturar', 'rubroId', 'comision'],
  } as const satisfies Record<PanelCuenta, readonly (keyof ReturnType<typeof datosDe>)[]>
  const cambioEn = (p: PanelCuenta): boolean => CLAVES[p].some((k) => b[k] !== base[k])
  const cambio = $derived(cambioEn('datos') || cambioEn('mp') || cambioEn('cobros'))
  /** Lo que pasó al guardar se dice en su panel. */
  let ultimo = $state<{ panel: PanelCuenta; estado: string; error: string } | null>(null)
  const resultado = (p: PanelCuenta) => ({ estado: ultimo?.panel === p ? ultimo.estado : '', error: ultimo?.panel === p ? ultimo.error : '' })
  $effect(() => {
    cambios = cambio && !esCajero
  })
  const estadoFact = $derived(
    estadoFacturacionCuenta({
      facturarAutomatico: cuenta.facturarAutomatico ?? false,
      facturarDesde: cuenta.facturarDesde ?? null,
      rubroId: cuenta.rubroId ?? null,
      pausada: cuenta.pausada ?? false,
    }),
  )
  const avisoFacturar = $derived(avisoFacturarSolos(base, b))
  const nombreCaja = $derived(cajas.find((c) => c.externalId === cuenta.mpExternalPosId)?.nombre ?? cuenta.mpExternalPosId ?? '')

  const comisionQR = $derived.by(() => {
    const partes = [
      ['QR', 'QR'],
      ['TRANSFERENCIA', 'transferencia'],
    ].flatMap(([medio, texto]) => {
      const f = vigentes.find((v) => v.medio === medio && v.cuotas === null)
      return f ? [`${texto} ${textoPb(f.comisionPb)}`] : []
    })
    return partes.length > 0 ? partes.join(' · ') : 'la que informa Mercado Pago'
  })

  async function cargarListas(): Promise<void> {
    listas = false
    terminalesFallo = false
    if (!cuenta.tieneToken || !cuenta.activo || esCajero) return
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
      onResultado({ error: mensajeDe(e) })
    }
  }

  async function cargarComision(): Promise<void> {
    if (esCajero) return
    try {
      vigentes = (await comisionesApi.listar(cuenta.id)).vigentes
    } catch {
      return
    }
    const t = vigentes.find((v) => v.medio === 'TARJETA' && v.cuotas === null)
    const texto = t ? textoPb(t.comisionPb).replace(/\s*%$/, '') : ''
    const sinTocar = b.comision === base.comision
    base.comision = texto
    if (sinTocar) b.comision = texto
  }

  $effect(() => {
    void versionComisiones
    untrack(() => void cargarComision())
  })

  onMount(() => {
    void cargarListas()
    if (cuenta.activo && cuenta.tieneToken && !esCajero) {
      void leerRubros(rubros).then((r) => {
        listaRubros = r.lista
        errorRubros = r.error
      })
    }
  })

  // Tras conectar o quitar llega otra cuenta: lo de Mercado Pago vuelve a lo guardado; lo demás que se editaba queda.
  let tokenVisto = untrack(() => `${cuenta.tieneToken}|${cuenta.mpExternalPosId}`)
  $effect(() => {
    const clave = `${cuenta.tieneToken}|${cuenta.mpExternalPosId}`
    untrack(() => {
      if (clave === tokenVisto) return
      tokenVisto = clave
      const nueva = datosDe(cuenta)
      for (const k of ['caja', 'terminal'] as const) {
        base[k] = nueva[k]
        b[k] = nueva[k]
      }
      void cargarListas()
    })
  })

  function datosCuenta(): DatosCuenta {
    return {
      cuit: cuenta.cuit,
      tipo: cuenta.tipo,
      nombre: b.nombre.trim(),
      alias: b.alias.trim() || null,
      cvu: b.cvu.trim() || null,
      terminalId: cuenta.terminalId ?? null,
      admiteTransferencia: b.transferencia,
      admiteQr: b.qr,
      admiteTarjeta: b.point || b.manual,
      admiteTarjetaManual: b.manual,
      admitePoint: b.point,
    }
  }

  /** Guarda una parte; lo cambiado en las demás queda como está. */
  async function guardar(panel: PanelCuenta): Promise<void> {
    if (ocupado || !cambioEn(panel)) return
    onResultado({})
    ultimo = null
    const falla = (error: string): void => void (ultimo = { panel, estado: '', error })
    const claves: readonly (keyof typeof b)[] = panel === 'cobros' ? CLAVES.cobros : [...CLAVES.datos, ...CLAVES.mp]
    let comisionPb: number | null = null
    if (panel === 'cobros') {
      const malRubro = errorRubroFactura(b.facturar, b.rubroId, base.rubroId)
      if (malRubro !== null) return falla(malRubro)
      if (b.comision.trim() !== base.comision) {
        const c = parsearComision(b.comision)
        if (c.tipo === 'error') return falla(c.mensaje)
        // Las comisiones solo se agregan (RN-26): una cargada no se borra, se pone en 0.
        if (c.tipo === 'vacio') return falla('Poné 0 si no cobra comisión.')
        comisionPb = c.pb
      }
    } else if (b.point && !b.terminal) return falla(conectada ? 'Elegí la terminal Point.' : 'Conectá Mercado Pago para cobrar con el Point.')
    const distinto = (...cuales: (keyof typeof b)[]): boolean => cuales.some((k) => claves.includes(k) && b[k] !== base[k])
    const id = cuenta.id
    const pasos: Array<[boolean, (pin: string) => Promise<unknown>]> = [
      [distinto('nombre', 'alias', 'cvu', 'transferencia', 'qr', 'point', 'manual'), (pin) => admin.modificarCuenta(id, datosCuenta(), pin)],
      [distinto('verCobros', 'sonidoCobros'), (pin) => cobrosApi.configurarCuenta(id, { verCobros: b.verCobros, sonidoCobros: b.sonidoCobros, pin })],
      [distinto('facturar', 'rubroId'), (pin) => facturacionApi.configurarFacturacion(id, { ...datosFacturacion(b.facturar, b.rubroId), pin })],
      [distinto('caja'), (pin) => mp.elegirCaja(id, cajas.find((c) => c.externalId === b.caja)?.sucursalId ?? cuenta.mpStoreId ?? '', b.caja, pin)],
      // Vacía, el backend la limpia.
      [distinto('terminal'), (pin) => mp.guardarTerminalMP(id, b.terminal, pin)],
      [comisionPb !== null, (pin) => comisionesApi.cargar(id, { medio: 'TARJETA', cuotas: null, comisionPb: comisionPb!, vigenteDesde: null }, pin)],
    ]
    // Solo espacios en la comisión: no hay nada para mandar, no se pide el PIN.
    if (!pasos.some(([hacer]) => hacer)) {
      b.comision = base.comision
      return
    }
    const hechos: number[] = []
    ocupado = true
    try {
      const listo = await pedirPin(async (pin) => {
        for (const [i, [hacer, paso]] of pasos.entries()) {
          if (!hacer || hechos.includes(i)) continue
          await paso(pin)
          hechos.push(i)
        }
      })
      if (!listo) return
      await recargar()
      await tick()
      base = { ...base, ...Object.fromEntries(claves.map((k) => [k, b[k]])) }
      ultimo = { panel, estado: 'Guardado.', error: '' }
      void cargarComision()
    } catch (e) {
      if (hechos.length > 0) await recargar()
      falla(mensajeDe(e))
    } finally {
      ocupado = false
    }
  }

  async function conPin(accion: (pin: string) => Promise<unknown>, mensaje: string, confirmar?: ConfirmarAccion): Promise<void> {
    if (ocupado) return
    onResultado({})
    ocupado = true
    try {
      if (!(await pedirPin(accion, undefined, confirmar))) return
      await recargar()
      onResultado({ estado: mensaje })
    } catch (e) {
      onResultado({ error: mensajeDe(e) })
    } finally {
      ocupado = false
    }
  }

  /** Prende en la caja lo que le falta a esta cuenta (ADR 0029: conectar no lo prende solo). */
  async function prender(): Promise<void> {
    if (ocupado || !porPrender) return
    onResultado({})
    ocupado = true
    try {
      onResultado({ estado: await guardarLlaves('flags', porPrender.cambios) })
    } catch (e) {
      onResultado({ error: mensajeDe(e) })
    } finally {
      ocupado = false
    }
  }

  const horaAhora = (): string => new Date().toLocaleTimeString('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', hour: '2-digit', minute: '2-digit', hour12: false })

  async function probar(): Promise<void> {
    if (ocupado) return
    onResultado({})
    avisosMP = []
    ocupado = true
    try {
      avisosMP = (await mp.verificar(cuenta.id)).avisos
      onPrueba({ estado: 'ok', hora: horaAhora() })
      await recargar()
      onResultado({ estado: `${cuenta.nombre}: conexión verificada.` })
    } catch (e) {
      onPrueba({ estado: 'fallo', hora: horaAhora(), rechazada: e instanceof ErrorApi && e.codigo === 'mp_token_rechazado' })
      await recargar().catch(() => {})
      onResultado({ error: `${cuenta.nombre}: ${mensajeDe(e)}` })
    } finally {
      ocupado = false
    }
  }

  function abrirMP(paso: 'clave' | 'caja', ev: Event): void {
    onResultado({})
    enMP = { paso, origen: ev.currentTarget as HTMLElement }
  }

  async function cerrarMP(): Promise<void> {
    const origen = enMP?.origen
    enMP = null
    await tick()
    origen?.focus()
  }

  function darDeBaja(): void {
    void conPin((pin) => admin.activarCuenta(cuenta.id, false, pin), 'Cuenta dada de baja.', {
      titulo: `¿Dar de baja ${cuenta.nombre}?`,
      texto: 'Deja de aparecer al cobrar. Lo ya cobrado y facturado queda guardado, y la podés reactivar.',
      boton: 'Dar de baja',
      peligro: true,
    })
  }
</script>

<div class="flex min-h-0 min-w-0 flex-1 flex-col gap-3 overflow-y-auto" data-testid="cuenta-ficha">
  <Panel titulo="Datos" class="shrink-0">
    <div class="grid grid-cols-[1fr_1.4fr] items-end gap-2">
      <Campo rotulo="Nombre" bind:value={b.nombre} disabled={esCajero} />
      <ListaElegir rotulo="Negocio que factura" value={cuenta.cuit} disabled title="Para cambiar el CUIT, dala de baja y creá otra.">
        <option value={cuenta.cuit}>{nombreNegocio ? `${nombreNegocio} · ` : ''}{cuitConGuiones(cuenta.cuit)}</option>
      </ListaElegir>
    </div>
    <fieldset class="m-0 border-0 p-0" disabled={esCajero}>
      <legend class="p-0 text-minimo font-semibold text-tinta-suave">Con qué se cobra en esta cuenta</legend>
      <div class="flex flex-wrap gap-x-4.5">
        <Casilla class="min-h-7" texto="Transferencia" bind:checked={b.transferencia} />
        <Casilla class="min-h-7" texto="QR" bind:checked={b.qr} />
        <Casilla class="min-h-7" texto="Tarjeta con Point" bind:checked={b.point} />
        <Casilla class="min-h-7" texto="Tarjeta a mano" bind:checked={b.manual} />
        {#if !verAlias}
          <Boton class="ml-auto" variante="fantasma" tamano="renglon" data-testid="cuenta-ver-alias" onclick={() => (verAlias = true)}>Alias y CVU</Boton>
        {/if}
      </div>
      {#if b.manual && !base.manual}<p class="m-0 text-detalle text-tinta-suave" data-testid="ayuda-terminales">{AYUDA_TERMINALES}</p>{/if}
    </fieldset>
    {#if verAlias}
      <div class="grid grid-cols-2 gap-2">
        <Campo rotulo="Alias" bind:value={b.alias} disabled={esCajero} />
        <Campo rotulo="CVU" bind:value={b.cvu} inputmode="numeric" disabled={esCajero} />
      </div>
    {/if}
    {#if !esCajero}<GuardarPanel inactivo={!cambioEn('datos')} deshabilitado={ocupado} {...resultado('datos')} guardar={() => guardar('datos')} />{/if}
  </Panel>

  <Panel titulo="Mercado Pago" class="shrink-0" testid="cuenta-mp">
    {#if !conectada}
      <Aviso tipo="apagado" titulo="Sin conectar." texto="Esta cuenta cobra a mano." testid="cuenta-mp-detalle" />
      {#if cuenta.activo && !esCajero}
        <div><Boton variante="principal" onclick={(ev) => abrirMP('clave', ev)}>Conectar con Mercado Pago</Boton></div>
      {/if}
    {:else}
      {#if revisar}
        <Aviso tipo="error" titulo="Mercado Pago rechazó la conexión." texto="La clave venció o se cambió. Mientras tanto, esta cuenta cobra a mano." testid="cuenta-mp-detalle" rol="alert">
          {#snippet acciones()}
            {#if !esCajero}<Boton tamano="chico" onclick={(ev) => abrirMP('clave', ev)}>Volver a conectar</Boton>{/if}
          {/snippet}
        </Aviso>
        <dl class="m-0 rounded-control border border-linea text-control">
          <div class="flex h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-2.5"><dt>Última vez que anduvo</dt><dd class="m-0 font-bold">{anduvo}</dd></div>
          <div class="flex h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-2.5"><dt>Caja del QR</dt><dd class="m-0 truncate font-bold">{nombreCaja || 'Sin elegir'}</dd></div>
          <div class="flex h-7.5 items-center justify-between gap-2 px-2.5"><dt>Terminal Point</dt><dd class="m-0 truncate font-bold">{cuenta.terminalId || '—'}</dd></div>
        </dl>
      {:else}
        <Aviso
          tipo="listo"
          titulo="Conectada con Mercado Pago."
          texto="{probada ? `Probada ${probada}` : 'Todavía no se probó'}{cuenta.mpCuit ? ` · la cuenta es de ${cuitConGuiones(cuenta.mpCuit)}` : ''}."
          testid="cuenta-mp-detalle"
        />
        <div class="grid grid-cols-2 items-end gap-2">
          <ListaElegir rotulo="Caja del QR" bind:value={b.caja} disabled={esCajero || !listas || cajas.length === 0}>
            <!-- La caja se cambia por otra; no se puede dejar sin caja. -->
            {#if !base.caja}<option value="">Sin elegir</option>{/if}
            {#if !listas && b.caja}<option value={b.caja}>{b.caja}</option>{/if}
            {#each sucursales as s (s.id)}
              {#each cajasDeSucursal(cajas, s.id) as c (c.externalId)}
                <option value={c.externalId}>{c.nombre} · {s.nombre}</option>
              {/each}
            {/each}
          </ListaElegir>
          <ListaElegir rotulo="Terminal Point" bind:value={b.terminal} disabled={esCajero || !listas || terminales.length === 0}>
            <option value="">Sin elegir</option>
            {#if !listas && b.terminal}<option value={b.terminal}>{b.terminal}</option>{/if}
            {#each terminales as t (t.id)}
              <option value={t.id}>{t.id} ({t.modo})</option>
            {/each}
          </ListaElegir>
        </div>
        {#if listas && terminalesFallo}
          <p class="m-0 text-detalle font-semibold text-error" data-testid="mp-terminales-error">No pudimos traer las terminales. Probá de nuevo en un rato.</p>
        {/if}
        {#if !esCajero}<GuardarPanel inactivo={!cambioEn('mp')} deshabilitado={ocupado} {...resultado('mp')} guardar={() => guardar('mp')} />{/if}
      {/if}
      {#if porPrender}
        <Aviso
          tipo="atencion"
          titulo={porPrender.falta === 'todo' ? 'La caja todavía cobra a mano.' : 'El Point todavía se cobra a mano.'}
          texto={porPrender.falta === 'todo' ? 'Falta prender el cobro con Mercado Pago. Vale para todas las cuentas conectadas.' : 'Falta prender el cobro con el Point. Vale para todas las cuentas conectadas.'}
          testid="mp-apagado"
          accion={esCajero ? undefined : { texto: 'Prender', onclick: () => void prender(), testid: 'mp-prender' }}
        />
      {/if}
      {#if faltaCaja && cuenta.activo && !esCajero}
        <Aviso tipo="atencion" titulo="Falta elegir la caja del QR." texto="Sin caja no se puede cobrar con QR." accion={{ texto: 'Elegir', onclick: () => (enMP = { paso: 'caja', origen: document.activeElement as HTMLElement }) }} />
      {/if}
      {#if avisosMP.length > 0}
        <div data-testid="avisos-mp" class="flex flex-col gap-2">
          {#each textosAvisos(faltaCaja ? avisosMP.filter((x) => x !== 'sin_caja') : avisosMP) as texto (texto)}<Aviso tipo="atencion" titulo={texto} />{/each}
        </div>
      {/if}
      {#if cuenta.activo && !esCajero && !revisar}
        <div class="flex flex-wrap items-center gap-2">
          <Boton disabled={ocupado} onclick={() => void probar()}>Probar la conexión</Boton>
          <Boton icono="candado" disabled={ocupado} onclick={(ev) => abrirMP('clave', ev)}>Cambiar la clave</Boton>
          <Boton variante="peligro" disabled={ocupado} onclick={() => void conPin((pin) => mp.quitar(cuenta.id, pin), 'Mercado Pago quitado.', confirmarQuitarMP(cuenta.nombre))}>Desconectar</Boton>
        </div>
      {/if}
    {/if}
  </Panel>

  {#if !esCajero}
    <Panel titulo="Cobros recibidos y comisiones" class="shrink-0" testid="facturacion-cuenta">
      {#if conectada && cuenta.activo}
        <AjusteLlave
          prendida={b.verCobros}
          onCambiar={(v) => Object.assign(b, llavesAlVer(b, v))}
          titulo="Ver los cobros que entran sin venta"
          detalle="Aparecen en Cobros y en el panel de la caja."
          testid="llave-ver-cobros"
        />
        <AjusteLlave
          prendida={b.facturar}
          onCambiar={(v) => Object.assign(b, llavesAlFacturar(b, v))}
          titulo="Facturarlos solos"
          detalle={estadoFact === 'PAUSADA' && !b.facturar ? 'Pausada: lo que llegue mientras tanto no se factura solo.' : 'Las facturas salen con el cierre de caja, solo de los cobros sin dudas. Los demás quedan para revisar.'}
          testid="llave-facturar"
        />
        <p class="m-0 -mt-2 ml-12 text-detalle text-tinta-suave" data-testid="nota-fiado-facturado">Si un cliente te paga un fiado ya facturado, anotalo en su cuenta antes del cierre.</p>
        {#if avisoFacturar}
          <Aviso tipo="atencion" titulo={avisoFacturar.titulo} texto={avisoFacturar.texto} testid="aviso-facturar-solos" />
        {/if}
        <ListaElegir rotulo="Rubro de la factura" bind:value={b.rubroId} error={errorRubros || null} class="max-w-80">
          <option value="">Elegí…</option>
          {#each listaRubros as r (r.id)}
            <option value={String(r.id)}>{r.nombre}</option>
          {/each}
        </ListaElegir>
        <AjusteLlave
          prendida={b.sonidoCobros}
          onCambiar={(v) => (b.sonidoCobros = v)}
          titulo="Sonar cuando entra un cobro"
          detalle="Apagado, solo se resalta en el panel de la caja."
          testid="llave-sonido"
        />
      {/if}
      <div class="grid grid-cols-[1fr_1.6fr] items-end gap-2">
        <Campo rotulo="Comisión de tarjeta a mano" unidad="%" inputmode="decimal" bind:value={b.comision} data-testid="cuenta-comision" />
        <div class="flex min-w-0 flex-col gap-0.75">
          <span class="truncate text-minimo font-semibold text-tinta-suave">Comisión de QR y transferencia</span>
          <button
            type="button"
            class="h-8.5 cursor-pointer truncate rounded-control border border-borde-control bg-superficie px-2.5 text-left text-texto font-medium"
            title="Ver todas las comisiones"
            aria-label="Ver todas las comisiones. QR y transferencia: {comisionQR}"
            data-testid="cuenta-comisiones-{cuenta.id}"
            onclick={(ev) => abrirComisiones(cuenta.id, ev.currentTarget)}>{comisionQR}</button
          >
        </div>
      </div>
      <GuardarPanel inactivo={!cambioEn('cobros')} deshabilitado={ocupado} {...resultado('cobros')} guardar={() => guardar('cobros')} />
    </Panel>

    <div class="flex shrink-0 items-center gap-2">
      {#if cuenta.activo}
        <Boton variante="peligro" disabled={ocupado} onclick={darDeBaja} aria-label="Dar de baja la cuenta · PIN">Dar de baja la cuenta</Boton>
      {:else}
        <Boton disabled={ocupado} onclick={() => void conPin((pin) => admin.activarCuenta(cuenta.id, true, pin), 'Cuenta reactivada.')} aria-label="Reactivar · PIN">Reactivar</Boton>
        {#if conectada}
          <Boton variante="peligro" disabled={ocupado} data-testid="cuenta-quitar-mp-{cuenta.id}" onclick={() => void conPin((pin) => mp.quitar(cuenta.id, pin), 'Mercado Pago quitado.', confirmarQuitarMP(cuenta.nombre))}>Quitar Mercado Pago</Boton>
        {/if}
        <p class="m-0 text-detalle text-tinta-suave">Dada de baja: no se ofrece en la caja.</p>
      {/if}
    </div>
  {/if}
</div>

{#if enMP}
  <ConexionMP
    {mp}
    {cuenta}
    {recargar}
    {pedirPin}
    paso={enMP.paso}
    {aviso}
    alConectar={(a) => {
      avisosMP = a
      onPrueba({ estado: 'ok', hora: horaAhora() })
    }}
    onCerrar={() => void cerrarMP()}
  />
{/if}
