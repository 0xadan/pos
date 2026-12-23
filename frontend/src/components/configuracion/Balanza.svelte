<script lang="ts">
  // Balanza (10.4, ADR 0025): carpeta/archivo de PLU editable con PIN (RN-21);
  // formato de PLU y etiquetas EAN solo lectura. T-PC4-01, tanda 3.
  // T-DIS-06: boceto ConfigBalanza (campo de 52 y recuadro de datos).
  import { untrack } from 'svelte'
  import type { Seccion } from '../../lib/configuracionApi'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import { CLASE_SECCION, mensajeDe, type GuardarSeccion } from './comun'
  import BotonGuardar from './BotonGuardar.svelte'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  // El formato de PLU, dicho como lo dice el Dueño (lienzo 00f4: «Genérica (la más común)»); uno desconocido se muestra tal cual.
  const tipoBalanza = (formato: string): string => (formato === 'generico-1' ? 'Genérica (la más común)' : formato)

  let { balanza, flags, guardar }: { balanza: Seccion; flags: Seccion; guardar: GuardarSeccion } = $props()

  let archivo = $state(untrack(() => String(balanza.valores.archivo_plu ?? '')))
  let estado = $state('')
  let error = $state('')

  const formato = $derived(String(balanza.valores.formato_plu ?? ''))
  const ean = $derived(flags.valores.balanza_ean as { prefijos?: string[]; valor?: string } | undefined)
  const resumenEan = $derived(
    ean === undefined
      ? ''
      : `Empiezan con ${(ean.prefijos ?? []).join(' o ')} y traen ${ean.valor === 'peso' ? 'el peso' : 'el importe'}.`,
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

<SeccionConfig titulo="Balanza" descripcion="Dónde se escribe el archivo de PLU que lee el software de la balanza. Se aplica al instante.">
  {#snippet accion()}
    <BotonGuardar testid="balanza-guardar" onclick={() => void alGuardar()} />
  {/snippet}
  {#snippet avisos()}<Resultado {estado} {error} />{/snippet}
  <div class="{CLASE_SECCION} shrink-0">
    <div class="max-w-[35em]">
      <CampoGestion etiqueta="Archivo de productos de la balanza" para="balanza-archivo" ayuda="Dónde está el archivo en la computadora. Si lo dejás vacío, se usa la carpeta de siempre.">
        <input id="balanza-archivo" class="campo-gestion" data-testid="balanza-archivo-plu" placeholder="/var/lib/pos/balanza/plu.csv" bind:value={archivo} />
      </CampoGestion>
    </div>
    <dl class="m-0 flex flex-col rounded-[0.75em] bg-fondo px-[1em] py-[0.25em] text-[0.9375em]">
      <div class="flex min-h-[2.5333em] items-center gap-[0.75em] border-b border-superficie-2 last:border-b-0">
        <dt class="w-[13.3333em] shrink-0 text-tinta-suave">Tipo de balanza</dt>
        <dd class="m-0 font-bold" data-testid="balanza-formato-plu">{tipoBalanza(formato)}</dd>
      </div>
      <div class="flex min-h-[2.5333em] items-center gap-[0.75em]">
        <dt class="w-[13.3333em] shrink-0 text-tinta-suave">Etiquetas de la balanza</dt>
        <dd class="m-0 font-bold" data-testid="balanza-ean">{resumenEan}</dd>
      </div>
    </dl>
  </div>
</SeccionConfig>
