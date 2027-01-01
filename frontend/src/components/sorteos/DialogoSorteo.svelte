<script lang="ts">
  // Ventana de una acción del sorteo (láminas P-Sorteo-{elegir-*,suspender,reanudar,retirar,reimprimir-pin}): los
  // renglones, la consecuencia, el motivo si hace falta y el PIN. Solo junta los datos; los manda quien la abre.
  import { tick, untrack } from 'svelte'
  import type { Dialogo } from '../../lib/sorteosDialogos'
  import { errorMotivo } from '../../lib/sorteosDialogos'
  import { pasoPinAlConfirmar } from '../../lib/ventanaPin'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import ErrorCampo from '../base/ErrorCampo.svelte'
  import type { NombreIcono } from '../base/iconos'
  import PinEnVentana from '../base/PinEnVentana.svelte'
  import Ventana from '../base/Ventana.svelte'
  import Renglones from './Renglones.svelte'

  interface Props {
    dialogo: Dialogo
    pedirPin: boolean
    conMotivo?: boolean
    icono?: NombreIcono
    /** Lo que contestó el servidor, fuera del PIN. */
    error?: string | null
    errorPin?: { mensaje: string; bloqueado?: boolean } | null
    ocupado?: boolean
    /** El PIN va vacío si no se pide. */
    onConfirmar: (pin: string, motivo: string) => void
    onCerrar: () => void
  }
  let { dialogo, pedirPin, conMotivo = false, icono, error = null, errorPin = null, ocupado = false, onConfirmar, onCerrar }: Props = $props()

  let pin = $state('')
  let motivo = $state('')
  let faltaPin = $state<string | null>(null)
  let faltaMotivo = $state<string | null>(null)
  let campoPin = $state<HTMLInputElement>()
  let campoMotivo = $state<HTMLInputElement>()

  /** El rechazo que ya se dejó de mostrar porque se volvió a escribir. */
  let apagado = $state.raw<Props['errorPin']>(null)
  const rechazo = $derived(errorPin === apagado ? null : (errorPin?.mensaje ?? null))

  // El error del PIN se va al escribir (no al vaciarlo tras el rechazo).
  $effect(() => {
    if (pin === '') return
    untrack(() => {
      faltaPin = null
      apagado = errorPin
    })
  })

  // Un PIN rechazado deja el campo vacío y con el foco.
  $effect(() => {
    if (errorPin === null) return
    untrack(() => (pin = ''))
    void tick().then(() => campoPin?.focus())
  })

  const partes = $derived.by(() => {
    const r = dialogo.resaltar
    const i = r ? dialogo.texto.indexOf(r) : -1
    return r && i >= 0 ? [dialogo.texto.slice(0, i), r, dialogo.texto.slice(i + r.length)] : [dialogo.texto, '', '']
  })

  function confirmar(desdeOtroCampo = false): void {
    if (ocupado || errorPin?.bloqueado) return
    faltaMotivo = conMotivo ? errorMotivo(motivo) : null
    if (faltaMotivo !== null) {
      campoMotivo?.focus()
      return
    }
    if (pedirPin) {
      const paso = pasoPinAlConfirmar(pin, !desdeOtroCampo)
      if (paso !== 'listo') {
        faltaPin = paso === 'error' ? 'Ingresá el PIN del Dueño.' : null
        campoPin?.focus()
        return
      }
    }
    faltaPin = null
    onConfirmar(pedirPin ? pin : '', motivo.trim())
  }
</script>

<Ventana titulo={dialogo.titulo} tamano="max-w-120" {onCerrar} cerrarDeshabilitado={ocupado}>
  {#if dialogo.filas.length > 0}<Renglones filas={dialogo.filas} total={dialogo.filas.length > 2} />{/if}
  {#if dialogo.texto}
    <p class="m-0">{partes[0]}<b>{partes[1]}</b>{partes[2]}</p>
  {/if}
  {#if conMotivo}
    <Campo
      rotulo="Motivo"
      data-testid="sorteo-motivo"
      bind:value={motivo}
      bind:elemento={campoMotivo}
      error={faltaMotivo}
      onkeydown={(ev) => {
        if (ev.key !== 'Enter') return
        ev.preventDefault()
        confirmar(true)
      }}
    />
  {/if}
  {#if error}<ErrorCampo detalle>{error}</ErrorCampo>{/if}
  {#if pedirPin && dialogo.lineaPin !== null}
    <div class="flex flex-col gap-1.5">
      <PinEnVentana
        bind:value={pin}
        bind:elemento={campoPin}
        texto={dialogo.lineaPin}
        error={rechazo ?? faltaPin}
        onRestaurar={(e) => {
          // Una ráfaga del lector no cuenta como escribir: vuelve el error.
          apagado = null
          if (errorPin === null) faltaPin = e
        }}
        data-testid="sorteo-pin"
        disabled={ocupado || errorPin?.bloqueado}
        onEnter={() => confirmar()}
      />
    </div>
  {/if}
  {#snippet pie()}
    <Boton disabled={ocupado} data-foco-inicial={!conMotivo && !pedirPin ? '' : undefined} onclick={onCerrar}>{dialogo.volver}</Boton>
    <Boton variante="principal" {icono} {ocupado} disabled={errorPin?.bloqueado} data-testid="dialogo-confirmar" onclick={() => confirmar()}>{dialogo.boton}</Boton>
  {/snippet}
</Ventana>
