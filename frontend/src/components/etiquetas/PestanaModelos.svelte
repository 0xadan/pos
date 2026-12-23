<script lang="ts">
  // Pestaña «Modelos» de «Etiquetas» (T-DIS-18, propuesta 0061; boceto 05). Solo el Dueño: los dos grupos,
  // «De etiqueta» y «De cartel», con sus tarjetas. Los modelos de cartel se ven con los datos de una oferta vigente (o, si no
  // hay, de la primera que haya).
  import { onMount } from 'svelte'
  import type { ClienteCarteles, Partes } from '../../lib/cartelesApi'
  import type { ClienteModelosCartel } from '../../lib/modelosCartelApi'
  import type { ClienteModelosEtiqueta } from '../../lib/modelosEtiquetaApi'
  import type { ClienteModelosFijos } from '../../lib/modelosFijosApi'
  import ModelosCartelGrupo from './ModelosCartelGrupo.svelte'
  import ModelosEtiquetaGrupo from './ModelosEtiquetaGrupo.svelte'

  interface Props {
    modelosEtiquetaApi: ClienteModelosEtiqueta
    modelosCartelApi: ClienteModelosCartel
    modelosFijosApi: ClienteModelosFijos
    cartelesApi: ClienteCarteles
    /** Una oferta con la que ver los carteles (para pruebas); sin ella se busca una vigente. */
    partesDeMuestra?: Partes | null
  }
  let { modelosEtiquetaApi, modelosCartelApi, modelosFijosApi, cartelesApi, partesDeMuestra }: Props = $props()

  // svelte-ignore state_referenced_locally
  let partes = $state<Partes | null>(partesDeMuestra ?? null)

  onMount(() => {
    if (partesDeMuestra !== undefined) return
    void cartelesApi.vigentes().then(
      (l) => (partes = l.carteles[0] ?? null),
      () => undefined,
    )
  })
</script>

<div class="flex min-h-0 flex-1 flex-col gap-[1.25em] overflow-y-auto" data-testid="pestana-modelos">
  <ModelosEtiquetaGrupo modelosApi={modelosEtiquetaApi} />
  <ModelosCartelGrupo modelosApi={modelosCartelApi} fijosApi={modelosFijosApi} {partes} />
</div>
