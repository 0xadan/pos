<script lang="ts">
  // «Facturar de nuevo» una venta cuya Factura C se anuló con Nota de Crédito (RF-38, ADR 0109, RN-21). No mueve plata:
  // pide el PIN del Dueño y el backend decide cuánto (lo anulado que ningún pago volvió a facturar). Muestra a nombre de
  // quién y con qué CUIT sale, y deja corregir los dos: anular por un DNI o un CUIT mal cargado es lo más común.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { crearAudioWeb } from '../../lib/audio'
  import { TIPOS_DOCUMENTO } from '../../lib/cobro'
  import { formatearPantalla } from '../../lib/dinero'
  import { armarDeNuevo, leerOpcionesDeNuevo, rubrosAConfirmar, textoReceptorDeNuevo, type OpcionesDeNuevo } from '../../lib/facturaDeNuevo'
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
  import ListaElegir from '../base/ListaElegir.svelte'
  import PinEnVentana from '../base/PinEnVentana.svelte'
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
  let pin = $state('')
  let enviando = $state(false)
  let error = $state<string | null>(null)
  let campo: HTMLInputElement | undefined = $state()
  let opciones = $state<OpcionesDeNuevo | null>(null)
  let errorCarga = $state<string | null>(null)
  let quien = $state<'MISMO' | 'OTRO'>('MISMO')
  let docTipo = $state<80 | 86 | 96>(96)
  let docNro = $state('')
  let condicion = $state(5)
  let cuit = $state('')
  let rubroConfirmado = $state(false)
  let errorDatos = $state<{ campo: 'documento' | 'cuit'; mensaje: string } | null>(null)
  let campoNro: HTMLInputElement | undefined = $state()

  const rubros = $derived(opciones === null ? [] : rubrosAConfirmar(opciones, cuit))
  const guarda = crearGuardaRafaga<{ docNro: string }>({
    capturar: () => ({ docNro }),
    aplicar: (s) => (docNro = s.docNro),
    esDeRafaga,
  })

  const mensajeDe = (e: unknown): string => (e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO)

  async function cargar(): Promise<void> {
    errorCarga = null
    try {
      const o = await leerOpcionesDeNuevo(api, ventaId)
      opciones = o
      cuit = o.cuits.some((c) => c.cuit === o.cuit) ? o.cuit : ''
    } catch (e) {
      errorCarga = mensajeDe(e)
    }
  }

  export async function confirmar(): Promise<void> {
    if (enviando) return
    if (opciones === null) {
      if (errorCarga !== null) await cargar()
      return
    }
    const armado = armarDeNuevo(opciones, { cliente: quien === 'OTRO' ? { docTipo, docNro, condicionIva: condicion } : null, cuit, rubroConfirmado })
    if (!armado.valido) {
      audio.error()
      errorDatos = armado
      if (armado.campo === 'documento') campoNro?.focus()
      return
    }
    if (pin.length < 4) {
      audio.error()
      error = 'Ingresá el PIN del Dueño.'
      campo?.focus()
      return
    }
    enviando = true
    error = null
    try {
      const r = await api.pedir<{ monto_centavos: number }>('POST', `/api/ventas/${ventaId}/factura-de-nuevo`, { ...armado.cuerpo, pin })
      onListo(r.monto_centavos)
    } catch (e) {
      pin = ''
      audio.error()
      error = mensajeDe(e)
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
  titulo="Facturar de nuevo"
  tituloSufijo={`Venta ${numeroVentaCorto(numeroTicket)}`}
  onCerrar={onVolver}
  cerrarDeshabilitado={enviando}
  tamano="max-w-150"
  testid="ventana-factura-de-nuevo"
  ariaCerrar="Volver a Ventas"
>
  <p class="m-0 text-control">La factura de esta venta se anuló. Sale otra Factura C por lo anulado{#if opciones}: <b>{formatearPantalla(opciones.montoCentavos)}</b>{/if}. No mueve plata.</p>
  {#if errorCarga !== null}
    <Aviso tipo="error" titulo="No se pudo ver a nombre de quién sale." texto={errorCarga} />
  {:else if opciones !== null}
    <Circulos
      rotulo="A nombre de"
      testid="de-nuevo-quien"
      opciones={[
        { id: 'MISMO', nombre: textoReceptorDeNuevo(opciones.receptor), detalle: 'como la anulada' },
        { id: 'OTRO', nombre: 'Otro documento' },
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
    {#if rubros.length > 0}
      <Aviso tipo="atencion" titulo={`Ese CUIT no factura ${rubros.join(', ')}.`} texto="La venta tiene productos de ese rubro." testid="de-nuevo-rubro" />
      <Casilla bind:checked={rubroConfirmado} texto="Facturar igual con ese CUIT" disabled={enviando} data-testid="de-nuevo-rubro-confirmar" onchange={() => (errorDatos = null)} />
    {/if}
  {/if}
  <PinEnVentana bind:value={pin} bind:elemento={campo} {error} disabled={enviando} />
  {#snippet pie()}
    <Boton sinFoco disabled={enviando} onclick={onVolver}>Volver</Boton>
    <Boton variante="principal" sinFoco data-testid="factura-de-nuevo-confirmar" disabled={enviando || (opciones === null && errorCarga === null)} onclick={() => void confirmar()}>{enviando ? 'Enviando…' : errorCarga !== null ? 'Reintentar' : 'Facturar de nuevo'}</Boton>
  {/snippet}
</Ventana>
