<script lang="ts">
  // Cambio del PIN del Dueño (RF-26, RNF-04). El PIN no se guarda. T-PC1-24. Panel con tres campos enmascarados.
  import type { ClienteConfiguracion } from '../../lib/configuracionApi'
  import { pinDesdeTexto } from '../../lib/ventanaPin'
  import Boton from '../base/Boton.svelte'
  import CampoPin from '../base/CampoPin.svelte'
  import Icono from '../base/Icono.svelte'
  import Panel from '../base/Panel.svelte'
  import { mensajeDe } from './comun'
  import PinOlvidado from './PinOlvidado.svelte'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let { cliente }: { cliente: ClienteConfiguracion } = $props()

  let actual = $state('')
  let nuevo = $state('')
  let repetido = $state('')
  let enviando = $state(false)
  let olvidado = $state(false)
  let estado = $state('')
  // Validación de la pantalla: debajo de los campos; lo que responde el backend, como aviso.
  let error = $state('')
  let errorServidor = $state('')
  let campoMalo = $state<'actual' | 'nuevo' | 'repetido' | null>(null)

  async function enviar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (enviando) return
    estado = ''
    error = ''
    errorServidor = ''
    campoMalo = null
    if (actual === '' || nuevo === '') {
      error = 'Completá los tres campos.'
      campoMalo = actual === '' ? 'actual' : 'nuevo'
      return
    }
    if (!/^\d{4,8}$/.test(nuevo)) {
      error = 'El PIN nuevo tiene que tener de 4 a 8 números.'
      campoMalo = 'nuevo'
      return
    }
    if (nuevo !== repetido) {
      error = 'Los PIN nuevos no coinciden.'
      campoMalo = 'repetido'
      return
    }
    enviando = true
    try {
      await cliente.cambiarPin(actual, nuevo)
      actual = nuevo = repetido = ''
      estado = 'PIN cambiado.'
    } catch (e) {
      // Ningún PIN queda escrito en pantalla después de un error.
      actual = nuevo = repetido = ''
      errorServidor = mensajeDe(e)
    } finally {
      enviando = false
    }
  }

  const poner = (ev: Event & { currentTarget: HTMLInputElement }): string => (ev.currentTarget.value = pinDesdeTexto(ev.currentTarget.value))
  const CLASE = 'h-10! w-42.5! text-titular!'
</script>

<SeccionConfig titulo="PIN del Dueño">
  {#snippet accion()}
    <Boton variante="principal" tamano="encabezado" icono="listo" type="submit" form="form-pin-dueno" disabled={enviando}>Cambiar PIN</Boton>
  {/snippet}
  {#snippet avisos()}<Resultado {estado} error={errorServidor} />{/snippet}
  <Panel titulo="El PIN que piden las acciones del Dueño" class="shrink-0">
    <form id="form-pin-dueno" class="flex flex-col gap-3" onsubmit={enviar}>
      <div class="flex flex-wrap gap-6">
        <label class="flex flex-col gap-0.75">
          <span class="text-minimo font-semibold text-tinta-suave">PIN actual</span>
          <CampoPin etiqueta="PIN actual" class="{CLASE} {campoMalo === 'actual' ? 'border-error!' : ''}" aria-invalid={campoMalo === 'actual' ? 'true' : undefined} value={actual} oninput={(ev) => (actual = poner(ev))} />
        </label>
        <label class="flex flex-col gap-0.75">
          <span class="text-minimo font-semibold text-tinta-suave">PIN nuevo</span>
          <CampoPin etiqueta="PIN nuevo" class="{CLASE} {campoMalo === 'nuevo' ? 'border-error!' : ''}" aria-invalid={campoMalo === 'nuevo' ? 'true' : undefined} value={nuevo} oninput={(ev) => (nuevo = poner(ev))} />
        </label>
        <label class="flex flex-col gap-0.75">
          <span class="text-minimo font-semibold text-tinta-suave">Repetí el PIN nuevo</span>
          <CampoPin etiqueta="Repetí el PIN nuevo" class="{CLASE} {campoMalo === 'repetido' ? 'border-error!' : ''}" aria-invalid={campoMalo === 'repetido' ? 'true' : undefined} value={repetido} oninput={(ev) => (repetido = poner(ev))} />
        </label>
      </div>
      {#if error}
        <p class="m-0 flex items-center gap-1 text-detalle font-semibold text-error" role="alert"><Icono nombre="atencion" tamano={14} />{error}</p>
      {:else}
        <p class="m-0 text-detalle text-tinta-suave">De 4 a 8 números.</p>
      {/if}
      <Boton variante="fantasma" tamano="chico" class="-ml-3 self-start" data-testid="pin-olvidado" onclick={() => (olvidado = true)}>¿Olvidaste el PIN?</Boton>
    </form>
  </Panel>
</SeccionConfig>

{#if olvidado}<PinOlvidado onCerrar={() => (olvidado = false)} />{/if}
