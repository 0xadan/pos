<script lang="ts">
  // Pestañas de la sección «Cobros» del menú (I-Cobros-recibidos, I-Conciliacion): la Conciliación del mes ya no tiene
  // lugar propio en el menú. Es solo del Dueño (RF-89): el Cajero no ve pestañas. «Cobros recibidos · N» cuenta lo que
  // espera una decisión, igual que el menú.
  import { contarCobrosPendientes } from '../../lib/cobrosRecibidos'
  import { cobrosRecibidos } from '../../stores/cobrosRecibidos.svelte'
  import { operador } from '../../stores/operador.svelte'
  import Pestanas from '../base/Pestanas.svelte'

  let { elegida }: { elegida: 'cobros-recibidos' | 'conciliacion' } = $props()

  const pendientes = $derived(contarCobrosPendientes(cobrosRecibidos.estado.cobros, cobrosRecibidos.estado.cuentas))
  const pestanas = $derived([
    { id: 'cobros-recibidos', nombre: pendientes > 0 ? `Cobros recibidos · ${pendientes}` : 'Cobros recibidos', href: '#/cobros-recibidos', testid: 'pestana-cobros-recibidos' },
    { id: 'conciliacion', nombre: 'Conciliación del mes', href: '#/conciliacion', testid: 'pestana-conciliacion' },
  ])
</script>

{#if operador.estado.rol !== 'CAJERO'}<Pestanas {pestanas} {elegida} etiqueta="Cobros" />{/if}
