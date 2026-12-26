<script lang="ts">
  // Sin internet (lienzo K-Sin-internet): el aviso y, con el efectivo a la vista (así abre el cobro), qué medios
  // andan, cuáles pasan a mano y qué pasa con las facturas. Solo presentación: el backend no cambia.
  import Aviso from '../base/Aviso.svelte'
  import Icono from '../base/Icono.svelte'

  interface Props {
    tabla: boolean
    qr: 'sin-cuenta' | 'no' | 'mano'
    hayTransferencia: boolean
    hayTarjeta: boolean
    fiadoEnabled: boolean
  }
  const { tabla, qr, hayTransferencia, hayTarjeta, fiadoEnabled }: Props = $props()

  type Tono = 'anda' | 'mano' | 'no'
  const sinCuenta = (medio: string): [Tono, string] => ['no', `No hay ninguna cuenta para cobrar con ${medio}.`]
  const filas = $derived(
    (
      [
        ['Efectivo', 'anda', 'Anda normal.'],
        ['Fiado', ...(fiadoEnabled ? (['anda', 'Anda normal.'] as const) : (['no', 'El fiado está apagado.'] as const))],
        ['Transferencia', ...(hayTransferencia ? (['mano', 'A mano: mirás el comprobante en el celular del cliente.'] as const) : sinCuenta('transferencia'))],
        ['Tarjeta', ...(hayTarjeta ? (['mano', 'A mano, con el posnet: lote y cupón.'] as const) : sinCuenta('tarjeta'))],
        ['QR', ...(qr === 'sin-cuenta' ? sinCuenta('QR') : qr === 'no' ? (['no', 'No se puede hasta que vuelva internet.'] as const) : (['mano', 'A mano: mirás el comprobante en el celular del cliente.'] as const))],
      ] as [string, Tono, string][]
    ).map(([medio, tono, texto]) => ({ medio, tono, texto })),
  )
  const ICONO = { anda: ['listo', 'text-listo'], mano: ['atencion', 'text-atencion'], no: ['sin-internet', 'text-tinta-suave'] } as const
</script>

<Aviso tipo="sin-internet" class="shrink-0">
  <b>Sin internet.</b>
  <span class="text-tinta-suave">El QR y el Point no andan. La transferencia y la tarjeta se pueden cargar a mano.{tabla ? '' : ' Las facturas esperan a que vuelva.'}</span>
</Aviso>
{#if tabla}
  <ul class="m-0 shrink-0 list-none rounded-control border border-linea p-0" aria-label="Qué medios andan sin internet" data-testid="cobro-sin-internet-medios">
    {#each filas as f (f.medio)}
      <li class="flex min-h-9 items-center gap-2.5 border-b border-linea-renglon px-3 last:border-b-0 [@media(max-height:900px)]:min-h-6.5">
        <Icono nombre={ICONO[f.tono][0]} tamano={16} class="shrink-0 {ICONO[f.tono][1]}" />
        <b class="w-30 shrink-0">{f.medio}</b>
        <span class="min-w-0 text-control text-tinta-suave">{f.texto}</span>
      </li>
    {/each}
  </ul>
  <p class="m-0 flex shrink-0 items-start gap-2 text-control">
    <Icono nombre="atencion" tamano={16} class="shrink-0 text-atencion" />
    <span><b>Las facturas esperan.</b> Se hacen solas cuando vuelve internet; el ticket sale con «Comprobante en trámite».</span>
  </p>
{/if}
