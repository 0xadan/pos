<script lang="ts">
  // Medios cuando el cobro terminó sin pago (lámina K-Espera-fallas): se puede elegir otro acá arriba. Es la misma tira
  // del cobro, así los botones no se corren. Con la espera abierta no se muestran: el medio no se cambia mientras
  // Mercado Pago tiene la orden. Elegir uno cierra la espera y abre el cobro en ese medio.
  import type { MedioPago } from '../../lib/cobro'
  import { listaMedios, type PasoCobro } from '../../lib/listaMedios'
  import MediosCobro from './MediosCobro.svelte'

  interface Props {
    medio: Exclude<PasoCobro, 'selector' | 'pin'>
    enviando: boolean
    /** Cierra la espera y vuelve a abrir el cobro en ese medio. */
    onElegir: (medio: MedioPago) => void
  }
  const { medio, enviando, onElegir }: Props = $props()

  // Acá no se sabe qué cuentas hay: se ofrecen todos y el cobro que se abre avisa lo que falte.
  const items = $derived(
    listaMedios({
      paso: medio,
      medio: medio.toUpperCase() as MedioPago,
      enviando,
      fiadoEnabled: true,
      cliente: null,
      cuentas: { TRANSFERENCIA: 1, QR: 1, TARJETA: 1 },
    }).map((it) => ({ ...it, testid: `espera-medio-${it.medio.toLowerCase()}`, nota: null, atajo: '' })),
  )
</script>

<div class="shrink-0" data-testid="espera-medios">
  <MediosCobro {items} onTocar={onElegir} testid="espera-medio" />
</div>
