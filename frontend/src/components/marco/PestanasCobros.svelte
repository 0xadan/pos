<script lang="ts">
  // Pestañas de la sección «Cobros» del menú (I-Cobros-recibidos, I-Conciliacion): la Conciliación del mes ya no tiene
  // lugar propio en el menú. Es solo del Dueño (RF-89): el Cajero no ve pestañas. «Cobros recibidos · N» cuenta lo que
  // espera una decisión, igual que el menú. «Lotes de tarjeta» (RN-22) aparece solo si alguna vez se cobró con una
  // terminal a mano y «Controlar lotes de tarjeta» está prendido (ADR 0132): apagado, el servidor dice que no hubo.
  import { contarCobrosPendientes } from '../../lib/cobrosRecibidos'
  import { cobrosRecibidos } from '../../stores/cobrosRecibidos.svelte'
  import { lotesTarjeta } from '../../stores/lotesTarjeta.svelte'
  import { operador } from '../../stores/operador.svelte'
  import Pestanas from '../base/Pestanas.svelte'

  let { elegida }: { elegida: 'cobros-recibidos' | 'conciliacion' | 'lotes-tarjeta' } = $props()

  const pendientes = $derived(contarCobrosPendientes(cobrosRecibidos.estado.cobros, cobrosRecibidos.estado.cuentas))
  const porControlar = $derived(lotesTarjeta.estado.porControlar.length)
  const pestanas = $derived([
    { id: 'cobros-recibidos' as const, nombre: pendientes > 0 ? `Cobros recibidos · ${pendientes}` : 'Cobros recibidos', href: '#/cobros-recibidos', testid: 'pestana-cobros-recibidos' },
    { id: 'conciliacion' as const, nombre: 'Conciliación del mes', href: '#/conciliacion', testid: 'pestana-conciliacion' },
    ...(lotesTarjeta.estado.huboLotes || elegida === 'lotes-tarjeta'
      ? [{ id: 'lotes-tarjeta' as const, nombre: porControlar > 0 ? `Lotes de tarjeta · ${porControlar}` : 'Lotes de tarjeta', href: '#/lotes-tarjeta', testid: 'pestana-lotes-tarjeta' }]
      : []),
  ])
  $effect(() => {
    if (operador.estado.rol === 'DUENO') void lotesTarjeta.cargar()
  })
</script>

{#if operador.estado.rol !== 'CAJERO'}<Pestanas {pestanas} {elegida} etiqueta="Cobros" />{/if}
