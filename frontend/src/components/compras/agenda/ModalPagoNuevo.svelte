<script lang="ts">
  // Anotar un pago (lámina Q-Pago-marcar-y-anotar; RF-43, propuesta 0077). Ventana: el lector se ignora (RN-15).
  // «Proveedor», «Concepto», «Importe», «Vence» y «Se repite». La clave de la solicitud nace al abrir y se reusa en todo
  // reintento de la misma ventana (un 409 repetido, un corte de red): una ventana nueva lleva clave nueva. No mueve la
  // caja: el backend solo anota. Importes en centavos, sin float.
  import { onMount, tick } from 'svelte'
  import { ErrorApi } from '../../../lib/api'
  import { accionErrorPago } from '../../../lib/agendaVista'
  import type { ClienteAgenda } from '../../../lib/agendaApi'
  import { crearAudioWeb } from '../../../lib/audio'
  import { parsearCentavos } from '../../../lib/dinero'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../../../lib/montoEntrada'
  import { mensajeError } from '../errores'
  import { esDeRafaga } from '../../../teclado/lectorDom'
  import Aviso from '../../base/Aviso.svelte'
  import Boton from '../../base/Boton.svelte'
  import Campo from '../../base/Campo.svelte'
  import ListaElegir from '../../base/ListaElegir.svelte'
  import Ventana from '../../base/Ventana.svelte'

  interface Props {
    agendaApi: ClienteAgenda
    proveedores: ReadonlyArray<{ id: number; nombre: string }>
    alHecho: () => void
    alCerrar: () => void
  }
  let { agendaApi, proveedores, alHecho, alCerrar }: Props = $props()

  const audio = crearAudioWeb()
  const clave = crypto.randomUUID()

  let proveedorId = $state('')
  let errorProveedor = $state<string | null>(null)
  let concepto = $state('')
  let monto = $state('')
  let vence = $state('')
  let repite = $state<'no' | 'mensual'>('no')
  let enviando = $state(false)
  let errorConcepto = $state<string | null>(null)
  let errorMonto = $state<string | null>(null)
  let errorVence = $state<string | null>(null)
  let repetido = $state<string | null>(null)
  let errorGeneral = $state<string | null>(null)
  let campoConcepto: HTMLInputElement | undefined = $state()
  let campoMonto: HTMLInputElement | undefined = $state()

  const centavos = $derived(parsearCentavos(sinComaFinal(monto)))

  onMount(() => document.getElementById('pago-para')?.focus())

  function limpiar(): void {
    errorProveedor = errorConcepto = errorMonto = errorVence = errorGeneral = null
    repetido = null
  }

  function alEscribirMonto(ev: Event): void {
    const c = ev.currentTarget as HTMLInputElement
    monto = entradaDesdeTexto(c.value)
    c.value = formatearEntrada(monto)
    limpiar()
  }

  function campoDelError(mensaje: string): 'concepto' | 'monto' | 'vence' | null {
    const m = mensaje.toLowerCase()
    if (m.includes('fecha')) return 'vence'
    if (m.includes('monto')) return 'monto'
    if (m.includes('concepto')) return 'concepto'
    return null
  }

  async function anotar(aceptarRepetido: boolean): Promise<void> {
    if (enviando) return
    limpiar()
    if (proveedorId === '') {
      audio.error()
      errorProveedor = 'Elegí el proveedor.'
      document.getElementById('pago-para')?.focus()
      return
    }
    if (concepto.trim() === '') {
      audio.error()
      errorConcepto = 'Escribí el concepto (hasta 120 letras).'
      campoConcepto?.focus()
      return
    }
    if (centavos === null || centavos <= 0) {
      audio.error()
      errorMonto = 'El monto tiene que ser mayor que cero.'
      campoMonto?.focus()
      return
    }
    if (vence === '') {
      audio.error()
      errorVence = 'Elegí cuándo vence.'
      return
    }
    enviando = true
    try {
      await agendaApi.crearPago({ claveSolicitud: clave, proveedorId: Number(proveedorId), concepto: concepto.trim(), montoCentavos: centavos, vence, aceptarRepetido, repite: repite === 'mensual' ? 'mensual' : null })
      alHecho()
    } catch (e) {
      audio.error()
      if (e instanceof ErrorApi) {
        const accion = accionErrorPago(e.codigo)
        const campo = accion === 'campo' ? campoDelError(e.message) : null
        if (accion === 'cargar_igual') repetido = e.message
        else if (campo === 'vence') errorVence = e.message
        else if (campo === 'monto') errorMonto = e.message
        else if (campo === 'concepto') errorConcepto = e.message
        else errorGeneral = mensajeError(e)
      } else errorGeneral = mensajeError(e)
    } finally {
      enviando = false
    }
    // El botón quedó sin foco mientras estaba apagado: vuelve a la ventana, para que Esc siga andando.
    await tick()
    if (document.activeElement === document.body) campoConcepto?.focus()
  }

  /** Enter confirma, como en las demás ventanas (U-070). */
  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'Enter' || !(ev.target instanceof HTMLInputElement) || ev.repeat || ev.defaultPrevented || esDeRafaga(ev)) return
    ev.preventDefault()
    void anotar(repetido !== null)
  }
</script>

<Ventana titulo="Anotar un pago" onCerrar={alCerrar} cerrarDeshabilitado={enviando} testid="modal-pago-nuevo" onkeydown={alTeclear}>
  <ListaElegir
    id="pago-para"
    rotulo="Proveedor"
    bind:value={proveedorId}
    error={errorProveedor}
    data-testid="pago-proveedor"
    disabled={enviando}
    onchange={limpiar}
  >
    <option value="">Elegí el proveedor</option>
    {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
  </ListaElegir>
  <Campo rotulo="Concepto" bind:elemento={campoConcepto} bind:value={concepto} oninput={(ev) => { concepto = ev.currentTarget.value; limpiar() }} maxlength={120} error={errorConcepto} data-testid="pago-concepto" />
  <div class="flex gap-2.5">
    <Campo class="flex-1" rotulo="Importe" bind:elemento={campoMonto} importe value={formatearEntrada(monto)} oninput={alEscribirMonto} inputmode="decimal" error={errorMonto} data-testid="pago-monto" />
    <Campo class="flex-1" rotulo="Vence" type="date" bind:value={vence} oninput={(ev) => { vence = ev.currentTarget.value; limpiar() }} error={errorVence} data-testid="pago-vence" />
  </div>
  <ListaElegir rotulo="Se repite" bind:value={repite} disabled={enviando} data-testid="pago-repite" onchange={limpiar}>
    <option value="no">No se repite</option>
    <option value="mensual">Todos los meses</option>
  </ListaElegir>
  {#if repetido}
    <Aviso tipo="atencion" titulo={repetido} testid="pago-repetido" />
  {/if}
  {#if errorGeneral}<Aviso tipo="error" titulo={errorGeneral} rol="alert" testid="pago-error" />{/if}

  {#snippet pie()}
    <Boton disabled={enviando} data-testid="pago-cancelar" onclick={alCerrar}>Volver</Boton>
    <Boton variante="principal" icono="listo" disabled={enviando} data-testid={repetido ? 'pago-cargar-igual' : 'pago-anotar'} onclick={() => void anotar(repetido !== null)}>{enviando ? 'Enviando…' : 'Anotar'}</Boton>
  {/snippet}
</Ventana>
