<script lang="ts">
  // Avisos del tope de Monotributo (T-PC3-09), informativos.
  import type { NivelTope } from '../../lib/topeVista'
  import Aviso from '../base/Aviso.svelte'

  interface Props {
    avisosTope: Array<{ cuit: string; nivel: NivelTope; texto: string }>
  }
  const { avisosTope }: Props = $props()
</script>

{#each avisosTope as av (av.cuit)}
  <Aviso tipo={av.nivel === 'superado' ? 'error' : 'atencion'} testid="aviso-tope-cuit" texto={av.texto} />
{/each}
