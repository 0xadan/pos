<script lang="ts">
  // Pestañas de la sección «Cobros» del menú (I-Cobros-recibidos, I-Conciliacion): la Conciliación del mes ya no tiene
  // lugar propio en el menú. Es solo del Dueño (RF-89): el Cajero no ve pestañas.
  import { operador } from '../../stores/operador.svelte'
  import Pestanas from '../base/Pestanas.svelte'

  let { elegida }: { elegida: 'cobros-recibidos' | 'conciliacion' } = $props()

  const PESTANAS = [
    { id: 'cobros-recibidos', nombre: 'Cobros recibidos', href: '#/cobros-recibidos', testid: 'pestana-cobros-recibidos' },
    { id: 'conciliacion', nombre: 'Conciliación del mes', href: '#/conciliacion', testid: 'pestana-conciliacion' },
  ] as const
</script>

{#if operador.estado.rol !== 'CAJERO'}<Pestanas pestanas={PESTANAS} {elegida} etiqueta="Cobros" />{/if}
