<script lang="ts">
  // Encabezado del ticket (comercio.json); un dato vacío no se imprime. T-PC1-24.
  import { untrack } from 'svelte'
  import type { Seccion } from '../../lib/configuracionApi'
  import { CLASE_BOTON, CLASE_CAMPO, CLASE_SECCION, CLASE_TITULO, mensajeDe, type GuardarSeccion } from './comun'
  import Resultado from './Resultado.svelte'

  let { comercio, guardar }: { comercio: Seccion; guardar: GuardarSeccion } = $props()

  let b = $state(
    untrack(() => ({
      nombre_fantasia: comercio.valores.nombre_fantasia as string,
      direccion: comercio.valores.direccion as string,
      telefono: comercio.valores.telefono as string,
    })),
  )
  let estado = $state('')
  let error = $state('')

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    try {
      estado = await guardar('comercio', { ...b })
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<section class={CLASE_SECCION} aria-label="Datos del comercio">
  <h2 class={CLASE_TITULO}>Datos del comercio</h2>
  <div class="mt-3 grid gap-3 md:grid-cols-3">
    <label class="block font-medium text-slate-700">
      Nombre de fantasía
      <input class={CLASE_CAMPO} bind:value={b.nombre_fantasia} />
    </label>
    <label class="block font-medium text-slate-700">
      Dirección
      <input class={CLASE_CAMPO} bind:value={b.direccion} />
    </label>
    <label class="block font-medium text-slate-700">
      Teléfono
      <input class={CLASE_CAMPO} bind:value={b.telefono} />
    </label>
  </div>
  <button type="button" class="mt-4 {CLASE_BOTON}" onclick={() => void alGuardar()}>Guardar</button>
  <Resultado {estado} {error} />
</section>
