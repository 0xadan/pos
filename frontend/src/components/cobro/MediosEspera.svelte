<script lang="ts">
  // Medios durante una espera, en la franja verde (lienzo «Todas las pantallas y flujos», CobroMedios con
  // `apagados`): el medio que se está cobrando en blanco (aria-current) y los demás punteados y deshabilitados: el
  // medio no se cambia mientras Mercado Pago tiene la orden (se sale con Cancelar o Elegir otro medio).
  type Medio = 'efectivo' | 'transferencia' | 'qr' | 'tarjeta' | 'fiado'
  interface Props {
    medio: Medio
  }
  const { medio }: Props = $props()

  const MEDIOS: { id: Medio; nombre: string }[] = [
    { id: 'efectivo', nombre: 'Efectivo' },
    { id: 'transferencia', nombre: 'Transferencia' },
    { id: 'qr', nombre: 'QR' },
    { id: 'tarjeta', nombre: 'Tarjeta' },
    { id: 'fiado', nombre: 'Fiado' },
  ]
</script>

<div role="group" aria-label="Medio de pago" class="flex shrink-0 flex-col gap-[0.5em]" data-testid="espera-medios">
  <span class="mt-[0.4615em] text-[0.8125em] font-bold uppercase leading-[normal] tracking-[0.06em] text-marca-claro">Medio de pago</span>
  {#each MEDIOS as m (m.id)}
    {@const elegido = m.id === medio}
    <button
      type="button"
      tabindex="-1"
      disabled
      aria-current={elegido ? 'true' : undefined}
      data-testid="espera-medio-{m.id}"
      class="flex h-[3.2941em] shrink-0 cursor-default items-center rounded-[0.7059em] border px-[0.8235em] text-left text-[1.0625em] font-semibold {elegido
        ? 'border-white bg-white text-marca'
        : 'border-dashed border-white/30 bg-transparent text-white/55'}"
    >
      {m.nombre}
    </button>
  {/each}
</div>
