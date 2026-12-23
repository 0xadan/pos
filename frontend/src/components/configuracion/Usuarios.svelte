<script lang="ts">
  // Sección «Usuarios» de Configuración (T-PC4-02 tanda 4; RN-21, RF-32; dibujos Usuarios, UsuariosVacia y
  // UsuariosError): solo con el Dueño verificado. El Dueño va primero y sin acciones; cada cajero con «Cambiar PIN»,
  // «Dar de baja» y, si está bloqueado, «! Bloqueado hasta HH:MM». Los modales los abre y los pinta Configuración (fuera
  // del fondo inerte); acá solo se dibuja la lista que ella carga.
  import { horaBloqueo } from '../../lib/operador'
  import type { UsuarioLista } from '../../lib/operadorApi'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import MenuMas from '../gestion/MenuMas.svelte'
  import { crearClienteConfiguracionPaneles, mensajePendiente, type PermisosCajero } from '../../lib/configuracionPanelesApi'
  import { PENDIENTE } from '../../lib/pendientesGestion'
  import Insignia from '../gestion/Insignia.svelte'
  import Candado from './Candado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let {
    usuarios,
    error,
    reintentar,
    abrirAlta,
    abrirCambioPin,
    abrirBaja,
  }: {
    /** null mientras carga. */
    usuarios: UsuarioLista[] | null
    error: boolean
    reintentar: () => void
    abrirAlta: (origen: HTMLElement) => void
    abrirCambioPin: (u: UsuarioLista, origen: HTMLElement) => void
    abrirBaja: (u: UsuarioLista, origen: HTMLElement) => void
  } = $props()

  // El menú «⋯» se cierra al elegir; el foco vuelve a ese botón si la fila sigue.
  const origenMenu = (id: number): HTMLElement => (document.querySelector(`[data-testid="usuario-menu-${id}"]`) as HTMLElement | null) ?? (document.activeElement as HTMLElement)

  const dueno = $derived(usuarios?.find((u) => u.rol === 'DUENO'))
  const cajeros = $derived((usuarios ?? []).filter((u) => u.rol !== 'DUENO'))

  function bloqueo(u: UsuarioLista): string | null {
    if (u.bloqueadoHasta === null) return null
    const hasta = new Date(u.bloqueadoHasta)
    return hasta.getTime() > Date.now() ? `! Bloqueado hasta ${horaBloqueo(hasta)}` : null
  }

  // Lo que el lienzo 00f4 suma y el backend todavía no tiene: «Permisos» y «Desbloquear» (ver docs/tareas/BACKEND-PENDIENTE.md).
  const paneles = crearClienteConfiguracionPaneles()
  let avisoPendiente = $state('')

  async function pendiente(accion: () => Promise<unknown>): Promise<void> {
    avisoPendiente = ''
    try {
      await accion()
    } catch (e) {
      avisoPendiente = mensajePendiente(e)
    }
  }

  // Lienzo 64be: lo que cada cajero puede sin pedir permiso (✓) y lo que pide el PIN del Dueño (candado). Mientras el
  // backend no lo tenga (PENDIENTE-BACKEND), no hay datos y no se dibuja ninguna etiqueta.
  let permisos = $state<Record<number, PermisosCajero>>({})
  $effect(() => {
    if (!PENDIENTE.usuariosPermisos) return
    for (const u of cajeros) {
      if (permisos[u.id] !== undefined) continue
      paneles.permisosCajero(u.id).then(
        (p) => (permisos[u.id] = p),
        () => {},
      )
    }
  })
  const PERMISOS = [
    { clave: 'descuentos', texto: 'Descuentos' },
    { clave: 'abrirCajon', texto: 'Abrir el cajón' },
    { clave: 'devoluciones', texto: 'Devoluciones' },
  ] as const

  const CLASE_FILA = 'flex min-h-[4.5em] shrink-0 items-center gap-[1em] border-b border-superficie-2 px-[1.125em] py-[0.75em] last:border-b-0'
</script>

<SeccionConfig titulo="Usuarios">
  {#snippet avisos()}
    {#if avisoPendiente}<AvisoGestion tono="aviso" texto={avisoPendiente} testid="usuarios-pendiente" onCerrar={() => (avisoPendiente = '')} />{/if}
    {#if error}
      <div
        class="flex min-h-[3.25em] shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo pr-[0.25em] pl-[0.75em] leading-[normal] text-error-texto"
        role="alert"
        data-testid="usuarios-error"
      >
        <span aria-hidden="true" class="flex size-[1.75em] shrink-0 items-center justify-center rounded-full bg-error font-black text-white">✕</span>
        <b class="min-w-0 flex-1 text-[0.9375em] font-bold">No se pudieron cargar los usuarios.</b>
        <button type="button" class="boton-fila border-current font-bold text-current" onclick={reintentar}>Reintentar</button>
      </div>
    {/if}
  {/snippet}
  {#snippet accion()}
    <button type="button" class="boton-gestion-primario disabled:bg-superficie-2 disabled:text-tinta-3" disabled={error} onclick={(ev) => abrirAlta(ev.currentTarget)}>+ Nuevo cajero</button>
  {/snippet}
  {#if usuarios !== null && !error}
    <div class="shrink-0 rounded-[0.75em] border border-borde bg-superficie leading-[normal]">
      {#if dueno}
        <div class={CLASE_FILA} data-testid="usuario-fila">
          <span class="min-w-0 flex-1">
            <b class="text-[1.125em]">{dueno.nombre}</b> <span class="text-[0.875em] text-tinta-2">· todo</span>
          </span>
          <a class="boton-gestion no-underline" href="#/configuracion/pin" data-testid="usuario-cambiar-pin-dueno">Cambiar PIN</a>
        </div>
      {/if}
      {#each cajeros as u (u.id)}
        {@const b = bloqueo(u)}
        <div class={CLASE_FILA} data-testid="usuario-fila">
          <span class="min-w-0 flex-1">
            <b class="truncate text-[1.125em]">{u.nombre}</b> <span class="text-[0.875em] text-tinta-2">· Cajero</span>
            {#if b}<span class="mt-[0.125em] block text-[0.875em] text-tinta-2">Se equivocó de PIN.</span>{/if}
            {#if permisos[u.id]}
              <span class="mt-[0.3125em] flex flex-wrap gap-[0.375em]" data-testid="usuario-permisos-chips-{u.id}">
                {#each PERMISOS as p (p.clave)}
                  {#if permisos[u.id][p.clave]}
                    <span title="Puede sin pedir permiso" class="inline-flex h-[1.846em] items-center gap-[0.385em] rounded-[0.615em] bg-exito-fondo px-[0.692em] text-[0.8125em] font-bold text-exito-texto">✓ {p.texto}</span>
                  {:else}
                    <span title="Con el PIN del Dueño" class="inline-flex h-[1.846em] items-center gap-[0.385em] rounded-[0.615em] bg-superficie-2 px-[0.692em] text-[0.8125em] font-bold text-tinta-suave"><Candado />{p.texto}</span>
                  {/if}
                {/each}
              </span>
            {/if}
          </span>
          {#if b}
            <Insignia tono="aviso" texto={b} testid="usuario-bloqueado" />
            {#if PENDIENTE.usuariosDesbloquear}
              <button type="button" class="boton-gestion" data-testid="usuario-desbloquear-{u.id}" onclick={() => void pendiente(() => paneles.desbloquearCajero(u.id, ''))}>Desbloquear</button>
            {/if}
          {:else if PENDIENTE.usuariosPermisos}
            <button type="button" class="boton-gestion" data-testid="usuario-permisos-{u.id}" onclick={() => void pendiente(() => paneles.permisosCajero(u.id))}>Permisos</button>
          {/if}
          <MenuMas
            soloIcono
            texto="Más acciones: cambiar PIN, dar de baja"
            testid="usuario-menu-{u.id}"
            items={[
              { id: 'pin', texto: 'Cambiar PIN', testid: `usuario-cambiar-pin-${u.id}`, onElegir: () => abrirCambioPin(u, origenMenu(u.id)) },
              { id: 'baja', texto: 'Dar de baja', peligro: true, testid: `usuario-dar-de-baja-${u.id}`, onElegir: () => abrirBaja(u, origenMenu(u.id)) },
            ]}
          />
        </div>
      {/each}
      {#if cajeros.length === 0}
        <div class="px-[1.125em] py-[1.5em] text-center text-tinta-2" data-testid="usuarios-vacio">Todavía no hay cajeros.</div>
      {/if}
    </div>
  {/if}
</SeccionConfig>
