<script lang="ts">
  // «Facturas de cobros de Mercado Pago» del paso 2 del Cierre Z (RF-20, RF-81, RN-23, ADR 0114). Sigue el patrón de
  // «Ventas por medio» (título + tabla), sin plegables. Solo cantidades, montos y cuentas: nunca quién pagó (un fiado ya facturado nombra al que debe).
  import { avisosTope, motivosARevisar, textoCobros, textoSinFacturar, type VistaCierreCobros } from '../../lib/cierreCobros'
  import { formatearPantalla } from '../../lib/dinero'
  import Aviso from '../base/Aviso.svelte'

  let { vista, onVerCobros }: { vista: VistaCierreCobros; onVerCobros: () => void } = $props()

  const FILA = 'flex min-h-7.5 items-center gap-2 border-b border-linea-renglon px-2.5 py-1 last:border-b-0'
  const SUB = `${FILA} pl-5 text-tinta-suave`
</script>

<section class="flex flex-col gap-2" data-testid="cierre-facturas-cobros" aria-labelledby="titulo-facturas-cobros">
  <h3 id="titulo-facturas-cobros" class="m-0 flex h-6 shrink-0 items-center border-b border-linea text-detalle font-bold text-azul">
    Facturas de cobros de Mercado Pago
  </h3>
  {#if vista.seFacturan.cantidad > 0 || vista.aRevisar.cantidad > 0 || vista.sinFacturar.cantidad > 0}
    <div class="shrink-0 rounded-control border border-linea text-control">
      {#if vista.seFacturan.cantidad > 0}
        <div data-testid="cierre-cobros-se-facturan">
          <div class="{FILA} font-bold">
            <span class="min-w-0 flex-1">Se van a facturar {textoCobros(vista.seFacturan.cantidad)}</span>
            <b>{formatearPantalla(vista.seFacturan.montoCentavos)}</b>
          </div>
          {#each vista.seFacturan.cuentas as c (c.cuentaNombre)}
            <div class={SUB}>
              <span class="min-w-0 flex-1">{c.cuentaNombre} · {textoCobros(c.cantidad)}</span>
              <span>{formatearPantalla(c.montoCentavos)}</span>
            </div>
          {/each}
        </div>
      {/if}
      {#if vista.aRevisar.cantidad > 0}
        <div data-testid="cierre-cobros-a-revisar">
          <div class="{FILA} font-bold">
            <span class="min-w-0 flex-1">Quedan para revisar {vista.aRevisar.cantidad}</span>
            <a href="#/cobros-recibidos" class="shrink-0 font-semibold text-azul underline" onclick={onVerCobros}>Ver en Cobros recibidos</a>
            <b>{formatearPantalla(vista.aRevisar.montoCentavos)}</b>
          </div>
          {#each motivosARevisar(vista.aRevisar) as m (m.texto)}
            <div class={SUB}>
              <span class="min-w-0 flex-1">{m.texto} · {textoCobros(m.cantidad)}</span>
              <span>{formatearPantalla(m.montoCentavos)}</span>
            </div>
          {/each}
        </div>
      {/if}
      {#if vista.sinFacturar.cantidad > 0}
        <div data-testid="cierre-cobros-sin-facturar">
          <div class="{FILA} font-bold">
            <span class="min-w-0 flex-1">Sin facturar {textoCobros(vista.sinFacturar.cantidad)}</span>
            <b>{formatearPantalla(vista.sinFacturar.montoCentavos)}</b>
          </div>
          {#each vista.sinFacturar.cuentas as c (`${c.cuentaNombre}:${c.motivo}`)}
            <div class={SUB}>
              <span class="min-w-0 flex-1">{textoSinFacturar(c)}</span>
              <span>{formatearPantalla(c.montoCentavos)}</span>
            </div>
          {/each}
        </div>
      {/if}
    </div>
  {/if}
  {#each avisosTope(vista) as t (t)}
    <Aviso tipo="atencion" titulo={t} testid="cierre-cobros-tope" />
  {/each}
</section>
