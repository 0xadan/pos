<script lang="ts">
  // Cambio del PIN del Dueño (RF-26, RNF-04). El PIN no se guarda. T-PC1-24.
  import type { ClienteConfiguracion } from '../../lib/configuracionApi'
  import { CLASE_BOTON, CLASE_CAMPO, CLASE_SECCION, CLASE_TITULO, mensajeDe } from './comun'
  import Resultado from './Resultado.svelte'

  let { cliente }: { cliente: ClienteConfiguracion } = $props()

  let actual = $state('')
  let nuevo = $state('')
  let repetido = $state('')
  let enviando = $state(false)
  let estado = $state('')
  let error = $state('')

  async function enviar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (enviando) return
    estado = ''
    error = ''
    if (actual === '' || nuevo === '') {
      error = 'Completá los tres campos.'
      return
    }
    if (nuevo !== repetido) {
      error = 'Los PIN nuevos no coinciden.'
      return
    }
    enviando = true
    try {
      await cliente.cambiarPin(actual, nuevo)
      actual = nuevo = repetido = ''
      estado = 'PIN cambiado.'
    } catch (e) {
      error = mensajeDe(e)
    } finally {
      enviando = false
    }
  }
</script>

<section class={CLASE_SECCION} aria-label="PIN del Dueño">
  <h2 class={CLASE_TITULO}>PIN del Dueño</h2>
  <form onsubmit={enviar}>
    <div class="mt-3 grid gap-3 md:grid-cols-3">
      <label class="block font-medium text-slate-700">
        PIN actual
        <input class={CLASE_CAMPO} type="password" inputmode="numeric" autocomplete="off" bind:value={actual} />
      </label>
      <label class="block font-medium text-slate-700">
        PIN nuevo
        <input class={CLASE_CAMPO} type="password" inputmode="numeric" autocomplete="off" bind:value={nuevo} />
      </label>
      <label class="block font-medium text-slate-700">
        Repetí el PIN nuevo
        <input class={CLASE_CAMPO} type="password" inputmode="numeric" autocomplete="off" bind:value={repetido} />
      </label>
    </div>
    <button type="submit" class="mt-4 {CLASE_BOTON}" disabled={enviando}>Cambiar PIN</button>
  </form>
  <Resultado {estado} {error} />
</section>
