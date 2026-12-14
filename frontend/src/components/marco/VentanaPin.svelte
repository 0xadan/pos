<script lang="ts">
  // Ventanita del PIN del Dueño (T-DIS-04 tanda 0, decisión 3; lienzo PIN 440×640; RN-21, RN-15, ADR 0006).
  // Encima del modal que la pidió (capa 'encima'). Junta de 4 a 8 dígitos con el teclado en pantalla o el físico
  // y se los entrega a `pedido.enviar` (stores/ventanaPin): la validación y la auditoría siguen en el backend, en
  // el mismo pedido de siempre. Sin eco: un `input type="password"` real, invisible, tapa los puntos y tiene el
  // foco (así anda el teclado físico, `getByLabel('PIN del Dueño')` y la guarda de ráfaga). Nada se envía solo:
  // «Aceptar» o Enter (Enter llega por teclado/caja.ts → `confirmar`). Esc / ✕ cierran solo la ventanita.
  // Con `pin_bloqueado` quedan el mensaje y la ✕: «Aceptar», el teclado y el campo se deshabilitan.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { crearAudioWeb } from '../../lib/audio'
  import { crearGuardaRafaga } from '../../lib/rafaga'
  import { TECLAS_PIN, type TeclaPin } from '../../lib/tecladoNumerico'
  import { aplicarTeclaPin, errorPinDe, esErrorDePin, pinDesdeTexto, pinListo, puntosPin } from '../../lib/ventanaPin'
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
  }
  let { pedido, onEnviandoChange, onTerminar, onCancelar, enviando = false, aviso = '' }: Props = $props()

  const audio = crearAudioWeb()
  let campo: HTMLInputElement | undefined = $state()
  let pin = $state('')
  let error = $state<string | null>(null)
  /** `pin_bloqueado`: queda el mensaje y solo se puede cerrar (RN-21; revisión F4 de T-DIS-06). */
  let bloqueado = $state(false)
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

  function fallar(texto: string, bloquear = false): void {
    audio.error()
    error = texto
    if (bloquear) bloqueado = true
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
        fallar(r.errorPin, r.bloqueado === true)
        return
      }
      onEnviandoChange(false)
      pin = ''
      onTerminar()
    } catch (e) {
      onEnviandoChange(false)
      if (e instanceof ErrorApi && esErrorDePin(e.codigo)) {
        const r = errorPinDe(e.codigo, e.message)
        fallar(r.errorPin, r.bloqueado === true)
      } else fallar(mensaje(e))
    } finally {
      ocupado = false
    }
  }
</script>

<MarcoModal
  titulo="PIN del Dueño"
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
    <div class="nota-modal">{pedido.para}</div>
    <div class="text-[1.25em] font-bold" data-testid="ventana-pin-que">{pedido.que}</div>
  </div>

  <div class="relative flex justify-center gap-[1em] py-[0.5em]">
    {#each puntos as lleno, i (i)}
      <span
        aria-hidden="true"
        class="h-[1.25em] w-[1.25em] rounded-full {lleno ? 'bg-tinta' : 'border-2 border-punto-vacio'}"
        data-lleno={lleno}
      ></span>
    {/each}
    <input
      bind:this={campo}
      value={pin}
      oninput={alEditar}
      onkeydown={(ev) => guarda.alTeclear(ev)}
      aria-label="PIN del Dueño"
      aria-describedby={error ? 'ventana-pin-error' : undefined}
      data-testid="ventana-pin-campo"
      class="sin-aro absolute inset-0 h-full w-full cursor-default opacity-0"
      type="password"
      inputmode="numeric"
      autocomplete="off"
      maxlength="8"
      readonly={enviando || bloqueado}
    />
  </div>

  {#if error}
    <p id="ventana-pin-error" class="text-center text-[0.9375em] font-semibold text-error" role="alert">{error}</p>
  {:else if aviso}
    <p class="nota-modal text-center" role="status" data-testid="ventana-pin-aviso">{aviso}</p>
  {/if}

  <TecladoNumerico teclas={TECLAS_PIN} onTecla={alTecla} deshabilitado={enviando || bloqueado} testid="ventana-pin-teclado" variante="pin" />

  {#snippet pie()}
    <button
      type="button"
      tabindex="-1"
      class="boton-primario w-full"
      data-testid="ventana-pin-aceptar"
      disabled={enviando || bloqueado}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => void confirmar()}>{enviando ? 'Verificando…' : 'Aceptar'}</button
    >
  {/snippet}
</MarcoModal>
