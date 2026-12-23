<script lang="ts">
  // Cambio del PIN del Dueño (RF-26, RNF-04). El PIN no se guarda. T-PC1-24.
  // T-DIS-06: boceto ConfigPin (tres campos de 52, error debajo, «Cambiar PIN» arriba a la derecha).
  import type { ClienteConfiguracion } from '../../lib/configuracionApi'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import { CLASE_BOTON, CLASE_SECCION, mensajeDe } from './comun'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let { cliente }: { cliente: ClienteConfiguracion } = $props()

  let actual = $state('')
  let nuevo = $state('')
  let repetido = $state('')
  let enviando = $state(false)
  let estado = $state('')
  // Validación de la pantalla: debajo de los campos (boceto ConfigPin); lo que responde el backend, como aviso.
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
</script>

<SeccionConfig titulo="PIN del Dueño" descripcion="El PIN que piden las acciones del Dueño.">
  {#snippet accion()}
    <button type="submit" form="form-pin-dueno" class={CLASE_BOTON} disabled={enviando}>Cambiar PIN</button>
  {/snippet}
  {#snippet avisos()}<Resultado {estado} error={errorServidor} />{/snippet}
  <form id="form-pin-dueno" class="{CLASE_SECCION} shrink-0" onsubmit={enviar}>
    <div class="grid grid-cols-3 gap-[0.875em]">
      <CampoGestion etiqueta="PIN actual" para="pin-actual">
        <input id="pin-actual" class="campo-gestion h-[2.6em] rounded-[0.5em] px-[0.7em] text-[1.25em] tracking-[0.3em]" type="password" inputmode="numeric" autocomplete="off" bind:value={actual} aria-invalid={campoMalo === 'actual' ? 'true' : undefined} />
      </CampoGestion>
      <CampoGestion etiqueta="PIN nuevo" para="pin-nuevo">
        <input id="pin-nuevo" class="campo-gestion h-[2.6em] rounded-[0.5em] px-[0.7em] text-[1.25em] tracking-[0.3em]" type="password" inputmode="numeric" autocomplete="off" bind:value={nuevo} aria-invalid={campoMalo === 'nuevo' ? 'true' : undefined} />
      </CampoGestion>
      <CampoGestion etiqueta="Repetí el PIN nuevo" para="pin-repetido">
        <input id="pin-repetido" class="campo-gestion h-[2.6em] rounded-[0.5em] px-[0.7em] text-[1.25em] tracking-[0.3em]" type="password" inputmode="numeric" autocomplete="off" bind:value={repetido} aria-invalid={campoMalo === 'repetido' ? 'true' : undefined} />
      </CampoGestion>
    </div>
    {#if error}
      <p class="m-0 text-[0.875em] font-semibold text-error" role="alert">✕ {error}</p>
    {/if}
  </form>
</SeccionConfig>
