<script lang="ts">
  // «Facturado afuera» (RF-11, RN-02, RN-21, ADR 0112): lo que el negocio facturó por otro lado, mes por
  // mes de la ventana del tope. Cargar, corregir (el total del mes, no se suma) y borrar piden el PIN del Dueño. Solo
  // el Dueño: a otro el backend le responde 403 y el panel no se muestra.
  import { onMount, untrack } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { centavosAEntrada, formatearPantalla } from '../../lib/dinero'
  import { entradaDesdeTexto, formatearEntrada } from '../../lib/montoEntrada'
  import { crearClienteTope, type FacturadoExterno } from '../../lib/topeApi'
  import { mesesDeVentana, montoExternoCentavos, nombreMes } from '../../lib/topeVista'
  import type { ColumnaTabla } from '../base/tabla'
  import { api } from '../../stores/sesion.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Panel from '../base/Panel.svelte'
  import Tabla from '../base/Tabla.svelte'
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
  const titulo = (mes: string): string => nombreMes(mes).replace(/^./, (x) => x.toUpperCase())
  const COLUMNAS: ColumnaTabla[] = [
    { id: 'mes', titulo: 'Mes' },
    { id: 'monto', titulo: 'Monto', derecha: true, ancho: 120 },
    { id: 'acciones', titulo: 'Acciones', tituloOculto: true, derecha: true, ancho: 160 },
  ]
  const monto = $derived(editando ? montoExternoCentavos(editando.texto) : null)
  const montoListo = $derived(monto !== null && monto > 0)
  const sinSigno = (e: string): string => formatearEntrada(e).replace('$', '')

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
  <Panel titulo="Facturado afuera" class="shrink-0" testid="facturado-afuera">
    <p class="m-0 text-detalle text-tinta-suave">Cargá solo lo que facturaste fuera del sistema.</p>
    <p class="m-0 text-control">Afuera en estos meses: <b data-testid="externo-total">{formatearPantalla(datos.totalEnVentanaCentavos)}</b></p>
    <Tabla class="shrink-0" etiqueta="Facturado afuera por mes" altoFila={34} columnas={COLUMNAS} filas={meses} clave={(mes) => mes} testidFila={(mes) => `externo-mes-${mes}`}>
      {#snippet celda(mes, columna)}
        {@const m = cargados.get(mes)}
        {#if columna.id === 'mes'}
          {titulo(mes)}
        {:else if columna.id === 'monto'}
          <b class="tabular-nums">{m === undefined ? '—' : formatearPantalla(m)}</b>
        {:else}
          <Boton tamano="renglon" data-testid="externo-cargar" aria-label="{m === undefined ? 'Cargar' : 'Cambiar'} {titulo(mes)}" onclick={() => (editando = { mes, texto: m === undefined ? '' : centavosAEntrada(m) })}>{m === undefined ? 'Cargar' : 'Cambiar'}</Boton>
          {#if m !== undefined}
            <Boton tamano="renglon" variante="peligro" data-testid="externo-borrar" aria-label="Borrar {titulo(mes)}" onclick={() => (borrando = mes)}>Borrar</Boton>
          {/if}
        {/if}
      {/snippet}
    </Tabla>
  </Panel>
{/if}

{#if editando}
  {@const e = editando}
  <VentanaConPin
    bind:this={ventana}
    titulo="Facturado afuera en {titulo(e.mes)}"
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
      error={e.texto.trim() !== '' && !montoListo ? 'El importe tiene que ser mayor a cero.' : null}
      ayuda={montoListo && monto !== null ? `Vas a guardar ${formatearPantalla(monto)} como total del mes.` : 'Es el total del mes: reemplaza lo cargado antes.'}
      importe
      value={sinSigno(e.texto)}
      oninput={(ev) => {
        const c = ev.currentTarget as HTMLInputElement
        e.texto = entradaDesdeTexto(c.value)
        c.value = sinSigno(e.texto)
      }}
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
    titulo="Borrar {titulo(mes)}"
    verbo="Borrar"
    variante="peligro"
    motivo="Borrar este monto pide el PIN del Dueño."
    tamano="max-w-100"
    testid="modal-externo-borrar"
    accion={(pin) => cliente.borrarExterno(cuit, mes, pin)}
    alTerminar={(r) => terminar(r, 'Borrado.')}
  >
    <p class="m-0 text-control">Se saca del tope lo facturado afuera en {titulo(mes)}: <b>{formatearPantalla(cargados.get(mes) ?? 0)}</b>.</p>
  </VentanaConPin>
{/if}
