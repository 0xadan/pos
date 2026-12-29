<script lang="ts">
  import PinEnVentana from '../base/PinEnVentana.svelte'
  // Corregir y reenviar un rechazado (lámina I-Corregir-y-reenviar): receptor precargado y editable, y PIN en la misma
  // ventana. En la nota de crédito el cliente no se edita: es el de la factura (ADR 0044). El lector se ignora (RN-15).
  import { untrack } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { TIPOS_DOCUMENTO } from '../../lib/cobro'
  import { DOC_SIN_IDENTIFICAR, MOTIVO_MAX, numeroDeVenta, opcionesCondicion, receptorDelReenvio } from '../../lib/pendientes'
  import type { ReceptorCompleto } from '../../lib/pendientesApi'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { crearPinInline } from './pinInline.svelte'

  let {
    inicial,
    editable,
    tipo,
    monto,
    contexto,
    rechazo = '',
    enviar,
    alTerminar,
    alCancelar,
    onEnviando,
  }: {
    inicial: ReceptorCompleto | null
    editable: boolean
    /** «Factura C» por «$8.300» · «venta 79 · El Molino». */
    tipo: string
    monto: string
    contexto: string
    /** Lo que dijo ARCA. */
    rechazo?: string
    /** Receptor corregido, o null si va igual (nota de crédito, o factura sin documento). */
    enviar: (pin: string, receptor: ReceptorCompleto | null, motivo: string) => Promise<unknown>
    alTerminar: (r: { hecho: boolean; error?: unknown }) => void
    alCancelar: () => void
    onEnviando?: (v: boolean) => void
  } = $props()

  const audio = crearAudioWeb()
  const pin = crearPinInline()
  const ID_FORM = 'form-receptor-reenvio'
  // La que salió sin documento abre con el número vacío: así se reenvía igual, o se le escribe uno.
  const sinDocumento = untrack(() => inicial?.docTipo === DOC_SIN_IDENTIFICAR)
  let docTipo = $state(untrack(() => (sinDocumento ? 96 : (inicial?.docTipo ?? 96))))
  // El DNI se muestra con puntos; la validación los saca.
  let docNro = $state(untrack(() => (sinDocumento ? '' : inicial?.docTipo === 96 ? numeroDeVenta(Number(inicial.docNro)) : (inicial?.docNro ?? ''))))
  let motivo = $state('')
  let condicion = $state(untrack(() => inicial?.condicionIva ?? 5))
  let error = $state('')

  async function confirmar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    let receptor: ReceptorCompleto | null = null
    if (editable) {
      const r = receptorDelReenvio(inicial, docTipo as 80 | 86 | 96, docNro, condicion)
      if (!r.valido) {
        audio.error()
        error = r.mensaje
        return
      }
      receptor = r.receptor
    }
    onEnviando?.(true)
    const res = await pin.enviar((p) => enviar(p, receptor, motivo))
    onEnviando?.(false)
    if (res === null) {
      if (pin.error) audio.error()
      return
    }
    alTerminar(res)
  }
</script>

<Ventana titulo={editable ? 'Corregir y reenviar' : 'Reenviar la nota de crédito'} tamano="max-w-150" onCerrar={alCancelar} cerrarDeshabilitado={pin.enviando}>
  <p class="m-0 text-control">{tipo} por <b>{monto}</b> · {contexto}</p>
  {#if rechazo}<Aviso tipo="error" titulo="ARCA la rechazó:" texto={rechazo} />{/if}
  {#if !editable}
    <p class="m-0 text-control" data-testid="aviso-receptor-nc">En una nota de crédito el cliente es el mismo de la factura y no se cambia. Se manda de nuevo a ARCA.</p>
  {/if}
  <form id={ID_FORM} class="flex flex-col gap-3" onsubmit={confirmar}>
    {#if editable}
      <div class="flex items-start gap-2">
        <ListaElegir
          rotulo="Documento"
          class="w-27.5 shrink-0"
          bind:value={docTipo}
          opciones={TIPOS_DOCUMENTO.map((t) => ({ id: t.tipo, nombre: t.nombre }))}
          disabled={pin.enviando}
          data-testid="reenvio-doc-tipo"
          onchange={() => (error = '')}
        />
        <Campo
          rotulo="Número"
          class="flex-1"
          aria-label="Número de documento"
          data-foco-inicial
          inputmode="numeric"
          bind:value={docNro}
          invalido={error !== ''}
          readonly={pin.enviando}
          oninput={(ev) => {
            docNro = ev.currentTarget.value
            error = ''
          }}
        />
        <ListaElegir
          rotulo="Condición frente al IVA"
          class="flex-[1.4]"
          bind:value={condicion}
          opciones={opcionesCondicion(condicion).map((o) => ({ id: o.id, nombre: o.descripcion }))}
          disabled={pin.enviando}
          data-testid="reenvio-condicion"
          onchange={() => (error = '')}
        />
      </div>
    {/if}
    <Campo
      rotulo="Motivo de la corrección"
      bind:value={motivo}
      maxlength={MOTIVO_MAX}
      readonly={pin.enviando}
      data-testid="campo-motivo"
      oninput={(ev) => (motivo = ev.currentTarget.value)}
    />
    {#if error}<p class="m-0 text-detalle font-semibold text-error" role="alert">{error}</p>{/if}
    {#if !pin.oculto}<PinEnVentana errorChico texto={editable ? 'Corregir una factura rechazada pide el PIN del Dueño.' : 'Reenviar pide el PIN del Dueño.'} bind:value={pin.pin} error={pin.error} disabled={pin.bloqueado || pin.enviando} />{/if}
    {#if pin.enviando}<p class="m-0 text-control font-semibold" role="status" data-testid="consultando-arca">Consultando a ARCA… puede tardar unos segundos.</p>{/if}
  </form>
  {#snippet pie()}
    <Boton disabled={pin.enviando} onclick={alCancelar}>Volver</Boton>
    <Boton variante="principal" icono="listo" type="submit" form={ID_FORM} disabled={pin.enviando || pin.bloqueado} data-testid="receptor-seguir">
      {pin.enviando ? 'Un momento…' : 'Reenviar a ARCA'}
    </Boton>
  {/snippet}
</Ventana>
