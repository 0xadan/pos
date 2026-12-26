<script lang="ts">
  // Ventana de una acción de cobros que pide el PIN del Dueño, con el PIN dentro de la misma ventana
  // (I-Nota-de-credito-y-pausa; RF-81, RN-21, RN-15, ADR 0047/0048). El PIN viaja en el MISMO pedido (`accion`): la
  // validación y la auditoría siguen en el backend. Con el Dueño verificado no se pide el PIN: la ventana queda como
  // confirmación y manda `pin: ""`; si el backend contesta `pin_requerido`, aparece el campo. Una ráfaga del lector
  // dentro del campo se deshace.
  import { onMount, tick, untrack, type Snippet } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { crearAudioWeb } from '../../lib/audio'
  import { arrancarDirectoGestion, ejecutarConPin } from '../../lib/pinGestion'
  import { pinDirecto, pinListo, type ErrorPinInicial } from '../../lib/ventanaPin'
  import { operador } from '../../stores/operador.svelte'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import type { NombreIcono } from '../base/iconos'
  import PinEnVentana from '../base/PinEnVentana.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    titulo: string
    /** El verbo del botón. */
    verbo: string
    variante?: 'principal' | 'peligro'
    icono?: NombreIcono
    /** Por qué pide el PIN. */
    motivo: string
    tamano?: string
    accion: (pin: string) => Promise<unknown>
    /** Sin `hecho` ni `error`: se cerró sin terminar. */
    alTerminar: (r: { hecho: boolean; error?: unknown }) => void
    children: Snippet
    /** Entre el cuadro y el PIN. */
    antes?: Snippet
    /** Debajo del PIN. */
    despues?: Snippet
    testid?: string
    textoVolver?: string
    testidVolver?: string
    testidAceptar?: string
    /** Falta completar algo: el verbo queda apagado. */
    inhabilitado?: boolean
    onEnviando?: (v: boolean) => void
  }
  let { titulo, verbo, variante = 'principal', icono, motivo, tamano = 'max-w-125', accion, alTerminar, children, antes, despues, testid, textoVolver = 'Volver', testidVolver = 'ventana-pin-volver', testidAceptar = 'ventana-pin-aceptar', inhabilitado = false, onEnviando }: Props = $props()

  const audio = crearAudioWeb()
  let conCampo = $state(untrack(() => !pinDirecto(operador.operador)))
  let campo: HTMLInputElement | undefined = $state()
  let pin = $state('')
  let error = $state<string | null>(null)
  let bloqueado = $state(false)
  let enviando = $state(false)
  let terminado = false

  onMount(() => campo?.focus())
  $effect(() => {
    const v = enviando
    untrack(() => onEnviando?.(v))
  })

  export function enviar(): void {
    void confirmar()
  }

  function terminar(r: { hecho: boolean; error?: unknown }): void {
    if (terminado) return
    terminado = true
    alTerminar(r)
  }

  function fallar(texto: string, bloquear = false): void {
    audio.error()
    error = texto
    if (bloquear) bloqueado = true
    pin = ''
    void tick().then(() => campo?.focus())
  }

  async function confirmar(): Promise<void> {
    if (enviando || terminado) return
    if (inhabilitado) {
      audio.error()
      return
    }
    if (bloqueado) {
      audio.error()
      return
    }
    if (conCampo && !pinListo(pin)) {
      fallar(pin === '' ? 'Ingresá el PIN del Dueño.' : 'El PIN tiene de 4 a 8 números.')
      return
    }
    enviando = true
    error = null
    try {
      if (!conCampo) {
        let previo: ErrorPinInicial | null = null
        const r = await arrancarDirectoGestion(accion, () => operador.alPinRequerido(), (e) => (previo = e))
        if (r.tipo === 'ventana') {
          conCampo = true
          const p = previo as ErrorPinInicial | null
          if (p) fallar(p.mensaje, p.bloqueado === true)
          else void tick().then(() => campo?.focus())
        } else terminar(r.tipo === 'error' ? { hecho: false, error: r.error } : { hecho: true })
        return
      }
      const r = await ejecutarConPin(accion, pin)
      if (r.tipo === 'errorPin') fallar(r.mensaje, r.bloqueado === true)
      else terminar(r.tipo === 'error' ? { hecho: false, error: r.error } : { hecho: true })
    } catch (e) {
      fallar(e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO)
    } finally {
      enviando = false
    }
  }
</script>

<Ventana {titulo} onCerrar={() => terminar({ hecho: false })} cerrarDeshabilitado={enviando} {tamano} {testid} ariaCerrar="Volver">
  {@render children()}
  {@render antes?.()}

  {#if conCampo}
    <PinEnVentana
      texto={motivo}
      bind:elemento={campo}
      bind:value={() => pin, (v) => { if (v !== pin) error = null; pin = v }}
      {error}
      idError="cobros-pin-error"
      onRestaurar={(e) => (error = e)}
      onEnter={() => void confirmar()}
      data-testid="ventana-pin-campo"
      readonly={enviando || bloqueado}
    />
  {:else if error}
    <p id="cobros-pin-error" class="m-0 flex items-center gap-1 text-detalle font-semibold text-error" role="alert"><Icono nombre="atencion" tamano={14} />{error}</p>
  {/if}
  {@render despues?.()}

  {#snippet pie()}
    <Boton disabled={enviando} onclick={() => terminar({ hecho: false })} data-testid={testidVolver} data-foco-inicial={conCampo ? undefined : true}>{textoVolver}</Boton>
    <Boton variante={variante} {icono} disabled={enviando || bloqueado || inhabilitado} data-testid={testidAceptar} onclick={() => void confirmar()}>{enviando ? 'Un momento…' : verbo}</Boton>
  {/snippet}
</Ventana>
