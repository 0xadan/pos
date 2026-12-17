<script lang="ts">
  // «Cambiar operador» (U o el indicador de la cabecera; RF-32, HU-03, RN-21, RN-15; dibujos OperadorLista,
  // OperadorPin, OperadorPinMalo y OperadorBloqueado). Paso 1: la lista de usuarios (640×460, sin pie); tocar una
  // fila lleva al paso 2: la ventanita del PIN del elegido (440×640) con «Elegir otro». Aceptar llama a
  // POST /api/operador; el ticket y la espera no se tocan (el backend los conserva). Lista y PIN son el mismo
  // modal para la caja (bandera `operador`): la lectura del lector se ignora con error y Esc cierra (RN-15).
  import { onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import { horaBloqueo } from '../../lib/operador'
  import { crearClienteOperador, type UsuarioLista } from '../../lib/operadorApi'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import type { PedidoPin } from '../../stores/ventanaPin.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import VentanaPin from '../marco/VentanaPin.svelte'

  let { onCerrar }: { onCerrar: () => void } = $props()

  const cliente = crearClienteOperador(api)
  let dialogo: HTMLDivElement | undefined = $state()
  let usuarios = $state<UsuarioLista[] | null>(null)
  let errorLista = $state<string | null>(null)
  /** Fila resaltada de la lista (↑ ↓ y Enter con el teclado). */
  let resaltada = $state(0)
  let elegido = $state<UsuarioLista | null>(null)
  let enviando = $state(false)
  let pinRef: { confirmar(): Promise<void> } | undefined = $state()

  async function cargar(): Promise<void> {
    errorLista = null
    try {
      usuarios = await cliente.listarUsuarios()
      resaltada = 0
    } catch (e) {
      errorLista = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    }
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    void cargar().then(() => tick()).then(() => dialogo?.focus())
    return () => {
      if (previo?.isConnected && (document.activeElement === document.body || document.activeElement === null)) previo.focus()
    }
  })

  /** Bloqueado hasta una hora futura (una vencida ya no cuenta). */
  function hastaDe(u: UsuarioLista): Date | null {
    if (u.bloqueadoHasta === null) return null
    const d = new Date(u.bloqueadoHasta)
    return d.getTime() > Date.now() ? d : null
  }

  function inicial(nombre: string): string {
    return [...nombre.trim()][0]?.toLocaleUpperCase('es-AR') ?? '?'
  }

  function elegir(u: UsuarioLista): void {
    if (enviando) return
    elegido = u
  }

  async function volverALista(): Promise<void> {
    if (enviando) return
    elegido = null
    await cargar() // la hora de un bloqueo nuevo
    await tick()
    dialogo?.focus()
  }

  function pedidoDe(u: UsuarioLista): PedidoPin {
    return {
      para: '',
      que: `PIN de ${u.nombre}`,
      enviar: async (pin) => {
        await operador.cambiar(u.id, pin)
        return { listo: true }
      },
    }
  }

  /** Esc: durante el pedido no cierra (true); si no, la caja cierra el modal. */
  export function volver(): boolean {
    return enviando
  }

  /** Enter: en la lista elige la fila resaltada (con la lista en error, reintenta); en el PIN lo acepta. */
  export async function confirmar(): Promise<void> {
    if (elegido !== null) return await pinRef?.confirmar()
    if (errorLista !== null) return await cargar()
    const u = usuarios?.[resaltada]
    if (u) elegir(u)
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (elegido !== null || usuarios === null) return
    if (ev.key === 'ArrowDown') {
      resaltada = Math.min(usuarios.length - 1, resaltada + 1)
      ev.preventDefault()
    } else if (ev.key === 'ArrowUp') {
      resaltada = Math.max(0, resaltada - 1)
      ev.preventDefault()
    }
  }
</script>

{#if elegido}
  {#key elegido.id}
    <VentanaPin
      bind:this={pinRef}
      pedido={pedidoDe(elegido)}
      titulo="Cambiar operador"
      etiquetaCampo="PIN de {elegido.nombre}"
      secundario={{ texto: 'Elegir otro', onClick: () => void volverALista() }}
      bloqueadoHasta={hastaDe(elegido)}
      formatoAlmacen
      {enviando}
      onEnviandoChange={(v) => (enviando = v)}
      onTerminar={onCerrar}
      onCancelar={onCerrar}
    />
  {/key}
{:else}
  <MarcoModal
    titulo="Cambiar operador"
    idTitulo="titulo-operador"
    testid="modal-operador"
    tamano="h-[28.75em] max-w-[40em]"
    ariaCerrar="Cerrar"
    bind:dialogo
    {onCerrar}
    onkeydown={alTeclear}
  >
    {#if errorLista}
      <div class="flex flex-1 flex-col items-center justify-center gap-[0.75em] text-center" role="alert">
        <p class="text-[1.0625em] font-semibold text-error">{errorLista}</p>
        <button type="button" tabindex="-1" class="boton-secundario" onmousedown={(ev) => ev.preventDefault()} onclick={() => void cargar()}>Reintentar</button>
      </div>
    {:else if usuarios === null}
      <p class="nota-modal flex-1 text-center">Cargando…</p>
    {:else}
      <div role="listbox" aria-label="Usuarios" class="flex min-h-0 flex-1 flex-col gap-[0.375em] overflow-y-auto">
        {#each usuarios as u, i (u.id)}
          {@const actual = u.id === operador.estado.usuarioId}
          {@const hasta = hastaDe(u)}
          <button
            type="button"
            role="option"
            aria-selected={i === resaltada}
            tabindex="-1"
            data-testid="operador-fila"
            class="flex h-[4.5em] shrink-0 items-center gap-[0.875em] rounded-[0.75em] px-[1em] text-left text-tinta {i === resaltada
              ? 'border-[2.5px] border-foco bg-seleccion'
              : 'border border-borde bg-superficie'}"
            onmousedown={(ev) => ev.preventDefault()}
            onmouseenter={() => (resaltada = i)}
            onclick={() => elegir(u)}
          >
            <span
              class="flex size-[2.75em] shrink-0 items-center justify-center rounded-full font-extrabold {i === resaltada ? 'bg-foco text-white' : 'bg-superficie-2 text-tinta-suave'}"
              aria-hidden="true">{inicial(u.nombre)}</span
            >
            <span class="flex min-w-0 flex-1 flex-col items-start gap-[0.125em]">
              <span class="max-w-full truncate text-[1.125em] font-bold">{u.nombre}</span>
              {#if u.rol === 'CAJERO'}<span class="text-[0.875em] text-tinta-2">Cajero</span>{/if}
            </span>
            {#if hasta}
              <span class="shrink-0 rounded-[0.5em] bg-aviso-fondo px-[0.75em] py-[0.375em] text-[0.9375em] font-bold tabular-nums text-aviso-texto"
                >! Bloqueado hasta {horaBloqueo(hasta)}</span
              >
            {:else if actual}
              <span class="shrink-0 rounded-[0.5em] bg-superficie-2 px-[0.75em] py-[0.375em] text-[0.9375em] font-bold tabular-nums text-tinta-suave">Operando ahora</span>
            {/if}
          </button>
        {/each}
      </div>
    {/if}
  </MarcoModal>
{/if}
