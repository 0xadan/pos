<script lang="ts">
  // Sección «Usuarios» de Configuración (T-PC4-02 tanda 4; RN-21, RF-32; dibujos Usuarios, UsuariosVacia y
  // UsuariosError): solo con el Dueño verificado. El Dueño va primero y sin acciones; cada cajero con «Cambiar PIN»,
  // «Dar de baja» y, si está bloqueado, «! Bloqueado hasta HH:MM». Los modales los abre y los pinta Configuración (fuera
  // del fondo inerte); acá solo se dibuja la lista que ella carga.
  import { horaBloqueo } from '../../lib/operador'
  import type { UsuarioLista } from '../../lib/operadorApi'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import { CLASE_BOTON, CLASE_BOTON_SUAVE } from './comun'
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

  const dueno = $derived(usuarios?.find((u) => u.rol === 'DUENO'))
  const cajeros = $derived((usuarios ?? []).filter((u) => u.rol !== 'DUENO'))

  function bloqueo(u: UsuarioLista): string | null {
    if (u.bloqueadoHasta === null) return null
    const hasta = new Date(u.bloqueadoHasta)
    return hasta.getTime() > Date.now() ? `! Bloqueado hasta ${horaBloqueo(hasta)}` : null
  }

  const CLASE_FILA = 'flex min-h-[4.8125em] shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-borde bg-superficie px-[1.125em] py-[0.75em]'
</script>

<SeccionConfig titulo="Usuarios">
  {#snippet accion()}
    <button type="button" class="{CLASE_BOTON} h-[3em]" onclick={(ev) => abrirAlta(ev.currentTarget)}>+ Nuevo cajero</button>
  {/snippet}
  {#if error}
    <EstadoVacio texto="No se pudieron cargar los usuarios." tarjeta testid="usuarios-error">
      <button type="button" class={CLASE_BOTON_SUAVE} onclick={reintentar}>Reintentar</button>
    </EstadoVacio>
  {:else if usuarios !== null}
    {#if dueno}
      <div class={CLASE_FILA} data-testid="usuario-fila">
        <span class="min-w-0 flex-1 text-[1.125em] font-bold">{dueno.nombre}</span>
      </div>
    {/if}
    {#each cajeros as u (u.id)}
      {@const b = bloqueo(u)}
      <div class={CLASE_FILA} data-testid="usuario-fila">
        <div class="flex min-w-0 flex-1 flex-col">
          <span class="truncate text-[1.125em] font-bold">{u.nombre}</span>
          <span class="text-[0.9375em] text-tinta-2">Cajero</span>
        </div>
        {#if b}<Insignia tono="aviso" texto={b} testid="usuario-bloqueado" />{/if}
        <button type="button" class={CLASE_BOTON_SUAVE} onclick={(ev) => abrirCambioPin(u, ev.currentTarget)}>Cambiar PIN</button>
        <button type="button" class="boton-fila-peligro" onclick={(ev) => abrirBaja(u, ev.currentTarget)}>Dar de baja</button>
      </div>
    {/each}
    {#if cajeros.length === 0}
      <EstadoVacio texto="Todavía no hay cajeros." testid="usuarios-vacio" />
    {/if}
  {/if}
</SeccionConfig>
