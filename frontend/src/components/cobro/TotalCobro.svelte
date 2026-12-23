<script lang="ts">
  // Tarjeta «Total del ticket» de la franja verde del cobro (lienzo «Todas las pantallas y flujos», CobroTotal):
  // el total grande y, con varios medios, una fila por parte (✓ cobrado, ● el que se ve, … esperando a Mercado
  // Pago) y el pie «Falta», «Esperando» o «✓ Completo». Solo presentación: los textos llegan formateados.
  interface Props {
    total: string
    partes?: { etiqueta: string; monto: string; estado: 'ok' | 'ahora' | 'espera' }[]
    estado?: { tipo: 'falta' | 'espera' | 'completo'; monto: string } | null
    /** Qué pasa con la factura (lienzo 64be): sola, con factura, solo la parte digital o sin factura (con su tecla). */
    factura?: 'auto' | 'si' | 'parte' | 'no' | null
    teclaFactura?: string
  }
  const { total, partes = [], estado = null, factura = null, teclaFactura = 'C' }: Props = $props()

  const MARCA = { ok: '✓ ', ahora: '● ', espera: '… ' } as const
  const TEXTO_ESTADO = { falta: 'Falta', espera: 'Esperando', completo: '✓ Completo' } as const
  const TEXTO_FACTURA = { auto: '✓ Se factura sola', si: '✓ Con factura', parte: '✓ Se factura la parte digital', no: 'Sin factura ·' } as const
  const resumen = $derived(
    `Total del ticket ${total}` +
      (partes.length > 0 ? `. ${partes.map((p) => `${p.etiqueta} ${p.monto}`).join(', ')}` : '') +
      (estado ? `. ${TEXTO_ESTADO[estado.tipo]}${estado.tipo === 'completo' ? '' : ` ${estado.monto}`}` : ''),
  )
</script>

<div
  role="status"
  aria-label={resumen}
  data-testid="cobro-total-ticket"
  class="flex shrink-0 flex-col gap-[0.375em] rounded-[0.875em] border border-marca-borde-total bg-marca-total px-[1em] py-[0.875em] leading-[normal] tabular-nums text-white"
>
  <span class="text-[0.875em] font-semibold text-marca-claro">Total del ticket</span>
  <span class="text-[2.5em] leading-[1.05] font-extrabold tracking-[-0.02em]" data-testid="cobro-total">{total}</span>
  {#if factura}
    <span class="text-[0.875em] font-semibold {factura === 'no' ? 'text-marca-claro' : 'text-exito-claro'}" data-testid="cobro-factura" data-factura={factura}>
      {TEXTO_FACTURA[factura]}{#if factura === 'no'}&nbsp;<kbd>{teclaFactura}</kbd>{/if}
    </span>
  {/if}
  {#if partes.length > 0}
    <span class="mt-[0.375em] flex flex-col gap-[0.25em] border-t border-white/20 pt-[0.625em]">
      {#each partes as p, i (i)}
        <span
          class="flex justify-between gap-[0.5em] text-[0.9375em] {p.estado === 'ahora' ? 'font-bold text-white' : p.estado === 'ok' ? 'font-semibold text-exito-claro' : 'font-semibold text-marca-claro'}"
          data-testid="cobro-parte"
          data-estado={p.estado}
        >
          <span>{MARCA[p.estado]}{p.etiqueta}</span><span>{p.monto}</span>
        </span>
      {/each}
      {#if estado}
        <span
          class="mt-[0.375em] flex items-center justify-between rounded-[0.625em] px-[0.75em] py-[0.5em] text-[1.0625em] font-extrabold {estado.tipo === 'falta'
            ? 'bg-aviso-fondo text-aviso-texto'
            : estado.tipo === 'espera'
              ? 'bg-superficie-2 text-tinta-suave'
              : 'bg-exito-fondo text-exito-texto'}"
          data-testid="cobro-estado-total"
          data-estado={estado.tipo}
        >
          <span>{TEXTO_ESTADO[estado.tipo]}</span>
          {#if estado.tipo !== 'completo'}<span data-testid="cobro-restante">{estado.monto}</span>{/if}
        </span>
      {/if}
    </span>
  {/if}
</div>
