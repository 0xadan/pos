<script lang="ts">
  // PIN del Dueño de las pantallas de gestión (T-DIS-06 tanda 0; relevamiento b.12; RN-21, RN-15). Adaptador:
  // conserva la interfaz de antes (`accion`, `alTerminar`, `aviso`) y muestra la ventanita de la caja
  // (base/VentanaPin: un solo campo). El PIN viaja en el MISMO pedido de la pantalla
  // (`accion`): la validación y la auditoría siguen en el backend. Error de PIN: queda abierta con el mensaje;
  // otro error: se cierra y lo recibe la pantalla. Enter acepta; Esc, Alt+V o ✕ cancelan (no mientras envía).
  // Dueño verificado (RN-21, plan §2): arranca en modo directo, sin pintarse, con `accion('')`; si vuelve `pin_requerido`
  // refresca el operador y recién ahí muestra la ventana. (La sección «PIN del Dueño» no pasa por acá.)
  // La lectura del lector la deshace la guarda de ráfaga de la ventanita; la pantalla avisa con `aviso`.
  import { onMount } from 'svelte'
  import { arrancarDirectoGestion, ejecutarConPin, MOTIVO_PIN_POR_DEFECTO, type MotivoPin } from '../../lib/pinGestion'
  import { pinDirecto, type ErrorPinInicial } from '../../lib/ventanaPin'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'
  import { operador } from '../../stores/operador.svelte'
  import type { PedidoPin } from '../../stores/ventanaPin.svelte'
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'
  import VentanaPin from '../base/VentanaPin.svelte'

  let {
    accion,
    alTerminar,
    aviso = '',
    motivo = MOTIVO_PIN_POR_DEFECTO,
    siempre = false,
    confirmar,
  }: {
    accion: (pin: string) => Promise<unknown>
    alTerminar: (r: { hecho: boolean; error?: unknown }) => void
    aviso?: string
    /** Para qué es («Para guardar» / «los datos del comercio»). */
    motivo?: MotivoPin
    /** Pide el PIN aunque el Dueño esté verificado (el backend lo exige siempre; T-PC6-14, frase del backup). */
    siempre?: boolean
    /**
     * Acción que no se deshace (nota de crédito, baja, desconectar…): con el Dueño ya verificado no aparece la ventana
     * del PIN, así que antes se pregunta con esta confirmación (foco en «Cancelar»). Sin verificar, la ventana del PIN
     * ya es el freno y dice para qué es.
     */
    confirmar?: { titulo: string; texto: string; boton: string; peligro?: boolean }
  } = $props()

  let enviando = $state(false)
  // Modo directo: hay pedido pero la ventanita no se pinta.
  // svelte-ignore state_referenced_locally
  let oculta = $state(!siempre && pinDirecto(operador.operador))
  // svelte-ignore state_referenced_locally
  let preguntando = $state(oculta && confirmar !== undefined)
  let errorInicial = $state.raw<ErrorPinInicial | null>(null)
  let ventana: { confirmar(): Promise<void> } | undefined = $state()
  // Error que no es de PIN: la ventanita se cierra y la pantalla lo recibe en `alTerminar`.
  let errorPendiente: { error: unknown } | null = null
  let terminado = false

  const pedido: PedidoPin = {
    get para() {
      return motivo.para
    },
    get que() {
      return motivo.que
    },
    enviar: async (pin) => {
      const r = await ejecutarConPin(accion, pin)
      if (r.tipo === 'errorPin') return r.bloqueado ? { errorPin: r.mensaje, bloqueado: true } : { errorPin: r.mensaje }
      if (r.tipo === 'error') errorPendiente = { error: r.error }
      return { listo: true }
    },
  }

  onMount(() => {
    if (!preguntando) arrancarDirecto()
  })

  function aceptarConfirmacion(): void {
    if (!preguntando || enviando) return
    arrancarDirecto()
  }

  function arrancarDirecto(): void {
    if (!oculta || enviando) return
    enviando = true
    void arrancarDirectoGestion(accion, () => operador.alPinRequerido(), (e) => (errorInicial = e)).then((r) => {
      enviando = false
      if (terminado) return
      preguntando = false
      if (r.tipo === 'ventana') oculta = false
      else {
        if (r.tipo === 'error') errorPendiente = { error: r.error }
        terminar()
      }
    })
  }

  function terminar(): void {
    if (terminado) return
    terminado = true
    const e = errorPendiente
    errorPendiente = null
    alTerminar(e ? { hecho: false, error: e.error } : { hecho: true })
  }

  function cancelar(): void {
    if (enviando || terminado) return
    terminado = true
    alTerminar({ hecho: false })
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || ev.isComposing) return
    if (preguntando) {
      // Enter lo resuelve el botón enfocado (arranca en «Cancelar»); acá solo Esc y la tecla de volver.
      if (esTeclaVolver(ev)) {
        usarTecla(ev)
        cancelar()
      }
      return
    }
    if (oculta) return
    if (ev.key === 'Enter') {
      ev.preventDefault()
      void ventana?.confirmar()
    } else if (esTeclaVolver(ev)) {
      usarTecla(ev)
      cancelar()
    }
  }
</script>

<svelte:window onkeydown={alTeclear} />

{#if preguntando && confirmar}
  <Ventana titulo={confirmar.titulo} onCerrar={cancelar} cerrarDeshabilitado={enviando} ariaCerrar="Cancelar" capa="encima" escCierra={false} testid="confirmar-accion">
    <p class="m-0 text-texto whitespace-pre-line" data-testid="confirmar-accion-texto">{confirmar.texto}</p>
    {#snippet pie()}
      <Boton data-foco-inicial data-testid="confirmar-accion-cancelar" disabled={enviando} onclick={cancelar}>Cancelar</Boton>
      <Boton variante={confirmar!.peligro ? 'peligro-lleno' : 'principal'} data-testid="confirmar-accion-aceptar" disabled={enviando} onclick={aceptarConfirmacion}
        >{enviando ? 'Un momento…' : confirmar!.boton}</Boton
      >
    {/snippet}
  </Ventana>
{:else if !oculta}
  <VentanaPin
    bind:this={ventana}
    {pedido}
    {enviando}
    {aviso}
    {errorInicial}
    onEnviandoChange={(v) => (enviando = v)}
    onTerminar={terminar}
    onCancelar={cancelar}
  />
{/if}
