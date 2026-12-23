<script lang="ts">
  // «Cambiar de usuario» (U o el indicador de la cabecera; RF-32, HU-03, RN-21, RN-15), lienzo C-Usuario: la lista y el
  // PIN del elegido en la misma ventana. «Entrar como X» o Enter llama a POST /api/operador; el ticket y la espera no
  // se tocan. ↑/↓ cambian de usuario. Para la caja es un solo modal (bandera `operador`): la lectura del lector se
  // ignora con error y Esc cierra (RN-15).
  import { onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { crearAudioWeb } from '../../lib/audio'
  import { horaBloqueo } from '../../lib/operador'
  import { crearClienteOperador, type UsuarioLista } from '../../lib/operadorApi'
  import { crearGuardaRafaga } from '../../lib/rafaga'
  import { errorPinDe, esErrorDePin, hastaDelBloqueo, pinDesdeTexto, pinListo } from '../../lib/ventanaPin'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { esDeRafaga } from '../../teclado/lectorDom'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import CampoPin from '../base/CampoPin.svelte'
  import Icono from '../base/Icono.svelte'
  import Ventana from '../base/Ventana.svelte'

  let { onCerrar }: { onCerrar: () => void } = $props()

  const cliente = crearClienteOperador(api)
  const audio = crearAudioWeb()
  let usuarios = $state<UsuarioLista[] | null>(null)
  let errorLista = $state<string | null>(null)
  let elegido = $state<UsuarioLista | null>(null)
  let pin = $state('')
  let error = $state<string | null>(null)
  let enviando = $state(false)
  let campo: HTMLInputElement | undefined = $state()
  /** Bloqueo que llegó al probar el PIN (el de la lista viene en cada usuario). */
  let bloqueos = $state<Record<number, Date>>({})

  /** Bloqueado hasta una hora futura (una vencida ya no cuenta). */
  function hastaDe(u: UsuarioLista): Date | null {
    const d = bloqueos[u.id] ?? (u.bloqueadoHasta === null ? null : new Date(u.bloqueadoHasta))
    return d !== null && d.getTime() > Date.now() ? d : null
  }
  const hastaElegido = $derived(elegido === null ? null : hastaDe(elegido))
  const errorVisible = $derived(error ?? (hastaElegido !== null ? 'Demasiados intentos.' : null))

  // RN-15: una ráfaga del lector que llegó a escribir en el campo se deshace.
  const guarda = crearGuardaRafaga<{ pin: string; error: string | null }>({
    capturar: () => ({ pin, error }),
    aplicar: (p) => {
      pin = p.pin
      error = p.error
    },
    esDeRafaga,
  })

  async function elegir(u: UsuarioLista): Promise<void> {
    if (enviando) return
    if (u.id !== elegido?.id) {
      elegido = u
      pin = ''
      error = null
    }
    await tick()
    campo?.focus()
  }

  async function cargar(): Promise<void> {
    errorLista = null
    try {
      const lista = [...(await cliente.listarUsuarios())].sort((a, b) => a.nombre.localeCompare(b.nombre, 'es'))
      usuarios = lista
      // De entrada, el primero que puede entrar y no está operando.
      const inicial = lista.find((u) => u.id !== operador.estado.usuarioId && hastaDe(u) === null) ?? lista[0]
      if (inicial) await elegir(inicial)
    } catch (e) {
      errorLista = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    }
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    void cargar()
    return () => {
      if (previo?.isConnected && (document.activeElement === document.body || document.activeElement === null)) previo.focus()
    }
  })

  function alEditar(ev: Event): void {
    const el = ev.currentTarget as HTMLInputElement
    if (guarda.restaurarSi(ev, (p) => el.value === p.pin)) return
    if (!enviando && hastaElegido === null) {
      pin = pinDesdeTexto(el.value)
      error = null
    }
    el.value = pin
  }

  function fallar(texto: string): void {
    audio.error()
    error = texto
    pin = ''
    campo?.focus()
  }

  /** Esc: durante el pedido no cierra (true); si no, la caja cierra la ventana. */
  export function volver(): boolean {
    return enviando
  }

  /** Enter o «Entrar como X»; con la lista en error, la vuelve a pedir. */
  export async function confirmar(): Promise<void> {
    if (errorLista !== null) return await cargar()
    const u = elegido
    if (u === null || enviando) return
    if (hastaDe(u) !== null) {
      audio.error()
      return
    }
    if (!pinListo(pin)) {
      fallar(pin === '' ? 'Ingresá el PIN.' : 'El PIN tiene de 4 a 8 números.')
      return
    }
    enviando = true
    error = null
    try {
      await operador.cambiar(u.id, pin)
      pin = ''
      enviando = false
      onCerrar()
    } catch (e) {
      enviando = false
      if (e instanceof ErrorApi && esErrorDePin(e.codigo)) {
        const r = errorPinDe(e.codigo, e.message)
        if (r.bloqueado === true) {
          const hasta = hastaDelBloqueo(e.reintentarEnSeg, operador.estado.bloqueoPinHasta, Date.now())
          if (hasta !== null) bloqueos = { ...bloqueos, [u.id]: hasta }
        }
        fallar(r.bloqueado === true ? 'Demasiados intentos.' : r.errorPin)
      } else fallar(e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO)
    }
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (usuarios === null || (ev.key !== 'ArrowDown' && ev.key !== 'ArrowUp')) return
    ev.preventDefault()
    const i = usuarios.findIndex((u) => u.id === elegido?.id)
    const sig = usuarios[Math.max(0, Math.min(usuarios.length - 1, i + (ev.key === 'ArrowDown' ? 1 : -1)))]
    if (sig) void elegir(sig)
  }

  /** Tocar la ventana no saca el foco del campo del PIN. */
  const retenerFoco = (ev: Event): void => {
    if (!(ev.target instanceof HTMLInputElement)) ev.preventDefault()
  }
</script>

<Ventana
  titulo="Cambiar de usuario"
  idTitulo="titulo-operador"
  testid="modal-operador"
  tamano="max-w-110"
  cerrarDeshabilitado={enviando}
  {onCerrar}
  onkeydown={alTeclear}
>
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="flex min-h-0 flex-col gap-3" onmousedown={retenerFoco}>
    {#if errorLista}
      <Aviso tipo="error" titulo={errorLista} rol="alert" accion={{ texto: 'Reintentar', onclick: () => void cargar() }} />
    {:else if usuarios === null}
      <p class="m-0 py-4 text-center text-control text-tinta-suave">Cargando…</p>
    {:else}
      <div role="listbox" aria-label="Usuarios" class="max-h-60 min-h-11 overflow-y-auto rounded-control border border-linea">
        {#each usuarios as u (u.id)}
          {@const hasta = hastaDe(u)}
          {@const marcada = u.id === elegido?.id}
          <button
            type="button"
            role="option"
            aria-selected={marcada}
            tabindex="-1"
            data-testid="operador-fila"
            class="flex h-11 w-full cursor-pointer items-center gap-2.5 border-0 border-b border-linea-renglon px-3 text-left text-control last:border-b-0 {marcada
              ? 'bg-azul-claro shadow-[inset_4px_0_0_var(--color-azul)]'
              : 'bg-superficie hover:bg-azul-muy-claro'} {hasta ? 'text-tinta-suave' : 'text-tinta'}"
            onclick={() => elegir(u)}
          >
            <Icono nombre={hasta ? 'candado' : 'usuario'} />
            <span class="min-w-0 flex-1 truncate"><b>{u.nombre}</b> · {u.rol === 'CAJERO' ? 'Cajero' : 'Dueño'}</span>
            {#if hasta}
              <span class="shrink-0 text-detalle tabular-nums">Bloqueado hasta las {horaBloqueo(hasta)}</span>
            {:else if u.id === operador.estado.usuarioId}
              <span class="shrink-0 text-detalle text-tinta-suave">Operando ahora</span>
            {/if}
          </button>
        {/each}
      </div>
      {#if elegido}
        <div class="flex items-center gap-2.5 rounded-control border border-linea bg-fondo px-2.5 py-2">
          <Icono nombre="candado" tamano={17} class="text-tinta-suave" />
          <span class="min-w-0 flex-1 text-detalle text-tinta-suave">PIN de {elegido.nombre}. Enter confirma.</span>
          <CampoPin
            bind:elemento={campo}
            etiqueta="PIN de {elegido.nombre}"
            value={pin}
            oninput={alEditar}
            onkeydown={(ev) => guarda.alTeclear(ev)}
            aria-describedby={errorVisible ? 'operador-pin-error' : undefined}
            readonly={enviando || hastaElegido !== null}
          />
        </div>
        {#if errorVisible}
          <p id="operador-pin-error" class="m-0 flex items-center gap-1 text-detalle font-semibold text-error" role="alert">
            <Icono nombre="atencion" tamano={14} />{errorVisible}
          </p>
        {/if}
      {/if}
    {/if}
  </div>
  {#snippet pie()}
    <Boton sinFoco disabled={enviando} onclick={onCerrar}>Volver</Boton>
    <Boton variante="principal" sinFoco disabled={enviando || elegido === null || hastaElegido !== null} onclick={() => void confirmar()}
      >{enviando ? 'Verificando…' : elegido ? `Entrar como ${elegido.nombre}` : 'Entrar'}</Boton
    >
  {/snippet}
</Ventana>
