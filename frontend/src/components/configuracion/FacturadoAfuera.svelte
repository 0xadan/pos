<script lang="ts">
  // «Facturado fuera del sistema» (RF-11, RN-02, RN-21, ADR 0112): lo que el negocio facturó por otro lado, mes por
  // mes de la ventana del tope. Cargar, corregir (el total del mes, no se suma) y borrar piden el PIN del Dueño. Solo
  // el Dueño: a otro el backend le responde 403 y el panel no se muestra.
  import { onMount, untrack } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { centavosAEntrada, formatearPantalla, parsearCentavos } from '../../lib/dinero'
  import { crearClienteTope, type FacturadoExterno } from '../../lib/topeApi'
  import { mesesDeVentana, nombreMes } from '../../lib/topeVista'
  import { api } from '../../stores/sesion.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Panel from '../base/Panel.svelte'
  import VentanaConPin from '../cobros/VentanaConPin.svelte'
  import { mensajeDe } from './comun'

  interface Props {
    cuit: string
    onCambiado: () => void
    onResultado: (r: { estado?: string; error?: string }) => void
  }
  let { cuit, onCambiado, onResultado }: Props = $props()

  const cliente = crearClienteTope(api)
  let datos = $state<FacturadoExterno | null>(null)
  let oculto = $state(false)
  let editando = $state<{ mes: string; texto: string } | null>(null)
  let borrando = $state<string | null>(null)
  let ventana = $state<ReturnType<typeof VentanaConPin>>()

  const cargados = $derived(new Map((datos?.meses ?? []).map((m) => [m.mes, m.montoCentavos])))
  const meses = $derived(datos ? mesesDeVentana(datos.desdeMes, datos.hastaMes) : [])
  const monto = $derived(editando ? parsearCentavos(editando.texto) : null)
  const montoListo = $derived(monto !== null && monto > 0)

  async function cargar(): Promise<void> {
    try {
      datos = await cliente.externo(cuit)
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'sin_permiso') oculto = true
      else onResultado({ error: mensajeDe(e) })
    }
  }

  onMount(() => void untrack(cargar))

  function terminar(r: { hecho: boolean; error?: unknown }, mensaje: string): void {
    editando = null
    borrando = null
    if (r.hecho) {
      onResultado({ estado: mensaje })
      void cargar()
      onCambiado()
    } else if (r.error) onResultado({ error: mensajeDe(r.error) })
  }
</script>

{#if !oculto && datos}
  <Panel titulo="Facturado fuera del sistema" class="shrink-0" testid="facturado-afuera">
    <p class="m-0 text-detalle text-tinta-suave">Cargá solo lo que no salió de este sistema: suma al tope. Total: <b class="text-tinta" data-testid="externo-total">{formatearPantalla(datos.totalEnVentanaCentavos)}</b></p>
    <table class="w-full border-collapse text-control">
      <thead class="sr-only"><tr><th>Mes</th><th>Monto</th><th>Acciones</th></tr></thead>
      <tbody>
        {#each meses as mes (mes)}
          {@const m = cargados.get(mes)}
          <tr class="h-8 border-t border-linea-renglon" data-testid="externo-mes-{mes}">
            <th scope="row" class="text-left font-medium">{nombreMes(mes)}</th>
            <td class="text-right font-bold tabular-nums">{m === undefined ? '—' : formatearPantalla(m)}</td>
            <td class="w-44 py-0.5 text-right whitespace-nowrap">
              <Boton tamano="renglon" data-testid="externo-cargar" aria-label="{m === undefined ? 'Cargar' : 'Cambiar'} {nombreMes(mes)}" onclick={() => (editando = { mes, texto: m === undefined ? '' : centavosAEntrada(m) })}>{m === undefined ? 'Cargar' : 'Cambiar'}</Boton>
              {#if m !== undefined}
                <Boton tamano="renglon" variante="fantasma" data-testid="externo-borrar" aria-label="Borrar {nombreMes(mes)}" onclick={() => (borrando = mes)}>Borrar</Boton>
              {/if}
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  </Panel>
{/if}

{#if editando}
  {@const e = editando}
  <VentanaConPin
    bind:this={ventana}
    titulo="Facturado afuera en {nombreMes(e.mes)}"
    verbo="Guardar"
    motivo="Cargar este monto pide el PIN del Dueño."
    tamano="max-w-110"
    testid="modal-externo"
    inhabilitado={!montoListo}
    accion={(pin) => cliente.guardarExterno(cuit, e.mes, monto!, pin)}
    alTerminar={(r) => terminar(r, 'Guardado.')}
  >
    <Campo
      rotulo="Total facturado afuera en el mes"
      unidad="$"
      inputmode="decimal"
      tamano="grande"
      data-foco-inicial
      data-testid="externo-monto"
      error={e.texto.trim() !== '' && !montoListo ? 'Escribí el importe sin puntos de miles, por ejemplo 1250,50.' : null}
      ayuda={montoListo && monto !== null ? `Vas a guardar ${formatearPantalla(monto)} como total del mes.` : 'Es el total del mes: reemplaza lo cargado antes.'}
      bind:value={e.texto}
      onkeydown={(ev) => {
        if (ev.key !== 'Enter') return
        ev.preventDefault()
        ventana?.enviar()
      }}
    />
  </VentanaConPin>
{/if}

{#if borrando}
  {@const mes = borrando}
  <VentanaConPin
    titulo="Borrar {nombreMes(mes)}"
    verbo="Borrar"
    variante="peligro"
    motivo="Borrar este monto pide el PIN del Dueño."
    tamano="max-w-100"
    testid="modal-externo-borrar"
    accion={(pin) => cliente.borrarExterno(cuit, mes, pin)}
    alTerminar={(r) => terminar(r, 'Borrado.')}
  >
    <p class="m-0 text-control">Se saca del tope lo facturado afuera en {nombreMes(mes)}: <b>{formatearPantalla(cargados.get(mes) ?? 0)}</b>.</p>
  </VentanaConPin>
{/if}
