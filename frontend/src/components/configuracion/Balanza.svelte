<script lang="ts">
  // Balanza (10.4, ADR 0025): carpeta/archivo de PLU editable con PIN (RN-21);
  // formato de PLU y etiquetas EAN solo lectura. T-PC4-01, tanda 3.
  import { untrack } from 'svelte'
  import type { Seccion } from '../../lib/configuracionApi'
  import { CLASE_BOTON, CLASE_CAMPO, CLASE_SECCION, CLASE_TITULO, mensajeDe, type GuardarSeccion } from './comun'
  import Resultado from './Resultado.svelte'

  let { balanza, flags, guardar }: { balanza: Seccion; flags: Seccion; guardar: GuardarSeccion } = $props()

  let archivo = $state(untrack(() => String(balanza.valores.archivo_plu ?? '')))
  let estado = $state('')
  let error = $state('')

  const formato = $derived(String(balanza.valores.formato_plu ?? ''))
  const ean = $derived(flags.valores.balanza_ean as { prefijos?: string[]; valor?: string } | undefined)
  const resumenEan = $derived(
    ean === undefined
      ? ''
      : `Prefijos ${(ean.prefijos ?? []).join(', ')}; la etiqueta trae el ${ean.valor === 'peso' ? 'peso' : 'importe'}.`,
  )

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    try {
      estado = await guardar('balanza', { archivo_plu: archivo.trim() })
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<section class={CLASE_SECCION} aria-label="Balanza">
  <h2 class={CLASE_TITULO}>Balanza</h2>
  <p class="mt-1 text-sm text-slate-600">Dónde se escribe el archivo de PLU que lee el software de la balanza. Al guardar te pide el PIN. Se aplica al instante.</p>
  <div class="mt-3 max-w-xl">
    <label class="block font-medium text-slate-700">
      Archivo de PLU de la balanza
      <input
        class={CLASE_CAMPO}
        data-testid="balanza-archivo-plu"
        placeholder="/var/lib/pos/balanza/plu.csv"
        bind:value={archivo}
      />
    </label>
    <p class="mt-1 text-sm text-slate-500">Ruta completa. Vacío usa la carpeta por defecto.</p>
  </div>
  <dl class="mt-3 text-sm text-slate-700">
    <div class="flex gap-2">
      <dt class="font-medium">Formato de PLU:</dt>
      <dd data-testid="balanza-formato-plu">{formato}</dd>
    </div>
    <div class="flex gap-2">
      <dt class="font-medium">Etiquetas de la balanza:</dt>
      <dd data-testid="balanza-ean">{resumenEan}</dd>
    </div>
  </dl>
  <button type="button" data-testid="balanza-guardar" class="mt-4 {CLASE_BOTON}" onclick={() => void alGuardar()}>Guardar</button>
  <Resultado {estado} {error} />
</section>
