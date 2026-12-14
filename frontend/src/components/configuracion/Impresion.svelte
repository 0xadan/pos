<script lang="ts">
  // Modo de impresión del ticket (RF-47); rige en el cobro siguiente. T-PC1-24.
  // T-DIS-06: boceto ConfigImpresion; los select de 2 y 3 valores pasan a chips (LEEME-2, decisión 4).
  import { untrack } from 'svelte'
  import type { Seccion } from '../../lib/configuracionApi'
  import { CHIPS_IMPRESION_DEFAULT, CHIPS_IMPRESION_MODO } from '../../lib/configuracionVista'
  import Chips from '../gestion/Chips.svelte'
  import { CLASE_BOTON, CLASE_SECCION, mensajeDe, type GuardarSeccion } from './comun'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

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

<SeccionConfig titulo="Impresión" descripcion="Cuándo sale el ticket al confirmar una venta.">
  {#snippet accion()}
    <button type="button" class={CLASE_BOTON} onclick={() => void alGuardar()}>Guardar · PIN</button>
  {/snippet}
  {#snippet avisos()}<Resultado {estado} {error} />{/snippet}
  <div class="{CLASE_SECCION} shrink-0 gap-[1.25em]">
    <div>
      <span class="etiqueta-campo mb-[0.6154em]">Modo de impresión</span>
      <Chips anchoMinimo opciones={CHIPS_IMPRESION_MODO} elegido={modo} onElegir={(id) => (modo = id)} etiqueta="Modo de impresión" testid="chips-impresion-modo" />
    </div>
    <div>
      <span class="etiqueta-campo mb-[0.6154em]">Si pregunta, Enter hace</span>
      <Chips anchoMinimo
        opciones={CHIPS_IMPRESION_DEFAULT}
        elegido={porDefecto}
        onElegir={(id) => (porDefecto = id)}
        etiqueta="Si pregunta, Enter hace"
        testid="chips-impresion-default"
      />
    </div>
  </div>
</SeccionConfig>
