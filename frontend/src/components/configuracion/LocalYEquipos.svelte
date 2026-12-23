<script lang="ts">
  // «Local y equipos» (lámina H-Local-y-equipos): datos del local, impresora y cajón, balanza y, a la derecha, cómo sale el
  // ticket. Un solo «Guardar» con un solo PIN (RN-21) manda cada parte a su archivo. «Abrir el cajón» pide el PIN siempre
  // (RN-21). La densidad («Tamaño de las cosas») es de este equipo: se aplica al tocarla y no pasa por «Guardar».
  import { onMount, untrack } from 'svelte'
  import { crearClienteConfiguracionPaneles, type EstadoBalanza } from '../../lib/configuracionPanelesApi'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { CHIPS_IMPRESION_DEFAULT } from '../../lib/configuracionVista'
  import { aplicarDensidad, guardarDensidad, leerDensidad, OPCIONES_DENSIDAD, type Densidad } from '../../lib/densidad'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Circulos from '../base/Circulos.svelte'
  import Icono from '../base/Icono.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'
  import { mensajeDe, type GuardarVarias, type PedirPin } from './comun'
  import BotonGuardar from './BotonGuardar.svelte'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'
  import Segmentado from './Segmentado.svelte'

  let { config, guardarVarias, pedirPin }: { config: Configuracion; guardarVarias: GuardarVarias; pedirPin: PedirPin } = $props()

  const paneles = crearClienteConfiguracionPaneles(api)
  const dato = <T,>(v: unknown, por: T): T => (v === undefined || v === null ? por : (v as T))

  function inicial() {
    return {
      nombre_fantasia: dato(config.comercio.valores.nombre_fantasia, ''),
      direccion: dato(config.comercio.valores.direccion, ''),
      telefono: dato(config.comercio.valores.telefono, ''),
      mensaje_pie: dato(config.comercio.valores.mensaje_pie, ''),
      columnas: String(dato(config.impresora.valores.columnas, 48)),
      cajon_pin: String(dato(config.impresora.valores.cajon_pin, 2)),
      modo: String(dato(config.flags.valores.impresion_modo, 'nunca')),
      porDefecto: String(dato(config.flags.valores.impresion_default, 'no_imprimir')),
      formato: String(dato(config.balanza?.valores.formato_plu, 'generico-1')),
      archivo: String(dato(config.balanza?.valores.archivo_plu, '')),
    }
  }
  let b = $state(untrack(inicial))
  let base = $state(untrack(inicial))
  const cambio = $derived(JSON.stringify(b) !== JSON.stringify(base))
  const hayBalanza = $derived(config.balanza !== undefined)
  const ean = $derived(config.flags.valores.balanza_ean as { prefijos?: string[]; valor?: string } | undefined)
  const resumenEan = $derived(ean === undefined ? '—' : `Empiezan con ${(ean.prefijos ?? []).join(' o ')} · llevan el ${ean.valor === 'peso' ? 'peso' : 'importe'}`)
  const nombreFormato = (f: string): string => (f === 'generico-1' ? 'Genérico 1' : f)

  // Tamaño de la interfaz: es de este equipo (localStorage).
  let densidad = $state<Densidad>(leerDensidad())
  function elegirDensidad(d: Densidad): void {
    densidad = d
    guardarDensidad(d)
    aplicarDensidad(d)
  }

  let estado = $state('')
  let error = $state('')
  let resultadoPrueba = $state<{ tipo: 'listo' | 'error'; texto: string } | null>(null)
  let probando = $state(false)

  let balanza = $state<EstadoBalanza | null>(null)
  let balanzaNoCarga = $state(false)
  async function cargarBalanza(): Promise<void> {
    try {
      balanza = await paneles.estadoBalanza()
      balanzaNoCarga = false
    } catch {
      balanzaNoCarga = true
    }
  }
  onMount(() => {
    if (config.balanza !== undefined) void cargarBalanza()
  })

  const nombreArchivo = (ruta: string): string => ruta.split('/').pop() || ruta
  function cuando(iso: string): string {
    const d = new Date(iso)
    const hora = new Intl.DateTimeFormat('es-AR', { hour: '2-digit', minute: '2-digit', hour12: false, timeZone: 'America/Argentina/Buenos_Aires' }).format(d)
    const dia = (x: Date): string => new Intl.DateTimeFormat('es-AR', { day: '2-digit', month: '2-digit', timeZone: 'America/Argentina/Buenos_Aires' }).format(x)
    return dia(d) === dia(new Date()) ? `hoy ${hora}` : `el ${dia(d)} ${hora}`
  }

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    resultadoPrueba = null
    const partes = [
      { nombre: 'comercio' as const, cambios: { nombre_fantasia: b.nombre_fantasia, direccion: b.direccion, telefono: b.telefono, mensaje_pie: b.mensaje_pie } },
      { nombre: 'impresora' as const, cambios: { columnas: Number(b.columnas), cajon_pin: Number(b.cajon_pin) } },
      { nombre: 'flags' as const, cambios: { impresion_modo: b.modo, impresion_default: b.porDefecto } },
      ...(hayBalanza ? [{ nombre: 'balanza' as const, cambios: { archivo_plu: b.archivo.trim(), formato_plu: b.formato } }] : []),
    ]
    try {
      estado = await guardarVarias(partes)
      if (estado !== '') {
        base = { ...b }
        if (hayBalanza) void cargarBalanza()
      }
    } catch (e) {
      error = mensajeDe(e)
    }
  }

  async function probar(accion: () => Promise<boolean>, bien: string): Promise<void> {
    estado = ''
    error = ''
    resultadoPrueba = null
    probando = true
    try {
      if (await accion()) resultadoPrueba = { tipo: 'listo', texto: bien }
    } catch (e) {
      resultadoPrueba = { tipo: 'error', texto: mensajeDe(e) }
    } finally {
      probando = false
    }
  }

  const imprimir = (): Promise<void> =>
    probar(async () => {
      await paneles.imprimirPrueba()
      return true
    }, 'Se mandó la prueba a la impresora.')
  const abrirCajon = (): Promise<void> =>
    probar(() => pedirPin((pin) => paneles.abrirCajon(pin, Number(b.cajon_pin)), { para: 'Para abrir', que: 'el cajón' }, undefined, true), 'Se abrió el cajón.')
  const actualizarArchivo = (): Promise<void> =>
    probar(async () => {
      await paneles.probarBalanza()
      await cargarBalanza()
      return true
    }, 'Se escribió el archivo de la balanza.')

  // Vista previa del ticket: lo que se cargó; los renglones de venta son de ejemplo.
  const lineasDireccion = $derived(
    b.direccion
      .split(',')
      .map((x) => x.trim())
      .filter(Boolean),
  )
  const RAYA = '--------------------------------'
</script>

<SeccionConfig titulo="Local y equipos" claseCuerpo="grid content-start gap-3 grid-cols-[minmax(0,1fr)_20.625rem] max-[1279px]:grid-cols-1">
  {#snippet accion()}
    <BotonGuardar inactivo={!cambio} onclick={() => void alGuardar()} testid="local-guardar" />
  {/snippet}
  {#snippet avisos()}
    <Resultado {estado} {error} />
  {/snippet}

  <div class="flex min-w-0 flex-col gap-3">
    <Panel titulo="Tu local" class="shrink-0">
      <Campo rotulo="Nombre del local" bind:value={b.nombre_fantasia} />
      <Campo rotulo="Dirección" bind:value={b.direccion} />
      <div class="flex items-end gap-2">
        <Campo class="flex-1" rotulo="Teléfono" inputmode="tel" bind:value={b.telefono} />
        <Campo class="flex-[1.6]" rotulo="Mensaje al pie del ticket" maxlength={42} bind:value={b.mensaje_pie} />
      </div>
    </Panel>

    <Panel titulo="Impresora y cajón" class="shrink-0">
      <Circulos
        rotulo="Ticket al cobrar"
        horizontal
        testid="chips-impresion-modo"
        elegido={b.modo}
        onElegir={(id) => (b.modo = id)}
        opciones={[
          { id: 'siempre', nombre: 'Imprimir siempre' },
          { id: 'preguntar', nombre: 'Preguntar cada vez' },
          { id: 'nunca', nombre: 'No imprimir', detalle: 'se saca después desde Ventas' },
        ]}
      />
      {#if b.modo === 'preguntar'}
        <div class="flex items-center gap-3">
          <span class="text-control font-semibold">Si pregunta, Enter hace</span>
          <Segmentado opciones={CHIPS_IMPRESION_DEFAULT} elegido={b.porDefecto as 'imprimir' | 'no_imprimir'} onElegir={(id) => (b.porDefecto = id)} etiqueta="Si pregunta, Enter hace" testid="chips-impresion-default" />
        </div>
      {/if}
      <div class="flex items-end gap-2">
        <ListaElegir
          class="flex-1"
          rotulo="Ancho de la letra"
          data-testid="chips-columnas"
          bind:value={b.columnas}
          opciones={[
            { id: '48', nombre: 'Normal · 48 letras por renglón' },
            { id: '42', nombre: 'Grande · 42 letras por renglón' },
          ]}
        />
        <ListaElegir
          class="flex-1"
          rotulo="Conexión del cajón"
          data-testid="chips-pin-cajon"
          bind:value={b.cajon_pin}
          opciones={[
            { id: '2', nombre: 'Conector 2 (el más común)' },
            { id: '5', nombre: 'Conector 5' },
          ]}
        />
      </div>
      <div class="flex items-center gap-2">
        <Boton icono="impresora" data-testid="imprimir-prueba" disabled={probando} onclick={() => void imprimir()}>Imprimir una prueba</Boton>
        <Boton icono="cajon" data-testid="abrir-cajon" disabled={probando} onclick={() => void abrirCajon()}>Abrir el cajón</Boton>
      </div>
      {#if resultadoPrueba}
        <Aviso tipo={resultadoPrueba.tipo} titulo={resultadoPrueba.texto} rol={resultadoPrueba.tipo === 'error' ? 'alert' : 'status'} testid="local-prueba" onCerrar={() => (resultadoPrueba = null)} />
      {/if}
      {#if config.impresora.pendienteReinicio}<p class="m-0 text-detalle text-tinta-suave">El ancho y el cajón se aplican al reiniciar el programa.</p>{/if}
    </Panel>

    {#if hayBalanza}
      <Panel titulo="Balanza" class="shrink-0">
        <div class="flex items-end gap-2">
          <ListaElegir class="flex-1" rotulo="Formato del archivo" data-testid="balanza-formato-plu" bind:value={b.formato} opciones={[{ id: b.formato, nombre: nombreFormato(b.formato) }]} />
          <Campo class="flex-[1.6]" rotulo="Archivo donde se guarda" data-testid="balanza-archivo-plu" placeholder="/var/lib/pos/balanza/plu.csv" bind:value={b.archivo} />
        </div>
        <div class="flex items-end gap-2">
          <ListaElegir class="flex-1" rotulo="Etiquetas de la balanza" data-testid="balanza-ean" value="actual" disabled opciones={[{ id: 'actual', nombre: resumenEan }]} />
          <span class="flex-1"></span>
        </div>
        <div class="flex items-center gap-2.5 rounded-control border px-2.5 py-2 {balanza?.actualizada ? 'border-listo-borde bg-listo-fondo' : 'border-linea bg-fondo'}" role="status" data-testid="balanza-estado">
          <Icono nombre={balanza?.actualizada ? 'listo' : 'info'} tamano={18} class={balanza?.actualizada ? 'text-listo' : 'text-tinta-suave'} />
          <span class="min-w-0 flex-1 text-control">
            {#if balanzaNoCarga}
              <b>No se pudo leer el archivo.</b>
            {:else if balanza === null}
              <b>Leyendo el archivo…</b>
            {:else if balanza.actualizada === null}
              <b>Todavía no hay archivo.</b>
            {:else}
              <b>{nombreArchivo(balanza.archivo)} · {balanza.productos} productos · actualizado {cuando(balanza.actualizada)}.</b>
            {/if}
            <span class="text-tinta-suave">Se carga en la balanza con el programa del fabricante.</span>
          </span>
          <Boton tamano="chico" data-testid="probar-balanza" disabled={probando} onclick={() => void actualizarArchivo()}>Actualizar el archivo</Boton>
        </div>
      </Panel>
    {/if}

    <Panel titulo="Esta pantalla" class="shrink-0" testid="tarjeta-densidad">
      <div class="flex items-center gap-3">
        <span class="min-w-0 flex-1">
          <b class="block text-control">Tamaño de las cosas</b>
          <span class="block text-detalle text-tinta-suave">Vale solo para este equipo y cambia al tocarlo.</span>
        </span>
        <Segmentado opciones={OPCIONES_DENSIDAD} elegido={densidad} onElegir={elegirDensidad} etiqueta="Tamaño de las cosas" testid="chips-densidad" />
      </div>
    </Panel>
  </div>

  <Panel titulo="Así sale el ticket" class="min-h-110" claseCuerpo="flex flex-col gap-2.5 p-3">
    <div class="w-62.5 self-center border border-linea bg-superficie px-3 py-3.5 text-center font-mono text-minimo leading-normal" data-testid="vista-ticket">
      {#if b.nombre_fantasia.trim()}<b class="block text-panel uppercase">{b.nombre_fantasia}</b>{/if}
      {#each lineasDireccion as l, i (i)}<span class="block">{l}</span>{/each}
      {#if b.telefono.trim()}<span class="block">Tel. {b.telefono}</span>{/if}
      <span class="block overflow-hidden whitespace-nowrap">{RAYA}</span>
      <div class="text-left whitespace-pre-wrap">22/12/2026 19:52   Venta 1.284
Atendió: Ana

2 x Coca-Cola 2,25 L    7.900,00
0,350 kg Jamón cocido  5.215,00
1 x Pan francés          2.800,00</div>
      <span class="block overflow-hidden whitespace-nowrap">{RAYA}</span>
      <b class="block text-control">TOTAL  $15.915,00</b>
      {#if b.mensaje_pie.trim()}<span class="mt-3 block">{b.mensaje_pie}</span>{/if}
    </div>
    <span class="flex-1"></span>
    <p class="m-0 text-detalle text-tinta-suave">Así sale el encabezado con lo que cargaste. Un dato vacío no imprime su línea.</p>
  </Panel>
</SeccionConfig>
