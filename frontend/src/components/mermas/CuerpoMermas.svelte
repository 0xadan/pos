<script lang="ts">
  // Cuerpo de «Mermas» (I-Mermas; RF-51): dos tarjetas y «Lo que se dio de baja» (cada baja o por producto), el vacío o
  // el error con «Reintentar». Solo presentación: la carga vive en ModalMermas.svelte y lib/mermasVista.ts.
  import {
    filasBajas,
    filasPorProducto,
    MENSAJE_BAJA_REGISTRADA,
    MENSAJE_ERROR_MERMAS,
    MENSAJE_VACIO_MERMAS,
    sinBajas,
    tarjetasMermas,
    VISTAS_MERMAS,
    type EstadoMermas,
    type VistaMermas,
  } from '../../lib/mermasVista'
  import { parteSobreVendidoPb, textoUnDecimalPb } from '../../lib/rentabilidad'
  import Aviso from '../base/Aviso.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import Icono from '../base/Icono.svelte'
  import Panel from '../base/Panel.svelte'
  import Tarjeta from '../control/Tarjeta.svelte'
  import { MARCO_TABLA, TABLA, TD, TH, TR } from '../control/tabla'

  interface Props {
    estado: EstadoMermas
    vista: VistaMermas
    onVista?: (v: VistaMermas) => void
    /** Nombre del mes si el período arranca el día 1 de un solo mes. */
    mes?: string | null
    /** Lo vendido en el período, en centavos. */
    vendido?: number | null
    /** Recién se registró una baja. */
    hecha?: boolean
    /** Baja recién registrada: su fila va marcada. */
    destacadoId?: number | null
    onReintentar: () => void
  }
  let { estado, vista, onVista, mes = null, vendido = null, hecha = false, destacadoId = null, onReintentar }: Props = $props()

  const resumen = $derived(estado.tipo === 'listo' ? estado.resumen : null)
  const tarjetas = $derived(tarjetasMermas(resumen, mes))
  const bajas = $derived(resumen ? filasBajas(resumen, destacadoId) : [])
  const productos = $derived(resumen ? filasPorProducto(resumen) : [])
  const vacio = $derived(resumen !== null && sinBajas(resumen))
  const parte = $derived(resumen && vendido !== null ? parteSobreVendidoPb(resumen.costoTotalCentavos, vendido) : null)
</script>

<div class="grid shrink-0 grid-cols-2 gap-3" data-testid="mermas-tarjetas">
  {#each tarjetas as t (t.id)}
    <Tarjeta rotulo={t.rotulo} valor={t.importe} testidValor="mermas-{t.id}">
      {#if t.id === 'total' && parte !== null}
        <span class="inline-flex items-center gap-1 text-detalle font-semibold text-azul" data-testid="mermas-parte"><Icono nombre="info" tamano={13} />{textoUnDecimalPb(parte)} de lo vendido</span>
      {/if}
      {#if t.estimado}
        <span class="inline-flex items-center gap-1 text-detalle font-semibold text-atencion" data-testid="mermas-insignia-estimado"><Icono nombre="atencion" tamano={13} />Costo estimado</span>
      {/if}
    </Tarjeta>
  {/each}
</div>

{#if estado.tipo === 'error'}
  <Aviso tipo="error" rol="alert" titulo={MENSAJE_ERROR_MERMAS} testid="mermas-error" accion={{ texto: 'Reintentar', onclick: onReintentar, testid: 'mermas-reintentar' }} />
{:else}
  <Panel titulo="Lo que se dio de baja" class="min-h-80 flex-1" claseCuerpo="flex min-h-0 flex-col gap-2.5 p-3">
    {#snippet acciones()}
      {#if hecha}
        <span role="status" class="inline-flex items-center gap-1 text-control font-semibold text-listo" data-testid="mermas-baja-hecha">{MENSAJE_BAJA_REGISTRADA}</span>
      {/if}
      <FilaBotones opciones={VISTAS_MERMAS} elegido={vista} onElegir={(v) => onVista?.(v)} etiqueta="Vistas de mermas" variante="pildoras" testid="mermas-vista-tab" />
    {/snippet}
    {#if vacio}
      <EstadoVacio titulo={MENSAJE_VACIO_MERMAS} texto="Probá con otro período." testid="mermas-vacio" />
    {:else if resumen === null}
      {#if estado.tipo !== 'invertido'}
        <p class="m-0 py-6 text-center text-tinta-suave" data-testid="mermas-cargando">
          {estado.tipo === 'incompleto' ? 'Completá las dos fechas.' : 'Cargando listado…'}
        </p>
      {/if}
    {:else}
      <div class={MARCO_TABLA} data-testid="mermas-vista" data-vista={vista}>
        <table class={TABLA} aria-label={vista === 'bajas' ? 'Cada baja' : 'Por producto'}>
          <thead class="sobre-azul" data-testid="mermas-cabecera">
            <tr>
              {#if vista === 'bajas'}<th scope="col" class="{TH} w-16 xl:w-20">Fecha</th>{/if}
              <th scope="col" class={TH}>Producto</th>
              <th scope="col" class="{TH} w-18 text-right xl:w-24">Cantidad</th>
              <th scope="col" class="{TH} w-20 text-right xl:w-28">Costo</th>
              <th scope="col" class="{TH} w-28 pl-3 xl:w-44">{vista === 'bajas' ? 'Motivo' : 'Tipo'}</th>
              {#if vista === 'bajas'}<th scope="col" class="{TH} w-16 xl:w-24">Quién</th>{/if}
            </tr>
          </thead>
          <tbody>
            {#if vista === 'bajas'}
              {#each bajas as f (f.clave)}
                <tr class="{TR} {f.destacado ? 'bg-azul-claro' : ''}" data-testid="merma-fila" data-destacado={f.destacado ? 'true' : 'false'}>
                  <td class={TD} data-celda title={f.fecha}>{f.fecha.slice(0, 5)}</td>
                  <td class={TD} data-celda title={f.producto}>{f.producto}</td>
                  <td class="{TD} text-right" data-celda data-testid="merma-cantidad">{f.cantidad}</td>
                  <td class="{TD} text-right" data-celda data-testid="merma-costo">
                    {#if f.estimado}<span class="text-tinta-suave" title="Costo estimado" aria-label="estimado" data-testid="merma-estimado">≈&#32;</span>{/if}{f.costo}
                  </td>
                  <td class="{TD} pl-3" data-celda title={f.tipo === 'Consumo interno' ? `${f.motivo} (consumo interno)` : f.motivo}>{f.motivo}</td>
                  <td class={TD} data-celda title={f.usuario}>{f.usuario}</td>
                </tr>
              {/each}
            {:else}
              {#each productos as f (f.clave)}
                <tr class={TR} data-testid="merma-producto-fila">
                  <td class={TD} data-celda title={f.producto}>{f.producto}</td>
                  <td class="{TD} text-right" data-celda>{f.cantidad}</td>
                  <td class="{TD} text-right" data-celda>{f.costo}</td>
                  <td class="{TD} pl-3" data-celda>{f.tipo}</td>
                </tr>
              {/each}
            {/if}
          </tbody>
        </table>
      </div>
    {/if}
  </Panel>
{/if}
