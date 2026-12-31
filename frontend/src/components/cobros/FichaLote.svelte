<script lang="ts">
  // Ficha de un lote de tarjeta (RN-22, CP-93; propuesta 0132): los cierres que abarca y el total de la liquidación, antes
  // de descuentos. Si coincide, el lote sale de la lista; si no, queda con la diferencia hasta cerrarlo con una nota. No
  // pide PIN ni mueve plata. Una lectura del lector no escribe en los campos (RN-15).
  import { untrack } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import { importeEgreso } from '../../lib/cierre'
  import { fechaHoraBA } from '../../lib/conciliacionVista'
  import { centavosAEntrada, formatearPantalla, parsearCentavos } from '../../lib/dinero'
  import { MAX_NOTA_LOTE, textoDiferencia, validarControl, type CierreLote, type LoteTarjeta } from '../../lib/lotesTarjeta'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../../lib/montoEntrada'
  import { crearGuardaRafaga } from '../../lib/rafaga'
  import { clienteLotes } from '../../stores/lotesTarjeta.svelte'
  import { esDeRafaga } from '../../teclado/lectorDom'
  import Aviso from '../base/Aviso.svelte'
  import BloqueFicha from '../base/BloqueFicha.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Estado from '../base/Estado.svelte'
  import Panel from '../base/Panel.svelte'
  import Tabla from '../base/Tabla.svelte'
  import type { ColumnaTabla } from '../base/tabla'

  interface Props {
    lote: LoteTarjeta
    alGuardar: (l: LoteTarjeta) => void
    /** El lote cambió mientras se miraba: hay que volver a leer la lista. */
    alCambiar: () => void
    alFallar: () => void
  }
  let { lote, alGuardar, alCambiar, alFallar }: Props = $props()

  // Sistema y Anotado se reparten lo que sobra: entran importes de más de un millón con centavos.
  const COLUMNAS: readonly ColumnaTabla[] = [
    { id: 'cierre', titulo: 'Cierre', ancho: 95 },
    { id: 'pagos', titulo: 'Pagos', ancho: 40, derecha: true },
    { id: 'sistema', titulo: 'Sistema', derecha: true },
    { id: 'anotado', titulo: 'Anotado', derecha: true },
  ]

  let total = $state(untrack(() => (lote.declaradoCentavos === null ? '' : centavosAEntrada(lote.declaradoCentavos))))
  let nota = $state(untrack(() => (lote.control?.vigente ? lote.control.nota : '')))
  let enviando = $state(false)
  let error = $state<{ campo: 'total' | 'nota' | 'general'; mensaje: string } | null>(null)
  let campoTotal = $state<HTMLInputElement>()
  let campoNota = $state<HTMLInputElement>()

  const declarado = $derived(parsearCentavos(sinComaFinal(total)))
  const diferencia = $derived(declarado === null ? null : declarado - lote.esperadoCentavos)
  const conDiferencia = $derived(diferencia !== null && diferencia !== 0)
  // Un lote ya controlado se vuelve a guardar solo si cambia el total: si no, volvería a la lista por un toque de más.
  const sinCambios = $derived(!lote.porControlar && declarado === lote.declaradoCentavos)

  const mostrar = (e: string): string => formatearEntrada(e).replace('$', '')
  const guarda = crearGuardaRafaga<{ total: string; nota: string }>({
    capturar: () => ({ total, nota }),
    aplicar: (p) => {
      total = p.total
      nota = p.nota
    },
    esDeRafaga,
  })

  export function enfocar(): void {
    campoTotal?.focus()
    campoTotal?.select()
  }

  async function guardar(cerrarConDiferencia: boolean): Promise<void> {
    if (enviando || (sinCambios && !cerrarConDiferencia)) return
    const v = validarControl(total, nota, cerrarConDiferencia)
    if (!v.ok) {
      alFallar()
      error = { campo: v.campo, mensaje: v.error }
      ;(v.campo === 'total' ? campoTotal : campoNota)?.focus()
      return
    }
    error = null
    enviando = true
    try {
      alGuardar(await clienteLotes.controlar(lote, { declaradoCentavos: v.declaradoCentavos, cerrarConDiferencia, nota: v.nota }))
    } catch (e) {
      alFallar()
      error = { campo: 'general', mensaje: e instanceof ErrorApi ? e.message : MENSAJE_GENERICO }
      if (e instanceof ErrorApi && e.codigo === 'lote_cambio') alCambiar()
    } finally {
      enviando = false
    }
  }

  /** Enter en un campo hace lo de su botón. */
  function alTeclear(ev: KeyboardEvent): void {
    guarda.alTeclear(ev)
    if (ev.key !== 'Enter' || ev.defaultPrevented || esDeRafaga(ev)) return
    ev.preventDefault()
    void guardar(ev.target === campoNota)
  }
</script>

<Panel titulo="Lote {lote.lote} · {lote.cuentaNombre}" class="w-105 shrink-0 max-[1279px]:w-80" claseCuerpo="flex min-h-0 flex-1 flex-col gap-3.5 overflow-y-auto p-3" testid="ficha-lote">
  <BloqueFicha titulo="Cierres que abarca">
    <Tabla class="shrink-0" etiqueta="Cierres del lote {lote.lote}" altoFila={34} columnas={COLUMNAS} filas={lote.cierres} clave={(c: CierreLote) => c.conciliacionId} testidFila={() => 'lote-cierre'}>
      {#snippet celda(c: CierreLote, col: ColumnaTabla)}
        {#if col.id === 'cierre'}{fechaHoraBA(c.cierre)}
        {:else if col.id === 'pagos'}{c.cantidadPagos}
        {:else if col.id === 'sistema'}{formatearPantalla(c.esperadoCentavos)}
        {:else}{c.declaradoCentavos === null ? '—' : formatearPantalla(c.declaradoCentavos)}{/if}
      {/snippet}
    </Tabla>
    {#if lote.anuladoOtroTurnoCentavos !== 0}
      <div class="flex items-baseline justify-between gap-2 px-3 text-control" data-testid="lote-anulado-otro-turno">
        <span>Anulado o devuelto en otro turno</span>
        <b>{importeEgreso(-lote.anuladoOtroTurnoCentavos)}</b>
      </div>
    {/if}
    <div class="flex items-baseline justify-between gap-2 px-3 text-control">
      <span>Total del sistema</span>
      <b class="text-panel" data-testid="lote-esperado">{formatearPantalla(lote.esperadoCentavos)}</b>
    </div>
  </BloqueFicha>

  <BloqueFicha titulo="Control">
    {#if lote.control && !lote.control.vigente}
      <Aviso tipo="atencion" titulo={lote.anuladoOtroTurnoCentavos === 0 ? 'Entró otro cierre de este lote.' : 'La suma de este lote cambió.'} texto="Habías anotado {formatearPantalla(lote.control.declaradoCentavos)}. Controlá la suma nueva." testid="lote-otro-cierre" />
    {:else if lote.control}
      <p class="m-0 text-detalle text-tinta-suave" data-testid="lote-ultimo-control">{lote.porControlar ? 'Lo anotó' : 'Lo controló'} {lote.control.usuario} el {fechaHoraBA(lote.control.fechaHora)}.</p>
    {:else if !lote.porControlar}
      <p class="m-0 text-detalle text-tinta-suave" data-testid="lote-ultimo-control">Coincidió con lo anotado en el Cierre Z.</p>
    {/if}
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="flex flex-col gap-2.5" onkeydown={alTeclear}>
      <Campo
        rotulo="Total de ventas según la liquidación (antes de descuentos)"
        unidad="$"
        inputmode="decimal"
        importe
        data-testid="lote-total"
        value={mostrar(total)}
        bind:elemento={campoTotal}
        readonly={enviando}
        error={error?.campo === 'total' ? error.mensaje : null}
        oninput={(ev) => {
          const c = ev.currentTarget
          const e = entradaDesdeTexto(c.value)
          if (!guarda.restaurarSi(ev, (p) => e === p.total)) {
            total = e
            error = null
          }
          c.value = mostrar(total)
        }}
      />
      {#if diferencia !== null}
        <div role="status"><Estado tono={diferencia === 0 ? 'listo' : 'atencion'} texto={textoDiferencia(diferencia)} testid="lote-diferencia" /></div>
      {/if}
      {#if conDiferencia}
        <Campo
          rotulo="Por qué no coincide"
          maxlength={MAX_NOTA_LOTE}
          data-testid="lote-nota"
          value={nota}
          bind:elemento={campoNota}
          readonly={enviando}
          error={error?.campo === 'nota' ? error.mensaje : null}
          ayuda="Hace falta para cerrarlo con diferencia."
          oninput={(ev) => {
            const v = ev.currentTarget.value
            if (guarda.restaurarSi(ev, (p) => v === p.nota)) return
            nota = v
            error = null
          }}
        />
      {/if}
    </div>
    {#if error?.campo === 'general'}
      <Aviso tipo="error" titulo={error.mensaje} rol="alert" testid="lote-error" />
    {/if}
    <div class="flex flex-wrap justify-end gap-2">
      {#if conDiferencia}
        <Boton disabled={enviando} data-testid="lote-cerrar-diferencia" onclick={() => void guardar(true)}>Cerrar con diferencia</Boton>
      {/if}
      <Boton variante="principal" icono="listo" disabled={enviando || sinCambios} data-testid="lote-guardar" onclick={() => void guardar(false)}>{enviando ? 'Guardando…' : 'Guardar'}</Boton>
    </div>
  </BloqueFicha>
</Panel>
