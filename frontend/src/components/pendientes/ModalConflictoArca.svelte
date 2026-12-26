<script lang="ts">
  import PinEnVentana from '../base/PinEnVentana.svelte'
  // Conflicto al destrabar (lámina I-Conflicto-de-numero): ARCA tiene otra cosa con ese número. Lo de ARCA y lo propio
  // lado a lado (documentos enmascarados), y destrabar con motivo y PIN (decisión 11, ADR 0045). El foco arranca en el
  // texto: un Enter al abrir no destraba nada.
  import { untrack } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { crearAudioWeb } from '../../lib/audio'
  import { MOTIVO_MAX, filasConflicto, numeroComprobante, validarMotivo } from '../../lib/pendientes'
  import type { ConflictoArca } from '../../lib/pendientesApi'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Circulos from '../base/Circulos.svelte'
  import Icono from '../base/Icono.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { crearPinInline } from './pinInline.svelte'

  let {
    conflicto,
    puntoVenta,
    negocio,
    motivoInicial = '',
    enviar,
    alCopiar,
    alTerminar,
    alCancelar,
    onEnviando,
  }: {
    conflicto: ConflictoArca
    puntoVenta: number
    negocio: string
    motivoInicial?: string
    /** `numeroArca`: «Sí, con otro número». */
    enviar: (pin: string, motivo: string, numeroArca?: number) => Promise<unknown>
    alCopiar: () => void
    alTerminar: (r: { hecho: boolean; error?: unknown }) => void
    alCancelar: () => void
    onEnviando?: (v: boolean) => void
  } = $props()

  const audio = crearAudioWeb()
  const pin = crearPinInline()
  const ID_FORM = 'form-conflicto-arca'
  const filas = $derived(filasConflicto(conflicto.arca, conflicto.propio, puntoVenta))
  let motivo = $state(untrack(() => motivoInicial))
  let error = $state('')
  let yaEsta = $state(false)
  let numero = $state('')
  let errorNumero = $state('')
  // Lo que contestó ARCA o el backend sobre el número: se queda en la ventana para corregirlo.
  let errorArca = $state('')
  const DEL_NUMERO = new Set(['no_detenida', 'no_trabado', 'numero_usado', 'numero_no_esta', 'otra_factura', 'serie_ocupada', 'consulta_fallida', 'consulta_ambigua', 'datos_invalidos'])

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
      if (!/^\d{1,8}$/.test(numero.trim()) || Number(numero) <= 0) {
        audio.error()
        errorNumero = 'Escribí el número que le dio ARCA.'
        return
      }
      numeroArca = Number(numero)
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

<Ventana titulo="ARCA tiene otra cosa con ese número" tamano="max-w-165" onCerrar={alCancelar} cerrarDeshabilitado={pin.enviando}>
  <p tabindex="-1" data-foco-inicial class="sin-aro m-0 text-control outline-none" data-testid="conflicto-inicio">
    El número <b>{numeroComprobante(puntoVenta, conflicto.propio.numero)}</b> ya figura en ARCA, pero con datos distintos. No se reenvía sola para no duplicar.
  </p>
  <div class="shrink-0 overflow-hidden rounded-control border border-linea text-control" role="table" aria-label="Comparación" data-testid="comparacion-conflicto">
    <div role="row" class="flex h-6.5 items-center gap-2.5 bg-azul px-3 text-minimo font-bold text-white">
      <span role="columnheader" class="w-37.5 shrink-0"><span class="sr-only">Dato</span></span>
      <span role="columnheader" class="min-w-0 flex-1">En ARCA</span>
      <span role="columnheader" class="min-w-0 flex-1">En tu sistema</span>
    </div>
    {#each filas as f (f.etiqueta)}
      <div role="row" class="flex min-h-8 items-center gap-2.5 border-b border-linea-renglon px-3 last:border-b-0" data-difiere={f.difiere ? 'si' : 'no'}>
        <span role="rowheader" class="w-37.5 shrink-0">{f.etiqueta}</span>
        <span role="cell" class="flex min-w-0 flex-1 items-center gap-1 {f.difiere ? 'font-semibold text-error' : ''}">
          {#if f.difiere}<Icono nombre="atencion" tamano={13} /><span class="sr-only">Distinto:</span>{/if}{f.arca}
        </span>
        <span role="cell" class="min-w-0 flex-1">{f.propio}</span>
      </div>
    {/each}
  </div>
  <Aviso tipo="atencion" titulo="La serie {negocio} · Punto de venta {puntoVenta} queda trabada hasta que lo resuelvas." texto="Las demás series siguen facturando." />
  <form id={ID_FORM} class="flex flex-col gap-3" onsubmit={confirmar}>
    <Circulos
      rotulo="¿Esta factura ya está hecha en ARCA?"
      testid="ya-en-arca"
      deshabilitado={pin.enviando}
      opciones={[
        { id: 'no', nombre: 'No', detalle: 'queda como rechazada y suelta el número; después la reenviás o la descartás' },
        { id: 'si', nombre: 'Sí, con otro número', detalle: 'poné el número que le dio ARCA y queda facturada' },
      ]}
      elegido={yaEsta ? 'si' : 'no'}
      onElegir={(v) => {
        yaEsta = v === 'si'
        // Con «No» no queda un número escrito que se ignore al destrabar (I25).
        if (!yaEsta) numero = ''
        errorNumero = ''
        errorArca = ''
      }}
    />
    <div class="flex items-start gap-2">
      <Campo
        rotulo="Motivo"
        class="flex-[1.6]"
        bind:value={motivo}
        error={error || null}
        maxlength={MOTIVO_MAX + 50}
        data-testid="campo-motivo"
        readonly={pin.enviando}
        oninput={(ev) => {
          motivo = ev.currentTarget.value
          error = ''
        }}
        onkeydown={sinEnter}
      />
      <Campo
        rotulo="Número en ARCA (solo si ya está)"
        class="flex-1"
        bind:value={numero}
        error={errorNumero || null}
        inputmode="numeric"
        disabled={!yaEsta}
        data-testid="campo-numero-arca"
        readonly={pin.enviando}
        oninput={(ev) => {
          numero = ev.currentTarget.value
          errorNumero = ''
          errorArca = ''
        }}
        onkeydown={sinEnter}
      />
    </div>
    {#if errorArca}<Aviso tipo="error" titulo={errorArca} rol="alert" />{/if}
    {#if !pin.oculto}<PinEnVentana errorChico texto="Destrabar una serie pide el PIN del Dueño y queda registrado." bind:value={pin.pin} error={pin.error} disabled={pin.bloqueado || pin.enviando} />{/if}
    {#if pin.enviando}<p class="m-0 text-control font-semibold" role="status" data-testid="consultando-arca">Consultando a ARCA… puede tardar unos segundos.</p>{/if}
  </form>
  {#snippet pie()}
    <Boton class="mr-auto" onclick={alCopiar}>Copiar los datos</Boton>
    <Boton disabled={pin.enviando} onclick={alCancelar}>Volver</Boton>
    <Boton variante="peligro" type="submit" form={ID_FORM} disabled={pin.enviando || pin.bloqueado} data-testid="liberar-numero">
      {pin.enviando ? 'Un momento…' : 'Destrabar la serie'}
    </Boton>
  {/snippet}
</Ventana>
