<script lang="ts">
  // Panel de los estados del cobro de cuenta que reemplazan el formulario (T-PC6-15, diseño CobroCuenta*):
  // «Revisando», «No sabemos si se registró», «Cobro registrado», «El cobro ya estaba registrado» y «Ese cobro ya
  // se registró con otros datos». Círculo de 64 px («…» azul, «!» ámbar, «✓» verde), título, subtítulo y tarjeta
  // blanca «Cliente · monto · medio»; en el hecho, recuadros de saldo. Solo presentación. El pie va en PiePanelCobroCC.
  import type { ResultadoCobroCC } from '../../lib/clientesApi'
  import type { EstadoPanelCC } from '../../lib/cobroCuentaPendiente'
  import { formatearPantalla } from '../../lib/dinero'

  interface Props {
    estado: EstadoPanelCC
    nombre: string
    montoCentavos: number
    nombreMedio: string
    /** Solo en `registrado` y `yaRegistrado`. */
    resultado?: ResultadoCobroCC | null
    /** El cobro salió hecho pero la pantalla no se pudo actualizar. */
    aviso?: string | null
  }
  const { estado, nombre, montoCentavos, nombreMedio, resultado = null, aviso = null }: Props = $props()

  const VISUAL = {
    revisando: { icono: '…', tono: 'info', titulo: 'Revisando el cobro anterior', detalle: null, rol: 'status' },
    incierto: { icono: '!', tono: 'aviso', titulo: 'No sabemos si se registró', detalle: 'Reintentá. No se cobra dos veces.', rol: 'alert' },
    registrado: { icono: '✓', tono: 'exito', titulo: 'Cobro registrado', detalle: null, rol: 'status' },
    yaRegistrado: { icono: '✓', tono: 'exito', titulo: 'El cobro ya estaba registrado', detalle: 'No se cobró dos veces.', rol: 'status' },
    otrosDatos: { icono: '!', tono: 'aviso', titulo: 'Ese cobro ya se registró con otros datos.', detalle: 'Revisá la cuenta del cliente.', rol: 'alert' },
  } as const
  const CLASE_ICONO = { info: 'bg-info-fondo text-foco', aviso: 'bg-aviso text-white', exito: 'bg-exito text-white' } as const

  const v = $derived(VISUAL[estado])
  const tarjeta = $derived(estado === 'otrosDatos' ? nombre : `${nombre} · ${formatearPantalla(montoCentavos)} · ${nombreMedio}`)

  /** Recuadros del hecho: 201 «Debía / Pagó / Debe ahora»; 200 «Pagó / Debe ahora» (saldo vigente de la ficha); «Vuelto» solo si hay. */
  const recuadros = $derived.by((): Array<{ id: string; rotulo: string; texto: string; tono: 'neutro' | 'exito' | 'aviso' }> => {
    if (resultado === null || (estado !== 'registrado' && estado !== 'yaRegistrado')) return []
    const filas: Array<{ id: string; rotulo: string; texto: string; tono: 'neutro' | 'exito' | 'aviso' }> = []
    const saldo = estado === 'registrado' ? resultado.saldoActualCentavos : resultado.cliente.saldoCentavos
    if (estado === 'registrado') filas.push({ id: 'debia', rotulo: 'Debía', texto: formatearPantalla(resultado.saldoAnteriorCentavos), tono: 'neutro' })
    filas.push({
      id: 'pago',
      rotulo: 'Pagó',
      texto: estado === 'registrado' ? `− ${formatearPantalla(resultado.pago.montoCentavos)}` : formatearPantalla(resultado.pago.montoCentavos),
      tono: 'neutro',
    })
    if (resultado.pago.vueltoCentavos > 0) filas.push({ id: 'vuelto', rotulo: 'Vuelto', texto: formatearPantalla(resultado.pago.vueltoCentavos), tono: 'neutro' })
    filas.push({ id: 'debe-ahora', rotulo: 'Debe ahora', texto: formatearPantalla(saldo), tono: saldo === 0 ? 'exito' : 'aviso' })
    return filas
  })
  const CAJA = { neutro: 'bg-fondo', exito: 'bg-exito-fondo', aviso: 'bg-aviso-fondo' } as const
  const ROTULO = { neutro: 'text-tinta-2', exito: 'text-exito-texto', aviso: 'text-aviso-texto' } as const
  const CIFRA = { neutro: 'text-tinta', exito: 'text-exito-texto', aviso: 'text-aviso-texto' } as const
  const COLUMNAS = ['', '', 'grid-cols-2', 'grid-cols-3', 'grid-cols-4']
</script>

<div class="flex min-h-0 min-w-0 flex-1 flex-col gap-[0.875em]" data-testid="cobro-cc-panel" data-estado={estado}>
  <div
    role={v.rol}
    class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.625em] rounded-[0.875em] bg-fondo px-[1.5em] text-center"
  >
    <div
      aria-hidden="true"
      data-testid="cobro-cc-panel-icono"
      data-tono={v.tono}
      class="flex h-[2.2857em] w-[2.2857em] shrink-0 items-center justify-center rounded-full text-[1.75em] font-black {CLASE_ICONO[v.tono]}"
    >
      {#if v.icono === '✓'}
        <svg class="h-[1.1em] w-[1.1em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12l5 5L20 7" /></svg>
      {:else}
        {v.icono}
      {/if}
    </div>
    <h3 class="text-[1.5em] leading-[1.2] font-bold text-tinta" data-testid="cobro-cc-panel-titulo">{v.titulo}</h3>
    {#if v.detalle}
      <p class="text-[1em] leading-[1.2] text-tinta-suave" data-testid="cobro-cc-panel-detalle">{v.detalle}</p>
    {/if}
    <p class="mt-[0.5em] rounded-[0.75em] border border-borde bg-white px-[1em] py-[0.5em] text-[1.125em] font-bold tabular-nums text-tinta" data-testid="cobro-cc-panel-tarjeta">{tarjeta}</p>
    {#if aviso}
      <p class="text-[0.9375em] font-semibold text-aviso-texto" role="status" data-testid="cobro-cc-panel-aviso">{aviso}</p>
    {/if}
  </div>
  {#if recuadros.length > 0}
    <div class="grid shrink-0 gap-[0.5em] {COLUMNAS[recuadros.length]}" data-testid="cobro-cc-recuadros">
      {#each recuadros as r (r.id)}
        <div class="rounded-[0.75em] px-[1em] py-[0.875em] {CAJA[r.tono]}" data-testid="cobro-cc-recuadro-{r.id}">
          <div class="text-[0.875em] {ROTULO[r.tono]}">{r.rotulo}</div>
          <div class="text-[1.625em] leading-[1.2] font-extrabold tabular-nums {CIFRA[r.tono]}">{r.texto}</div>
        </div>
      {/each}
    </div>
  {/if}
</div>
