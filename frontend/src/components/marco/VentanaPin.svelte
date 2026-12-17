<script lang="ts">
  // Ventanita del PIN del Dueño (T-DIS-04 tanda 0, decisión 3; lienzo PIN 440×640; RN-21, RN-15, ADR 0006).
  // Encima del modal que la pidió (capa 'encima'). Junta de 4 a 8 dígitos con el teclado en pantalla o el físico
  // y se los entrega a `pedido.enviar` (stores/ventanaPin): la validación y la auditoría siguen en el backend, en
  // el mismo pedido de siempre. Sin eco: un `input type="password"` real, invisible, tapa los puntos y tiene el
  // foco (así anda el teclado físico, `getByLabel('PIN del Dueño')` y la guarda de ráfaga). Nada se envía solo:
  // «Aceptar» o Enter (Enter llega por teclado/caja.ts → `confirmar`). Esc / ✕ cierran solo la ventanita.
  // Con `pin_bloqueado` quedan el mensaje y la ✕: «Aceptar», el teclado y el campo se deshabilitan.
  import { onMount, untrack } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { crearAudioWeb } from '../../lib/audio'
  import { crearGuardaRafaga } from '../../lib/rafaga'
  import { TECLAS_PIN, type TeclaPin } from '../../lib/tecladoNumerico'
  import { horaBloqueo } from '../../lib/operador'
  import { aplicarTeclaPin, errorPinDe, esErrorDePin, hastaDelBloqueo, hastaTrasErrorPin, pinDesdeTexto, pinListo, puntosPin, type ErrorPinInicial } from '../../lib/ventanaPin'
  import { operador } from '../../stores/operador.svelte'
  import type { PedidoPin } from '../../stores/ventanaPin.svelte'
  import { esDeRafaga } from '../../teclado/lectorDom'
  import MarcoModal from './MarcoModal.svelte'
  import TecladoNumerico from './TecladoNumerico.svelte'

  interface Props {
    pedido: PedidoPin
    /** Espera de la respuesta del backend (la caja bloquea Esc y las teclas mientras tanto). */
    onEnviandoChange: (v: boolean) => void
    /** Terminó (éxito o error que muestra el modal que la abrió). */
    onTerminar: () => void
    /** ✕ (Esc y Alt+V llegan por la caja). */
    onCancelar: () => void
    enviando?: boolean
    /** Aviso de la pantalla que la abrió (lectura ignorada, para qué es la NC); el error de PIN lo tapa. */
    aviso?: string
    /** Título del marco (T-PC4-02: «Cambiar operador»); por defecto el PIN del Dueño. */
    titulo?: string
    /** Nombre accesible del campo (T-PC4-02: «PIN de Lucas»). */
    etiquetaCampo?: string
    /** Botón secundario del pie, a la izquierda de «Aceptar» («Elegir otro»). */
    secundario?: { texto: string; onClick: () => void }
    /** Ya bloqueado al abrir (fila bloqueada de la lista): «Demasiados intentos.» y el botón con la hora. */
    bloqueadoHasta?: Date | null
    /** Textos y avisos del dibujo Almacén: «✕ PIN incorrecto.» y el aviso ámbar «Demasiados intentos.» con la hora. */
    formatoAlmacen?: boolean
    /** Error con que abre tras el modo directo (Dueño verificado que igual recibió un error de PIN): no abre vacía. */
    errorInicial?: ErrorPinInicial | null
  }
  let {
    pedido,
    onEnviandoChange,
    onTerminar,
    onCancelar,
    enviando = false,
    aviso = '',
    titulo = 'PIN del Dueño',
    etiquetaCampo = 'PIN del Dueño',
    secundario,
    bloqueadoHasta: bloqueadoInicial = null,
    formatoAlmacen: formatoAlmacenProp = false,
    errorInicial = null,
  }: Props = $props()

  // Las ventanas de la caja (una línea) llevan los textos de los dibujos PinDuenoMalo y PinDuenoBloqueado.
  const formatoAlmacen = $derived(formatoAlmacenProp || !!pedido.linea)
  const audio = crearAudioWeb()
  let campo: HTMLInputElement | undefined = $state()
  let pin = $state('')
  let error = $state<string | null>(untrack(() => errorInicial?.mensaje ?? null))
  /** `pin_bloqueado`: queda el mensaje y solo se puede cerrar (RN-21; revisión F4 de T-DIS-06). */
  let bloqueadoLocal = $state(untrack(() => errorInicial?.bloqueado === true))
  let hastaLocal = $state<Date | null>(untrack(() => errorInicial?.hasta ?? null))
  const hasta = $derived(hastaLocal ?? bloqueadoInicial)
  const bloqueado = $derived(bloqueadoLocal || hasta !== null)
  const puntos = $derived(puntosPin(pin))

  // RN-15: una ráfaga del lector que llegó a escribir en el campo se deshace (lectorDom dispara 'input').
  const guarda = crearGuardaRafaga<{ pin: string; error: string | null }>({
    capturar: () => ({ pin, error }),
    aplicar: (p) => {
      pin = p.pin
      error = p.error
    },
    esDeRafaga,
  })

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    campo?.focus()
    return () => {
      if (previo?.isConnected && (document.activeElement === document.body || document.activeElement === null)) previo.focus()
    }
  })

  function alEditar(ev: Event): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (guarda.restaurarSi(ev, (p) => valor === p.pin)) return
    if (bloqueado) {
      if (campo) campo.value = pin
      return
    }
    pin = pinDesdeTexto(valor)
    error = null
    if (campo && campo.value !== pin) campo.value = pin
  }

  function alTecla(t: TeclaPin): void {
    if (enviando || bloqueado) return
    pin = aplicarTeclaPin(pin, t)
    error = null
    campo?.focus()
  }

  function mensaje(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  function fallar(texto: string, bloquear = false, hastaBloqueo: Date | null = null): void {
    audio.error()
    error = bloquear && formatoAlmacen ? 'Demasiados intentos.' : texto
    if (bloquear) {
      bloqueadoLocal = true
      // El 429 llega por el pedido del modal que abrió la ventana (sin `hasta`): se usa el respaldo del operador.
      hastaBloqueo = hastaTrasErrorPin(true, hastaBloqueo, operador.estado.bloqueoPinHasta, Date.now())
    }
    if (hastaBloqueo !== null) hastaLocal = hastaBloqueo
    pin = ''
    campo?.focus()
  }

  /** Aceptar / Enter. */
  let ocupado = false
  export async function confirmar(): Promise<void> {
    if (enviando || ocupado) return
    if (bloqueado) {
      audio.error()
      return
    }
    if (!pinListo(pin)) {
      fallar(pin === '' ? 'Ingresá el PIN del Dueño.' : 'El PIN tiene de 4 a 8 números.')
      return
    }
    ocupado = true
    onEnviandoChange(true)
    error = null
    try {
      const r = await pedido.enviar(pin)
      if ('errorPin' in r) {
        onEnviandoChange(false)
        fallar(r.errorPin, r.bloqueado === true, r.bloqueadoHasta ?? null)
        return
      }
      onEnviandoChange(false)
      pin = ''
      onTerminar()
    } catch (e) {
      onEnviandoChange(false)
      if (e instanceof ErrorApi && esErrorDePin(e.codigo)) {
        const r = errorPinDe(e.codigo, e.message)
        fallar(r.errorPin, r.bloqueado === true, r.bloqueado ? hastaDelBloqueo(e.reintentarEnSeg, operador.estado.bloqueoPinHasta, Date.now()) : null)
      } else fallar(mensaje(e))
    } finally {
      ocupado = false
    }
  }
</script>

<MarcoModal
  {titulo}
  onCerrar={onCancelar}
  tamano="h-[40em] max-w-[27.5em]"
  idTitulo="titulo-ventana-pin"
  testid="ventana-pin"
  testidCerrar="ventana-pin-cerrar"
  cerrarDeshabilitado={enviando}
  capa="encima"
  claseCuerpo="flex flex-col gap-[0.875em] px-[1.5em] py-[1.25em]"
>
  <div class="text-center leading-[normal]">
    {#if pedido.linea}
      <div class="text-[1.25em] font-bold tabular-nums" data-testid="ventana-pin-linea">{pedido.linea}</div>
    {:else}
      {#if pedido.para}<div class="nota-modal">{pedido.para}</div>{/if}
      <div class="text-[1.25em] font-bold" data-testid="ventana-pin-que">{pedido.que}</div>
    {/if}
  </div>

  <div class="relative flex justify-center gap-[1em] py-[0.5em]">
    {#each puntos as lleno, i (i)}
      <span
        aria-hidden="true"
        class="h-[1.25em] w-[1.25em] rounded-full {lleno ? 'bg-marca' : 'border-2 border-punto-vacio'}"
        data-lleno={lleno}
      ></span>
    {/each}
    <input
      bind:this={campo}
      value={pin}
      oninput={alEditar}
      onkeydown={(ev) => guarda.alTeclear(ev)}
      aria-label={etiquetaCampo}
      aria-describedby={error ? 'ventana-pin-error' : undefined}
      data-testid="ventana-pin-campo"
      class="sin-aro absolute inset-0 h-full w-full cursor-default opacity-0"
      type="password"
      inputmode="numeric"
      autocomplete="off"
      maxlength="8"
      readonly={enviando || bloqueado}
      disabled={bloqueado && formatoAlmacen}
    />
  </div>

  {#if bloqueado && formatoAlmacen}
    <div
      id="ventana-pin-error"
      role="alert"
      class="flex h-[3.25em] shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-aviso-borde bg-aviso-fondo pl-[0.75em] pr-[1em] text-aviso-texto"
    >
      <span aria-hidden="true" class="flex size-[1.75em] shrink-0 items-center justify-center rounded-full bg-aviso font-black text-white">!</span>
      <span class="min-w-0 flex-1 text-[0.9375em] font-bold">{error ?? 'Demasiados intentos.'}</span>
    </div>
  {:else if error}
    <p id="ventana-pin-error" class="text-center {formatoAlmacen ? 'text-[0.875em]' : 'text-[0.9375em]'} font-semibold text-error" role="alert">{formatoAlmacen ? '✕ ' : ''}{error}</p>
  {:else if aviso}
    <p class="nota-modal text-center" role="status" data-testid="ventana-pin-aviso">{aviso}</p>
  {/if}

  <TecladoNumerico teclas={TECLAS_PIN} onTecla={alTecla} deshabilitado={enviando || bloqueado} testid="ventana-pin-teclado" variante="pin" />

  {#snippet pie()}
    {#if secundario}
      <button
        type="button"
        tabindex="-1"
        class="boton-secundario !h-[3.75em] !rounded-[0.75em] !px-[1.125em] shrink-0"
        data-testid="ventana-pin-secundario"
        disabled={enviando}
        onmousedown={(ev) => ev.preventDefault()}
        onclick={secundario.onClick}>{secundario.texto}</button
      >
    {/if}
    <button
      type="button"
      tabindex="-1"
      class="boton-primario {secundario ? 'min-w-0 flex-1 !px-[0.6em]' : 'w-full'} {bloqueado && formatoAlmacen ? '!bg-superficie-2 !h-[3.3333em] !px-[0.6667em] !text-[1.125em] !text-tinta-3 !opacity-100' : ''}"
      data-testid="ventana-pin-aceptar"
      disabled={enviando || bloqueado}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => void confirmar()}>{enviando ? 'Verificando…' : bloqueado && formatoAlmacen && hasta ? `Bloqueado hasta ${horaBloqueo(hasta)}` : 'Aceptar'}</button
    >
  {/snippet}
</MarcoModal>
