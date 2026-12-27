<script lang="ts">
  // «Local y equipos» (lámina H-Local-y-equipos): datos del local, impresora y cajón, balanza y, a la derecha, cómo sale el
  // ticket. Un solo «Guardar» (RN-21, propuesta 0149) y manda cada parte a su archivo. «Abrir el cajón» pide el PIN
  // (RN-21). La balanza se muestra por carpeta; lo que se guarda es la ruta del archivo (carpeta + nombre).
  import { onMount, untrack } from 'svelte'
  import { textoArchivoBalanza } from '../../lib/balanza'
  import { crearClienteConfiguracionPaneles, type EstadoBalanza } from '../../lib/configuracionPanelesApi'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { CHIPS_IMPRESION_DEFAULT } from '../../lib/configuracionVista'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Circulos from '../base/Circulos.svelte'
  import Icono from '../base/Icono.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'
  import { mensajeDe, type GuardarVarias, type PedirPin } from './comun'
  import GuardarPanel from './GuardarPanel.svelte'
  import SeccionConfig from './SeccionConfig.svelte'
  import Segmentado from './Segmentado.svelte'

  let { config, guardarVarias, pedirPin }: { config: Configuracion; guardarVarias: GuardarVarias; pedirPin: PedirPin } = $props()

  const paneles = crearClienteConfiguracionPaneles(api)
  const dato = <T,>(v: unknown, por: T): T => (v === undefined || v === null ? por : (v as T))

  const carpetaDe = (ruta: string): string => ruta.slice(0, Math.max(0, ruta.lastIndexOf('/')))
  const nombreArchivo = (ruta: string): string => ruta.split('/').pop() || ruta
  // Claves en orden para comparar el formato guardado con los que se ofrecen.
  const canonico = (v: unknown): string =>
    JSON.stringify(v, (_, x: unknown) => (typeof x === 'object' && x !== null && !Array.isArray(x) ? Object.fromEntries(Object.entries(x).sort(([a], [b]) => a.localeCompare(b))) : x))
  type Ean = { prefijos?: string[]; valor?: string; decimales?: number }
  const eanGuardado = (): Ean | undefined => config.flags.valores.balanza_ean as Ean | undefined
  const resumenEan = (e: Ean | undefined): string =>
    e === undefined ? '—' : `Empiezan con ${(e.prefijos ?? []).join(' o ')} · llevan el ${e.valor === 'peso' ? 'peso' : 'importe'}`
  const eanElegido = (): string => {
    const guardado = canonico({ decimales: 0, ...eanGuardado() })
    return config.flags.formatosBalanza?.find((f) => canonico({ decimales: 0, ...(f.valor as object) }) === guardado)?.clave ?? 'otro'
  }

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
      carpeta: carpetaDe(String(dato(config.balanza?.valores.archivo_plu, ''))),
      ean: eanElegido(),
    }
  }
  let b = $state(untrack(inicial))
  let base = $state(untrack(inicial))
  type PanelLocal = 'local' | 'impresora' | 'balanza'
  const CLAVES = {
    local: ['nombre_fantasia', 'direccion', 'telefono', 'mensaje_pie'],
    impresora: ['columnas', 'cajon_pin', 'modo', 'porDefecto'],
    balanza: ['formato', 'carpeta', 'ean'],
  } as const satisfies Record<PanelLocal, readonly (keyof ReturnType<typeof inicial>)[]>
  const cambio = (p: PanelLocal): boolean => CLAVES[p].some((k) => b[k] !== base[k])
  const hayBalanza = $derived(config.balanza !== undefined)
  const eanEditable = $derived((config.flags.formatosBalanza?.length ?? 0) > 0 && config.flags.catalogo.some((f) => f.clave === 'balanza_ean' && f.editable))
  const opcionesEan = $derived([
    ...(config.flags.formatosBalanza ?? []).map((f) => ({ id: f.clave, nombre: f.nombre })),
    // Un formato escrito a mano en features.json se muestra sin perderlo.
    ...(b.ean === 'otro' || !eanEditable ? [{ id: b.ean, nombre: resumenEan(eanGuardado()) }] : []),
  ])
  const nombreFormato = (f: string): string => (f === 'generico-1' ? 'Genérico 1' : f)

  /** Lo que pasó al guardar se dice en su panel. */
  let ultimo = $state<{ panel: PanelLocal; estado: string; error: string } | null>(null)
  const resultado = (p: PanelLocal) => ({ estado: ultimo?.panel === p ? ultimo.estado : '', error: ultimo?.panel === p ? ultimo.error : '' })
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

  function rutaBalanza(): string {
    const guardada = String(dato(config.balanza?.valores.archivo_plu, ''))
    if (b.carpeta === base.carpeta) return guardada
    const carpeta = b.carpeta.trim().replace(/\/+$/, '')
    return carpeta === '' ? '' : `${carpeta}/${guardada === '' ? 'plu.csv' : nombreArchivo(guardada)}`
  }
  function cuando(iso: string): string {
    const d = new Date(iso)
    const hora = new Intl.DateTimeFormat('es-AR', { hour: '2-digit', minute: '2-digit', hour12: false, timeZone: 'America/Argentina/Buenos_Aires' }).format(d)
    const dia = (x: Date): string => new Intl.DateTimeFormat('es-AR', { day: '2-digit', month: '2-digit', timeZone: 'America/Argentina/Buenos_Aires' }).format(x)
    return dia(d) === dia(new Date()) ? `hoy ${hora}` : `el ${dia(d)} ${hora}`
  }

  function partesDe(panel: PanelLocal): Parameters<GuardarVarias>[0] {
    if (panel === 'local') return [{ nombre: 'comercio', cambios: { nombre_fantasia: b.nombre_fantasia, direccion: b.direccion, telefono: b.telefono, mensaje_pie: b.mensaje_pie } }]
    if (panel === 'impresora')
      return [
        { nombre: 'impresora', cambios: { columnas: Number(b.columnas), cajon_pin: Number(b.cajon_pin) } },
        { nombre: 'flags', cambios: { impresion_modo: b.modo, impresion_default: b.porDefecto } },
      ]
    return [
      ...(b.ean !== base.ean ? [{ nombre: 'flags' as const, cambios: { balanza_ean: config.flags.formatosBalanza?.find((f) => f.clave === b.ean)?.valor } }] : []),
      { nombre: 'balanza', cambios: { archivo_plu: rutaBalanza(), formato_plu: b.formato } },
    ]
  }

  async function alGuardar(panel: PanelLocal): Promise<void> {
    ultimo = null
    resultadoPrueba = null
    try {
      const estado = await guardarVarias(partesDe(panel))
      ultimo = { panel, estado, error: '' }
      if (estado === '') return
      base = { ...base, ...Object.fromEntries(CLAVES[panel].map((k) => [k, b[k]])) }
      if (panel === 'balanza') void cargarBalanza()
    } catch (e) {
      ultimo = { panel, estado: '', error: mensajeDe(e) }
    }
  }

  async function probar(accion: () => Promise<boolean>, bien: string): Promise<void> {
    ultimo = null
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
    probar(() => pedirPin((pin) => paneles.abrirCajon(pin, Number(b.cajon_pin)), { para: 'Para abrir', que: 'el cajón' }), 'Se abrió el cajón.')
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

<SeccionConfig titulo="Local y equipos" testidGuardar="local-guardar" claseCuerpo="grid content-start gap-3 grid-cols-[minmax(0,1fr)_20.625rem] max-[1279px]:grid-cols-1">
  <div class="flex min-w-0 flex-col gap-3">
    <Panel titulo="Tu local" class="shrink-0">
      <Campo rotulo="Nombre del local" bind:value={b.nombre_fantasia} />
      <Campo rotulo="Dirección" bind:value={b.direccion} />
      <div class="flex items-end gap-2">
        <Campo class="flex-1" rotulo="Teléfono" inputmode="tel" bind:value={b.telefono} />
        <Campo class="flex-[1.6]" rotulo="Mensaje al pie del ticket" maxlength={42} bind:value={b.mensaje_pie} />
      </div>
      <GuardarPanel inactivo={!cambio('local')} {...resultado('local')} guardar={() => alGuardar('local')} />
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
      {#if resultadoPrueba}
        <Aviso tipo={resultadoPrueba.tipo} titulo={resultadoPrueba.texto} rol={resultadoPrueba.tipo === 'error' ? 'alert' : 'status'} testid="local-prueba" onCerrar={() => (resultadoPrueba = null)} />
      {/if}
      <GuardarPanel inactivo={!cambio('impresora')} {...resultado('impresora')} guardar={() => alGuardar('impresora')}>
        <Boton icono="impresora" data-testid="imprimir-prueba" disabled={probando} onclick={() => void imprimir()}>Imprimir una prueba</Boton>
        <Boton icono="cajon" data-testid="abrir-cajon" disabled={probando} onclick={() => void abrirCajon()}>Abrir el cajón</Boton>
      </GuardarPanel>
    </Panel>

    {#if hayBalanza}
      <Panel titulo="Balanza" class="shrink-0">
        <div class="flex items-end gap-2">
          <ListaElegir class="flex-1" rotulo="Formato del archivo" data-testid="balanza-formato-plu" bind:value={b.formato} opciones={[{ id: b.formato, nombre: nombreFormato(b.formato) }]} />
          <Campo class="flex-[1.6]" rotulo="Carpeta de la balanza" data-testid="balanza-carpeta" bind:value={b.carpeta} />
        </div>
        <div class="flex items-end gap-2">
          <ListaElegir class="flex-1" rotulo="Etiquetas de la balanza" data-testid="balanza-ean" bind:value={b.ean} disabled={!eanEditable} opciones={opcionesEan} />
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
              <b>{textoArchivoBalanza(balanza.productos, cuando(balanza.actualizada))}</b>
            {/if}
            <span class="text-tinta-suave">Se carga en la balanza con el programa del fabricante.</span>
          </span>
          <Boton tamano="chico" data-testid="probar-balanza" disabled={probando} onclick={() => void actualizarArchivo()}>Actualizar el archivo</Boton>
        </div>
        <GuardarPanel inactivo={!cambio('balanza')} {...resultado('balanza')} guardar={() => alGuardar('balanza')} />
      </Panel>
    {/if}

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
  </Panel>
</SeccionConfig>
