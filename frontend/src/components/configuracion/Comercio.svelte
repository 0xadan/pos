<script lang="ts">
  // Encabezado del ticket (comercio.json); un dato vacío no se imprime. T-PC1-24.
  // T-DIS-06: boceto ConfigComercio (campos de 52, «Guardar · PIN» arriba a la derecha).
  import { untrack } from 'svelte'
  import type { Seccion } from '../../lib/configuracionApi'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import { CLASE_BOTON, CLASE_SECCION, mensajeDe, type GuardarSeccion } from './comun'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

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

<SeccionConfig titulo="Comercio" region="Datos del comercio" descripcion="Salen en el encabezado del ticket. Un dato vacío no se imprime.">
  {#snippet accion()}
    <button type="button" class={CLASE_BOTON} onclick={() => void alGuardar()}>Guardar · PIN</button>
  {/snippet}
  {#snippet avisos()}<Resultado {estado} {error} />{/snippet}
  <div class="{CLASE_SECCION} shrink-0">
    <CampoGestion etiqueta="Nombre de fantasía" para="comercio-nombre">
      <input id="comercio-nombre" class="campo-gestion" bind:value={b.nombre_fantasia} />
    </CampoGestion>
    <div class="grid grid-cols-2 gap-[0.875em]">
      <CampoGestion etiqueta="Dirección" para="comercio-direccion">
        <input id="comercio-direccion" class="campo-gestion" bind:value={b.direccion} />
      </CampoGestion>
      <CampoGestion etiqueta="Teléfono" para="comercio-telefono">
        <input id="comercio-telefono" class="campo-gestion" bind:value={b.telefono} />
      </CampoGestion>
    </div>
  </div>
</SeccionConfig>
