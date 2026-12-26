<script lang="ts">
  // Cuentas de cobro (RF-07; láminas H-Cuentas-de-cobro y H-Cuenta-para-revisar): la lista «Con qué se cobra» (Efectivo,
  // las cuentas y Fiado) y al lado la ficha de la elegida. «Guardar» del encabezado guarda lo cambiado con un PIN (RN-21).
  // Las opciones de Mercado Pago (vencimiento del QR, Point, intervalo de cobros) y la tabla de recargo por cuotas no
  // están en la lámina: van en «Opciones y cuotas», al pie de la lista.
  import { onMount, tick, untrack, type Snippet } from 'svelte'
  import type { ClienteCobrosFacturacion } from '../../lib/cobrosFacturacion'
  import type { ClienteCobrosRecibidos } from '../../lib/cobrosRecibidos'
  import type { ClienteComisiones } from '../../lib/comisionesApi'
  import { cuitConGuiones } from '../../lib/conciliacionVista'
  import type { crearAdminCuentas, CuentaCobro, CuitMonotributo } from '../../lib/cuentasApi'
  import type { crearClienteMP } from '../../lib/cuentasMP'
  import { operador } from '../../stores/operador.svelte'
  import { anotarSinGuardar } from '../../stores/sinGuardar.svelte'
  import Boton from '../base/Boton.svelte'
  import Estado, { type TonoEstado } from '../base/Estado.svelte'
  import Panel from '../base/Panel.svelte'
  import Ventana from '../base/Ventana.svelte'
  import BotonGuardar from './BotonGuardar.svelte'
  import type { GuardarSeccion, PedirPin } from './comun'
  import CuentaFicha, { type Prueba } from './CuentaFicha.svelte'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let {
    admin,
    cuentas,
    cuits = [],
    recargar,
    pedirPin,
    llaves,
    guardarLlaves,
    mp,
    cobrosApi,
    facturacionApi,
    comisionesApi,
    rubros,
    abrirCuenta,
    abrirComisiones,
    versionComisiones = 0,
    fiado,
    opciones,
    enOpciones = false,
    cuentaInicial = null,
    aviso = '',
  }: {
    admin: ReturnType<typeof crearAdminCuentas>
    cuentas: CuentaCobro[]
    cuits?: CuitMonotributo[]
    recargar: () => Promise<void>
    pedirPin: PedirPin
    /** Valores de `flags` y su guardado: la ficha avisa si la caja todavía cobra a mano. */
    llaves: Record<string, unknown>
    guardarLlaves: GuardarSeccion
    mp: ReturnType<typeof crearClienteMP>
    cobrosApi: ClienteCobrosRecibidos
    facturacionApi: ClienteCobrosFacturacion
    comisionesApi: ClienteComisiones
    rubros: () => Promise<Array<{ id: number; nombre: string }>>
    /** Abre el alta de una cuenta. */
    abrirCuenta: (id: number | null, origen: HTMLElement) => void
    /** Historial de comisiones de una cuenta (RN-26); el Cajero no lo ve. */
    abrirComisiones: (id: number, origen: HTMLElement) => void
    versionComisiones?: number
    /** El fiado está prendido (renglón fijo de la lista). */
    fiado?: boolean
    /** Las opciones de Mercado Pago (FlagsCobros y ConfigCobrosRecibidos). */
    opciones?: Snippet
    /** Abre directo en las opciones (#/configuracion/cobros-recibidos). */
    enOpciones?: boolean
    /** La cuenta que pide la ruta (las comisiones desde «Hoy»). */
    cuentaInicial?: number | null
    aviso?: string
  } = $props()

  const esCajero = $derived(operador.estado.rol === 'CAJERO')
  const ordenadas = $derived([...cuentas.filter((c) => c.activo), ...cuentas.filter((c) => !c.activo)])

  let elegida = $state<number | 'opciones' | null>(untrack(() => cuentaInicial))
  const actual = $derived(elegida === 'opciones' ? null : (ordenadas.find((c) => c.id === elegida) ?? ordenadas[0] ?? null))
  const verOpciones = $derived(elegida === 'opciones' || (elegida === null && enOpciones))
  let pruebas = $state<Record<number, Prueba>>({})
  let estado = $state('')
  let error = $state('')
  let cambios = $state(false)
  let ficha = $state<ReturnType<typeof CuentaFicha>>()
  // Con cambios sin guardar, elegir otra cuenta pregunta antes de perderlos.
  let pendiente = $state<{ destino: number | 'opciones' } | null>(null)

  onMount(() => anotarSinGuardar(() => cambios))

  // Una cuenta nueva queda elegida: se ve recién creada, lista para conectar.
  let ids: number[] | null = null
  $effect(() => {
    const ahora = cuentas.map((c) => c.id)
    const nueva = ids === null || ids.length === 0 ? undefined : ahora.find((id) => !ids!.includes(id))
    ids = ahora
    if (nueva !== undefined) void tick().then(() => (elegida = nueva))
  })

  function elegir(destino: number | 'opciones'): void {
    if (destino === (verOpciones ? 'opciones' : actual?.id)) return
    if (cambios) {
      pendiente = { destino }
      return
    }
    mostrar(destino)
  }

  function mostrar(destino: number | 'opciones'): void {
    estado = ''
    error = ''
    cambios = false
    elegida = destino
  }

  function estadoDe(c: CuentaCobro): { tono: TonoEstado; texto: string } {
    if (!c.activo) return { tono: 'apagado', texto: 'Dada de baja' }
    if (!c.tieneToken) return { tono: 'info', texto: 'A mano' }
    if (c.mpEstado === 'rechazada' || pruebas[c.id]?.rechazada || (c.admiteQr && !c.mpExternalPosId)) return { tono: 'error', texto: 'Revisar' }
    return { tono: 'listo', texto: 'Conectada' }
  }

  function detalleDe(c: CuentaCobro): string {
    if (c.tieneToken) return `CUIT ${cuitConGuiones(c.cuit)}`
    const medios = [c.admiteTransferencia ? 'transferencia' : '', c.admiteQr ? 'QR' : '', c.admiteTarjeta ? 'tarjeta' : ''].filter(Boolean).join(' y ')
    const quien = cuits.find((q) => q.cuit === c.cuit)?.razonSocial ?? `CUIT ${cuitConGuiones(c.cuit)}`
    return medios ? `${quien} · ${medios} a mano` : quien
  }

  const CLASE_FILA = 'flex w-full items-center gap-2 border-0 border-b border-solid border-linea-renglon px-2.5 py-1.75 text-left text-texto text-tinta'
</script>

{#snippet renglon(titulo: string, detalle: string, tono: TonoEstado, texto: string, testid?: string)}
  <span class="min-w-0 flex-1">
    <span class="block truncate font-bold">{titulo}</span>
    <span class="block truncate text-minimo text-tinta-suave" data-testid={testid ? 'detalle-cuenta' : undefined}>{detalle}</span>
  </span>
  <Estado {tono} {texto} testid={testid ? 'insignia-cuenta' : undefined} />
{/snippet}

<SeccionConfig titulo="Cuentas de cobro" claseCuerpo="flex gap-3">
  {#snippet accion()}
    {#if !esCajero && !verOpciones && actual}
      {#if cambios}
        <span class="flex items-center gap-1.5 text-control font-semibold text-atencion" role="status"><span aria-hidden="true" class="size-2 rounded-full bg-atencion"></span>Cambios sin guardar</span>
      {/if}
      <BotonGuardar inactivo={!cambios} onclick={() => void ficha?.guardar()} testid="cuenta-guardar" />
    {/if}
  {/snippet}
  {#snippet avisos()}<Resultado {estado} error={error || aviso} />{/snippet}

  <Panel titulo="Con qué se cobra" class="w-82.5 shrink-0 max-xl:w-60" claseCuerpo="flex flex-col overflow-y-auto">
    <ul class="m-0 list-none p-0">
      <li class={CLASE_FILA}>{@render renglon('Efectivo', 'Caja del local', 'listo', 'Siempre disponible')}</li>
      {#each ordenadas as c (c.id)}
        {@const e = estadoDe(c)}
        {@const sel = !verOpciones && actual?.id === c.id}
        <li data-testid="cuenta-cobro-{c.id}" class="flex">
          <button
            type="button"
            class="{CLASE_FILA} cursor-pointer {sel ? 'bg-azul-claro shadow-[inset_4px_0_0_var(--color-azul)]' : 'bg-transparent hover:bg-azul-muy-claro'}"
            aria-current={sel ? 'true' : undefined}
            onclick={() => elegir(c.id)}>{@render renglon(c.nombre, detalleDe(c), e.tono, e.texto, 'cuenta')}</button
          >
        </li>
      {/each}
      <li class={CLASE_FILA}>
        {@render renglon('Fiado', 'Cuenta corriente', fiado ? 'listo' : 'apagado', fiado ? 'Prendido' : 'Apagado')}
      </li>
    </ul>
    <span class="flex-1"></span>
    <div class="flex flex-wrap items-center gap-2 p-3">
      {#if !esCajero}
        <Boton variante="principal" tamano="encabezado" icono="mas" onclick={(ev) => abrirCuenta(null, ev.currentTarget as HTMLElement)}>Cuenta nueva</Boton>
      {/if}
      {#if opciones}
        <Boton tamano="encabezado" variante="fantasma" data-testid="ir-cobros-recibidos" aria-pressed={verOpciones} onclick={() => elegir('opciones')}>Opciones y cuotas</Boton>
      {/if}
    </div>
  </Panel>

  {#if verOpciones && opciones}
    <div class="flex min-h-0 min-w-0 flex-1 flex-col gap-3 overflow-y-auto">{@render opciones()}</div>
  {:else if actual}
    {#key actual.id}
      <CuentaFicha
        bind:this={ficha}
        bind:cambios
        cuenta={actual}
        {cuits}
        {admin}
        {mp}
        {cobrosApi}
        {facturacionApi}
        {comisionesApi}
        {rubros}
        {pedirPin}
        {llaves}
        {guardarLlaves}
        {recargar}
        {abrirComisiones}
        {versionComisiones}
        {esCajero}
        {aviso}
        prueba={pruebas[actual.id]}
        onPrueba={(p) => (pruebas[actual!.id] = p)}
        onResultado={(r) => {
          estado = r.estado ?? ''
          error = r.error ?? ''
        }}
      />
    {/key}
  {:else}
    <p class="m-0 flex-1 text-control text-tinta-suave">Todavía no hay cuentas de cobro.</p>
  {/if}
</SeccionConfig>

{#if pendiente}
  <Ventana titulo="Hay cambios sin guardar" onCerrar={() => (pendiente = null)}>
    <p class="m-0">Si seguís, se pierde lo que cambiaste en esta cuenta.</p>
    {#snippet pie()}
      <Boton data-foco-inicial onclick={() => (pendiente = null)}>Seguir editando</Boton>
      <Boton
        variante="peligro"
        onclick={() => {
          const destino = pendiente!.destino
          pendiente = null
          mostrar(destino)
        }}>Salir sin guardar</Boton
      >
    {/snippet}
  </Ventana>
{/if}
