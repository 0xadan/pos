<script lang="ts">
  // Ventana de una espera de cobro (láminas K-Espera-*): «Cobrar el ticket», la franja amarilla con lo que se cobra,
  // el cuerpo de la espera y el pie. Con la espera abierta el pie es «Cancelar el cobro» y «Esperando $X»; terminada
  // sin pago, «Falta $X», «Volver al ticket» y cobrar de nuevo. Los botones no toman el foco (RN-15).
  import type { Snippet } from 'svelte'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    /** «QR», «Tarjeta con el Point», «Transferencia». */
    subtitulo: string
    idTitulo: string
    testid: string
    enviando: boolean
    /** El cobro terminó sin pago. */
    final: boolean
    onCerrar: () => void
    banda: string
    /** Líneas a la izquierda del importe (cuenta, o ticket y recargo). */
    detalleBanda?: string[]
    /** Lo que se cobra, ya formateado, y su testid (qr-monto, transf-monto, point-monto). */
    monto: string
    idMonto: string
    /** Cobro mixto: lo que queda después de este pago y lo que ya se cobró. */
    resto?: string
    pagado?: string
    /** «Falta $X» del pie cuando terminó sin pago. */
    falta: string
    botonesPie: { id: string; texto: string }[]
    onBoton: (id: string) => void
    /** A la derecha del pie (confirmar la transferencia). */
    principal?: Snippet
    /** Se dejó de esperar sin que el cobro terminara (la transferencia no apareció): sin «Esperando $X». */
    sinEsperando?: boolean
    children: Snippet
  }
  let {
    subtitulo, idTitulo, testid, enviando, final, onCerrar, banda, detalleBanda = [], monto, idMonto, resto = '', pagado = '', falta,
    botonesPie, onBoton, principal, sinEsperando = false, children,
  }: Props = $props()
</script>

<Ventana
  titulo="Cobrar el ticket"
  tituloSufijo={subtitulo}
  {idTitulo}
  {testid}
  tamano="max-w-195"
  cabeceraGrande
  alinearPie="libre"
  clasePie="flex-wrap gap-3!"
  cerrarDeshabilitado={enviando}
  ariaCerrar={final ? 'Cerrar' : 'Volver al ticket'}
  testidCerrar="marco-cobro-cerrar"
  {onCerrar}
>
  {#snippet cabeceraExtra()}
    <span class="flex items-center gap-1.5 text-detalle whitespace-nowrap text-menu-texto max-md:hidden">
      <Icono nombre="codigo" tamano={15} />El lector espera hasta terminar el cobro
    </span>
  {/snippet}
  <div class="flex shrink-0 flex-wrap items-center gap-x-3 rounded-bloque bg-amarillo px-4 py-2 text-azul-oscuro">
    <span class="text-control font-bold">{banda}</span>
    <span class="flex-1"></span>
    <span class="text-right text-detalle leading-[1.35] font-semibold">
      {#each detalleBanda as linea, i (i)}<span class="block">{linea}</span>{/each}
    </span>
    <span class="text-n40 leading-[1.1] font-black tracking-[-0.03em] whitespace-nowrap tabular-nums" data-testid="cobro-total">
      <span data-testid={idMonto}>{monto}</span>
    </span>
  </div>
  {@render children()}
  {#if resto || pagado}
    <p class="m-0 text-detalle text-tinta-suave tabular-nums">
      {#if pagado}Ya cobrado: {pagado}.{/if}
      {#if resto}Después de este pago faltan <b class="text-tinta" data-testid="espera-resto">{resto}</b>.{/if}
    </p>
  {/if}
  {#snippet pie()}
    {#if final}
      <span class="inline-flex items-center gap-1.5 text-control font-bold text-atencion tabular-nums" data-testid="espera-pie">
        <Icono nombre="atencion" tamano={15} />Falta {falta}
      </span>
      <span class="flex-1"></span>
      {#each botonesPie as b (b.id)}
        <Boton
          variante={b.id === 'otro' ? 'principal' : 'secundario'}
          tamano="grande"
          class={b.id === 'otro' ? 'min-w-62.5' : 'px-3! text-control! font-semibold!'}
          sinFoco
          disabled={enviando}
          onclick={() => onBoton(b.id)}>{b.texto}</Boton
        >
      {/each}
    {:else}
      {#each botonesPie as b (b.id)}
        <Boton variante="peligro" class="h-10!" sinFoco disabled={enviando} onclick={() => onBoton(b.id)}>{b.texto}</Boton>
      {/each}
      {#if principal}
        <span class="flex-1"></span>
        {@render principal()}
      {:else if !sinEsperando}
        <span class="inline-flex items-center gap-1.5 text-control font-bold text-azul tabular-nums" data-testid="espera-pie">
          <Icono nombre="reloj" tamano={15} />Esperando {monto}
        </span>
        <span class="flex-1"></span>
      {/if}
    {/if}
  {/snippet}
</Ventana>
