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
  import { crearGuardaRafaga } from '../../lib/rafaga'
  import { pinDesdeTexto, pinDirecto, pinListo, type ErrorPinInicial } from '../../lib/ventanaPin'
  import { operador } from '../../stores/operador.svelte'
  import { esDeRafaga } from '../../teclado/lectorDom'
  import Boton from '../base/Boton.svelte'
  import CampoPin from '../base/CampoPin.svelte'
  import Icono from '../base/Icono.svelte'
  import type { NombreIcono } from '../base/iconos'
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
  }
  let { titulo, verbo, variante = 'principal', icono, motivo, tamano = 'max-w-125', accion, alTerminar, children, antes, despues, testid }: Props = $props()

  const audio = crearAudioWeb()
  let conCampo = $state(untrack(() => !pinDirecto(operador.operador)))
  let campo: HTMLInputElement | undefined = $state()
  let pin = $state('')
  let error = $state<string | null>(null)
  let bloqueado = $state(false)
  let enviando = $state(false)
  let terminado = false

  const guarda = crearGuardaRafaga<{ pin: string; error: string | null }>({
    capturar: () => ({ pin, error }),
    aplicar: (p) => {
      pin = p.pin
      error = p.error
    },
    esDeRafaga,
  })

  onMount(() => campo?.focus())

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

  function alEditar(ev: Event): void {
    const caja = ev.currentTarget as HTMLInputElement
    if (guarda.restaurarSi(ev, (p) => caja.value === p.pin)) return
    if (!bloqueado) {
      pin = pinDesdeTexto(caja.value)
      error = null
    }
    if (caja.value !== pin) caja.value = pin
  }
</script>

<Ventana {titulo} onCerrar={() => terminar({ hecho: false })} cerrarDeshabilitado={enviando} {tamano} {testid} ariaCerrar="Volver">
  {@render children()}
  {@render antes?.()}

  {#if conCampo}
    <div class="flex shrink-0 items-center gap-2.5 rounded-control border border-linea bg-fondo px-2.5 py-2">
      <Icono nombre="candado" tamano={17} class="text-tinta-suave" />
      <span class="min-w-0 flex-1 text-detalle text-tinta-suave">{motivo}</span>
      <CampoPin
        bind:elemento={campo}
        value={pin}
        oninput={alEditar}
        onkeydown={(ev) => {
          guarda.alTeclear(ev)
          if (ev.key === 'Enter') {
            ev.preventDefault()
            void confirmar()
          }
        }}
        data-testid="ventana-pin-campo"
        readonly={enviando || bloqueado}
        aria-describedby={error ? 'cobros-pin-error' : undefined}
      />
    </div>
  {/if}
  {#if error}
    <p id="cobros-pin-error" class="m-0 flex items-center gap-1 text-detalle font-semibold text-error" role="alert"><Icono nombre="atencion" tamano={14} />{error}</p>
  {/if}
  {@render despues?.()}

  {#snippet pie()}
    <Boton disabled={enviando} onclick={() => terminar({ hecho: false })} data-testid="ventana-pin-volver" data-foco-inicial={conCampo ? undefined : true}>Volver</Boton>
    <Boton variante={variante} {icono} disabled={enviando || bloqueado} data-testid="ventana-pin-aceptar" onclick={() => void confirmar()}>{enviando ? 'Un momento…' : verbo}</Boton>
  {/snippet}
</Ventana>
