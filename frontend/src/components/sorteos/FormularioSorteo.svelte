<script lang="ts">
  // Sorteo nuevo y editar (RF-100, RN-32, RN-21, RN-15; láminas P-Sorteo-nuevo-* y -editar-con-numeros). Con números
  // entregados solo cambian el nombre y el enlace. El costo, el margen y los ejemplos los calcula el backend.
  import { onDestroy, onMount, tick, untrack } from 'svelte'
  import { mensajeError } from '../../lib/api'
  import { crearClienteConfiguracion } from '../../lib/configuracionApi'
  import { formatearPantalla, importeLinea, parsearCentavos } from '../../lib/dinero'
  import { conIntentos } from '../../lib/dispositivosApi'
  import type { ClienteProductos, Producto } from '../../lib/productosApi'
  import type { ClienteSorteosApi, CostoSorteo as Costo, FichaSorteo } from '../../lib/sorteosApi'
  import { cuponDeMuestra } from '../../lib/sorteosCupon'
  import { pidePinSorteo, resultadoDialogo } from '../../lib/sorteosDialogos'
  import {
    PRODUCTO_SIN_COSTO,
    campoDeError,
    cuerpoSorteo,
    enteroPositivo,
    erroresSorteo,
    estadoDeSorteo,
    formDesdeSorteo,
    formNuevo,
    premioDelCuerpo,
    soloNombreYEnlace,
    textoEjemplos,
    type CampoSorteo,
    type FormSorteo,
    type ProductoForm,
  } from '../../lib/sorteosVista'
  import { pasoPinAlConfirmar, pinDirecto } from '../../lib/ventanaPin'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { anotarSinGuardar } from '../../stores/sinGuardar.svelte'
  import Aviso from '../base/Aviso.svelte'
  import BloqueFicha from '../base/BloqueFicha.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import CampoFecha from '../base/CampoFecha.svelte'
  import ErrorCampo from '../base/ErrorCampo.svelte'
  import Estado from '../base/Estado.svelte'
  import Icono from '../base/Icono.svelte'
  import Panel from '../base/Panel.svelte'
  import PinEnVentana from '../base/PinEnVentana.svelte'
  import BuscarProductoOferta from '../ofertas/BuscarProductoOferta.svelte'
  import CampoOferta from '../ofertas/CampoOferta.svelte'
  import CostoSorteo from './CostoSorteo.svelte'
  import VistaCupon from './VistaCupon.svelte'

  interface Props {
    cliente: ClienteSorteosApi
    productosApi: Pick<ClienteProductos, 'listar'>
    /** null: sorteo nuevo. */
    ficha: FichaSorteo | null
    onGuardado: (ficha: FichaSorteo) => void
  }
  let { cliente, productosApi, ficha, onGuardado }: Props = $props()

  // La ficha con la que se abrió: el formulario no se pisa si se vuelve a leer.
  // svelte-ignore state_referenced_locally
  const inicial = ficha
  let form = $state<FormSorteo>(inicial === null ? formNuevo() : formDesdeSorteo(inicial))
  const bloqueado = soloNombreYEnlace(inicial)
  const borrador = inicial === null || inicial.situacion === 'BORRADOR'
  const claveSolicitud = crypto.randomUUID()
  let jsonBase = $state.raw(JSON.stringify($state.snapshot(form)))
  const sucio = $derived(JSON.stringify(form) !== jsonBase)

  // --- Errores ---
  /** Con qué se intentó guardar (activar o borrador); null = todavía no. */
  let intento = $state<boolean | null>(null)
  let delServidor = $state.raw<Partial<Record<CampoSorteo, string>>>({})
  let arriba = $state<string | null>(null)
  let sinCosto = $state(false)
  let fechaMal = $state({ desde: false, hasta: false, fechaSorteo: false })
  const errores = $derived<Partial<Record<CampoSorteo, string>>>({ ...(intento === null ? {} : erroresSorteo(form, intento)), ...delServidor })
  const errorPremio = $derived(sinCosto ? PRODUCTO_SIN_COSTO : (errores.premio ?? null))
  const errorFechas = $derived(errores.desde ?? errores.hasta ?? errores.fechaSorteo ?? null)

  // Cualquier cambio borra lo que contestó el servidor.
  $effect(() => {
    void JSON.stringify(form)
    delServidor = {}
  })

  // --- Premio ---
  let buscador = $state<ReturnType<typeof BuscarProductoOferta>>()

  /** Lectura del lector (RN-15): llena el buscador del premio; false si está bloqueado y no hay buscador. */
  export function leer(codigo: string): boolean {
    if (!buscador) return false
    buscador.recibirLectura(codigo)
    return true
  }

  function sumar(p: Producto): boolean {
    sinCosto = p.costoCentavos <= 0
    if (sinCosto) return false
    const i = form.premio.findIndex((x) => x.productoId === p.id)
    if (i >= 0) form.premio[i].cantidad += 1
    else form.premio.push({ productoId: p.id, nombre: p.nombre, cantidad: 1, costoCentavos: p.costoCentavos })
    return true
  }

  const teCuesta = (p: ProductoForm): number => importeLinea(p.costoCentavos ?? 0, Math.round(p.cantidad * 1000))

  // --- Costo: lo calcula el backend; mientras tanto, la suma de lo que se ve en la tabla ---
  let costo = $state.raw<Costo | null>(null)
  let simSeq = 0
  const suma = $derived(form.premio.length === 0 ? null : form.premio.reduce((s, p) => s + teCuesta(p), 0))
  const pedidoCosto = $derived(
    JSON.stringify({ premio: premioDelCuerpo(form), monto_por_numero_centavos: parsearCentavos(form.montoPorNumero) ?? 0, tope: enteroPositivo(form.tope) ?? 0 }),
  )
  $effect(() => {
    const cuerpo = JSON.parse(pedidoCosto) as { premio: unknown[] }
    const mia = ++simSeq
    costo = null
    if (cuerpo.premio.length === 0) return
    const t = setTimeout(() => {
      cliente.simular(cuerpo).then(
        (c) => {
          if (mia === simSeq) costo = c
        },
        () => {
          // sin el cálculo queda la suma del premio y «Todavía no se puede calcular.»
        },
      )
    }, 300)
    return () => clearTimeout(t)
  })
  const ejemplos = $derived((parsearCentavos(form.montoPorNumero) ?? 0) > 0 && costo !== null ? textoEjemplos(costo.ejemplos) : null)

  // --- Comercio, para la vista del cupón ---
  let comercio = $state('')
  const muestra = $derived(cuponDeMuestra(form, comercio))
  onMount(() => {
    crearClienteConfiguracion(api)
      .obtener()
      .then((c) => (comercio = String(c.comercio.valores.nombre_fantasia ?? '').trim()))
      .catch(() => {})
    return anotarSinGuardar(() => sucio)
  })
  onDestroy(() => {
    simSeq++
  })

  // --- Guardar ---
  let panel = $state<HTMLElement>()
  let enVuelo = $state(false)
  let pin = $state('')
  let errorPin = $state<string | null>(null)
  let pinBloqueado = $state(false)
  let pinPedido = $state(false)
  let campoPin = $state<HTMLInputElement>()
  const directo = $derived(pinDirecto(operador.operador))
  const pedirPin = $derived(pinPedido || pidePinSorteo('guardar', { directo }))

  // El error del PIN se va al escribir (no al vaciarlo tras el rechazo).
  $effect(() => {
    if (pin !== '') untrack(() => (errorPin = null))
  })

  async function enfocarError(): Promise<void> {
    await tick()
    panel?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus()
  }

  async function guardar(activar: boolean): Promise<void> {
    if (enVuelo || pinBloqueado) return
    arriba = null
    errorPin = null
    delServidor = {}
    // Un sorteo que ya no es borrador tiene que seguir completo.
    const completo = activar || !borrador
    intento = completo
    if (Object.keys(erroresSorteo(form, completo)).length > 0 || fechaMal.desde || fechaMal.hasta || fechaMal.fechaSorteo) {
      await enfocarError()
      return
    }
    if (pedirPin && pasoPinAlConfirmar(pin, true) !== 'listo') {
      errorPin = 'Ingresá el PIN del Dueño.'
      campoPin?.focus()
      return
    }
    enVuelo = true
    try {
      const cuerpo = cuerpoSorteo(form, { activar, pin: pedirPin ? pin : '', claveSolicitud: inicial === null ? claveSolicitud : undefined })
      const guardado = inicial === null ? await cliente.crear(cuerpo) : await cliente.modificar(inicial.id, cuerpo)
      jsonBase = JSON.stringify($state.snapshot(form))
      if (pedirPin && pin !== '') operador.alPinAceptado()
      pin = ''
      onGuardado(guardado)
    } catch (e) {
      const r = resultadoDialogo(e)
      if (r.tipo === 'pin') {
        pinPedido = true
        errorPin = mensajeError(conIntentos(e))
        pinBloqueado = r.bloqueado === true
        pin = ''
        await tick()
        campoPin?.focus()
      } else {
        const campo = campoDeError(e)
        if (campo === 'arriba') arriba = r.mensaje
        else {
          delServidor = { [campo]: r.mensaje }
          await enfocarError()
        }
      }
    } finally {
      enVuelo = false
    }
  }

  const titulo = inicial === null ? 'Sorteo nuevo' : inicial.nombre
  const estado = estadoDeSorteo(inicial?.situacion ?? 'BORRADOR')
</script>

{#snippet premio()}
  <BloqueFicha titulo="Premio">
    {#if !bloqueado}
      <BuscarProductoOferta
        bind:this={buscador}
        {productosApi}
        etiqueta="Escaneá o buscá un producto para sumarlo al premio"
        testid="sorteo-premio-buscar"
        invalido={errorPremio !== null}
        onElegir={sumar}
        onBuscar={() => (sinCosto = false)}
      />
    {/if}
    {#if errorPremio !== null}<ErrorCampo>{errorPremio}</ErrorCampo>{/if}
    {#if form.premio.length > 0}
      <div class="shrink-0 overflow-x-auto rounded-control border border-linea">
        <table class="w-full table-fixed border-collapse text-control" aria-label="Productos del premio">
          <thead class="sobre-azul">
            <tr class="h-6.5 bg-azul text-minimo font-bold text-white">
              <th scope="col" class="pl-3 text-left">Producto</th>
              <th scope="col" class="w-28 px-1.5 text-left">Cantidad</th>
              <th scope="col" class="w-24 px-1.5 text-right">Costo</th>
              <th scope="col" class="w-26 px-1.5 text-right {bloqueado ? 'pr-3' : ''}">Te cuesta</th>
              {#if !bloqueado}<th scope="col" class="w-19 pr-3"><span class="sr-only">Sacar</span></th>{/if}
            </tr>
          </thead>
          <tbody>
            {#each form.premio as p, i (p.productoId)}
              <tr class="h-9.5 border-b border-linea-renglon last:border-b-0">
                <td class="truncate pl-3" title={p.nombre}>{p.nombre}</td>
                <td class="px-1.5">
                  {#if bloqueado}
                    <b class="num">{p.cantidad}</b>
                  {:else}
                    <span class="flex items-center gap-1.5">
                      <Boton tamano="renglon" soloIcono icono="menos" nombre="Uno menos de {p.nombre}" disabled={p.cantidad <= 1} onclick={() => (form.premio[i].cantidad -= 1)} />
                      <b class="num min-w-5 text-center">{p.cantidad}</b>
                      <Boton tamano="renglon" soloIcono icono="mas" nombre="Uno más de {p.nombre}" onclick={() => (form.premio[i].cantidad += 1)} />
                    </span>
                  {/if}
                </td>
                <td class="num truncate px-1.5 text-right">{p.costoCentavos === null ? '—' : formatearPantalla(p.costoCentavos)}</td>
                <td class="num truncate px-1.5 text-right font-bold {bloqueado ? 'pr-3' : ''}">{formatearPantalla(teCuesta(p))}</td>
                {#if !bloqueado}
                  <td class="pr-3 text-right"><Boton tamano="renglon" aria-label="Sacar {p.nombre}" onclick={() => form.premio.splice(i, 1)}>Sacar</Boton></td>
                {/if}
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </BloqueFicha>
{/snippet}

{#snippet cuandoYNumeros()}
  <BloqueFicha titulo="Cuándo">
    <div class="grid grid-cols-2 items-start gap-2.5 min-[80rem]:grid-cols-4">
      <CampoFecha rotulo="Compras desde" data-testid="sorteo-desde" bind:value={form.desde} bind:mal={fechaMal.desde} invalido={errores.desde !== undefined} disabled={bloqueado} />
      <CampoFecha rotulo="Compras hasta" data-testid="sorteo-hasta" bind:value={form.hasta} bind:mal={fechaMal.hasta} invalido={errores.hasta !== undefined} disabled={bloqueado} />
      <CampoFecha rotulo="Se sortea el" data-testid="sorteo-fecha" bind:value={form.fechaSorteo} bind:mal={fechaMal.fechaSorteo} invalido={errores.fechaSorteo !== undefined} disabled={bloqueado} />
      <Campo rotulo="Plazo para retirar" unidad="días" inputmode="numeric" data-testid="sorteo-plazo" bind:value={form.plazoDias} error={errores.plazoDias} disabled={bloqueado} />
    </div>
    {#if errorFechas !== null}<ErrorCampo>{errorFechas}</ErrorCampo>{/if}
  </BloqueFicha>
  <BloqueFicha titulo="Números">
    <div class="grid grid-cols-2 items-start gap-2.5">
      <CampoOferta rotulo="Un número cada" unidad="$" importe inputmode="decimal" testid="sorteo-monto" bind:valor={form.montoPorNumero} error={errores.montoPorNumero} disabled={bloqueado} />
      <Campo rotulo="Tope por compra" unidad="números" inputmode="numeric" data-testid="sorteo-tope" bind:value={form.tope} error={errores.tope} disabled={bloqueado} />
    </div>
    {#if ejemplos !== null}<p class="m-0 text-detalle text-tinta-suave">{ejemplos}</p>{/if}
  </BloqueFicha>
{/snippet}

<div class="grid shrink-0 grid-cols-1 gap-3 min-[68.75rem]:min-h-0 min-[68.75rem]:flex-1 min-[68.75rem]:shrink min-[68.75rem]:grid-cols-[minmax(0,1.25fr)_minmax(0,1fr)]">
  <Panel etiqueta="Datos del sorteo" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3" class="min-h-0" bind:elemento={panel}>
    <div class="-mx-3 -mt-3 flex min-h-11 shrink-0 flex-wrap items-center gap-2.5 border-b border-linea px-3 py-1.5">
      <h2 class="m-0 min-w-0 flex-1 truncate text-panel font-extrabold">{titulo}</h2>
      <Estado tono={estado.tono} texto={estado.texto} icono={estado.icono} testid="sorteo-estado" />
      {#if sucio}<span class="text-detalle font-semibold text-atencion">● Cambios sin guardar</span>{/if}
      {#if borrador}
        <Boton tamano="encabezado" disabled={enVuelo} data-testid="sorteo-guardar-borrador" onclick={() => void guardar(false)}>Guardar borrador</Boton>
        <Boton variante="principal" tamano="encabezado" icono="listo" disabled={enVuelo} data-testid="sorteo-activar" onclick={() => void guardar(true)}>Guardar y activar</Boton>
      {:else}
        <Boton variante="principal" tamano="encabezado" icono="listo" disabled={enVuelo || !sucio} data-testid="sorteo-guardar" onclick={() => void guardar(false)}>Guardar</Boton>
      {/if}
    </div>

    {#if arriba !== null}<Aviso tipo="error" titulo={arriba} rol="alert" class="shrink-0" onCerrar={() => (arriba = null)} />{/if}

    <Campo class="shrink-0" rotulo="Nombre" data-testid="sorteo-nombre" bind:value={form.nombre} error={errores.nombre} />

    {#if bloqueado}
      <div class="flex shrink-0 flex-col gap-2.5 rounded-bloque border border-linea bg-fondo p-2.5 [&_input:disabled]:text-tinta [&_span:has(>input:disabled)]:bg-superficie">
        <span class="flex items-center gap-1.5 text-detalle font-bold text-tinta-suave"><Icono nombre="candado" tamano={14} />Solo lectura: ya se entregaron números</span>
        {@render premio()}
        {@render cuandoYNumeros()}
      </div>
    {:else}
      {@render premio()}
      {@render cuandoYNumeros()}
    {/if}

    <BloqueFicha titulo="Grupo de WhatsApp" class="shrink-0">
      <Campo rotulo="Enlace del grupo, para el QR del cupón (opcional)" data-testid="sorteo-enlace" bind:value={form.enlace} error={errores.enlace} />
    </BloqueFicha>

    {#if pedirPin}
      <div class="mt-auto flex shrink-0 flex-col gap-1.5 pt-2.5">
        <PinEnVentana
          bind:value={pin}
          bind:elemento={campoPin}
          texto="Guardar un sorteo pide el PIN del Dueño y queda registrado."
          error={errorPin}
          data-testid="sorteo-pin"
          disabled={enVuelo || pinBloqueado}
          onRestaurar={(e) => (errorPin = e)}
          onEnter={() => void guardar(borrador)}
        />
      </div>
    {/if}
  </Panel>

  <div class="flex flex-col gap-3 min-[68.75rem]:min-h-0 min-[68.75rem]:overflow-y-auto">
    <CostoSorteo costoCentavos={costo?.costoCentavos ?? suma} margenPb={costo?.margenPb ?? null} ventasDeMasCentavos={costo?.ventasDeMasCentavos ?? null} />
    <Panel titulo="Así sale el cupón" class="shrink-0">
      <VistaCupon cupon={muestra} />
    </Panel>
  </div>
</div>
