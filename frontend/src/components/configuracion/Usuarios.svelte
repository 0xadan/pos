<script lang="ts">
  // «Usuarios y PIN» (T-PC4-02, T-AND1-04; RN-21, RF-26, RF-32, RF-99; láminas H-Usuarios-y-PIN y H-Usuarios-encargado):
  // solo con el Dueño verificado. Tabla con todos, la vista simple del celular de cada activo y, a la derecha, los
  // permisos del cajero elegido (ADR 0087) o lo que puede un encargado, que no tiene tildes. Los modales de alta, PIN,
  // baja y vista simple los abre y los pinta Configuración (fuera del fondo inerte). Los de baja, en gris con «Reactivar».
  import { onMount } from 'svelte'
  import { anotarSinGuardar } from '../../stores/sinGuardar.svelte'
  import { horaBloqueo } from '../../lib/operador'
  import type { UsuarioLista } from '../../lib/operadorApi'
  import { crearClienteConfiguracionPaneles, type PermisosCajero } from '../../lib/configuracionPanelesApi'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Estado from '../base/Estado.svelte'
  import Icono from '../base/Icono.svelte'
  import Panel from '../base/Panel.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { detalleDeSalida } from './guardado.svelte'
  import { mensajeDe, type PedirPin } from './comun'
  import AjusteLlave from './AjusteLlave.svelte'
  import SeccionConfig from './SeccionConfig.svelte'
  import { cuandoVisible, diaVisible } from '../../lib/fechaAR'
  import Cargando from '../base/Cargando.svelte'
  import ErrorCarga from '../base/ErrorCarga.svelte'

  let {
    usuarios,
    error,
    reintentar,
    recargar,
    pedirPin,
    abrirAlta,
    abrirCambioPin,
    abrirBaja,
    abrirVistaSimple,
  }: {
    /** null mientras carga. */
    usuarios: UsuarioLista[] | null
    error: boolean
    reintentar: () => void
    recargar: () => Promise<void>
    pedirPin: PedirPin
    abrirAlta: (origen: HTMLElement) => void
    abrirCambioPin: (u: UsuarioLista, origen: HTMLElement) => void
    abrirBaja: (u: UsuarioLista, origen: HTMLElement) => void
    abrirVistaSimple: (u: UsuarioLista, origen: HTMLElement) => void
  } = $props()

  const paneles = crearClienteConfiguracionPaneles(api)
  const activo = (u: UsuarioLista): boolean => u.activo !== false
  const todos = $derived(
    [...(usuarios ?? [])].sort((a, b) => Number(b.rol === 'DUENO') - Number(a.rol === 'DUENO') || Number(activo(b)) - Number(activo(a)) || a.nombre.localeCompare(b.nombre, 'es')),
  )
  const activos = $derived(todos.filter(activo))
  // Cajeros y encargados activos: los que se eligen en la tabla.
  const personas = $derived(activos.filter((u) => u.rol !== 'DUENO'))
  const ROL = { DUENO: 'Dueño', CAJERO: 'Cajero', ENCARGADO: 'Encargado' } as const

  function bloqueadoHasta(u: UsuarioLista): string | null {
    if (u.bloqueadoHasta === null) return null
    const hasta = new Date(u.bloqueadoHasta)
    return hasta.getTime() > Date.now() ? horaBloqueo(hasta) : null
  }
  const bloqueados = $derived(personas.filter((u) => bloqueadoHasta(u) !== null))

  function entro(u: UsuarioLista): string {
    if (u.ultimoIngreso === undefined) return '—'
    // De un dado de baja alcanza con el día.
    const d = new Date(u.ultimoIngreso)
    return activo(u) ? cuandoVisible(d) : diaVisible(d)
  }

  let avisoError = $state('')
  async function accion(f: () => Promise<boolean>): Promise<void> {
    avisoError = ''
    try {
      if (await f()) await recargar()
    } catch (e) {
      avisoError = mensajeDe(e)
    }
  }
  const desbloquear = (u: UsuarioLista): Promise<void> => accion(() => pedirPin((pin) => paneles.desbloquearCajero(u.id, pin)))
  const reactivar = (u: UsuarioLista): Promise<void> => accion(() => pedirPin((pin) => paneles.reactivarUsuario(u.id, pin)))

  // El elegido (sin elegir, el primer cajero) y, si es cajero, sus permisos.
  let elegidoId = $state<number | null>(null)
  const elegido = $derived(personas.find((u) => u.id === elegidoId) ?? personas.find((u) => u.rol === 'CAJERO') ?? personas[0])
  let permisos = $state<PermisosCajero | null>(null)
  let errorPermisos = $state('')
  let guardado = $state(false)
  // Lo que está guardado del cajero elegido, para saber si hay tildes sin guardar.
  let permisosGuardados = $state<PermisosCajero | null>(null)
  const cambiados = $derived(
    permisos !== null &&
      permisosGuardados !== null &&
      (permisos.descuentos !== permisosGuardados.descuentos || permisos.abrirCajon !== permisosGuardados.abrirCajon || permisos.devoluciones !== permisosGuardados.devoluciones || permisos.compras !== permisosGuardados.compras),
  )
  onMount(() =>
    anotarSinGuardar(
      () => cambiados,
      () => detalleDeSalida('Usuarios y PIN', guardarPermisos),
    ),
  )
  // Con tildes sin guardar, elegir otro cajero pregunta antes de perderlas.
  let otroCajero = $state<number | null>(null)
  function elegirCajero(id: number): void {
    if (id === elegido?.id) return
    if (cambiados) otroCajero = id
    else elegidoId = id
  }
  let pedidoDe: number | null = null
  $effect(() => {
    const id = elegido?.rol === 'CAJERO' ? elegido.id : null
    if (id === pedidoDe) return
    pedidoDe = id
    permisos = null
    permisosGuardados = null
    errorPermisos = ''
    guardado = false
    if (id === null) return
    paneles.permisosCajero(id).then(
      (p) => {
        if (pedidoDe === id) permisos = permisosGuardados = p
      },
      (e: unknown) => {
        if (pedidoDe === id) errorPermisos = mensajeDe(e)
      },
    )
  })

  async function guardarPermisos(): Promise<boolean> {
    if (!elegido || permisos === null) return false
    const id = elegido.id
    const p = { ...permisos }
    errorPermisos = ''
    guardado = false
    try {
      guardado = await pedirPin((pin) => paneles.fijarPermisosCajero(id, p, pin))
      if (guardado) permisosGuardados = p
    } catch (e) {
      errorPermisos = mensajeDe(e)
    }
    return guardado
  }

  function cambiar(clave: keyof PermisosCajero, v: boolean): void {
    if (permisos === null) return
    permisos = { ...permisos, [clave]: v }
    guardado = false
  }

  const PUEDE_ENCARGADO: readonly [string, 'si' | 'no'][] = [
    ['Ver y comparar precios y costos', 'si'],
    ['Cargar productos, con su costo', 'si'],
    ['Cambiar un precio de venta', 'si'],
    ['Imprimir etiquetas y carteles', 'si'],
    ['Armar ofertas y pedidos, en borrador', 'si'],
    ['Anotar faltantes', 'si'],
    ['Activar una oferta o mandar un pedido', 'no'],
    ['Cambiar un costo o dar de baja', 'no'],
    ['Vender, cobrar y la caja', 'no'],
    ['Ganancias, ventas, clientes y cierres', 'no'],
    ['Configuración', 'no'],
  ]

  // [qué, el cajero]: «si», «no» o «pin». El Dueño puede todo.
  const PARA_TODOS: readonly [string, 'si' | 'no' | 'pin'][] = [
    ['Vender y cobrar', 'si'],
    ['Abrir y cerrar el turno', 'si'],
    ['Cargar productos', 'si'],
    ['Ver clientes y cobros', 'si'],
    ['Fiar sobre el límite', 'pin'],
    ['Compras y ofertas', 'no'],
    ['Ver costos y ganancia', 'no'],
    ['Configuración', 'no'],
  ]
  const ROTULOS = {
    si: { tono: 'listo', texto: 'Sí' },
    no: { tono: 'apagado', texto: 'No' },
    pin: { tono: 'info', texto: 'Con PIN' },
  } as const
</script>

<!-- Debajo de 1536 px va en una columna: así los botones de cada renglón entran en una sola fila. -->
<SeccionConfig titulo="Usuarios y PIN" region="Usuarios" claseCuerpo="grid content-start gap-3 grid-cols-[minmax(0,1fr)_22rem] min-[1536px]:grid-rows-[minmax(0,1fr)] max-[1535px]:grid-cols-1 max-[1535px]:auto-rows-max">
  {#snippet avisos()}
    {#if avisoError}<Aviso tipo="atencion" titulo={avisoError} testid="usuarios-pendiente" onCerrar={() => (avisoError = '')} />{/if}
    {#if error}
      <ErrorCarga mensaje="No se pudieron cargar los usuarios." testid="usuarios-error" onReintentar={reintentar} />
    {/if}
  {/snippet}

  <Panel titulo="Quiénes usan el sistema" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
    {#snippet acciones()}
      <Boton variante="principal" tamano="encabezado" icono="mas" data-testid="usuario-nuevo" disabled={error} onclick={(ev: MouseEvent) => abrirAlta(ev.currentTarget as HTMLElement)}>Usuario nuevo</Boton>
    {/snippet}
    {#if usuarios === null && !error}<Cargando role="status" class="text-control" />{/if}
    {#each bloqueados as u (u.id)}
      <Aviso tipo="error" titulo="{u.nombre} está bloqueado hasta las {bloqueadoHasta(u)}." texto="Puso mal el PIN 5 veces. Se desbloquea solo a esa hora, o ya mismo con «Desbloquear» y tu PIN." testid="usuario-bloqueado" />
    {/each}
    {#if usuarios !== null && !error}
      <div class="shrink-0 overflow-x-auto rounded-bloque border border-linea">
        <table class="w-full border-collapse text-control" aria-label="Usuarios">
          <thead class="bg-azul text-left text-detalle text-white">
            <tr>
              <th class="h-6.5 w-20 px-3 font-bold">Usuario</th>
              <th class="w-17.5 px-3 font-bold">Es</th>
              <th class="w-28 px-3 font-bold">Estado</th>
              <th class="w-25 px-3 font-bold">Entró</th>
              <th class="px-3"><span class="sr-only">Acciones</span></th>
            </tr>
          </thead>
          <tbody>
            {#each todos as u (u.id)}
              {@const b = activo(u) ? bloqueadoHasta(u) : null}
              {@const esElegido = u.id === elegido?.id}
              <tr
                class="border-b border-linea-renglon last:border-b-0 {esElegido ? 'bg-azul-claro' : ''} {u.rol !== 'DUENO' && activo(u) ? 'cursor-pointer' : ''}"
                data-testid="usuario-fila"
                onclick={() => u.rol !== 'DUENO' && activo(u) && elegirCajero(u.id)}
              >
                <td class="h-11 px-3 {esElegido ? 'font-bold shadow-[inset_4px_0_0_var(--color-azul)]' : ''}">
                  {#if u.rol !== 'DUENO' && activo(u)}
                    <button type="button" class="cursor-pointer border-0 bg-transparent p-0 text-left font-bold" aria-pressed={esElegido} title={u.rol === 'ENCARGADO' ? 'Ver qué puede hacer' : 'Ver sus permisos'} onclick={() => elegirCajero(u.id)}>{u.nombre}</button>
                  {:else}{u.nombre}{/if}
                </td>
                <td class="px-3">{ROL[u.rol]}</td>
                <td class="px-3 whitespace-nowrap">
                  {#if !activo(u)}<Estado tono="apagado" texto="De baja" />
                  {:else if b}<Estado tono="error" texto="Bloqueado" />
                  {:else}<Estado tono="listo" texto="Activo" />{/if}
                </td>
                <td class="num px-3 whitespace-nowrap">{entro(u)}</td>
                <td class="px-3 py-1">
                  <div class="flex flex-wrap gap-2">
                    {#if u.rol === 'DUENO'}
                      <Boton tamano="renglon" href="#/configuracion/pin" data-testid="usuario-cambiar-pin-dueno">Cambiar el PIN</Boton>
                    {:else if !activo(u)}
                      <Boton tamano="renglon" onclick={() => void reactivar(u)}>Reactivar</Boton>
                    {:else}
                      {#if b}<Boton tamano="renglon" icono="candado" data-testid="usuario-desbloquear-{u.id}" onclick={() => void desbloquear(u)}>Desbloquear</Boton>{/if}
                      <Boton tamano="renglon" data-testid="usuario-cambiar-pin-{u.id}" onclick={(ev: MouseEvent) => abrirCambioPin(u, ev.currentTarget as HTMLElement)}>Cambiar el PIN</Boton>
                      <Boton tamano="renglon" variante="peligro" data-testid="usuario-dar-de-baja-{u.id}" onclick={(ev: MouseEvent) => abrirBaja(u, ev.currentTarget as HTMLElement)}>Dar de baja</Boton>
                    {/if}
                  </div>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      {#if personas.length === 0}
        <p class="m-0 text-control text-tinta-suave" data-testid="usuarios-vacio">Todavía no hay cajeros.</p>
      {/if}
    {/if}
    <p class="m-0 text-detalle text-tinta-suave">El PIN tiene de 4 a 8 números.</p>
    {#if usuarios !== null && !error}
      <h3 class="m-0 mt-1 border-b border-linea pb-1 text-detalle font-bold text-azul">Vista simple del celular</h3>
      <div role="group" aria-label="Vista simple del celular" class="flex flex-wrap gap-x-8 gap-y-2">
        {#each activos as u (u.id)}
          <!-- La llave no cambia sola: abre la ventana que dice qué va a pasar y pide el PIN. -->
          <AjusteLlave
            titulo={u.nombre}
            etiqueta="Vista simple de {u.nombre}"
            prendida={u.vistaSimple === true}
            onCambiar={() => abrirVistaSimple(u, document.activeElement as HTMLElement)}
            testid="vista-simple-{u.id}"
          />
        {/each}
      </div>
      <p class="m-0 text-detalle text-tinta-suave">Botones y letra grandes. No cambia lo que cada uno puede hacer. Prenderla o apagarla pide el PIN del Dueño.</p>
    {/if}
  </Panel>

  <div class="flex min-w-0 flex-col gap-3 overflow-y-auto">
    {#if elegido?.rol === 'ENCARGADO'}
      <Panel titulo="Igual para todos los encargados" class="shrink-0" testid="usuario-encargado">
        <Aviso tipo="info" titulo="{elegido.nombre} usa solo el celular." texto="No aparece al cambiar de operador en la caja y su PIN no sirve acá." />
        <div class="overflow-hidden rounded-bloque border border-linea">
          <table class="w-full border-collapse text-control" aria-label="Lo que puede un encargado">
            <thead class="bg-azul text-left text-detalle text-white">
              <tr>
                <th class="h-6.5 px-3"><span class="sr-only">Qué</span></th>
                <th class="w-23 px-3 font-bold">Encargado</th>
              </tr>
            </thead>
            <tbody>
              {#each PUEDE_ENCARGADO as [que, puede] (que)}
                <tr class="border-b border-linea-renglon last:border-b-0">
                  <th class="h-8 px-3 text-left font-normal">{que}</th>
                  <td class="px-3"><Estado tono={ROTULOS[puede].tono} texto={ROTULOS[puede].texto} /></td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
        <p class="m-0 text-detalle text-tinta-suave">Nada de esto se habilita con el PIN del Dueño. Un encargado no tiene permisos para prender o apagar.</p>
      </Panel>
    {:else}
      {#if elegido}
        <Panel titulo="Permisos de {elegido.nombre}" class="shrink-0" testid="usuario-permisos">
          {#if permisos}
            <AjusteLlave titulo="Hacer descuentos" detalle={permisos.descuentos ? 'Sin pedirte el PIN.' : 'Cada descuento pide tu PIN.'} prendida={permisos.descuentos} onCambiar={(v) => cambiar('descuentos', v)} />
            <AjusteLlave titulo="Abrir el cajón sin venta" detalle={permisos.abrirCajon ? 'Queda anotado cada vez.' : 'Abrir el cajón pide tu PIN.'} prendida={permisos.abrirCajon} onCambiar={(v) => cambiar('abrirCajon', v)} />
            <AjusteLlave titulo="Hacer devoluciones" detalle={permisos.devoluciones ? 'Sin pedirte el PIN, salvo lo de abajo.' : 'Cada devolución pide tu PIN.'} prendida={permisos.devoluciones} onCambiar={(v) => cambiar('devoluciones', v)} />
          {:else if !errorPermisos}
            <Cargando role="status" class="text-control" />
          {/if}
          <div class="flex items-center gap-2.5 rounded-control border border-info-borde bg-azul-muy-claro px-2.5 py-2 text-control">
            <Icono nombre="info" tamano={18} class="text-azul" />
            <span class="min-w-0 flex-1"><b>Aun con permiso, la devolución pide tu PIN</b> <span class="text-tinta-suave">si anula la venta entera o si lo devuelto pasa la mitad del total. Devolver una seña o un envase lo pide siempre.</span></span>
          </div>
          {#if permisos}
            <AjusteLlave titulo="Hacer las compras" detalle={permisos.compras ? 'Ve en el celular los pedidos que le mandás.' : 'No ve pedidos en el celular.'} prendida={permisos.compras} onCambiar={(v) => cambiar('compras', v)} />
          {/if}
          {#if errorPermisos}<Aviso tipo="error" titulo={errorPermisos} rol="alert" />{/if}
          <div class="flex items-center justify-end gap-3">
            {#if guardado}<span role="status" class="flex items-center gap-1.5 text-control font-semibold text-listo"><Icono nombre="listo" tamano={16} />Guardado.</span>{/if}
            <Boton variante="principal" data-testid="usuario-permisos-guardar" disabled={permisos === null} onclick={() => void guardarPermisos()}>Guardar los permisos de {elegido.nombre}</Boton>
          </div>
        </Panel>
      {/if}
      <Panel titulo="Igual para todos los cajeros" class="shrink-0">
        <div class="overflow-hidden rounded-bloque border border-linea">
          <table class="w-full border-collapse text-control" aria-label="Igual para todos los cajeros">
            <thead class="bg-azul text-left text-detalle text-white">
              <tr>
                <th class="h-6.5 px-3"><span class="sr-only">Qué</span></th>
                <th class="w-23 px-3 font-bold">Cajero</th>
                <th class="w-17 px-3 font-bold">Dueño</th>
              </tr>
            </thead>
            <tbody>
              {#each PARA_TODOS as [que, cajero] (que)}
                <tr class="border-b border-linea-renglon last:border-b-0">
                  <th class="h-8 px-3 text-left font-normal">{que}</th>
                  <td class="px-3"><Estado tono={ROTULOS[cajero].tono} texto={ROTULOS[cajero].texto} /></td>
                  <td class="px-3"><Estado tono="listo" texto="Sí" /></td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
        <p class="m-0 text-detalle text-tinta-suave">«Con PIN»: lo hace el cajero si ponés tu PIN en el momento.</p>
      </Panel>
    {/if}
  </div>
</SeccionConfig>

{#if otroCajero !== null && elegido}
  <Ventana titulo="Hay cambios sin guardar" onCerrar={() => (otroCajero = null)}>
    <p class="m-0">Si seguís, se pierde lo que cambiaste en los permisos de {elegido.nombre}.</p>
    {#snippet pie()}
      <Boton data-foco-inicial onclick={() => (otroCajero = null)}>Seguir editando</Boton>
      <Boton
        variante="peligro"
        onclick={() => {
          elegidoId = otroCajero
          otroCajero = null
        }}>Salir sin guardar</Boton
      >
    {/snippet}
  </Ventana>
{/if}
