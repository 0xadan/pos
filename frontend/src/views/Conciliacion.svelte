<script lang="ts">
  // Conciliación del mes (#/conciliacion[/<AAAA-MM>[/<cuit>]]; RF-89, HU-12, CP-68, CP-69, ADR 0056; dibujos Almacén
  // Conciliacion*). Solo el Dueño. La pantalla solo lee y navega: no hay ningún POST, PUT ni PIN. «Facturar ›»,
  // «No es venta ›» y «Revisar ›» llevan a la pantalla donde se resuelve. El mes no se valida acá: lo valida el
  // backend con su 400. El lector se ignora con sonido de error (RN-15).
  import { onMount, untrack } from 'svelte'
  import AvisoLector from '../components/AvisoLector.svelte'
  import BotonPaquete from '../components/conciliacion/BotonPaquete.svelte'
  import PestanasConciliacion from '../components/conciliacion/PestanasConciliacion.svelte'
  import TablaCuentas from '../components/conciliacion/TablaCuentas.svelte'
  import TablaDevoluciones from '../components/conciliacion/TablaDevoluciones.svelte'
  import TablaNotasCredito from '../components/conciliacion/TablaNotasCredito.svelte'
  import TablaOtroMes from '../components/conciliacion/TablaOtroMes.svelte'
  import TablaRevisar from '../components/conciliacion/TablaRevisar.svelte'
  import TarjetaCuit from '../components/conciliacion/TarjetaCuit.svelte'
  import AvisoGestion from '../components/gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../components/gestion/CabeceraGestion.svelte'
  import PestanasCobros from '../components/marco/PestanasCobros.svelte'
  import Chips from '../components/gestion/Chips.svelte'
  import Desplegable from '../components/gestion/Desplegable.svelte'
  import { ErrorApi } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteConciliacion, type Conciliacion } from '../lib/conciliacionApi'
  import {
    cuitConGuiones,
    mesPorDefecto,
    mesValido,
    opcionesMes,
    plegarTarjetas,
    rotuloPestana,
    type DestinoAccion,
  } from '../lib/conciliacionVista'
  import { crearVigencia } from '../lib/vigencia'
  import { api } from '../stores/sesion.svelte'
  import { pedir } from '../stores/consultaPedida.svelte'
  import { irA, ruta } from '../stores/ruta.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  const AVISO_LECTOR = 'En esta pantalla no se puede escanear.'
  const TEXTO_ERROR_CARGA = 'No se pudo cargar la conciliación.'
  const TEXTO_ERROR_PAQUETE = 'No se pudo descargar el paquete.'

  type Pestana = 'revisar' | 'otro-mes' | 'nc' | 'devoluciones' | 'cuentas'

  const audio = crearAudioWeb()
  const cliente = crearClienteConciliacion(api)
  const vigencia = crearVigencia()
  const ahora = new Date()

  const mesRuta = $derived(ruta.partes[0] ?? '')
  const cuitRuta = $derived(ruta.partes[1] ?? '')

  let datos = $state<Conciliacion | null>(null)
  // La respuesta «Todos» del mes: de ahí salen los chips, que no cambian al elegir uno.
  let todos = $state<Conciliacion | null>(null)
  let error = $state<{ tipo: 'mes'; mensaje: string } | { tipo: 'carga' } | null>(null)
  let errorPaquete = $state(false)
  // Al cambiar de mes o de CUIT se ven las cifras anteriores atenuadas y un «Cargando…» hasta que llega lo nuevo.
  let cargando = $state(false)
  let pestana = $state<Pestana>('revisar')
  let reintento = $state(0)
  let avisoLector = $state<{ texto: string; marca: number } | null>(null)
  let marcaAviso = 0

  const hashDe = (mes: string, cuit = ''): string => `#/conciliacion/${mes}${cuit ? `/${cuit}` : ''}`

  // Sin mes en la ruta, la vista pone el que corresponde (decisión 2 del Dueño).
  $effect(() => {
    if (mesRuta === '') location.replace(hashDe(mesPorDefecto(new Date())))
  })

  $effect(() => {
    const mes = mesRuta
    const cuit = cuitRuta
    void reintento
    if (mes === '') return
    void cargar(mes, cuit)
  })

  async function cargar(mes: string, cuit: string): Promise<void> {
    const token = vigencia.nueva()
    errorPaquete = false
    cargando = true
    try {
      const faltanTodos = untrack(() => todos?.mes !== mes)
      const [filtrada, completa] = await Promise.all([
        cuit !== '' ? cliente.obtener(mes, cuit) : null,
        cuit === '' || faltanTodos ? cliente.obtener(mes) : null,
      ])
      if (!vigencia.esVigente(token)) return
      if (completa) todos = completa
      // Un CUIT que no está entre los chips pasa a «Todos».
      if (cuit !== '' && todos && !todos.cuits.some((c) => c.cuit === cuit)) {
        location.replace(hashDe(mes))
        return
      }
      datos = filtrada ?? completa
      error = null
    } catch (e) {
      if (!vigencia.esVigente(token)) return
      datos = null
      error = e instanceof ErrorApi && e.estado === 400 ? { tipo: 'mes', mensaje: e.message } : { tipo: 'carga' }
    } finally {
      if (vigencia.esVigente(token)) cargando = false
    }
  }

  const cuitElegido = $derived(cuitRuta !== '' && datos?.cuit === cuitRuta ? cuitRuta : null)
  const mesInvalido = $derived(error?.tipo === 'mes')
  const opcionesDeMes = $derived(opcionesMes(ahora, mesValido(mesRuta) ? mesRuta : undefined))
  const opcionesCuit = $derived([
    { id: 'todos', texto: 'Todos' },
    ...(todos?.cuits ?? []).map((c) => ({ id: c.cuit, texto: c.razonSocial || cuitConGuiones(c.cuit) })),
  ])
  const plegar = $derived(datos ? plegarTarjetas(datos.cuits.length, cuitElegido) : false)

  function paraRevisar(cuit: string): number {
    return datos?.inconsistencias.filter((i) => i.cuit === cuit).length ?? 0
  }

  const pestanas = $derived([
    { id: 'revisar' as const, nombre: rotuloPestana('Para revisar', datos?.inconsistencias.length ?? 0) },
    { id: 'otro-mes' as const, nombre: rotuloPestana('Facturado en otro mes', datos?.facturadoEnOtroMes.length ?? 0) },
    { id: 'nc' as const, nombre: rotuloPestana('Facturas anuladas', datos?.notasCredito.length ?? 0) },
    { id: 'devoluciones' as const, nombre: rotuloPestana('Devoluciones', datos?.devoluciones.length ?? 0) },
    { id: 'cuentas' as const, nombre: 'Última consulta' },
  ])

  function elegirMes(m: string): void {
    if (m !== '' && m !== mesRuta) irA(hashDe(m))
  }

  function elegirCuit(id: string): void {
    irA(hashDe(mesRuta, id === 'todos' ? '' : id))
  }

  function ir(destino: DestinoAccion): void {
    if (typeof destino !== 'string') pedir({ ventaId: destino.caja?.ventaId ?? null, dia: destino.caja?.dia ?? null })
    irA(typeof destino === 'string' ? destino : '#/')
  }

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    const quitar = instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: () => {
        audio.error()
        avisoLector = { texto: AVISO_LECTOR, marca: ++marcaAviso }
      },
    })
    return () => {
      quitar()
      vigencia.invalidar()
    }
  })
</script>

<CabeceraGestion
  titulo="Conciliación del mes"
  ayuda="El control del mes para el contador: compara, por cada CUIT, lo facturado con lo cobrado por medios digitales y marca las diferencias."
>
  {#snippet acciones()}
    <BotonPaquete
      mes={mesRuta}
      cuit={cuitElegido}
      deshabilitado={mesInvalido || datos === null}
      alEmpezar={() => (errorPaquete = false)}
      alFallar={() => {
        audio.error()
        errorPaquete = true
      }}
    />
  {/snippet}
  {#snippet centro()}<PestanasCobros elegida="conciliacion" />{/snippet}
</CabeceraGestion>

{#if error?.tipo === 'mes'}
  <AvisoGestion tono="error" texto={error.mensaje} testid="conciliacion-aviso" onCerrar={() => irA(hashDe(mesPorDefecto(new Date())))} />
{:else if errorPaquete}
  <AvisoGestion tono="error" texto={TEXTO_ERROR_PAQUETE} testid="conciliacion-aviso" onCerrar={() => (errorPaquete = false)} />
{/if}

<div class="flex shrink-0 items-center gap-[1em]">
  <div class="w-[13.75em] shrink-0">
    <Desplegable valor={mesInvalido || !mesValido(mesRuta) ? '' : mesRuta} etiqueta="Mes" testid="conciliacion-mes" invalido={mesInvalido} onchange={elegirMes}>
      {#if mesInvalido || !mesValido(mesRuta)}<option value="" disabled class="text-tinta-3">Elegí un mes</option>{/if}
      {#each opcionesDeMes as o (o.id)}<option value={o.id}>{o.texto}</option>{/each}
    </Desplegable>
  </div>
  {#if todos}
    <Chips
      opciones={opcionesCuit}
      elegido={cuitElegido ?? 'todos'}
      onElegir={elegirCuit}
      etiqueta="Quién factura"
      testid="conciliacion-cuits"
    />
  {/if}
  {#if cargando}
    <span class="text-tinta-2" role="status" data-testid="conciliacion-cargando">Cargando…</span>
  {/if}
</div>

{#if error?.tipo === 'carga'}
  <div role="alert" class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.5em] rounded-[0.875em] bg-superficie-2 text-center leading-[normal]" data-testid="conciliacion-error">
    <span aria-hidden="true" class="flex size-[4em] items-center justify-center rounded-full bg-error text-[1.875em] font-black text-white">✕</span>
    <div class="mt-[0.1667em] text-[1.5em] font-bold">{TEXTO_ERROR_CARGA}</div>
    <button type="button" class="boton-gestion mt-[0.75em]" data-testid="conciliacion-reintentar" onclick={() => reintento++}>Reintentar</button>
  </div>
{:else if error?.tipo === 'mes'}
  <div class="min-h-0 flex-1 rounded-[0.75em] border border-borde bg-superficie" data-testid="conciliacion-vacia-mes"></div>
{:else if datos}
  <div class={`flex shrink-0 flex-col ${plegar ? 'gap-[0.5em]' : 'gap-[0.625em]'} ${cargando ? 'opacity-50' : ''}`} aria-busy={cargando}>
    {#each datos.cuits as c (c.cuit)}
      <TarjetaCuit totales={c} mes={datos.mes} paraRevisar={paraRevisar(c.cuit)} plegada={plegar} />
    {/each}
    {#if datos.aclaracionTope}
      <div class="text-[0.875em] leading-[normal] text-tinta-2" data-testid="conciliacion-aclaracion">
        <strong class="text-tinta">Tope anual.</strong>
        {datos.aclaracionTope}
      </div>
    {/if}
  </div>

  <!-- Con varios CUIT las tarjetas ocupan el alto: la tabla no se achica a la cabecera (la pantalla desplaza). -->
  <div class="flex min-h-[16em] flex-1 flex-col gap-[0.75em] {cargando ? 'opacity-50' : ''}" aria-busy={cargando}>
    <PestanasConciliacion opciones={pestanas} elegido={pestana} onElegir={(id) => (pestana = id)} etiqueta="Conciliación" testid="pestana" />
    {#if pestana === 'revisar'}
      <TablaRevisar filas={datos.inconsistencias} conCuit={cuitElegido !== null} alIr={ir} />
    {:else if pestana === 'otro-mes'}
      <TablaOtroMes filas={datos.facturadoEnOtroMes} />
    {:else if pestana === 'nc'}
      <TablaNotasCredito filas={datos.notasCredito} />
    {:else if pestana === 'devoluciones'}
      <TablaDevoluciones filas={datos.devoluciones} />
    {:else}
      <TablaCuentas filas={datos.ultimaConsultaCuentas} />
    {/if}
  </div>
{/if}

{#if avisoLector}
  {#key avisoLector.marca}
    <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
  {/key}
{/if}
