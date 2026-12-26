<script lang="ts">
  // Medios cuando el cobro terminó sin pago (lámina K-Espera-fallas): se puede elegir otro acá arriba. Con la espera
  // abierta no se muestran: el medio no se cambia mientras Mercado Pago tiene la orden. Elegir uno cierra la espera,
  // abre el cobro en ese medio.
  import type { MedioPago } from '../../lib/cobro'
  import FilaBotones from '../base/FilaBotones.svelte'

  type Medio = 'efectivo' | 'transferencia' | 'qr' | 'tarjeta' | 'fiado'
  interface Props {
    medio: Medio
    enviando: boolean
    /** Cierra la espera y vuelve a abrir el cobro en ese medio. */
    onElegir: (medio: MedioPago) => void
  }
  const { medio, enviando, onElegir }: Props = $props()

  const MEDIOS = [
    { id: 'efectivo', nombre: 'Efectivo', icono: 'efectivo' },
    { id: 'transferencia', nombre: 'Transferencia', icono: 'transferencia' },
    { id: 'qr', nombre: 'QR', icono: 'qr' },
    { id: 'tarjeta', nombre: 'Tarjeta', icono: 'tarjeta' },
    { id: 'fiado', nombre: 'Fiado', icono: 'fiado' },
  ] as const
</script>

<div class="shrink-0" data-testid="espera-medios">
  <FilaBotones
    etiqueta="Medio de pago"
    opciones={MEDIOS}
    elegido={medio}
    onElegir={(m) => onElegir(m.toUpperCase() as MedioPago)}
    deshabilitado={enviando}
    estirar
    sinFoco
    testid="espera-medio"
    class="[&>button]:h-9.5 [&>button]:px-2"
  />
</div>
