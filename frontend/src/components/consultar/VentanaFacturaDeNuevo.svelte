<script lang="ts">
  // «Facturar de nuevo» una venta cuya factura se anuló con Nota de Crédito (RF-38, ADR 0109 y 0124, RN-21). No mueve
  // plata: pide el PIN del Dueño y el backend decide cuánto. Si hay más de una (un QR y la «C») se elige; va de a una.
  // Muestra a nombre de quién sale y deja corregirlo: anular por un DNI o un CUIT mal cargado es lo más común. El CUIT
  // que factura se elige solo en la «C»: un pago digital sale con el de la cuenta que lo cobró (RN-16).
  import { onMount, tick } from 'svelte'
  import { ErrorApi, mensajeError } from '../../lib/api'
  import { crearAudioWeb } from '../../lib/audio'
  import { TIPOS_DOCUMENTO } from '../../lib/cobro'
  import { formatearPantalla } from '../../lib/dinero'
  import { armarDeNuevo, leerOpcionesDeNuevo, rubrosAConfirmar, textoFacturaDeNuevo, textoReceptorDeNuevo, type OpcionesDeNuevo } from '../../lib/facturaDeNuevo'
  import { opcionesCondicion } from '../../lib/pendientes'
  import { crearGuardaRafaga } from '../../lib/rafaga'
  import { numeroVentaCorto } from '../../lib/ventasLista'
  import { api } from '../../stores/sesion.svelte'
  import { esDeRafaga } from '../../teclado/lectorDom'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Casilla from '../base/Casilla.svelte'
  import Circulos from '../base/Circulos.svelte'
  import ErrorCampo from '../base/ErrorCampo.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import PinEnVentana from '../base/PinEnVentana.svelte'
  import { pinDirecto } from '../../lib/ventanaPin'
  import { operador } from '../../stores/operador.svelte'
  import Ventana from '../base/Ventana.svelte'

  let {
    ventaId,
    numeroTicket,
    onListo,
    onVolver,
  }: {
    ventaId: number
    numeroTicket: number
    onListo: (montoCentavos: number) => void
    onVolver: () => void
  } = $props()

  const audio = crearAudioWeb()
  // Con el Dueño ya verificado no se pide (RN-21, propuesta 0142).
  const sinPin = $derived(pinDirecto(operador.operador))
  let pin = $state('')
  let enviando = $state(false)
  let error = $state<string | null>(null)
  let campo: HTMLInputElement | undefined = $state()
  let facturas = $state<OpcionesDeNuevo[]>([])
  let elegida = $state(0) // id del pago; 0 = la «C»
  let errorCarga = $state<string | null>(null)
  let noSePuede = $state(false) // lo dijo el backend; no es una falla de conexión, y no se pide el PIN
  let notaRechazada = $state(false) // se resuelve en Facturas pendientes: reintentar acá da lo mismo
  let dialogo: HTMLDivElement | undefined = $state()
  let quien = $state<'MISMO' | 'FINAL' | 'OTRO'>('MISMO')
  let docTipo = $state<80 | 86 | 96>(96)
  let docNro = $state('')
  let condicion = $state(5)
  let cuit = $state('')
  let rubroConfirmado = $state(false)
  let errorDatos = $state<{ campo: 'documento' | 'cuit'; mensaje: string } | null>(null)
  let campoNro: HTMLInputElement | undefined = $state()

  const opciones = $derived(facturas.find((f) => (f.pagoId ?? 0) === elegida) ?? null)
  const rubros = $derived(opciones === null ? [] : rubrosAConfirmar(opciones, cuit))
  const guarda = crearGuardaRafaga<{ docNro: string }>({
    capturar: () => ({ docNro }),
    aplicar: (s) => (docNro = s.docNro),
    esDeRafaga,
  })


  async function cargar(): Promise<void> {
    try {
      facturas = await leerOpcionesDeNuevo(api, ventaId)
      elegir(facturas[0])
      errorCarga = null
      if (noSePuede) {
        noSePuede = false
        await tick()
        campo?.focus()
      }
    } catch (e) {
      noSePuede = e instanceof ErrorApi && e.estado === 409
      notaRechazada = noSePuede && (e as ErrorApi).codigo === 'comprobante_rechazado'
      errorCarga = mensajeError(e)
      if (noSePuede) dialogo?.focus()
    }
  }

  /** Otra factura: vuelve a salir como la anulada. */
  function elegir(o: OpcionesDeNuevo): void {
    elegida = o.pagoId ?? 0
    cuit = o.cuits.some((c) => c.cuit === o.cuit) ? o.cuit : ''
    quien = 'MISMO'
    docNro = ''
    rubroConfirmado = false
    errorDatos = null
    error = null
  }

  export async function confirmar(): Promise<void> {
    if (enviando || notaRechazada) return
    if (opciones === null) {
      if (errorCarga !== null) await cargar()
      return
    }
    error = null
    const armado = armarDeNuevo(opciones, { cliente: quien === 'OTRO' ? { docTipo, docNro, condicionIva: condicion } : quien === 'FINAL' ? 'CONSUMIDOR_FINAL' : null, cuit, rubroConfirmado })
    if (!armado.valido) {
      audio.error()
      errorDatos = armado
      if (armado.campo === 'documento') campoNro?.focus()
      return
    }
    if (!sinPin && pin.length < 4) {
      audio.error()
      error = 'Ingresá el PIN del Dueño.'
      campo?.focus()
      return
    }
    enviando = true
    try {
      const r = await api.pedir<{ monto_centavos: number }>('POST', `/api/ventas/${ventaId}/factura-de-nuevo`, { ...armado.cuerpo, pin })
      onListo(r.monto_centavos)
    } catch (e) {
      audio.error()
      if (e instanceof ErrorApi && e.codigo === 'receptor_requerido') {
        // Llega al tope (RN-09): el PIN todavía no se miró, falta el documento.
        quien = 'OTRO'
        errorDatos = { campo: 'documento', mensaje: e.message }
        enviando = false
        await tick()
        campoNro?.focus()
        return
      }
      pin = ''
      error = mensajeError(e)
      if (sinPin && e instanceof ErrorApi && e.codigo === 'pin_requerido') {
        await operador.alPinRequerido()
        await tick()
      }
      campo?.focus()
    } finally {
      enviando = false
    }
  }

  onMount(() => {
    campo?.focus()
    void cargar()
  })
</script>

<Ventana
  bind:dialogo
  titulo="Facturar de nuevo"
  tituloSufijo={`Venta ${numeroVentaCorto(numeroTicket)}`}
  onCerrar={onVolver}
  cerrarDeshabilitado={enviando}
  tamano="max-w-150"
  testid="ventana-factura-de-nuevo"
  ariaCerrar="Volver a Ventas"
>
  {#if facturas.length > 1}
    <Circulos
      rotulo="¿Qué factura? Se hace de a una."
      testid="de-nuevo-factura"
      opciones={facturas.map((f) => ({ id: f.pagoId ?? 0, nombre: textoFacturaDeNuevo(f) }))}
      elegido={elegida}
      deshabilitado={enviando}
      onElegir={(id) => {
        const f = facturas.find((x) => (x.pagoId ?? 0) === id)
        if (f) elegir(f)
      }}
    />
  {/if}
  {#if opciones !== null && opciones.pagoId !== null}
    <p class="m-0 text-control" data-testid="de-nuevo-que">
      La factura de este pago se anuló. Sale otra Factura C{#if facturas.length === 1}: <b>{textoFacturaDeNuevo(opciones)}</b>{:else}&nbsp;por <b>{formatearPantalla(opciones.montoCentavos)}</b>{/if}.<br />
      Sale con el CUIT de la cuenta que cobró. No mueve plata.
    </p>
  {:else if errorCarga === null}
    <p class="m-0 text-control">La factura de esta venta se anuló. Sale otra Factura C por lo anulado{#if opciones}: <b>{formatearPantalla(opciones.montoCentavos)}</b>{/if}. No mueve plata.</p>
  {/if}
  {#if errorCarga !== null}
    <Aviso
      tipo={noSePuede ? 'atencion' : 'error'}
      titulo={noSePuede ? 'Ahora no se puede facturar de nuevo.' : 'No se pudo ver a nombre de quién sale.'}
      texto={errorCarga}
      accion={notaRechazada ? { texto: 'Ir a Facturas', href: '#/facturacion-pendiente' } : undefined}
      testid="de-nuevo-no-se-puede"
    />
  {:else if opciones !== null}
    <Circulos
      rotulo="¿A nombre de quién?"
      testid="de-nuevo-quien"
      opciones={[
        { id: 'MISMO', nombre: 'Igual que la anulada', detalle: textoReceptorDeNuevo(opciones.receptor) },
        ...(opciones.pagoId !== null && opciones.receptor.docTipo !== 99 ? [{ id: 'FINAL' as const, nombre: 'Consumidor final', detalle: 'sin documento' }] : []),
        { id: 'OTRO', nombre: 'Otro cliente' },
      ]}
      elegido={quien}
      deshabilitado={enviando}
      onElegir={(v) => {
        quien = v
        errorDatos = null
      }}
    />
    {#if quien === 'OTRO'}
      <div class="flex items-start gap-2">
        <ListaElegir
          rotulo="Documento"
          class="w-27.5 shrink-0"
          bind:value={docTipo}
          opciones={TIPOS_DOCUMENTO.map((t) => ({ id: t.tipo, nombre: t.nombre }))}
          disabled={enviando}
          data-testid="de-nuevo-doc-tipo"
          onchange={() => (errorDatos = null)}
        />
        <Campo
          rotulo="Número"
          class="flex-1"
          aria-label="Número de documento"
          inputmode="numeric"
          value={docNro}
          bind:elemento={campoNro}
          error={errorDatos?.campo === 'documento' ? errorDatos.mensaje : null}
          disabled={enviando}
          onkeydown={(ev) => guarda.alTeclear(ev)}
          oninput={(ev) => {
            const v = (ev.currentTarget as HTMLInputElement).value
            if (guarda.restaurarSi(ev, (s) => v === s.docNro)) return
            docNro = v
            errorDatos = null
          }}
        />
        <ListaElegir
          rotulo="Condición frente al IVA"
          class="flex-[1.4]"
          bind:value={condicion}
          opciones={opcionesCondicion(condicion).map((o) => ({ id: o.id, nombre: o.descripcion }))}
          disabled={enviando}
          data-testid="de-nuevo-condicion"
          onchange={() => (errorDatos = null)}
        />
      </div>
    {/if}
    {#if opciones.pagoId === null}
      <ListaElegir
        rotulo="CUIT que factura"
        value={cuit}
        opciones={[
          ...(opciones.cuits.some((c) => c.cuit === opciones?.cuit) ? [] : [{ id: '', nombre: 'Elegí el CUIT' }]),
          ...opciones.cuits.map((c) => ({ id: c.cuit, nombre: `${c.razonSocial} · ${c.cuit}` })),
        ]}
        error={errorDatos?.campo === 'cuit' ? errorDatos.mensaje : null}
        disabled={enviando}
        data-testid="de-nuevo-cuit"
        onchange={(v) => {
          cuit = v
          rubroConfirmado = false
          errorDatos = null
        }}
      />
    {/if}
    {#if rubros.length > 0}
      <Aviso tipo="atencion" titulo={`Ese CUIT no factura ${rubros.join(', ')}.`} texto="La venta tiene productos de ese rubro." testid="de-nuevo-rubro" />
      <Casilla bind:checked={rubroConfirmado} texto="Facturar igual con ese CUIT" disabled={enviando} data-testid="de-nuevo-rubro-confirmar" onchange={() => (errorDatos = null)} />
    {/if}
  {/if}
  {#if !noSePuede && !sinPin}<PinEnVentana bind:value={pin} bind:elemento={campo} {error} disabled={enviando} />{/if}
  {#if sinPin && error}<ErrorCampo como="p">{error}</ErrorCampo>{/if}
  {#snippet pie()}
    <Boton sinFoco disabled={enviando} onclick={onVolver}>Volver</Boton>
    {#if !notaRechazada}<Boton variante="principal" sinFoco data-testid="factura-de-nuevo-confirmar" disabled={enviando || (opciones === null && errorCarga === null)} onclick={() => void confirmar()}>{enviando ? 'Enviando…' : errorCarga !== null ? 'Reintentar' : 'Facturar de nuevo'}</Boton>{/if}
  {/snippet}
</Ventana>
