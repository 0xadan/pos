<script lang="ts">
  // Modo de impresión del ticket (RF-47); rige en el cobro siguiente. T-PC1-24.
  import { untrack } from 'svelte'
  import type { Seccion } from '../../lib/configuracionApi'
  import { CLASE_BOTON, CLASE_CAMPO, CLASE_SECCION, CLASE_TITULO, mensajeDe, type GuardarSeccion } from './comun'
  import Resultado from './Resultado.svelte'

  let { flags, guardar }: { flags: Seccion; guardar: GuardarSeccion } = $props()

  let modo = $state(untrack(() => flags.valores.impresion_modo as string))
  let porDefecto = $state(untrack(() => flags.valores.impresion_default as string))
  let estado = $state('')
  let error = $state('')

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    try {
      estado = await guardar('flags', { impresion_modo: modo, impresion_default: porDefecto })
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<section class={CLASE_SECCION} aria-label="Impresión">
  <h2 class={CLASE_TITULO}>Impresión</h2>
  <div class="mt-3 grid gap-3 md:grid-cols-2">
    <label class="block font-medium text-slate-700">
      Modo de impresión
      <select class={CLASE_CAMPO} bind:value={modo}>
        <option value="preguntar">preguntar</option>
        <option value="siempre">siempre</option>
        <option value="nunca">nunca</option>
      </select>
    </label>
    <label class="block font-medium text-slate-700">
      Si pregunta, Enter hace
      <select class={CLASE_CAMPO} bind:value={porDefecto}>
        <option value="imprimir">imprimir</option>
        <option value="no_imprimir">no imprimir</option>
      </select>
    </label>
  </div>
  <button type="button" class="mt-4 {CLASE_BOTON}" onclick={() => void alGuardar()}>Guardar</button>
  <Resultado {estado} {error} />
</section>
