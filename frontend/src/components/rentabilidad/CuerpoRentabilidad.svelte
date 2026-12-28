<script lang="ts">
  // Cuerpo de Ganancia (I-Ganancia; RF-22, RN-26, HU-12): las cuatro tarjetas y «De dónde sale»: avisos, por producto o
  // por rubro y, al pie, las «Otras comisiones». Solo presentación: la carga vive en ModalRentabilidad.svelte.
  import {
    filasProductos,
    filasRubros,
    MENSAJE_ERROR_RENTABILIDAD,
    MENSAJE_VACIO_RENTABILIDAD,
    otrasComisiones,
    resumenAvisosComision,
    tarjetasRentabilidad,
    type EstadoRentabilidad,
  } from '../../lib/rentabilidad'
  import { nombreMes } from '../../lib/informeVentasVista'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import Icono from '../base/Icono.svelte'
  import Panel from '../base/Panel.svelte'
  import Tarjeta from '../control/Tarjeta.svelte'
  import { MARCO_TABLA, TABLA, TD, TH, TR } from '../control/tabla'
  import CeldaImporte from './CeldaImporte.svelte'

  interface Props {
    estado: EstadoRentabilidad
    vista: 'producto' | 'rubro'
    onVista?: (v: 'producto' | 'rubro') => void
    onReintentar: () => void
    onCargarComisiones: () => void
  }
  let { estado, vista, onVista, onReintentar, onCargarComisiones }: Props = $props()

  const VISTAS = [
    { id: 'producto' as const, nombre: 'Por producto' },
    { id: 'rubro' as const, nombre: 'Por rubro' },
  ]

  let soloSinCosto = $state(false)

  const informe = $derived(estado.tipo === 'listo' ? estado.informe : null)
  const todas = $derived(informe === null ? [] : vista === 'producto' ? filasProductos(informe) : filasRubros(informe))
  const sinCosto = $derived(informe === null ? 0 : filasProductos(informe).filter((f) => f.sinCosto).length)
  const estimadas = $derived(todas.some((f) => f.costo.estimada || f.comision.estimada))
  const filas = $derived(soloSinCosto && vista === 'producto' && sinCosto > 0 ? todas.filter((f) => f.sinCosto) : todas)
  const vacio = $derived(informe !== null && todas.length === 0)
  const tarjetas = $derived(tarjetasRentabilidad(informe))
  const otras = $derived(informe !== null && !vacio ? otrasComisiones(informe.comisionesAparte) : [])

  const periodoRotulo = $derived.by(() => {
    if (estado.tipo !== 'listo') return 'Ganancia'
    const m = nombreMes(estado.periodo)
    return estado.periodo.desde.endsWith('-01') && m !== null ? `Ganancia de ${m}` : 'Ganancia del período'
  })
  const causas = $derived(
    [
      sinCosto > 0 ? `${sinCosto} ${sinCosto === 1 ? 'producto no tiene costo' : 'productos no tienen costo'}` : '',
      informe?.productos.some((p) => p.gananciaTipo === 'estimada') ? 'lo vendido a importe libre usa el margen estimado del genérico' : '',
    ]
      .filter((t) => t !== '')
      .join(' y '),
  )
  const gananciaEstimada = $derived(informe !== null && !vacio && (estimadas || sinCosto > 0))
  // Un solo aviso: las causas y, si falta cargar comisiones, la frase de comisiones con su botón (RN-26).
  const comisiones = $derived(informe === null ? '' : resumenAvisosComision(informe.avisos))
</script>

{#if estado.tipo === 'error'}
  <!-- Sin datos no se dibujan tarjetas ni tabla. -->
  <Aviso tipo="error" rol="alert" titulo={MENSAJE_ERROR_RENTABILIDAD} testid="rent-error" class="shrink-0" accion={{ texto: 'Reintentar', onclick: onReintentar, testid: 'rent-error-reintentar' }} />
{:else}
<div class="grid shrink-0 grid-cols-2 gap-3 lg:grid-cols-4">
  {#each tarjetas as t (t.id)}
    <Tarjeta
      rotulo={t.id === 'neta' ? periodoRotulo : t.rotulo}
      valor={t.id === 'neta' && gananciaEstimada ? `≈ ${t.cifra}` : t.cifra}
      testid="rent-tarjeta-{t.id}"
      testidValor="rent-tarjeta-{t.id}-cifra"
    >
      {#if t.id === 'neta' && gananciaEstimada}
        <span class="inline-flex items-center gap-1 text-detalle font-semibold text-atencion"><Icono nombre="atencion" tamano={13} />estimada</span>
      {/if}
      {#if t.parte}
        <span class="text-detalle font-semibold text-tinta-suave">{t.parte}</span>
      {/if}
    </Tarjeta>
  {/each}
</div>

  <Panel titulo="De dónde sale" class="min-h-80 flex-1" claseCuerpo="flex min-h-0 flex-col gap-2.5 p-3">
    {#if gananciaEstimada || comisiones}
      <Aviso tipo="atencion" titulo={gananciaEstimada ? 'Ganancia estimada (≈):' : undefined} testid={gananciaEstimada ? 'rent-leyenda-estimada' : undefined}>
        {#if causas}<span class="text-tinta-suave">{causas}.</span>{/if}
        {#if comisiones}<span class="text-tinta-suave" data-testid="rent-aviso">{comisiones}</span>{:else if !causas}<span class="text-tinta-suave">hay costos o comisiones estimados.</span>{/if}
        {#snippet acciones()}
          {#if gananciaEstimada && sinCosto > 0 && vista === 'producto'}
            <Boton tamano="chico" data-testid="rent-ver-sin-costo" onclick={() => (soloSinCosto = !soloSinCosto)}>
              {soloSinCosto ? 'Ver todos' : `Ver los ${sinCosto} sin costo`}
            </Boton>
          {/if}
          {#if comisiones}<Boton tamano="chico" data-testid="rent-cargar-comisiones" onclick={onCargarComisiones}>Cargar comisiones</Boton>{/if}
        {/snippet}
      </Aviso>
    {/if}
    <div class="flex">
      <FilaBotones variante="pildoras" opciones={VISTAS} elegido={vista} onElegir={(v) => onVista?.(v)} etiqueta="Vistas de ganancia" testid="rent-vista" />
    </div>
    {#if vacio}
      <EstadoVacio titulo={MENSAJE_VACIO_RENTABILIDAD} texto="Probá con otro período." testid="rent-vacio" />
    {:else if informe === null}
      {#if estado.tipo !== 'fecha'}
        <p class="m-0 py-6 text-center text-tinta-suave" data-testid="rent-cargando">
          {estado.tipo === 'incompleto' ? 'Completá las dos fechas.' : 'Cargando informe…'}
        </p>
      {/if}
    {:else}
      <div class={MARCO_TABLA} data-testid="rent-tabla">
        <table class={TABLA} aria-label={vista === 'producto' ? 'Por producto' : 'Por rubro'}>
          <thead class="sobre-azul" data-testid="rent-cabecera">
            <tr>
              <th scope="col" class={TH}>{vista === 'producto' ? 'Producto' : 'Rubro'}</th>
              <th scope="col" class="{TH} w-28 text-right">Vendido</th>
              <th scope="col" class="{TH} w-28 text-right 2xl:w-40">Costo</th>
              <th scope="col" class="{TH} w-28 text-right">Comisiones</th>
              <th scope="col" class="{TH} w-28 text-right 2xl:w-30">Ganancia</th>
              <th scope="col" class="{TH} w-20 text-right 2xl:w-22">Margen</th>
            </tr>
          </thead>
          <tbody>
            {#each filas as f (`${f.indice}-${f.id}`)}
              <tr
                class={TR}
                data-testid="rent-fila"
                data-producto-id={vista === 'producto' && f.id !== null ? f.id : undefined}
                data-rubro-id={vista === 'rubro' && f.id !== null ? f.id : undefined}
              >
                <td class={TD} title={f.nombre} data-testid="rent-celda-nombre">{f.nombre}</td>
                <td class="{TD} text-right" data-testid="rent-celda-vendido">{f.vendido}</td>
                <td class="{TD} text-right" data-testid="rent-celda-costo">
                  {#if f.sinCosto}
                    <span class="inline-flex items-center gap-1 text-control font-semibold text-atencion"><Icono nombre="atencion" tamano={14} />Sin costo</span>
                  {:else}<CeldaImporte celda={f.costo} />{/if}
                </td>
                <td class="{TD} text-right" data-testid="rent-celda-comision"><CeldaImporte celda={f.comision} /></td>
                <td class="{TD} text-right font-bold" data-testid="rent-celda-neta"><CeldaImporte celda={f.netaCelda} /></td>
                <td class="{TD} text-right" data-testid="rent-celda-margen"><CeldaImporte celda={f.margen} /></td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      {#if otras.length > 0}
        <div class="flex min-h-8 shrink-0 flex-wrap items-center gap-4 text-control" data-testid="rent-otras-comisiones">
          <span class="font-bold text-tinta-suave">Otras comisiones</span>
          {#each otras as o (o.id)}
            <span data-testid="rent-otra-{o.id}">{o.rotulo} <b>{o.texto}</b></span>
          {/each}
        </div>
      {/if}
    {/if}
  </Panel>
{/if}
