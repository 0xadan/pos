<script lang="ts">
  // Ancho del papel y pin del cajón (impresora.json, RF-39). T-PC1-24.
  // T-DIS-06: boceto ConfigImpresora; los dos select de 2 valores pasan a chips (LEEME-2, decisión 4).
  import { untrack } from 'svelte'
  import type { Seccion } from '../../lib/configuracionApi'
  import { CHIPS_COLUMNAS, CHIPS_PIN_CAJON } from '../../lib/configuracionVista'
  import Chips from '../gestion/Chips.svelte'
  import { CLASE_BOTON, CLASE_SECCION, mensajeDe, type GuardarSeccion } from './comun'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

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

<SeccionConfig titulo="Impresora" descripcion="La impresora térmica de la caja. El cajón se abre a través de ella.">
  {#snippet accion()}
    <button type="button" class={CLASE_BOTON} onclick={() => void alGuardar()}>Guardar · PIN</button>
  {/snippet}
  {#snippet avisos()}<Resultado {estado} {error} />{/snippet}
  <div class="{CLASE_SECCION} shrink-0 gap-[1.25em]">
    <div>
      <span class="etiqueta-campo mb-[0.6154em]" id="impresora-columnas">Columnas</span>
      <Chips anchoMinimo opciones={CHIPS_COLUMNAS} elegido={String(columnas)} onElegir={(id) => (columnas = Number(id))} etiqueta="Columnas" testid="chips-columnas" />
      <p class="m-0 mt-[0.5714em] text-[0.875em] text-tinta-2">Letras por renglón del ticket.</p>
    </div>
    <div>
      <span class="etiqueta-campo mb-[0.6154em]" id="impresora-pin">Pin del cajón</span>
      <Chips anchoMinimo opciones={CHIPS_PIN_CAJON} elegido={String(pinCajon)} onElegir={(id) => (pinCajon = Number(id))} etiqueta="Pin del cajón" testid="chips-pin-cajon" />
      <p class="m-0 mt-[0.5714em] text-[0.875em] text-tinta-2">Si el cajón no abre, probá con el otro.</p>
    </div>
  </div>
</SeccionConfig>
