<script lang="ts">
  import PinEnVentana from '../base/PinEnVentana.svelte'
  // Descartar y Destrabar (T-CERO-08, lámina I-Conflicto-de-numero; ADR 0045 y 0085): motivo y PIN en la misma
  // ventana. En una factura detenida al restaurar pregunta si ya está en ARCA y, si está, pide el número. Enter en los
  // campos de texto no envía (acciones sin vuelta atrás); en el PIN sí. El lector se ignora (RN-15).
  import { onMount, untrack } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { crearAudioWeb } from '../../lib/audio'
  import { AVISO_MOTIVO, MOTIVO_MAX, validarMotivo } from '../../lib/pendientes'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Circulos from '../base/Circulos.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { crearPinInline } from './pinInline.svelte'

  let {
    accion,
    detenida = false,
    resumen = '',
    enviar,
    alTerminar,
    alCancelar,
    onEnviando,
  }: {
    accion: 'descartar' | 'destrabar'
    /** Se restauró un backup: puede que ya esté en ARCA. */
    detenida?: boolean
    resumen?: string
    enviar: (pin: string, motivo: string, numeroArca?: number) => Promise<unknown>
    alTerminar: (r: { hecho: boolean; error?: unknown }) => void
    alCancelar: () => void
    onEnviando?: (v: boolean) => void
  } = $props()

  // Errores del número de ARCA: se corrigen en la misma ventana (contrato de `destrabar`).
  const DEL_NUMERO = new Set(['numero_usado', 'numero_no_esta', 'otra_factura', 'serie_ocupada', 'consulta_fallida', 'consulta_ambigua', 'datos_invalidos'])

  const audio = crearAudioWeb()
  const pin = crearPinInline()
  const ID_FORM = 'form-motivo-pendiente'
  const titulo = $derived(accion === 'descartar' ? 'Descartar la factura' : 'Destrabar la factura')
  let motivo = $state('')
  let numero = $state('')
  let yaEsta = $state(false)
  let error = $state('')
  let errorNumero = $state('')
  let errorArca = $state('')

  onMount(() => () => untrack(() => onEnviando?.(false)))

  async function confirmar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    const r = validarMotivo(motivo)
    if (!r.valido) {
      audio.error()
      error = r.mensaje
      return
    }
    let numeroArca: number | undefined
    if (yaEsta) {
      numeroArca = Number(numero.trim())
      if (!/^\d{1,8}$/.test(numero.trim()) || numeroArca <= 0) {
        audio.error()
        errorNumero = 'Escribí el número que le dio ARCA.'
        return
      }
    }
    errorArca = ''
    onEnviando?.(true)
    const res = await pin.enviar((p) => enviar(p, r.motivo, numeroArca))
    onEnviando?.(false)
    if (res === null) {
      if (pin.error) audio.error()
      return
    }
    if (!res.hecho && numeroArca !== undefined && res.error instanceof ErrorApi && DEL_NUMERO.has(res.error.codigo.toLowerCase())) {
      audio.error()
      errorArca = res.error.message
      return
    }
    alTerminar(res)
  }

  function sinEnter(ev: KeyboardEvent): void {
    if (ev.key === 'Enter') ev.preventDefault()
  }
</script>

<Ventana {titulo} tamano="max-w-165" onCerrar={alCancelar} cerrarDeshabilitado={pin.enviando}>
  {#if resumen}<p class="m-0 font-bold">{resumen}</p>{/if}
  <p class="m-0 text-control">
    {accion === 'descartar'
      ? 'El comprobante no se vuelve a enviar y queda como descartado.'
      : detenida
        ? 'Se restauró un backup y puede que esta factura ya haya salido. Buscala en ARCA antes de seguir.'
        : 'Le preguntamos a ARCA si ya la tiene y te mostramos qué hacer.'}
  </p>
  <form id={ID_FORM} class="flex flex-col gap-3" onsubmit={confirmar}>
    {#if detenida}
      <Circulos
        rotulo="¿Esta factura ya está hecha en ARCA?"
        testid="ya-en-arca"
        deshabilitado={pin.enviando}
        opciones={[
          { id: 'no', nombre: 'No', detalle: 'se vuelve a mandar a ARCA' },
          { id: 'si', nombre: 'Sí, ya está', detalle: 'poné el número que le dio ARCA y queda facturada' },
        ]}
        elegido={yaEsta ? 'si' : 'no'}
        onElegir={(v) => {
          yaEsta = v === 'si'
          errorNumero = ''
          errorArca = ''
        }}
      />
    {/if}
    <div class="flex items-start gap-2">
      <Campo
        rotulo="Motivo"
        class="flex-[1.6]"
        bind:value={motivo}
        error={error || null}
        maxlength={MOTIVO_MAX + 50}
        placeholder="Escribí por qué"
        aria-describedby="aviso-motivo-pendiente"
        data-testid="campo-motivo"
        readonly={pin.enviando}
        oninput={(ev) => {
          motivo = ev.currentTarget.value
          error = ''
        }}
        onkeydown={sinEnter}
      />
      {#if detenida}
        <Campo
          rotulo="Número en ARCA (solo si ya está)"
          class="flex-1"
          bind:value={numero}
          error={errorNumero || null}
          inputmode="numeric"
          disabled={!yaEsta}
          readonly={pin.enviando}
          data-testid="campo-numero-arca"
          oninput={(ev) => {
            numero = ev.currentTarget.value
            errorNumero = ''
            errorArca = ''
          }}
          onkeydown={sinEnter}
        />
      {/if}
    </div>
    <p id="aviso-motivo-pendiente" class="m-0 text-detalle text-tinta-suave" data-testid="aviso-motivo">{AVISO_MOTIVO}</p>
    {#if errorArca}<Aviso tipo="error" titulo={errorArca} rol="alert" testid="error-arca" />{/if}
    {#if !pin.oculto}<PinEnVentana errorChico texto={accion === 'descartar' ? 'Descartar una factura pide el PIN del Dueño y queda registrado.' : 'Destrabar una serie pide el PIN del Dueño y queda registrado.'} bind:value={pin.pin} error={pin.error} disabled={pin.bloqueado || pin.enviando} />{/if}
    {#if pin.enviando && accion === 'destrabar'}<p class="m-0 text-control font-semibold" role="status" data-testid="consultando-arca">Consultando a ARCA… puede tardar unos segundos.</p>{/if}
  </form>
  {#snippet pie()}
    <Boton tamano="normal" disabled={pin.enviando} onclick={alCancelar}>Volver</Boton>
    <Boton variante="peligro" type="submit" form={ID_FORM} disabled={pin.enviando || pin.bloqueado} data-testid="motivo-seguir">
      {pin.enviando ? 'Un momento…' : accion === 'descartar' ? 'Descartar la factura' : 'Destrabar'}
    </Boton>
  {/snippet}
</Ventana>
