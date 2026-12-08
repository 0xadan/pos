<script lang="ts">
  // Ancho del papel y pin del cajón (impresora.json, RF-39). T-PC1-24.
  import { untrack } from 'svelte'
  import type { Seccion } from '../../lib/configuracionApi'
  import { CLASE_BOTON, CLASE_CAMPO, CLASE_SECCION, CLASE_TITULO, mensajeDe, type GuardarSeccion } from './comun'
  import Resultado from './Resultado.svelte'

  let { impresora, guardar }: { impresora: Seccion; guardar: GuardarSeccion } = $props()

  let columnas = $state(untrack(() => impresora.valores.columnas as number))
  let pinCajon = $state(untrack(() => impresora.valores.cajon_pin as number))
  let estado = $state('')
  let error = $state('')

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    try {
      estado = await guardar('impresora', { columnas, cajon_pin: pinCajon })
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<section class={CLASE_SECCION} aria-label="Impresora">
  <h2 class={CLASE_TITULO}>Impresora</h2>
  <div class="mt-3 grid gap-3 md:grid-cols-2">
    <label class="block font-medium text-slate-700">
      Columnas
      <select class={CLASE_CAMPO} bind:value={columnas}>
        <option value={42}>42</option>
        <option value={48}>48</option>
      </select>
    </label>
    <label class="block font-medium text-slate-700">
      Pin del cajón
      <select class={CLASE_CAMPO} bind:value={pinCajon}>
        <option value={2}>2</option>
        <option value={5}>5</option>
      </select>
    </label>
  </div>
  <button type="button" class="mt-4 {CLASE_BOTON}" onclick={() => void alGuardar()}>Guardar</button>
  <Resultado {estado} {error} />
</section>
