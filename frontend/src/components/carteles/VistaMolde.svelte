<script lang="ts">
  // Dibuja el molde que le toca al medio con las `Partes` (RF-16, ADR 0068). Lo usan la vista previa, las
  // miniaturas de la galería y el lote (que lo dibuja fuera de pantalla para pasarlo a imagen).
  import Molde80Vertical from './moldes/Molde80Vertical.svelte'
  import Molde80Horizontal from './moldes/Molde80Horizontal.svelte'
  import MoldeTira from './moldes/MoldeTira.svelte'
  import MoldeA4 from './moldes/MoldeA4.svelte'
  import MoldeFiambre from './moldes/MoldeFiambre.svelte'
  import { moldeDe, orientacionEfectiva, type Destacar, type Medio, type Orientacion, type PorHoja } from '../../lib/cartelesModelos'
  import type { Partes } from '../../lib/cartelesApi'

  interface Props {
    partes: Partes
    medio: Medio
    modelo: string
    porHoja?: PorHoja
    orientacion?: Orientacion
    destacar?: Destacar
  }
  let { partes, medio, modelo, porHoja = 1, orientacion = 'vertical', destacar = 'precio' }: Props = $props()

  const molde = $derived(moldeDe(medio, modelo))
  const orient = $derived(orientacionEfectiva(orientacion, modelo, porHoja))
</script>

{#if molde === 'vertical80'}
  <Molde80Vertical {partes} {modelo} />
{:else if molde === 'horizontal80'}
  <Molde80Horizontal {partes} {modelo} />
{:else if molde === 'tira'}
  <MoldeTira {partes} {modelo} />
{:else if molde === 'fiambre'}
  <MoldeFiambre {partes} porHoja={porHoja === 2 ? 2 : 1} {destacar} />
{:else}
  <MoldeA4 {partes} {modelo} orientacion={orient} {porHoja} {destacar} />
{/if}
